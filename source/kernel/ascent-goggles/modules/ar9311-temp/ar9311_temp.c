// SPDX-License-Identifier: GPL-2.0-or-later
// The AR9311's SoC temperature sensor (the vendor DT's "artosyn,protemp",
// temperature@a108000) as hwmon temp1_input, for kernels without IIO. The
// block free-runs a 9-bit code at 0xcc (bits 7:0) and 0xd0 (bit 0, bit 8);
// probe enables it as the vendor driver does (CTRL bit 0, CFG bits 6:4).
// Conversion is the vendor's, kept linear here to the millidegree:
// T = (code * 5320 - 1373400) / 10000 degrees C (300 -> 22, 355 -> 51).
// Register map and conversion: Missing-Lynk ml-kernel
// docs/artosyn-protemp.md and modules/artosyn_protemp.c, which is the IIO
// version of the same driver.
//
// With "artosyn,vin-channel" and "artosyn,vin-ratio-permille" in its node,
// and a window covering the SAR ADC (0x21c, the vendor's adc@a108000), it is
// the board's supply as in0_input too, in millivolts: the SAR ADC (10-bit)
// sampled as the vendor driver does (Missing-Lynk docs/artosyn-adc.md) and
// scaled by the board's divider. The pin's millivolts follow stock P1's own
// two points (its adc.sh: code 425 = 887 mV, 573 = 1180 mV), offset by the
// channel's own reading of the on-chip reference (code 425 there), taken at
// probe, as the vendor does.
//
// With "artosyn,vin-fit" instead of the ratio, the supply comes from the raw
// code by the board's own piecewise-linear fit, as stock's receiver does it on
// the Ascent VRX (ar_ldy_gnd's fpv_gnd_fitting_raw_voltage, board 485):
// triplets <last-code slope-uV-per-code offset-uV>, the first whose last code
// is at or above the reading applies: mV = (code * slope - offset) / 1000.
//
// That fit is for codes taken with ADC_EN off. ar_ldy_gnd writes CTRL = 1 when
// it reads the chip's temperature (fpv_sys_get_cpu_temp), so the bit U-Boot had
// set is off from then on, and libhal_adc, which reads the supply, leaves CTRL
// alone. With the bit on the codes are others: a pull request's meter reading on
// the Ascent Goggles (8.102 V, 179 codes under the reference, 246 with the P1's
// reference of 425) comes out below 0 V in the goggles' fit. So for a fit the
// bit goes off for the reading. The goggles (board 401) take the ratio of that
// meter reading instead, the only one there is, and stay with the bit on;
// their device tree, which an update does not write, still has the fit alone.
// vin_raw (sysfs) has the codes of both ways and what either makes of them.
#include <linux/delay.h>
#include <linux/hwmon.h>
#include <linux/io.h>
#include <linux/module.h>
#include <linux/mod_devicetable.h>
#include <linux/mutex.h>
#include <linux/of.h>
#include <linux/platform_device.h>
#include <linux/sort.h>
#include <linux/sysfs.h>

#define CTRL		0x00
#define CTRL_EN		BIT(0)
#define CFG		0x38
#define CFG_BITS	0x70
#define DATA_LO		0xcc
#define DATA_HI		0xd0
#define SAMPLES		8

#define ADC_EN		BIT(7)		/* in CTRL */
#define ADC_SAMPLE	0x18		/* 0: a burst, 1: done */
#define ADC_CHAN	0x24
#define ADC_CALIB	0x2c
#define ADC_CALIB_REF	BIT(3)		/* the channel reads the on-chip reference */
#define ADC_RESET	0x200
#define ADC_DATA	0x210
#define ADC_WINDOW	0x214
#define ADC_SAMPLES	64		/* the vendor DT's samp-count */
#define ADC_REF_MV	887		/* stock P1 adc.sh: code 425 */
#define ADC_REF_MIN	300		/* a reference outside these is none */
#define ADC_REF_MAX	700
#define F401_RATIO	15216		/* fpvOS pull request 63: 8.102 V on a meter */
#define F401_FIT_UV	150000		/* stock adds 150 mV to the fit on board 401 */
#define ADC_SLOPE_UV	1980		/* (1180 - 887) mV over (573 - 425) codes */

