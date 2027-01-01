// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// 1.13: the VRX's menu over the network, for the organiser's window only (/api/menu there; here
// /api/zuschauer/menue..., zuschauer.go of the patcher). Whether a change is allowed is decided by
// the VRX in the frame that makes it. The viewers' port knows nothing of all this.
//
// The organiser's code stays in this struct: a window in the background asks for nothing, after
// 30 s the VRX lets go of the session, and the code opens the next one. Refused once, it is
// forgotten: five wrong ones and the VRX locks.
type Menue struct {
	v *VRX

	mu            sync.Mutex // one request at a time: the VRX takes one change at a time
	code, sitzung string
	marke         string // of the reading in letzter, in language letzteLang: the VRX need not send it again
	letzter       MenueStand
	letzteLang    int
}

const (
	menueZeit    = 6 * time.Second  // without a single byte; the VRX itself gives up after 2.5 s
	menueHoechst = 30 * time.Second // for one answer, however slow the WiFi
	menueMax     = 512 << 10        // a reading is about 41 kB
)

// Keys for the page, which has the words.
var (
	ErrMenueAnmelden = errors.New("menue_anmelden") // no code, or the session is over
	ErrMenueCode     = errors.New("menue_code")
	ErrMenueAus      = errors.New("menue_aus")     // Remote Menu is OFF on the VRX
	ErrMenueFremd    = errors.New("menue_fremd")   // the VRX does not take this address for its own
	ErrMenueBesetzt  = errors.New("menue_besetzt") // another organiser
	ErrMenueAlt      = errors.New("menue_alt")     // a PandoraOS without this interface
	ErrMenueStumm    = errors.New("menue_stumm")   // reached, but no answer from its HUD: nothing was done
	ErrMenueOffen    = errors.New("menue_offen")   // a change went out and no answer came: read again
	errMenueAnfrage  = errors.New("anfrage_ungueltig")
)

// Stand is one reading. Only what is named here goes on to the page.
type MenueStand struct {
	API      int          `json:"api"`
	Seq      int64        `json:"seq"`
	Arm      string       `json:"arm"`
	Rec      bool         `json:"rec"`
	VRXOffen bool         `json:"vrx_menu_open"`
	Seiten   []MenueSeite `json:"pages"`
}

type MenueSeite struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	Zeilen []MenueZeile `json:"rows"`
}

type MenueZeile struct {
	ID    string      `json:"id,omitempty"`
	Name  string      `json:"name"`
	Art   string      `json:"kind"`
	Wert  string      `json:"value"`
	Text  string      `json:"text"`
	Lock  string      `json:"lock"`
	Hilfe string      `json:"help"`
	Werte []MenueWert `json:"values"`
}

type MenueWert struct {
	Wert string `json:"value"`
	Text string `json:"text"`
}

// MenueAntwort: OK only on the VRX's own word, with the value it now has.
type MenueAntwort struct {
	OK     bool   `json:"ok"`
	Wert   string `json:"value,omitempty"`
	Fehler string `json:"error,omitempty"`
}

func NeuMenue(v *VRX) *Menue { return &Menue{v: v} }

// VRX is the one this menu belongs to.
func (m *Menue) VRX() *VRX { return m.v }

// Host is its address.
func (m *Menue) Host() string { return m.v.host }

