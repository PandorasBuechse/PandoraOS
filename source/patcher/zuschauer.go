// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.13: the switch for the viewers' service (package zuschauer), for the patcher's own page
// only. Off at every start; nothing of it is kept, the VRX's code least of all. The errors
// are keys, the page has the words.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"

	"pandoraos/patcher/zuschauer"
)

var zus struct {
	sync.Mutex
	d *zuschauer.Dienst
	q *zuschauer.VRX   // what d reads from
	m *zuschauer.Menue // the menu of that VRX, never of another
}

var errZusAus = errors.New("aus")

type zusQuelle struct {
	VRX  string `json:"vrx"`      // 192.168.x.x or pandora.local
	Code string `json:"vrx_code"` // the six digits from the VRX's menu, "" over USB or its hotspot
	Nr   string `json:"vrx_nr"`   // where pandora.local was the last time, "" if not known
}

func (q zusQuelle) quelle() (*zuschauer.VRX, error) {
	v, err := zuschauer.NeuVRX(q.VRX, q.Code, false)
	if err == nil {
		v.Merke(q.Nr)
	}
	return v, err
}

// zusZustand: the service's state for the host's page, and whether its VRX can have a menu at all.
type zusZustand struct {
	zuschauer.Zustand
	Menue bool   `json:"menue"`
	VRX   string `json:"vrx"`    // the address tried
	Nr    string `json:"vrx_nr"` // the number behind pandora.local
}

// zusStand: zus.d is there and its lock held.
func zusStand() zusZustand {
	host, nr := zus.q.Adresse()
	return zusZustand{zus.d.Zustand(), zus.q.ImNetz(), host, nr}
}

// zusLauft: the service with its lock held for f.
func zusLauft(f func(d *zuschauer.Dienst) error) (any, error) {
	zus.Lock()
	defer zus.Unlock()
	if zus.d == nil {
		return nil, errZusAus
	}
	if err := f(zus.d); err != nil {
		return nil, err
	}
	return zusStand(), nil
}

// zusLies: a change comes by POST and nothing else.
func zusLies(r *http.Request, v any) error {
	if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4096)).Decode(v) != nil {
		return errors.New("anfrage_ungueltig")
	}
	return nil
}

func apiZuschauer(http.ResponseWriter, *http.Request) (any, error) {
	zus.Lock()
	defer zus.Unlock()
	if zus.d == nil {
		return zuschauer.Zustand{Quelle: "aus", Adressen: []string{}, Zuschauer: []zuschauer.Zuschauer{}}, nil
	}
	return zusStand(), nil
}

func apiZuschauerStart(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		zusQuelle
		zuschauer.Werte
	}
	if err := zusLies(r, &in); err != nil {
		return nil, err
	}
	q, err := in.quelle()
	if err != nil {
		return nil, err
	}
	zus.Lock()
	defer zus.Unlock()
	if zus.d != nil {
		return nil, errors.New("laeuft")
	}
	d, err := zuschauer.Start(q, in.VRX, 0, in.Werte)
	if err != nil {
		return nil, err
	}
	zus.d, zus.q, zus.m = d, q, zuschauer.NeuMenue(q)
	return zusStand(), nil
}

func apiZuschauerQuelle(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in zusQuelle
	if err := zusLies(r, &in); err != nil {
		return nil, err
	}
	q, err := in.quelle()
	if err != nil {
		return nil, err
	}
	return zusLauft(func(d *zuschauer.Dienst) error {
		q.Wie(zus.q)
		zus.q = q
		d.NeueQuelle(q, in.VRX)
		if m := zuschauer.NeuMenue(q); m.Host() != zus.m.Host() {
			go zus.m.Abmelden(context.Background())
			zus.m = m
		}
		return nil
	})
}

func apiZuschauerWerte(_ http.ResponseWriter, r *http.Request) (any, error) {
	var w zuschauer.Werte
	if err := zusLies(r, &w); err != nil {
		return nil, err
	}
	return zusLauft(func(d *zuschauer.Dienst) error { return d.SetWerte(w) })
}

func apiZuschauerTrennen(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Nr int `json:"nr"`
	}
	if err := zusLies(r, &in); err != nil {
		return nil, err
	}
	return zusLauft(func(d *zuschauer.Dienst) error { return d.Trenne(in.Nr) })
}

func apiZuschauerCode(_ http.ResponseWriter, r *http.Request) (any, error) {
	if err := zusLies(r, &struct{}{}); err != nil {
		return nil, err
	}
	return zusLauft(func(d *zuschauer.Dienst) error { return d.NeuerCode() })
}

func apiZuschauerStop(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := zusLies(r, &struct{}{}); err != nil {
		return nil, err
	}
	zus.Lock()
	d, m := zus.d, zus.m
	zus.d, zus.q, zus.m = nil, nil, nil
	zus.Unlock()
	if d != nil {
		go m.Abmelden(context.Background()) // a VRX that is gone must not hold up the button
		d.Stop()
	}
	return apiZuschauer(w, r)
}

// apiZuschauerBild: the host's own picture, live, whatever the viewers' delay. fetch() with
// the token, then Media Source as in zuschauer/seite.html.
func apiZuschauerBild(w http.ResponseWriter, r *http.Request) (any, error) {
	zus.Lock()
	d := zus.d
	zus.Unlock()
	if d == nil {
		return nil, errZusAus
	}
	d.Livebild(w, r)
	return nil, nil
}

// The VRX's menu. The address is never the page's to choose: it is the one of the running service.
func menueLauft() (*zuschauer.Menue, error) {
	zus.Lock()
	defer zus.Unlock()
	if zus.m == nil {
		return nil, errZusAus
	}
	return zus.m, nil
}

func apiMenue(_ http.ResponseWriter, r *http.Request) (any, error) {
	m, err := menueLauft()
	if err != nil {
		return nil, err
	}
	lang, err := strconv.Atoi(r.URL.Query().Get("lang"))
	if err != nil || r.Method != http.MethodGet {
		return nil, errors.New("anfrage_ungueltig")
	}
	s, err := m.Lies(r.Context(), lang)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func apiMenueAnmelden(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Code string `json:"code"`
	}
	if err := zusLies(r, &in); err != nil {
		return nil, err
	}
	m, err := menueLauft()
	if err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, m.Anmelden(r.Context(), in.Code)
}

func apiMenueSetzen(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		ID   string `json:"id"`
		Wert string `json:"value"`
	}
	if err := zusLies(r, &in); err != nil {
		return nil, err
	}
	m, err := menueLauft()
	if err != nil {
		return nil, err
	}
	// Not the request's context: a window closed meanwhile must not leave a change half asked.
	a, err := m.Setze(context.Background(), in.ID, in.Wert)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func apiMenueAbmelden(_ http.ResponseWriter, r *http.Request) (any, error) {
	if err := zusLies(r, &struct{}{}); err != nil {
		return nil, err
	}
	m, err := menueLauft()
	if err != nil {
		return nil, err
	}
	m.Abmelden(r.Context())
	return map[string]bool{"ok": true}, nil
}
