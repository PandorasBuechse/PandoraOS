// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"bytes"
	"compress/zlib"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pandoraos/patcher/zuschauer/nachbau"
)

// The VRX holds the picture back: said so, on the same connection, and live again by itself.
func TestBildPausiert(t *testing.T) {
	v, d, _ := auf(t, "", Werte{Max: 5})
	warte(t, "live", 5*time.Second, func() bool { return d.Zustand().Quelle == "live" })
	v.Pause.Store(true)
	warte(t, "paused", 4*time.Second, func() bool { return d.Zustand().Quelle == "wlan_schwach" })
	for range 100 { // longer than stillBild
		time.Sleep(100 * time.Millisecond)
		if s := d.Zustand().Quelle; s != "wlan_schwach" {
			t.Fatal("while paused:", s)
		}
	}
	v.Pause.Store(false)
	warte(t, "live again", 4*time.Second, func() bool { return d.Zustand().Quelle == "live" })
	if n := v.Gesamt.Load(); n != 1 {
		t.Errorf("%d connections", n)
	}
}

// Compressed, and not sent again where nothing changed. The other tests' VRX knows neither.
func TestMenueKlein(t *testing.T) {
	n, marke := nachbau.NeuesMenue("246810"), "0123456789abcdef"
	var gross, gleich int
	kaputt := false
	m, _ := menueAn(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("X-Pandora-Session") == "" {
			n.ServeHTTP(w, r)
			return
		}
		w.Header().Set("X-Menu-Tag", marke)
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("X-Menu-Have") == marke {
			gleich++
			w.Write([]byte(`{"api":1,"unchanged":true}`))
			return
		}
		if r.Header.Get("Accept-Encoding") != "deflate" {
			t.Error("did not ask for it compressed")
		}
		gross++
		a := httptest.NewRecorder()
		n.ServeHTTP(a, r)
		b := a.Body.Bytes()
		if kaputt {
			b = append(b, bytes.Repeat([]byte(" "), 4*menueMax)...)
		}
		var z bytes.Buffer
		x := zlib.NewWriter(&z)
		x.Write(b)
		x.Close()
		w.Header().Set("Content-Encoding", "deflate")
		w.Write(z.Bytes())
	}))
	ctx := context.Background()
	if err := m.Anmelden(ctx, "246810"); err != nil {
		t.Fatal(err)
	}
	lies := func(lang int, wert string) {
		t.Helper()
		s, err := m.Lies(ctx, lang)
		if err != nil {
			t.Fatal(err)
		}
		if z := zeile(s, "system.voice"); z.Wert != wert || s.Arm != "disarmed" {
			t.Error(z, s.Arm)
		}
	}
	lies(0, "ALL")
	lies(0, "ALL")
	lies(1, "ALL") // another language: whole
	if gross != 2 || gleich != 1 {
		t.Error(gross, "whole,", gleich, "unchanged")
	}
	marke = "fedcba9876543210"
	n.Werte["system.voice"] = "OFF"
	time.Sleep(1100 * time.Millisecond) // the rebuilt VRX keeps a reading for 1 s
	lies(1, "OFF")
	marke, kaputt = strings.Repeat("1", 16), true
	_, err := m.Lies(ctx, 1)
	will(t, "far too long once unpacked", err, ErrMenueAlt)
}
