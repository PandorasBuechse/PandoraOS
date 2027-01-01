// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

//go:embed seite.html
var seite string

var stumm = log.New(stummT{}, "", 0) // net/http's own complaints carry addresses

const keks = "pandora_zuschauer"

// ServeHTTP is all there is on the open port. Only these five paths, only for reading.
func (d *Dienst) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	// Reached by its number only: a page elsewhere whose name was turned to point here has
	// its own name in Host.
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	if _, err := netip.ParseAddr(host); err != nil {
		http.Error(w, "", http.StatusForbidden)
		return
	}
	ip := adresseVon(r.RemoteAddr)
	if r.URL.Path == "/anmelden" && r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		d.anmelden(w, r, ip, r.PostFormValue("c"))
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/" && r.URL.Query().Has("c") { // the QR code
		d.anmelden(w, r, ip, r.URL.Query().Get("c"))
		return
	}
	var g *gast
	if c, err := r.Cookie(keks); err == nil {
		d.mu.Lock()
		g = d.gaeste[c.Value]
		d.mu.Unlock()
	}
	switch {
	case r.URL.Path == "/":
		d.mu.Lock()
		weg := d.gesperrt[ip]
		d.mu.Unlock()
		if g == nil && weg {
			d.zeige(w, false, 0, "weg")
			return
		}
		d.zeige(w, g != nil, 0, "")
	case g == nil:
		http.Error(w, "", http.StatusForbidden)
	case r.URL.Path == "/strom.mp4":
		d.strom(w, r, g)
	case r.URL.Path == "/zustand":
		d.berichte(w, r, g)
	default:
		http.NotFound(w, r)
	}
}

func (d *Dienst) anmelden(w http.ResponseWriter, r *http.Request, ip netip.Addr, code string) {
	c, wait, weg := d.klopfe(ip, strings.TrimSpace(code), geraet(r.UserAgent()))
	switch {
	case c != "":
		http.SetCookie(w, &http.Cookie{Name: keks, Value: c, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	case weg:
		d.zeige(w, false, 0, "weg")
	default:
		d.zeige(w, false, wait, "falsch")
	}
}

func (d *Dienst) zeige(w http.ResponseWriter, drin bool, wait time.Duration, grund string) {
	b := make([]byte, 16)
	rand.Read(b)
	nonce := base64.StdEncoding.EncodeToString(b)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'nonce-"+nonce+
		"'; connect-src 'self'; media-src blob: data:; img-src data:; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	if grund != "" {
		w.WriteHeader(http.StatusForbidden)
	}
	strings.NewReplacer("__NONCE__", nonce, "__DRIN__", strconv.FormatBool(drin), "__GRUND__", grund,
		"__WARTE__", strconv.Itoa(int(math.Ceil(wait.Seconds())))).WriteString(w, seite)
}

func (d *Dienst) strom(w http.ResponseWriter, r *http.Request, g *gast) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer context.AfterFunc(g.ctx, cancel)()
	a := neuesAbo()
	if !d.platz(g, a, cancel) {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "", http.StatusServiceUnavailable)
		return
	}
	defer func() {
		d.mu.Lock()
		delete(g.stroeme, a)
		d.mu.Unlock()
	}()
	d.vert.dazu(a, false)
	defer d.vert.weg(a)
	sende(ctx, w, a)
}

// sende: one viewer's pictures, until it is gone. Ten seconds without taking anything: gone.
func sende(ctx context.Context, w http.ResponseWriter, a *abo) {
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Cache-Control", "no-store")
	rc.SetReadDeadline(time.Time{})
	// A write that hangs is broken off as soon as the viewer is sent away.
	defer context.AfterFunc(ctx, func() { rc.SetWriteDeadline(time.Now()) })()
	put := func(b []byte) bool {
		rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if ctx.Err() != nil {
			return false
		}
		_, err := w.Write(b)
		return err == nil
	}
	if rc.Flush() != nil {
		return
	}
	var gen uint
	for {
		p := a.nimm()
		if p == nil {
			select {
			case <-ctx.Done():
				return
			case <-a.wach:
			}
			continue
		}
		if p.gen != gen {
			if gen = p.gen; !put(p.kopf) {
				return
			}
		}
		if !put(p.daten) || rc.Flush() != nil {
			return
		}
	}
}

// ---- the state, for the viewers' pages ----------------------------------------

func (d *Dienst) kurz() string {
	d.vert.mu.Lock()
	codec := d.vert.codec
	d.vert.mu.Unlock()
	d.mu.Lock()
	defer d.mu.Unlock()
	b, _ := json.Marshal(map[string]any{"live": d.stand == "live", "ton": d.werte.Ton, "verz": d.werte.Verz, "codec": codec})
	return string(b)
}

func (d *Dienst) melde() { d.anAlle(meldung{"", d.kurz()}) }

func (d *Dienst) ansageRaus(a Ansage) {
	b, _ := json.Marshal(map[string]any{"l": a.Stufe, "wav": base64.StdEncoding.EncodeToString(a.Wav)})
	d.anAlle(meldung{"ansage", string(b)})
}

func (d *Dienst) anAlle(m meldung) {
	d.mm.Lock()
	defer d.mm.Unlock()
	for c := range d.melder {
		select {
		case c <- m:
		default: // it does not read: the next state will tell it
		}
	}
}

// berichte: server-sent events. The state now and at each change, the prompts as they come.
func (d *Dienst) berichte(w http.ResponseWriter, r *http.Request, g *gast) {
	d.mu.Lock()
	ok := g.melder < 4
	if ok {
		g.melder++
	}
	d.mu.Unlock()
	if !ok {
		http.Error(w, "", http.StatusTooManyRequests)
		return
	}
	c := make(chan meldung, 16)
	d.mm.Lock()
	d.melder[c] = true
	d.mm.Unlock()
	defer func() {
		d.mm.Lock()
		delete(d.melder, c)
		d.mm.Unlock()
		d.mu.Lock()
		g.melder--
		d.mu.Unlock()
	}()
	rc := http.NewResponseController(w)
	rc.SetReadDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	put := func(s string) bool {
		rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_, err := fmt.Fprint(w, s)
		return err == nil && rc.Flush() == nil
	}
	if !put("retry: 2000\ndata: " + d.kurz() + "\n\n") {
		return
	}
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		s := ":\n\n"
		select {
		case <-r.Context().Done():
			return
		case <-g.ctx.Done():
			return
		case <-t.C:
		case m := <-c:
			if s = "data: " + m.text + "\n\n"; m.art != "" {
				s = "event: " + m.art + "\n" + s
			}
		}
		if !put(s) {
			return
		}
	}
}