struct ar9311_temp {
	void __iomem *regs;
	struct mutex adc_lock;
	u32 vin_channel;
	u32 vin_ratio;			/* per mille, 0: no in0 */
	int vin_ref;			/* the channel's reference code */
	u32 vin_fit[3][3];		/* <last code, uV per code, uV offset> */
	int vin_fits;			/* 0: no fit */
	bool vin_metered;		/* the ratio applies though there is a fit */
};

static int cmp_u16(const void *a, const void *b)
{
	return *(const u16 *)a - *(const u16 *)b;
}

/* Eight back-to-back codes, the outer quarter dropped, the rest averaged. */
static unsigned int ar9311_temp_code(struct ar9311_temp *t)
{
	u16 s[SAMPLES];
	unsigned int sum = 0;

	for (int i = 0; i < SAMPLES; i++)
		s[i] = (readl(t->regs + DATA_LO) & 0xff) | (readl(t->regs + DATA_HI) & 1) << 8;
	sort(s, SAMPLES, sizeof(s[0]), cmp_u16, NULL);
	for (int i = 1; i < SAMPLES - 1; i++)
		sum += s[i];
	return DIV_ROUND_CLOSEST(sum, SAMPLES - 2);
}

/* One reading of a channel as the vendor takes it: select, open a burst, 16
 * reads to settle, ADC_SAMPLES kept, close; the outer eighths dropped.
 * stock: with ADC_EN off meanwhile, as ar_ldy_gnd has it. */
static int ar9311_adc_code(struct ar9311_temp *t, u32 channel, bool ref, bool stock)
{
	u16 s[ADC_SAMPLES];
	unsigned int sum = 0;
	int i;

	mutex_lock(&t->adc_lock);
	if (stock) {
		writel(readl(t->regs + CTRL) & ~ADC_EN, t->regs + CTRL);
		usleep_range(3000, 4000);
	}
	if (ref)
		writel(readl(t->regs + ADC_CALIB) | ADC_CALIB_REF, t->regs + ADC_CALIB);
	writel(channel & 0xff, t->regs + ADC_CHAN);
	writel(0, t->regs + ADC_SAMPLE);
	for (i = 0; i < 16; i++)
		readl(t->regs + ADC_DATA);
	for (i = 0; i < ADC_SAMPLES; i++)
		s[i] = readl(t->regs + ADC_DATA) & 0x3ff;
	writel(1, t->regs + ADC_SAMPLE);
	if (ref)
		writel(readl(t->regs + ADC_CALIB) & ~ADC_CALIB_REF, t->regs + ADC_CALIB);
	if (stock)
		writel(readl(t->regs + CTRL) | ADC_EN, t->regs + CTRL);
	mutex_unlock(&t->adc_lock);

	sort(s, ADC_SAMPLES, sizeof(s[0]), cmp_u16, NULL);
	for (i = ADC_SAMPLES / 8; i < ADC_SAMPLES - ADC_SAMPLES / 8; i++)
		sum += s[i];
	return DIV_ROUND_CLOSEST(sum, ADC_SAMPLES - ADC_SAMPLES / 4);
}

static long ar9311_fit_mv(struct ar9311_temp *t, long code)
{
	long uv;
	int i;

	for (i = 0; i < t->vin_fits - 1 && code > t->vin_fit[i][0]; i++)
		;
	uv = code * (long)t->vin_fit[i][1] - (long)t->vin_fit[i][2];
	return uv <= 0 ? 0 : uv / 1000;
}

static long ar9311_ratio_mv(struct ar9311_temp *t, long code)
{
	long pin_uv = ADC_REF_MV * 1000L + (code - t->vin_ref) * ADC_SLOPE_UV;

	return pin_uv <= 0 ? 0 : pin_uv * t->vin_ratio / 1000000;
}

