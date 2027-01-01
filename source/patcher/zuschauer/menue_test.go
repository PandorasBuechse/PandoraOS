// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"pandoraos/patcher/zuschauer/nachbau"
)

func menueAn(t *testing.T, h http.Handler) (*Menue, *httptest.Server) {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	v, err := NeuVRX(s.URL, "", true)
	if err != nil {
		t.Fatal(err)
	}
	return NeuMenue(v), s
}

func will(t *testing.T, was string, err, soll error) {
	t.Helper()
	if !errors.Is(err, soll) {
		t.Errorf("%s: %v, not %v", was, err, soll)
	}
}

func zeile(s *MenueStand, id string) (z MenueZeile) {
	for _, p := range s.Seiten {
		for _, x := range p.Zeilen {
			if x.ID == id {
				z = x
			}
		}
	}
	return
}

func TestMenueWeg(t *testing.T) {
	n := nachbau.NeuesMenue("246810")
	m, _ := menueAn(t, n)
	ctx := context.Background()
	_, err := m.Lies(ctx, 0)
	will(t, "read without a code", err, ErrMenueAnmelden)
	will(t, "no code at all", m.Anmelden(ctx, "12"), ErrMenueCode)
	if n.Logins != 0 {
		t.Error("asked the VRX without a code")
	}
	if err := m.Anmelden(ctx, " 246810 "); err != nil {
		t.Fatal(err)
	}
	s, err := m.Lies(ctx, 0)
	if err != nil || len(s.Seiten) != 7 || s.Arm != "disarmed" || zeile(s, "tricks-race.space").Werte[0].Text != "KLEIN" {
		t.Fatalf("%v %+v", err, s)
	}
	if s, _ = m.Lies(ctx, 1); zeile(s, "hud.debug-info").Name != "Debug Info" {
		t.Error("language not passed on")
	}
	if _, err = m.Lies(ctx, 7); err == nil {
		t.Error("language 7")
	}
	// set; a value with everything that needs coding
	for _, w := range [][2]string{{"tricks-race.space", "SMALL"}, {"hud.hud-style", "FIGHTER JET"}, {"tricks-race.race-tracks", "karte & größe +1"}, {"tricks-race.ar-games", "asteroids"}, {"tricks-race.ar-games", "OFF"}} {
		if a, err := m.Setze(ctx, w[0], w[1]); err != nil || !a.OK || a.Wert != w[1] {
			t.Error(w, a, err)
		}
	}
	if !slices.Contains(n.Gesehen, "tricks-race.race-tracks=karte%20%26%20gr%C3%B6%C3%9Fe%20%2B1") {
		t.Error("coding:", n.Gesehen)
	}
	// refused by the VRX: its word, no error
	refus := func(id, wert, soll string) {
		t.Helper()
		if a, err := m.Setze(ctx, id, wert); err != nil || a.OK || a.Fehler != soll {
			t.Errorf("%s=%s: %+v %v, not %s", id, wert, a, err, soll)
		}
	}
	refus("radio.channel", "CH 1", "vrx_only")
	refus("tricks-race.space", "HUGE", "value")
	refus("no.such-row", "ON", "unknown_row")
	n.Befehl("arm armed")
	refus("hud.debug-info", "ON", "armed")
	if a, _ := m.Setze(ctx, "display.night-mode", "STRONG"); a == nil || !a.OK {
		t.Error("night mode goes in flight too")
	}
	n.Befehl("arm unknown")
	refus("hud.debug-info", "ON", "arm_unknown")
	n.Befehl("arm disarmed")
	n.Befehl("safety")
	refus("tricks-race.ar-games", "asteroids", "safety")
	n.Befehl("offen")
	refus("hud.debug-info", "ON", "vrx_menu")
	n.Befehl("zu")
	// never sent
	z := len(n.Gesehen)
	for _, w := range [][2]string{{"", "ON"}, {"hud.debug-info\r\nX: 1", "ON"}, {"HUD", "ON"}, {"hud.debug-info", ""}, {"hud.debug-info", "a\nb"}, {"hud.debug-info", strings.Repeat("x", 65)}, {"hud.debug-info", "\xff"}} {
		if _, err := m.Setze(ctx, w[0], w[1]); !errors.Is(err, errMenueAnfrage) {
			t.Errorf("%q: %v", w, err)
		}
	}
	if len(n.Gesehen) != z {
		t.Error("a bad request went out")
	}
	// its HUD does not answer: not done
	n.Befehl("stumm")
	_, err = m.Lies(ctx, 0)
	will(t, "HUD silent, read", err, ErrMenueStumm)
	_, err = m.Setze(ctx, "hud.debug-info", "ON")
	will(t, "HUD silent, set", err, ErrMenueStumm)
	n.Befehl("spricht")
	// the line breaks after the change: unclear, and never sent twice
	c := n.Aendern
	n.Befehl("reisst")
	_, err = m.Setze(ctx, "hud.debug-info", "ON")
	will(t, "line breaks", err, ErrMenueOffen)
	if n.Aendern != c+1 {
		t.Error("changes:", n.Aendern-c)
	}
}

