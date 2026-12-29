package main

// 1.13: the switch for the viewers' service (package zuschauer), for the patcher's own page
// only. Off at every start; nothing of it is kept, the VRX's code least of all. The errors
// are keys, the page has the words.

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"pandoraos/patcher/zuschauer"
)

var zus struct {
	sync.Mutex
	d *zuschauer.Dienst
}

var errZusAus = errors.New("aus")

type zusQuelle struct {
	VRX  string `json:"vrx"`      // 192.168.x.x or pandora.local
	Code string `json:"vrx_code"` // the six digits from the VRX's menu, "" over USB or its hotspot
}

func (q zusQuelle) quelle() (zuschauer.Quelle, error) { return zuschauer.NeuVRX(q.VRX, q.Code, false) }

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
	return zus.d.Zustand(), nil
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
	return zus.d.Zustand(), nil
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
	zus.d = d
	return d.Zustand(), nil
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
	return zusLauft(func(d *zuschauer.Dienst) error { d.NeueQuelle(q, in.VRX); return nil })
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
	d := zus.d
	zus.d = nil
	zus.Unlock()
	if d != nil {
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
