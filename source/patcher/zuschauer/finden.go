// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// The VRX by its name. pandora.local is looked up once and the number kept: every request is a
// connection of its own, and Windows does not always know the name. A number counts only when it
// is private, in a network of this PC, and a PandoraOS answers there (asked without any code).

const (
	vrxName    = "pandora.local"
	suchZeit   = 5 * time.Second         // one search
	alteZuerst = 1500 * time.Millisecond // the number of last time is asked alone for so long
	suchPause  = 2 * time.Second         // nothing found: no new search before that
)

// ErrKeinVRX: something answers there, but no PandoraOS. It was sent no code.
var ErrKeinVRX = errors.New("kein_vrx")

type festeNr struct{} // context: this number and no other, see waehle

// weg finds numbers for the name; netze are this PC's own.
type weg func(ctx context.Context, netze []netip.Prefix, melde func(netip.Addr))

type sucher struct {
	echt  func(context.Context, netip.Addr) error
	netze func() []netip.Prefix
	wege  []weg
	lokal bool
	platz chan struct{} // one search at a time

	mu       sync.Mutex
	nr       netip.Addr // confirmed (gilt), or only remembered
	gilt     bool
	versucht netip.Addr
	pause    time.Time
}

func neuerSucher(v *VRX, lokal bool) *sucher {
	return &sucher{echt: v.echt, lokal: lokal, wege: []weg{mdnsWeg, systemWeg}, platz: make(chan struct{}, 1),
		netze: func() []netip.Prefix { return eigeneNetze(lokal) }}
}

func (s *sucher) bekannt() (nr netip.Addr, gilt, pause bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nr, s.gilt, time.Now().Before(s.pause)
}

// vergiss: the number has to prove itself again; it is still the first one asked.
func (s *sucher) vergiss() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gilt = false
}

// finde: the VRX's number, searched for only when none is known.
func (s *sucher) finde(ctx context.Context) (netip.Addr, error) {
	if nr, gilt, _ := s.bekannt(); gilt {
		return nr, nil
	}
	select {
	case s.platz <- struct{}{}:
		defer func() { <-s.platz }()
	case <-ctx.Done():
		return netip.Addr{}, ErrNichtDa
	}
	alt, gilt, pause := s.bekannt() // another request may have searched meanwhile
	if gilt {
		return alt, nil
	}
	if pause {
		return netip.Addr{}, ErrNichtDa
	}
	nr := s.suche(ctx, alt)
	s.mu.Lock()
	defer s.mu.Unlock()
	if nr.IsValid() {
		s.nr, s.gilt = nr, true
		return nr, nil
	}
	if ctx.Err() == nil {
		s.pause = time.Now().Add(suchPause)
	}
	return netip.Addr{}, ErrNichtDa
}

func (s *sucher) suche(ctx context.Context, alt netip.Addr) netip.Addr {
	ctx, cancel := context.WithTimeout(ctx, suchZeit)
	defer cancel()
	type ergebnis struct {
		nr netip.Addr
		ok bool
	}
	kand, erg, fertig := make(chan netip.Addr), make(chan ergebnis), make(chan struct{})
	netze, gesehen := s.netze(), map[netip.Addr]bool{}
	offen, los := 0, false // what still runs; whether the ways have been started
	pruefe := func(nr netip.Addr) {
		nr = nr.Unmap()
		if gesehen[nr] || len(gesehen) >= 8 || !s.erlaubt(nr, netze) {
			return
		}
		gesehen[nr] = true
		s.mu.Lock()
		s.versucht = nr
		s.mu.Unlock()
		offen++
		go func() {
			e := ergebnis{nr, s.echt(ctx, nr) == nil}
			select {
			case erg <- e:
			case <-ctx.Done():
			}
		}()
	}
	start := time.NewTimer(alteZuerst)
	defer start.Stop()
	if alt.IsValid() {
		pruefe(alt)
	}
	for {
		if offen == 0 {
			if los {
				return netip.Addr{}
			}
			start.Reset(0)
		}
		select {
		case <-ctx.Done():
			return netip.Addr{}
		case <-start.C:
			if los {
				continue
			}
			los = true
			for _, w := range s.wege {
				offen++
				go func() {
					w(ctx, netze, func(nr netip.Addr) {
						select {
						case kand <- nr:
						case <-ctx.Done():
						}
					})
					select {
					case fertig <- struct{}{}:
					case <-ctx.Done():
					}
				}()
			}
		case nr := <-kand:
			pruefe(nr)
		case <-fertig:
			offen--
		case e := <-erg:
			if offen--; e.ok {
				return e.nr
			}
		}
	}
}