// auspacken: the body as it came, compressed if its head says so ("deflate" is zlib there).
func auspacken(kopf http.Header, b []byte) ([]byte, error) {
	switch kopf.Get("Content-Encoding") {
	case "":
		return b, nil
	case "deflate":
		z, err := zlib.NewReader(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		return io.ReadAll(io.LimitReader(z, menueMax+1))
	}
	return nil, errStrom
}

// frag: one request, one JSON answer. raus tells whether it may have reached the VRX.
func (m *Menue) frag(ctx context.Context, method, path string, kopf map[string]string, v any) (status int, raus bool, err error) {
	status, raus, _, err = m.fragKopf(ctx, method, path, kopf, v)
	return
}

func (m *Menue) fragKopf(ctx context.Context, method, path string, kopf map[string]string, v any) (status int, raus bool, antwort http.Header, err error) {
	ctx, cancel := context.WithTimeout(ctx, menueHoechst)
	defer cancel()
	if _, err := m.v.nummer(ctx); err != nil { // a search has its own limit
		return 0, false, nil, err
	}
	still := time.AfterFunc(menueZeit, cancel)
	defer still.Stop()
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn:              func(httptrace.GotConnInfo) { still.Reset(menueZeit) },
		GotFirstResponseByte: func() { still.Reset(menueZeit) },
	})
	q, err := http.NewRequestWithContext(ctx, method, "http://"+m.v.host+path, nil)
	if err != nil {
		return 0, false, nil, ErrNichtDa
	}
	for k, s := range kopf {
		q.Header.Set(k, s)
	}
	r, err := m.v.client.Do(q)
	if err != nil { // never the text: it carries the address
		if errors.Is(err, ErrNichtPrivat) {
			return 0, false, nil, ErrNichtPrivat
		}
		var o *net.OpError
		return 0, !errors.As(err, &o) || o.Op != "dial", nil, ErrNichtDa
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(stillReader{r.Body, still, menueZeit}, menueMax+1))
	if err != nil {
		return r.StatusCode, true, r.Header, ErrNichtDa
	}
	if len(b) <= menueMax {
		if b, err = auspacken(r.Header, b); err != nil {
			return r.StatusCode, true, r.Header, ErrMenueAlt
		}
	}
	if len(b) > menueMax || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.Unmarshal(b, v) != nil {
		return r.StatusCode, true, r.Header, ErrMenueAlt
	}
	return r.StatusCode, true, r.Header, nil
}

type menueFehler struct {
	Fehler  string `json:"error"`
	Warte   int    `json:"wait_s"`
	Sitzung string `json:"session"`
}

var (
	sitzungRe = regexp.MustCompile(`^[0-9a-f]{32}$`)
	markeRe   = regexp.MustCompile(`^[0-9a-f]{16}$`)
	kennungRe = regexp.MustCompile(`^[a-z0-9.-]{1,64}$`)
	codeRe    = regexp.MustCompile(`^[0-9]{6}$`)
)

// herein: a session for m.code, m.mu held. The code is kept only if it was right.
func (m *Menue) herein(ctx context.Context) error {
	code := m.code
	m.code, m.sitzung = "", ""
	if code == "" {
		return ErrMenueAnmelden
	}
	ctx, err := m.v.bestaetigt(ctx)
	if errors.Is(err, ErrKeinVRX) {
		return ErrMenueAlt
	} else if err != nil {
		if errors.Is(err, ErrNichtDa) {
			m.code = code
		}
		return err
	}
	var a menueFehler
	st, _, err := m.frag(ctx, "POST", "/api/menu/login", map[string]string{"X-Pandora-Code": code}, &a)
	switch {
	case errors.Is(err, ErrNichtDa):
		m.code = code // out of reach for a moment: the same code again later
		return err
	case err != nil:
		return err
	case st == 200 && sitzungRe.MatchString(a.Sitzung):
		m.code, m.sitzung = code, a.Sitzung
		return nil
	}
	return tuerFehler(st, a)
}

// tuerFehler: what the VRX's door says when it does not open.
func tuerFehler(st int, a menueFehler) error {
	switch {
	case st == 429:
		return fmt.Errorf("menue_warten:%d", min(max(a.Warte, 1), 3600))
	case a.Fehler == "code":
		return ErrMenueCode
	case a.Fehler == "off":
		return ErrMenueAus
	case a.Fehler == "foreign":
		return ErrMenueFremd
	case a.Fehler == "busy":
		return ErrMenueBesetzt
	case a.Fehler == "login":
		return ErrMenueAnmelden
	case a.Fehler == "request":
		return errMenueAnfrage
	case st == 503:
		return ErrMenueStumm
	}
	return ErrMenueAlt
}