func TestMenueSitzung(t *testing.T) {
	n := nachbau.NeuesMenue("246810")
	m, s := menueAn(t, n)
	ctx := context.Background()
	if err := m.Anmelden(ctx, "246810"); err != nil {
		t.Fatal(err)
	}
	// logged in again: our own old session is not another organiser
	if err := m.Anmelden(ctx, "246810"); err != nil {
		t.Error("again:", err)
	}
	// session over (a window in the background): opened again without a word
	n.Befehl("weg")
	if a, err := m.Setze(ctx, "hud.debug-info", "ON"); err != nil || !a.OK {
		t.Error("renewed:", a, err)
	}
	// another organiser has it: the code is forgotten, no second try
	n.Befehl("fremder")
	_, err := m.Lies(ctx, 0)
	will(t, "second organiser", err, ErrMenueBesetzt)
	l := n.Logins
	_, err = m.Lies(ctx, 0)
	will(t, "after that", err, ErrMenueAnmelden)
	will(t, "login beside another", m.Anmelden(ctx, "246810"), ErrMenueBesetzt)
	if n.Logins != l+1 {
		t.Error("logins:", n.Logins-l)
	}
	// a new code on the VRX: one try with the old one, no more
	n.Befehl("code 111111")
	if err := m.Anmelden(ctx, "111111"); err != nil {
		t.Fatal(err)
	}
	n.Befehl("code 222222")
	_, err = m.Lies(ctx, 0)
	will(t, "new code", err, ErrMenueCode)
	l = n.Logins
	for range 5 {
		_, err = m.Lies(ctx, 0)
	}
	will(t, "new code, later", err, ErrMenueAnmelden)
	if n.Logins != l {
		t.Error("a wrong code tried again by itself")
	}
	// five wrong ones
	for range 4 {
		err = m.Anmelden(ctx, "000000")
	}
	if err == nil || err.Error() != "menue_warten:60" {
		t.Error("locked:", err)
	}
	// switched off at the VRX
	n.Befehl("code 246810")
	m.Anmelden(ctx, "246810")
	n.Befehl("aus")
	_, err = m.Lies(ctx, 0)
	will(t, "off", err, ErrMenueAus)
	n.Befehl("an")
	_, err = m.Lies(ctx, 0)
	will(t, "on again", err, ErrMenueAnmelden)
	// logged out: free for the next, code gone
	m.Anmelden(ctx, "246810")
	m.Abmelden(ctx)
	if m.code != "" || m.sitzung != "" {
		t.Error("code kept")
	}
	o, _ := NeuVRX(s.URL, "", true)
	if err := NeuMenue(o).Anmelden(ctx, "246810"); err != nil {
		t.Error("the next organiser:", err)
	}
	// the VRX gone and back: the code lasts, nothing is typed again
	n.Befehl("fremder")
	n.Befehl("weg")
	m.Anmelden(ctx, "246810")
	s.CloseClientConnections()
	h := m.v.host
	m.v.host = "127.0.0.1:1"
	_, err = m.Lies(ctx, 0)
	will(t, "gone", err, ErrNichtDa)
	_, err = m.Setze(ctx, "hud.debug-info", "OFF")
	will(t, "gone, set: nothing was sent", err, ErrNichtDa)
	n.Befehl("weg")
	_, err = m.Lies(ctx, 0)
	will(t, "gone", err, ErrNichtDa)
	m.v.host = h
	if _, err = m.Lies(ctx, 0); err != nil {
		t.Error("back:", err)
	}
}

// What is no such VRX: an old one, one that sends too much, one that redirects or never answers.
func TestMenueFremdes(t *testing.T) {
	ctx := context.Background()
	js := func(st int, b string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(st)
			w.Write([]byte(b))
		}
	}
	for was, f := range map[string]struct {
		h    http.HandlerFunc
		soll error
	}{
		"404": {http.NotFound, ErrMenueAlt},
		"guest page": {func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(403)
			w.Write([]byte("<!doctype html><form>"))
		}, ErrMenueAlt},
		"empty JSON":   {js(200, "{}"), ErrMenueAlt},
		"bad session":  {js(200, `{"session":"a\r\nX: 1"}`), ErrMenueAlt},
		"foreign":      {js(403, `{"error":"foreign"}`), ErrMenueFremd},
		"too much":     {js(200, `{"session":"`+strings.Repeat("a", menueMax)+`"}`), ErrMenueAlt},
		"redirect":     {func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "http://8.8.8.8/", 307) }, ErrMenueAlt},
		"breaks":       {func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, ErrNichtDa},
		"large header": {func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("X", strings.Repeat("a", 64<<10)) }, ErrNichtDa},
	} {
		m, _ := menueAn(t, f.h)
		will(t, was, m.Anmelden(ctx, "246810"), f.soll)
		if m.code != "" {
			t.Error(was, ": code kept")
		}
	}
	m, s := menueAn(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	a := time.Now()
	will(t, "never answers", m.Anmelden(ctx, "246810"), ErrNichtDa)
	if d := time.Since(a); d > menueZeit+time.Second {
		t.Error("took", d)
	}
	s.CloseClientConnections()
}

// The viewers' port has none of it, whatever cookie or token comes along.
func TestMenueNichtFuerZuschauer(t *testing.T) {
	d := &Dienst{gaeste: map[string]*gast{}}
	for _, p := range []string{"/api/menu", "/api/menu/login", "/api/zuschauer/menue", "/api/zuschauer/menue/anmelden", "/api/zuschauer/menue/setzen"} {
		for _, me := range []string{"GET", "POST"} {
			r := httptest.NewRequest(me, "http://192.168.1.20:8090"+p, nil)
			r.Header.Set("X-Token", "x")
			w := httptest.NewRecorder()
			d.ServeHTTP(w, r)
			if w.Code < 400 {
				t.Error(me, p, w.Code)
			}
		}
	}
}
