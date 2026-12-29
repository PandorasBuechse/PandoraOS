// SPDX-License-Identifier: GPL-2.0-or-later
/* AR9311 MMC hosts use the SoC clock provider for source/gate configuration. */
#include <linux/clk.h>
#include <linux/module.h>
#include <linux/of.h>
#include <linux/platform_device.h>

#include "dw_mmc.h"
#include "dw_mmc-pltfm.h"

static int ar_dwmmc_probe(struct platform_device *pdev)
{
	struct clk *clk;

	/* dw_mmc permits a clock-frequency-only fallback. This board requires
	 * a real CIU clock: fail/defer instead of relying on bootloader gates.
	 * The core acquires/enables it and sets its rate during registration.
	 */
	clk = devm_clk_get(&pdev->dev, "ciu");
	if (IS_ERR(clk))
		return dev_err_probe(&pdev->dev, PTR_ERR(clk), "MMC source clock unavailable\n");
	return dw_mci_pltfm_register(pdev, NULL);
}

static const struct of_device_id ar_dwmmc_match[] = {
	{ .compatible = "artosyn,proxima-dw-mshc" },
	{ }
};
MODULE_DEVICE_TABLE(of, ar_dwmmc_match);

static struct platform_driver ar_dwmmc_driver = {
	.probe = ar_dwmmc_probe,
	.remove = dw_mci_pltfm_remove,
	.driver = {
		.name = "dwmmc_artosyn",
		.probe_type = PROBE_PREFER_ASYNCHRONOUS,
		.of_match_table = ar_dwmmc_match,
		.pm = &dw_mci_pltfm_pmops,
	},
};
module_platform_driver(ar_dwmmc_driver);
MODULE_DESCRIPTION("Artosyn AR9311 DesignWare MMC glue");
MODULE_LICENSE("GPL");
