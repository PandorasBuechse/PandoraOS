// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// PATCHER_TEST_AIR17=PandoraOS-Air-1.14.pandora, Caddx's 18.21.17 in the cache: an Air recipe on
// 18.21.17 needs no 350 MB zip, builds byte for byte and leaves the boot loader alone.
func TestAir17(t *testing.T) {
	f := os.Getenv("PATCHER_TEST_AIR17")
	if f == "" {
		t.Skip("PATCHER_TEST_AIR17 not set")
	}
	rc, err := readRecipe(f)
	if err != nil || rc.Kind != "air" || rc.needsCaddx() {
		t.Fatal(err, rc)
	}
	out := filepath.Join(t.TempDir(), rc.Name)
	if err := rc.assemble("", cacheDir(), out, func(string, int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if v := checkAirImage(rc.Name, b); !v.OK || airApp(b) != "PandoraOS Air 1.14" {
		t.Fatal(airApp(b), v)
	}
	for _, o := range []int{0x15, 0x21, 0x80 + 4711, airUbiOffset - 9} {
		c := append([]byte(nil), b...)
		c[o]++
		if checkAirImage(rc.Name, c).OK {
			t.Errorf("0x%x changed and still taken", o)
		}
	}
	// neither the image nor its recipe, under the Nexus's name, goes on a Nexus
	if v := checkNexusImage(b); v.OK {
		t.Error("the Lite's image passes for the Nexus")
	}
	as := filepath.Join(t.TempDir(), "PandoraOS-Nexus-1.14.pandora")
	r, _ := os.ReadFile(f)
	os.WriteFile(as, r, 0o644)
	if s, err := nexusMake(as, func(string, string, int64, int64) {}); err == nil || s != nil {
		t.Error("the Lite's recipe passes for the Nexus")
	}
	stock, err := os.ReadFile(nexusStockPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][]byte{stock, nexusBack(stock)} {
		if airApp(c) != airStock || !checkAirImage("Ascent_H_Sky_18_21_17.img", c).OK {
			t.Error("Caddx's own not known")
		}
	}
}
