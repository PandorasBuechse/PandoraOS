package main

import (
	"encoding/json"
	"os"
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
	if line(y, "ar8030_max_bw_mhz") != "10" || line(y, "enc_profile") != "2" || line(y, "radio_retries") != "0" {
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