func (s *sucher) erlaubt(nr netip.Addr, netze []netip.Prefix) bool {
	if !nr.Is4() || !privat(nr) || nr.IsLoopback() && !s.lokal {
		return false
	}
	for _, n := range netze {
		if n.Contains(nr) {
			return true
		}
	}
	return false
}

// eigeneNetze: this PC's address in each of its private networks, with the network's size.
func eigeneNetze(lokal bool) (out []netip.Prefix) {
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 && !lokal {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok {
				ip, _ := netip.AddrFromSlice(n.IP)
				bits, _ := n.Mask.Size()
				if ip = ip.Unmap(); ip.Is4() && privat(ip) && len(out) < 16 {
					out = append(out, netip.PrefixFrom(ip, bits))
				}
			}
		}
	}
	return
}

func systemWeg(ctx context.Context, _ []netip.Prefix, melde func(netip.Addr)) {
	as, _ := net.DefaultResolver.LookupNetIP(ctx, "ip4", vrxName)
	for _, a := range as {
		melde(a)
	}
}

// mdnsWeg asks for the name itself, once per network, from a port of its own: then the VRX answers
// straight to this PC (hal/wifi_home.cpp), not to all. No address is tried out.
func mdnsWeg(ctx context.Context, netze []netip.Prefix, melde func(netip.Addr)) {
	var w sync.WaitGroup
	for _, n := range netze {
		if !n.Addr().IsLoopback() {
			w.Go(func() { mdnsFrage(ctx, n.Addr(), "224.0.0.251:5353", melde) })
		}
	}
	w.Wait()
}

func mdnsFrage(ctx context.Context, von netip.Addr, an string, melde func(netip.Addr)) {
	ziel, err := net.ResolveUDPAddr("udp4", an)
	if err != nil {
		return
	}
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: von.AsSlice()})
	if err != nil {
		return
	}
	defer c.Close()
	if ziel.IP.IsMulticast() && multicastUeber(c, von) != nil {
		return
	}
	id := uint16(rand.Uint32())
	frage := binary.BigEndian.AppendUint16(nil, id)
	frage = append(frage, "\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x07pandora\x05local\x00\x00\x01\x00\x01"...)
	b := make([]byte, 1500)
	for _, d := range []time.Duration{400 * time.Millisecond, 800 * time.Millisecond, 1600 * time.Millisecond} { // WiFi loses a multicast easily
		if ctx.Err() != nil {
			return
		}
		c.WriteToUDP(frage, ziel)
		c.SetReadDeadline(time.Now().Add(d))
		for {
			n, _, err := c.ReadFromUDP(b)
			if ne := net.Error(nil); errors.As(err, &ne) && ne.Timeout() {
				break
			} else if err != nil { // Windows reports a closed port at the other end this way
				if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
					return
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(20 * time.Millisecond):
				}
				continue
			}
			if nr, ok := mdnsAntwort(b[:n], id); ok {
				melde(nr)
				return
			}
		}
	}
}

