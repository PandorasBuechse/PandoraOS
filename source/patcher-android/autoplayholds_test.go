// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "testing"

func TestAutoplayHolds(t *testing.T) {
	var h holds
	a := h.take()
	if !h.last(a) {
		t.Fatal("alone: it has to switch it on again")
	}
	b := h.take()
	if h.last(a) || !h.last(b) {
		t.Fatal("the first card's watch would switch it on under the second")
	}
}
