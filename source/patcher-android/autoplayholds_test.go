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