static bool ar9311_ref_ok(struct ar9311_temp *t)
{
	return t->vin_ref >= ADC_REF_MIN && t->vin_ref <= ADC_REF_MAX;
}

static int ar9311_vin_mv(struct ar9311_temp *t, long *mv)
{
	bool fit = t->vin_fits && !t->vin_metered;
	int code;

	if (t->vin_metered && !ar9311_ref_ok(t))	/* the ratio counts from it */
		return -ENODATA;
	code = ar9311_adc_code(t, t->vin_channel, false, fit);
	*mv = fit ? ar9311_fit_mv(t, code) : ar9311_ratio_mv(t, code);
	return 0;
}

/* For the log: what the block gives in either way, whatever in0 is made of. */
static ssize_t vin_raw_show(struct device *dev, struct device_attribute *attr, char *buf)
{
	struct ar9311_temp *t = dev_get_drvdata(dev);
	int on, off = -1;

	if (!t->vin_ratio)
		return -ENODATA;
	on = ar9311_adc_code(t, t->vin_channel, false, false);
	if (t->vin_fits)
		off = ar9311_adc_code(t, t->vin_channel, false, true);
	return sysfs_emit(buf, "ch %u ctrl %#x ref %d code %d = %ld mV, as stock %d = %ld mV, in0 by %s\n",
			  t->vin_channel, readl(t->regs + CTRL), t->vin_ref, on,
			  t->vin_metered || !t->vin_fits ? ar9311_ratio_mv(t, on) : -1L, off,
			  t->vin_fits ? ar9311_fit_mv(t, off) : -1L,
			  t->vin_fits && !t->vin_metered ? "fit" : "ratio");
}
static DEVICE_ATTR_RO(vin_raw);

static struct attribute *ar9311_temp_attrs[] = {
	&dev_attr_vin_raw.attr,
	NULL
};
ATTRIBUTE_GROUPS(ar9311_temp);

/* The vendor probe's order: data path reset, reference off, burst closed,
 * then the enable (CTRL is shared with the temperature engine: one bit). */
static void ar9311_adc_init(struct ar9311_temp *t)
{
	writel(0, t->regs + ADC_RESET);
	writel(readl(t->regs + ADC_CALIB) & ~ADC_CALIB_REF, t->regs + ADC_CALIB);
	writel(1, t->regs + ADC_SAMPLE);
	writel(readl(t->regs + CTRL) | ADC_EN, t->regs + CTRL);
	t->vin_ref = ar9311_adc_code(t, t->vin_channel, true, false);
}

static umode_t ar9311_temp_visible(const void *data, enum hwmon_sensor_types type,
				   u32 attr, int channel)
{
	const struct ar9311_temp *t = data;

	if (type == hwmon_temp)
		return attr == hwmon_temp_input ? 0444 : 0;
	if (type == hwmon_in && t->vin_ratio)
		return attr == hwmon_in_input || attr == hwmon_in_label ? 0444 : 0;
	return 0;
}

static int ar9311_temp_read(struct device *dev, enum hwmon_sensor_types type,
			    u32 attr, int channel, long *val)
{
	struct ar9311_temp *t = dev_get_drvdata(dev);

	if (type == hwmon_in && attr == hwmon_in_input)
		return ar9311_vin_mv(t, val);
	if (type != hwmon_temp || attr != hwmon_temp_input)
		return -EOPNOTSUPP;
	/* millidegrees: (code * 5320 - 1373400) / 10 */
	*val = ((long)ar9311_temp_code(t) * 5320 - 1373400) / 10;
	return 0;
}

static int ar9311_temp_read_string(struct device *dev, enum hwmon_sensor_types type,
				   u32 attr, int channel, const char **str)
{
	if (type != hwmon_in || attr != hwmon_in_label)
		return -EOPNOTSUPP;
	*str = "vin";
	return 0;
}

static const struct hwmon_ops ar9311_temp_ops = {
	.is_visible = ar9311_temp_visible,
	.read = ar9311_temp_read,
	.read_string = ar9311_temp_read_string,
};

