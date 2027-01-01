// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWlan(t *testing.T) {
	// IEEE 802.11's own example; the VRX's test has the same one (wifi_home_test.cpp).
	l, err := wlanLine("IEEE", "password")
	if err != nil || l != "NET=49454545 f42c6fc52df0ebef9ebb4b90b38a5f902e83fe1b135a70e23aed762e9710a12e" {
		t.Fatal(l, err)
	}
	for _, k := range []string{"kurz123", strings.Repeat("a", 64), "Kennwörter"} {
		_, err := wlanLine("Heim", k)
		if err == nil {
			t.Error("genommen:", k)
		} else if strings.Contains(err.Error(), k) {
			t.Error("Kennwort in der Meldung:", err)
		}
	}
	if _, err := wlanLine("", "12345678"); err == nil {
		t.Error("ohne Namen genommen")
	}
	p := filepath.Join(t.TempDir(), "PandoraOS", "wlan.txt")
	for _, n := range []string{"a", "b", "c", "d", "c"} {
		l, _ := wlanLine(n, "Suchwort geheim")
		if err := writeWlan(p, l); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(p)
	got := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(got) != 3 || !strings.HasPrefix(got[0], "NET=63 ") || !strings.HasPrefix(got[1], "NET=64 ") || !strings.HasPrefix(got[2], "NET=62 ") {
		t.Error(got)
	}
	if strings.Contains(string(b), "Suchwort") {
		t.Error("Kennwort im Klartext auf der Karte")
	}
	if !isCardWlan(p) || isCardWlan(filepath.Join("PandoraOS", "settings.yaml")) {
		t.Error("isCardWlan")
	}
	if err := writeWlan(p, ""); err != nil || exists(p) {
		t.Error("nicht gelöscht", err)
	}
}
