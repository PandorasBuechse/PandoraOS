// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"pandoraos/patcher/zuschauer/nachbau"
)

// The menu is offered only at a unit that has the page for the WiFi.
func TestImNetz(t *testing.T) {
	n := &nachbau.VRX{Code: "123456"}
	s := httptest.NewServer(n)
	defer s.Close()
	lies := func(v *VRX) bool {
		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		v.Lies(ctx, nil)
		return v.ImNetz()
	}
	v, err := NeuVRX(s.URL, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if v.ImNetz() {
		t.Error("known before it was asked")
	}
	if !lies(v) {
		t.Error("asks for its code, so it has the WiFi's page")
	}
	w, _ := NeuVRX(s.URL, "654321", true)
	if w.Wie(v); !w.ImNetz() {
		t.Error("another code, the same unit: forgotten")
	}
	n.OhneNetz.Store(true)
	if lies(v) {
		t.Error("no /stream.mp4: a receiver without WiFi")
	}
	o, _ := NeuVRX("http://127.0.0.1:1", "", true)
	if o.Wie(w); o.ImNetz() || lies(o) {
		t.Error("another unit, out of reach: nothing known")
	}
}
