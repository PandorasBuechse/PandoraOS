// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// With PRESET_RECIPE and PRESET_IMAGE set (a VRX recipe with a preset and the
// image it builds): the composer with no choice reproduces the yaml the
// image holds, and a choice lands in exactly those bytes.
func TestPresetAgainstImage(t *testing.T) {
	rp, ip := os.Getenv("PRESET_RECIPE"), os.Getenv("PRESET_IMAGE")
	if rp == "" || ip == "" {
		t.Skip("PRESET_RECIPE / PRESET_IMAGE not set")
	}
	rc, err := readRecipe(rp)
	if err != nil || rc.Preset == nil {
		t.Fatal("recipe without preset", err)
	}
	p := rc.Preset
	img, err := os.Open(ip)
	if err != nil {
		t.Fatal(err)
	}
	defer img.Close()
	read := func(path string) []byte {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var out []byte
		for _, r := range p.Ranges {
			b := make([]byte, r[1])
			if _, err := f.ReadAt(b, r[0]); err != nil {
				t.Fatal(err)
			}
			out = append(out, b...)
		}
		return out
	}
	def, err := p.compose(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(def, read(ip)) {
		t.Fatal("the composed default yaml differs from the image's")
	}
	if err := p.validate(map[string]string{"bf_osd": "1", "tx_power_mw": "25", "pilot_name": "Test Pilot"}); err != nil {
		t.Fatal(err)
	}
	if p.validate(map[string]string{"tx_power_mw": "1000"}) == nil || p.validate(map[string]string{"pilot_name": "a;b"}) == nil || p.validate(map[string]string{"nope": "1"}) == nil {
		t.Fatal("a wrong choice was accepted")
	}
	y, err := p.compose(map[string]string{"bf_osd": "1", "screen_mode": "1280x720@100"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(y, []byte("\nbf_osd: 1\n")) || !bytes.Contains(y, []byte("\nscreen_mode: 1280x720@100\n")) || len(y) != int(p.Size) {
		t.Fatal("the choice is not in the yaml")
	}
	out := filepath.Join(t.TempDir(), "x.img")
	if err := p.write(ip, out, y, func(int64) {}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(out), y) {
		t.Fatal("the written image does not hold the yaml")
	}
	// everything else of the image is untouched
	a, _ := os.Stat(ip)
	b, _ := os.Stat(out)
	if a.Size() != b.Size() {
		t.Fatal("size changed")
	}
	fa, _ := os.Open(ip)
	fb, _ := os.Open(out)
	defer fa.Close()
	defer fb.Close()
	ba, bb := make([]byte, 1<<20), make([]byte, 1<<20)
	var pos int64
	for {
		na, ea := fa.Read(ba)
		nb, _ := fb.Read(bb)
		if na != nb {
			t.Fatal("length")
		}
		if na == 0 {
			break
		}
		for i := 0; i < na; i++ {
			if ba[i] != bb[i] {
				in := false
				for _, r := range p.Ranges {
					if pos+int64(i) >= r[0] && pos+int64(i) < r[0]+r[1] {
						in = true
					}
				}
				if !in {
					t.Fatalf("byte %d changed outside the yaml", pos+int64(i))
				}
			}
		}
		pos += int64(na)
		if ea != nil {
			break
		}
	}
}

// Settings from older versions (a settings file saved from the card, a choice made before) go by key
// and value. "Betaflight OSD" is called "Flight Controller OSD" since 1.12.5, for the VRX it is
// still bf_osd. Every key, value and default of 1.12.5 Beta 2 has to be there with its meaning,
// only the default for radio_retries is BALANCED's new one.
func TestOldSettingsStillFit(t *testing.T) {
	p := &Preset{Size: 16384}
	b, err := os.ReadFile("tools/settings-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &p.Catalog); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(settingsBeta2), "\n") {
		f := strings.Split(l, "|") // key|default|value,value,...
		it := p.item(f[0])
		if it == nil {
			t.Errorf("%s is gone", f[0])
			continue
		}
		if it.Default != f[1] {
			t.Errorf("%s: default %q, was %q", f[0], it.Default, f[1])
		}
		if it.Type == "text" {
			continue
		}
		for _, v := range strings.Split(f[2], ",") {
			if err := p.validate(map[string]string{f[0]: v}); err != nil {
				t.Error(err)
			}
			n++
		}
	}
	if n < 100 {
		t.Error("only", n, "values looked at")
	}
	for v, want := range map[string]string{"0": "AUS", "1": "AN"} {
		y, err := p.compose(map[string]string{"bf_osd": v})
		if err != nil || !strings.Contains(string(y), "\nbf_osd: "+v+"\n") {
			t.Error("bf_osd", v, err)
		}
		for _, o := range p.item("bf_osd").Options {
			if o.Value == v && !strings.HasPrefix(o.Label, want) {
				t.Errorf("bf_osd %s is now %q", v, o.Label)
			}
		}
	}
}

// 1.12.6: the three cockpits. The catalogue is in the VRX Pro's image alone (tools/add_preset.py), the
// one receiver that has the graphics chip CHOPPER and FIGHTER JET need.
func TestCockpitStyles(t *testing.T) {
	p := &Preset{Size: 16384}
	b, err := os.ReadFile("tools/settings-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &p.Catalog); err != nil {
		t.Fatal(err)
	}
	const firmware = "2.0" // the VRX Pro's; the other packages stay at 1.12.6
	if p.Catalog.Version != firmware {
		t.Errorf("catalogue %s, patcher %s", p.Catalog.Version, firmware)
	}
	for _, v := range []string{"20", "21", "22", "23", "24"} {
		y, err := p.compose(map[string]string{"hud_overlay": v})
		if err != nil || !strings.Contains(string(y), "\nhud_overlay: "+v+"\n") {
			t.Error(v, err)
		}
	}
	if p.validate(map[string]string{"hud_overlay": "25"}) == nil {
		t.Error("a style the VRX does not have")
	}
}

const settingsBeta2 = `
link_preset|1|0,1,2,3,4,5
bf_osd|0|0,1
hud_overlay|17|1,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,2,3,0
signal_border|3|3,2,1,0
missing_slices|3|3,2,0,1
night_mode|0|0,1,2,3
detect_warn|2|0,1,2
cam_sharp_apply|0|0,-1,2,5
screen_mode||,1280x720@100,1920x1080@60,1280x720@60
display_lock|3|3,0,1,2
tx_power_mw|500|500,501,400,316,200,150,100,25
ar8030_max_bw_mhz|40|40,20,10
ar8030_link_profile|1|3,1,0,2
ar8030_frame_mode|2|2,0
enc_profile|0|2,1,0
heal_speed|1|2,1,0
breakup_style|0|0,1
radio_retries|4|3,1,4,5,0,2
temporal_layers|0|0,1
video_smooth|1|1,2,0
dvr_auto|1|1,0
dvr_audio|1|1,0
dvr_screen_size|0|0,1
usb_camera|0|0,1
warn_tones|0|0,1
voice|0|0,1,2
settings_backup|1|1,0
anim_level|2|2,1,0
season_greet|1|1,0
volt_mode|0|0,1
ui_lang||,0,1,2,3,4,5,6
pilot_name|PandorasBuechse|
web_test_api|1|1,0
rc_sticks|1|1,0
trick_counter|0|0,1
highlight_clips|1|1,0
race_scale|100|100,75,50,35,25,15
signal_compass|1|1,0
crash_assist|1|1,0
crash_rec|0|1,0
trick_hs_reset|0|0,1
`