static const struct hwmon_channel_info *const ar9311_temp_info[] = {
	HWMON_CHANNEL_INFO(temp, HWMON_T_INPUT),
	HWMON_CHANNEL_INFO(in, HWMON_I_INPUT | HWMON_I_LABEL),
	NULL
};

static const struct hwmon_chip_info ar9311_temp_chip = {
	.ops = &ar9311_temp_ops,
	.info = ar9311_temp_info,
};

static int ar9311_temp_probe(struct platform_device *pdev)
{
	struct device *dev = &pdev->dev;
	struct ar9311_temp *t;
	struct resource *r;
	struct device *hw;
	int n;

	t = devm_kzalloc(dev, sizeof(*t), GFP_KERNEL);
	if (!t)
		return -ENOMEM;
	r = platform_get_resource(pdev, IORESOURCE_MEM, 0);
	if (!r)
		return -EINVAL;
	/* Not exclusive: the SAR ADC's window covers this one (vendor DT). */
	t->regs = devm_ioremap(dev, r->start, resource_size(r));
	if (!t->regs)
		return -ENOMEM;
	writel(readl(t->regs + CTRL) | CTRL_EN, t->regs + CTRL);
	writel(readl(t->regs + CFG) | CFG_BITS, t->regs + CFG);

	mutex_init(&t->adc_lock);
	n = of_property_count_u32_elems(dev->of_node, "artosyn,vin-fit");
	if (n > 0 && n % 3 == 0 && n <= 9 &&
	    !of_property_read_u32_array(dev->of_node, "artosyn,vin-fit", &t->vin_fit[0][0], n)) {
		t->vin_fits = n / 3;
		t->vin_ratio = 1000;	/* in0 shown; the fit gives its value */
		if (of_machine_is_compatible("caddx,ascent-f401")) {
			t->vin_metered = true;
			t->vin_ratio = F401_RATIO;
			for (int i = 0; i < t->vin_fits; i++)
				t->vin_fit[i][2] -= F401_FIT_UV;
		}
	}
	if (!of_property_read_u32(dev->of_node, "artosyn,vin-channel", &t->vin_channel) &&
	    (t->vin_fits ||
	     (!of_property_read_u32(dev->of_node, "artosyn,vin-ratio-permille", &t->vin_ratio) && t->vin_ratio))) {
		if (t->vin_channel > 7 || resource_size(r) < ADC_WINDOW) {
			dev_warn(dev, "vin: channel %u or a window of %#llx unusable, no in0\n",
				 t->vin_channel, (unsigned long long)resource_size(r));
			t->vin_ratio = 0;
			t->vin_fits = 0;
		} else {
			ar9311_adc_init(t);
			if (t->vin_fits)
				dev_info(dev, "vin: channel %u, raw-code fit of %d segments\n",
					 t->vin_channel, t->vin_fits);
			else
				dev_info(dev, "vin: channel %u, reference code %d, x%u.%03u\n",
					 t->vin_channel, t->vin_ref, t->vin_ratio / 1000, t->vin_ratio % 1000);
		}
	}

	/* a fit with no channel to read: no in0 */
	if (t->vin_fits && of_property_read_u32(dev->of_node, "artosyn,vin-channel", &t->vin_channel)) {
		t->vin_fits = 0;
		t->vin_ratio = 0;
	}
	hw = devm_hwmon_device_register_with_info(dev, "ar9311_temp", t, &ar9311_temp_chip,
						  ar9311_temp_groups);
	return PTR_ERR_OR_ZERO(hw);
}

static const struct of_device_id ar9311_temp_of[] = {
	{ .compatible = "artosyn,protemp" },
	{ }
};
MODULE_DEVICE_TABLE(of, ar9311_temp_of);

static struct platform_driver ar9311_temp_driver = {
	.probe = ar9311_temp_probe,
	.driver = {
		.name = "ar9311-temp",
		.of_match_table = ar9311_temp_of,
	},
};
module_platform_driver(ar9311_temp_driver);

MODULE_DESCRIPTION("AR9311 SoC temperature sensor and board supply (hwmon)");
MODULE_LICENSE("GPL");
