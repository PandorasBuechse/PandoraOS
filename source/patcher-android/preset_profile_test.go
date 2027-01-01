// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

// The catalogue's profile: its "sets" decide the keys they name, EIGENE
// leaves the single choices, and the default yaml is BALANCED.
func TestProfileSets(t *testing.T) {
	b, err := os.ReadFile("tools/settings-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	p := &Preset{Size: 16384}
	if err := json.Unmarshal(b, &p.Catalog); err != nil {
		t.Fatal(err)
	}
	line := func(y []byte, k string) string {
		for _, l := range strings.Split(string(y), "\n") {
			if strings.HasPrefix(l, k+": ") {
				return strings.TrimPrefix(l, k+": ")
			}
		}
		return "?"
	}
	y, err := p.compose(map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	if line(y, "link_preset") != "1" || line(y, "ar8030_link_profile") != "1" || line(y, "video_smooth") != "1" {
		t.Fatal("default not BALANCED")
	}
	// RANGE wins over a single choice that came along
	y, _ = p.compose(map[string]string{"link_preset": "3", "ar8030_max_bw_mhz": "40"})
	if line(y, "ar8030_max_bw_mhz") != "20" || line(y, "enc_profile") != "2" || line(y, "radio_retries") != "0" {
		t.Fatal("RANGE not applied", line(y, "ar8030_max_bw_mhz"))
	}
	// EIGENE keeps the single choices
	y, _ = p.compose(map[string]string{"link_preset": "5", "ar8030_max_bw_mhz": "20", "video_smooth": "0"})
	if line(y, "ar8030_max_bw_mhz") != "20" || line(y, "video_smooth") != "0" || line(y, "link_preset") != "5" {
		t.Fatal("EIGENE changed the single choices")
	}
	if err := p.validate(map[string]string{"link_preset": "4", "radio_retries": "2"}); err != nil {
		t.Fatal(err)
	}
}

// The profiles as the VRX has them (kLinkPresets, hud/osd_detail.hpp, 3849edb; RANGE as the
// VRX Pro runs it: from 20 MHz). Otherwise its menu says CUSTOM after flashing.
func TestProfilesAsOnVRX(t *testing.T) {
	b, err := os.ReadFile("tools/settings-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	p := &Preset{Size: 16384}
	if err := json.Unmarshal(b, &p.Catalog); err != nil {
		t.Fatal(err)
	}
	keys := []string{"ar8030_link_profile", "ar8030_max_bw_mhz", "ar8030_frame_mode", "enc_profile", "heal_speed", "radio_retries", "video_smooth", "missing_slices"}
	for i, want := range [][8]int{
		{0, 40, 2, 0, 1, 3, 0, 3},
		{1, 40, 2, 0, 1, 4, 1, 3},
		{1, 40, 2, 1, 0, 4, 1, 3},
		{3, 20, 0, 2, 2, 0, 1, 3},
		{1, 40, 0, 0, 0, 0, 0, 2},
	} {
		sets := map[string]string{}
		for k, key := range keys {
			sets[key] = fmt.Sprint(want[k])
		}
		if o := p.item("link_preset").Options[i]; o.Value != fmt.Sprint(i) || !reflect.DeepEqual(o.Sets, sets) {
			t.Errorf("%s: %v, the VRX has %v", o.Label, o.Sets, sets)
		}
	}
	// with nothing chosen the page must not count a change: the defaults are BALANCED's
	for k, v := range p.effective(nil) {
		if d := p.item(k).Default; d != v {
			t.Errorf("%s: default %s, BALANCED sets %s", k, d, v)
		}
	}
	// an older image brings its own catalogue, and its values stay
	old := &Preset{Size: 16384, Catalog: PresetCatalog{Groups: []PresetGroup{{Items: []PresetItem{
		{Key: "link_preset", Default: "1", Options: []PresetOption{{Value: "0", Sets: map[string]string{"radio_retries": "2"}}, {Value: "1", Sets: map[string]string{"radio_retries": "3"}}}},
		{Key: "radio_retries", Default: "3", Options: []PresetOption{{Value: "3"}, {Value: "2"}}},
	}}}}}
	for v, want := range map[string]string{"0": "2", "1": "3"} {
		if y, err := old.compose(map[string]string{"link_preset": v}); err != nil || !strings.Contains(string(y), "\nradio_retries: "+want+"\n") {
			t.Error("older image, profile", v, err)
		}
	}
}
