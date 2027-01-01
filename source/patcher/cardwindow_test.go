// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "testing"

func TestCardWindowTitle(t *testing.T) {
	for _, c := range []struct {
		title   string
		letters []string
		want    bool
	}{
		{"dvr (G:)", nil, true},
		{"DVR (H:) - File Explorer", nil, true},
		{"dvr", nil, true},
		{"USB-Laufwerk (G:)", []string{"G"}, true},
		{"Downloads", []string{"G"}, false},
		{"dvrstuff", nil, false},
		{"Dieser PC", []string{"G"}, false},
		{"Data (E:)", []string{"G"}, false},
	} {
		if got := cardWindowTitle(c.title, c.letters); got != c.want {
			t.Errorf("%q %v: %v, want %v", c.title, c.letters, got, c.want)
		}
	}
}
