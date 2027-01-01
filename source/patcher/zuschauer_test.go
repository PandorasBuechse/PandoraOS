// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The switch is behind the page's token like everything else, off at the start, and refuses
// what is no VRX in the home network.
func TestZuschauerSchalter(t *testing.T) {
	token = "geheim"
	h := routes(47811)
	ask := func(method, path, body, tok string) (int, string) {
		r := httptest.NewRequest(method, "http://127.0.0.1:47811"+path, strings.NewReader(body))
		r.Header.Set("X-Token", tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	for _, p := range []string{"", "/start", "/quelle", "/werte", "/trennen", "/code", "/stop", "/bild", "/menue", "/menue/anmelden", "/menue/setzen", "/menue/abmelden"} {
		if c, _ := ask("POST", "/api/zuschauer"+p, "{}", ""); c != http.StatusForbidden {
			t.Errorf("%s without the token: %d", p, c)
		}
	}
	if c, b := ask("GET", "/api/zuschauer", "", token); c != 200 || !strings.Contains(b, `"an":false`) {
		t.Error("off at the start:", c, b)
	}
	for _, b := range []string{`{"vrx":"8.8.8.8","max":5}`, `{"vrx":"127.0.0.1","max":5}`, `{"vrx":"192.168.3.1","max":0}`, `{"vrx":"192.168.3.1","vrx_code":"12","max":5}`, `x`} {
		if c, _ := ask("POST", "/api/zuschauer/start", b, token); c != 400 {
			t.Errorf("start with %s: %d", b, c)
		}
	}
	if c, _ := ask("GET", "/api/zuschauer/start", "", token); c != 400 || zus.d != nil {
		t.Error("started by GET")
	}
	if c, b := ask("POST", "/api/zuschauer/werte", `{"max":5}`, token); c != 400 || !strings.Contains(b, "aus") {
		t.Error("a change while off:", c, b)
	}
	for _, p := range []string{"?lang=0", "/anmelden", "/setzen", "/abmelden"} {
		m := "POST"
		if p[0] == '?' {
			m = "GET"
		}
		if c, b := ask(m, "/api/zuschauer/menue"+p, "{}", token); c != 400 || !strings.Contains(b, `"aus"`) {
			t.Error("menu while off:", p, c, b)
		}
	}
	if c, b := ask("GET", "/api/zuschauer/menue/setzen", "", token); c != 400 || !strings.Contains(b, "anfrage") {
		t.Error("set by GET:", c, b)
	}
	if c, _ := ask("POST", "/api/zuschauer/stop", "{}", token); c != 200 {
		t.Error("stop while off")
	}
}
