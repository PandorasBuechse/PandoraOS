package main

import "testing"

func TestIsCardWlan(t *testing.T) {
	for p, want := range map[string]bool{"PandoraOS/wlan.txt": true, "/mnt/x/PANDORAOS/WLAN.TXT": true, "wlan.txt": false, "PandoraOS/settings.yaml": false, "DCIM/wlan.txt": false} {
		if isCardWlan(p) != want {
			t.Errorf("%s: %v", p, !want)
		}
	}
}
