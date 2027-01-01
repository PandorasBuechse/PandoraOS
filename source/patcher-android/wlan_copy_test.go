// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "testing"

func TestIsCardWlan(t *testing.T) {
	for p, want := range map[string]bool{"PandoraOS/wlan.txt": true, "/mnt/x/PANDORAOS/WLAN.TXT": true, "wlan.txt": false, "PandoraOS/settings.yaml": false, "DCIM/wlan.txt": false} {
		if isCardWlan(p) != want {
			t.Errorf("%s: %v", p, !want)
		}
	}
}