// Anmelden with the six digits under INFO//WI-FI > Organizer Code.
func (m *Menue) Anmelden(ctx context.Context, code string) error {
	if code = strings.TrimSpace(code); !codeRe.MatchString(code) {
		return ErrMenueCode
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.raus(ctx) // our own old session would be "another organiser"
	m.code = code
	err := m.herein(ctx)
	if err != nil {
		m.code = "" // typed in again, not tried again behind the organiser's back
	}
	return err
}

func (m *Menue) raus(ctx context.Context) {
	if m.sitzung != "" {
		var a menueFehler
		m.frag(ctx, "POST", "/api/menu/logout", map[string]string{"X-Pandora-Session": m.sitzung}, &a)
	}
	m.code, m.sitzung = "", ""
}

// Abmelden: the VRX is free for another organiser at once, the code forgotten.
func (m *Menue) Abmelden(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.raus(ctx)
}

// mitSitzung: f with a session; one that has run out is renewed once.
func (m *Menue) mitSitzung(ctx context.Context, f func() (st int, a menueFehler, err error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for neu := false; ; neu = true {
		if m.sitzung == "" {
			if err := m.herein(ctx); err != nil {
				return err
			}
		}
		st, a, err := f()
		if err != nil {
			return err
		}
		if st == 200 || st == 409 {
			return nil
		}
		err = tuerFehler(st, a)
		if !errors.Is(err, ErrMenueAnmelden) {
			if errors.Is(err, ErrMenueAus) {
				m.code, m.sitzung = "", "" // turned on again it has a new code
			}
			return err
		}
		if m.sitzung = ""; neu {
			m.code = ""
			return err
		}
	}
}

// Lies the whole menu, names and values in the VRX's language number (0 de 1 en 2 es 3 it 4 zh 5 ja 6 fr).
func (m *Menue) Lies(ctx context.Context, lang int) (*MenueStand, error) {
	if lang < 0 || lang > 6 {
		return nil, errMenueAnfrage
	}
	var s MenueStand
	err := m.mitSitzung(ctx, func() (int, menueFehler, error) {
		var a struct {
			MenueStand
			menueFehler
			Gleich bool `json:"unchanged"`
		}
		// Both only asked for: a VRX that knows neither sends the whole reading as it is.
		kopf := map[string]string{"X-Pandora-Session": m.sitzung, "Accept-Encoding": "deflate"}
		if m.marke != "" && m.letzteLang == lang {
			kopf["X-Menu-Have"] = m.marke
		}
		st, _, k, err := m.fragKopf(ctx, "GET", fmt.Sprintf("/api/menu?lang=%d", lang), kopf, &a)
		if s = a.MenueStand; err != nil || st != 200 {
			return st, a.menueFehler, err
		}
		if a.Gleich && kopf["X-Menu-Have"] != "" {
			s = m.letzter
			return st, a.menueFehler, nil
		}
		if m.marke = k.Get("X-Menu-Tag"); !markeRe.MatchString(m.marke) || s.API != 1 || len(s.Seiten) == 0 {
			m.marke = ""
		}
		m.letzter, m.letzteLang = s, lang
		return st, a.menueFehler, err
	})
	if err != nil {
		return nil, err
	}
	if s.API != 1 || len(s.Seiten) == 0 {
		return nil, ErrMenueAlt
	}
	if s.Arm != "armed" && s.Arm != "disarmed" {
		s.Arm = "unknown"
	}
	return &s, nil
}

// Setze one row. A refusal is an answer, not an error.
func (m *Menue) Setze(ctx context.Context, id, wert string) (*MenueAntwort, error) {
	if !kennungRe.MatchString(id) || wert == "" || len(wert) > 64 || !utf8.ValidString(wert) || strings.ContainsFunc(wert, func(r rune) bool { return r < 32 }) {
		return nil, errMenueAnfrage
	}
	var out MenueAntwort
	err := m.mitSitzung(ctx, func() (int, menueFehler, error) {
		var a struct {
			OK     bool   `json:"ok"`
			Wert   string `json:"value"`
			Fehler string `json:"error"`
			Warte  int    `json:"wait_s"`
		}
		st, raus, err := m.frag(ctx, "POST", "/api/menu", map[string]string{"X-Pandora-Session": m.sitzung, "X-Menu-Id": id,
			"X-Menu-Value": strings.ReplaceAll(url.QueryEscape(wert), "+", "%20")}, &a)
		if err != nil {
			if raus {
				err = ErrMenueOffen
			}
			return st, menueFehler{}, err
		}
		out = MenueAntwort{OK: st == 200 && a.OK && a.Wert == wert, Wert: a.Wert, Fehler: a.Fehler}
		if out.OK {
			out.Fehler = ""
		} else if out.Fehler == "" {
			out.Fehler = "refused"
		}
		return st, menueFehler{Fehler: a.Fehler, Warte: a.Warte}, nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}