// mdnsAntwort: the first A record for pandora.local in an answer to question id.
func mdnsAntwort(p []byte, id uint16) (netip.Addr, bool) {
	keine := netip.Addr{}
	if len(p) < 12 || binary.BigEndian.Uint16(p) != id || p[2]&0x80 == 0 || p[3]&15 != 0 {
		return keine, false
	}
	at := 12
	name := func() (string, bool) {
		var s []string
		weiter, spruenge := -1, 0
		for i := at; i < len(p); {
			l := int(p[i])
			switch {
			case l == 0:
				if at = i + 1; weiter >= 0 {
					at = weiter
				}
				return strings.ToLower(strings.Join(s, ".")), true
			case l >= 0xC0 && i+1 < len(p):
				if weiter < 0 {
					weiter = i + 2
				}
				if spruenge++; spruenge > 4 {
					return "", false
				}
				i = (l&0x3F)<<8 | int(p[i+1])
			case l < 64 && i+1+l <= len(p) && len(s) < 16:
				s = append(s, string(p[i+1:i+1+l]))
				i += 1 + l
			default:
				return "", false
			}
		}
		return "", false
	}
	for q := binary.BigEndian.Uint16(p[4:]); q > 0; q-- {
		if _, ok := name(); !ok || at+4 > len(p) {
			return keine, false
		}
		at += 4
	}
	for a := binary.BigEndian.Uint16(p[6:]); a > 0; a-- {
		n, ok := name()
		if !ok || at+10 > len(p) {
			return keine, false
		}
		typ, cls, l := binary.BigEndian.Uint16(p[at:]), binary.BigEndian.Uint16(p[at+2:])&0x7FFF, int(binary.BigEndian.Uint16(p[at+8:]))
		if at += 10; at+l > len(p) {
			return keine, false
		}
		if n == vrxName && typ == 1 && cls == 1 && l == 4 {
			return netip.AddrFrom4([4]byte(p[at:])), true
		}
		at += l
	}
	return keine, false
}

// nummer: where the VRX is, by its number.
func (v *VRX) nummer(ctx context.Context) (netip.Addr, error) {
	if v.s != nil {
		return v.s.finde(ctx)
	}
	h, _, err := net.SplitHostPort(v.host)
	if err != nil {
		h = v.host
	}
	nr, err := netip.ParseAddr(h)
	if err != nil {
		return nr, ErrNichtDa
	}
	return nr, nil
}

// bestaetigt goes before every code: a PandoraOS answers there now, and the request that carries
// the code goes to that same number (the context holds it), whatever the name leads to meanwhile.
func (v *VRX) bestaetigt(ctx context.Context) (context.Context, error) {
	nr, err := v.nummer(ctx)
	if err != nil {
		return ctx, err
	}
	p, cancel := context.WithTimeout(ctx, menueZeit)
	defer cancel()
	if err = v.echt(p, nr); err != nil {
		if v.s != nil {
			v.s.vergiss()
		}
		return ctx, err
	}
	return context.WithValue(ctx, festeNr{}, nr), nil
}

// echt asks nr, without code, cookie or session, whether it is a PandoraOS: nil, ErrKeinVRX or ErrNichtDa.
// /api/menu without a session has a short answer for that; a PandoraOS from before it shows its page.
func (v *VRX) echt(ctx context.Context, nr netip.Addr) error {
	ctx = context.WithValue(ctx, festeNr{}, nr)
	hol := func(path string) (*http.Response, []byte, error) {
		r, err := v.get(ctx, path, "")
		if err != nil {
			return nil, nil, err
		}
		defer r.Body.Close()
		b, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			return nil, nil, ErrNichtDa
		}
		return r, b, nil
	}
	r, b, err := hol("/api/menu")
	if err != nil {
		return err
	}
	var a struct {
		Fehler string `json:"error"`
	}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") && json.Unmarshal(b, &a) == nil {
		switch {
		case r.StatusCode == 401 && a.Fehler == "login",
			r.StatusCode == 403 && (a.Fehler == "off" || a.Fehler == "foreign" || strings.HasPrefix(a.Fehler, "not in this WiFi")):
			return nil
		}
	}
	if r.StatusCode != 404 {
		return ErrKeinVRX
	}
	if r, b, err = hol("/"); err != nil {
		return err
	}
	if r.StatusCode == 200 && strings.Contains(string(b), "<title>PandoraOS") {
		return nil
	}
	return ErrKeinVRX
}

// Merke: the number from the last time, asked first. It has to pass every check like any other.
func (v *VRX) Merke(nr string) {
	if a, err := netip.ParseAddr(nr); err == nil && v.s != nil {
		v.s.mu.Lock()
		defer v.s.mu.Unlock()
		if !v.s.nr.IsValid() {
			v.s.nr = a
		}
	}
}

// Adresse as the host gave it, and the number it led to ("" if none was found or it is one itself).
func (v *VRX) Adresse() (host, nr string) {
	if v.s == nil {
		return v.host, ""
	}
	v.s.mu.Lock()
	defer v.s.mu.Unlock()
	a := v.s.versucht
	if v.s.gilt {
		a = v.s.nr
	}
	if a.IsValid() {
		nr = a.String()
	}
	return v.host, nr
}
