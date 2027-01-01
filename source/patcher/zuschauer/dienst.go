// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

// Package zuschauer: the VRX sends its live picture once to this PC, the PC hands it to
// everybody in the home network who has the code.
//
// It is a server of its own on a port of its own. The patcher's page stays on 127.0.0.1;
// this package knows nothing of it, so nothing of it can be reached from here. Viewers get
// the page, the picture, the prompts and four words of state, all read only. Off until
// Start, over with Stop or the patcher's end. It writes no log and no firewall rule.
package zuschauer

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"
)

// Werte is what the host sets, at any time.
type Werte struct {
	Max  int  `json:"max"`    // at most so many viewers, 1..MaxZuschauer
	Verz int  `json:"verz_s"` // seconds behind live, 0..60
	Ton  bool `json:"ton"`    // the VRX's voice prompts for the viewers
}

const (
	MaxZuschauer = 200
	StandardPort = 8090
)

func (w Werte) geprueft() (Werte, error) {
	if w.Max < 1 || w.Max > MaxZuschauer || w.Verz < 0 || w.Verz > maxVerzoegern {
		return w, errors.New("wert_ungueltig")
	}
	return w, nil
}

// Zuschauer is one device that watches, as the host sees it.
type Zuschauer struct {
	Nr       int    `json:"nr"`
	Geraet   string `json:"geraet"` // iPhone, Android, Windows ...
	Adresse  string `json:"adresse"`
	Seit     int    `json:"seit_s"`
	Bilder   int    `json:"bilder"`
	Verloren int    `json:"verloren"`
	Hinten   int    `json:"hinten_ms"` // waiting here for its WiFi, the delay not counted
}

// Zustand is everything the host's page shows.
type Zustand struct {
	An        bool        `json:"an"`
	Port      int         `json:"port"`
	Adressen  []string    `json:"adressen"` // http://192.168.1.20:8090/, the likeliest first
	Code      string      `json:"code"`
	Quelle    string      `json:"quelle"` // aus, verbindet, live, wlan_schwach, or one of the Err... keys
	BilderS   float64     `json:"bilder_s"`
	Mbit      float64     `json:"mbit"`
	Codec     string      `json:"codec"`
	Werte     Werte       `json:"werte"`
	Zahl      int         `json:"zahl"`
	Zuschauer []Zuschauer `json:"zuschauer"`
	Gesperrt  int         `json:"gesperrt"` // devices the host has sent away
}

type gast struct {
	nr      int
	geraet  string
	ip      netip.Addr
	seit    time.Time
	ctx     context.Context
	cancel  context.CancelFunc
	stroeme map[*abo]context.CancelFunc
	melder  int
}

type versuche struct {
	falsch int
	zu     time.Time
}

// Dienst is one run, from Start to Stop.
type Dienst struct {
	quelle Quelle
	port   int
	vrx    string
	srv    *http.Server
	ctx    context.Context
	cancel context.CancelFunc
	vert   *verteiler
	fertig sync.WaitGroup

	mu       sync.Mutex
	code     string
	werte    Werte
	gaeste   map[string]*gast // by cookie
	nr       int
	falsch   map[netip.Addr]*versuche
	alle     versuche // wrong codes from everybody, by the minute
	alleSeit time.Time
	gesperrt map[netip.Addr]bool
	stand    string // the source's
	standAb  time.Time
	tonStop  context.CancelFunc
	qStop    context.CancelFunc
	wechsel  chan struct{}
	rate     [2]float64

	mm     sync.Mutex // the reports to the viewers' pages; taken last, never held for another
	melder map[chan meldung]bool
}

type meldung struct {
	art  string // "" state, "ansage"
	text string
}

// Start opens the port and begins to read. vrx is the source's address, only to find out
// which of this PC's networks it is in ("" if that says nothing).
func Start(q Quelle, vrx string, port int, w Werte) (*Dienst, error) {
	w, err := w.geprueft()
	if err != nil {
		return nil, err
	}
	code, err := neuerCode()
	if err != nil {
		return nil, err
	}
	if port == 0 {
		port = StandardPort
	}
	var ln net.Listener
	for i := 0; i < 10; i++ {
		if ln, err = net.Listen("tcp4", fmt.Sprintf(":%d", port+i)); err == nil {
			port += i
			break
		}
	}
	if err != nil {
		return nil, errors.New("port_belegt")
	}
	d := &Dienst{quelle: q, port: port, vrx: vrx, code: code, werte: w, stand: "verbindet",
		gaeste: map[string]*gast{}, falsch: map[netip.Addr]*versuche{}, gesperrt: map[netip.Addr]bool{},
		melder: map[chan meldung]bool{}, wechsel: make(chan struct{}, 1)}
	d.ctx, d.cancel = context.WithCancel(context.Background())
	d.vert = neuerVerteiler(d.ansageRaus, d.melde)
	d.vert.verz = time.Duration(w.Verz) * time.Second
	d.srv = &http.Server{Handler: d, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8 << 10, ErrorLog: stumm}
	d.fertig.Add(3)
	go func() { defer d.fertig.Done(); d.srv.Serve(nurPrivat(ln)) }()
	go func() { defer d.fertig.Done(); d.lies() }()
	go func() { defer d.fertig.Done(); d.zaehle() }()
	d.mu.Lock()
	d.tonSchalten()
	d.mu.Unlock()
	return d, nil
}

// Stop ends it: port closed, viewers gone, the VRX's connection too.
func (d *Dienst) Stop() {
	d.cancel()
	d.srv.Close()
	d.vert.schluss()
	d.fertig.Wait()
}

// lies keeps ONE connection to the source, the next only after the last is closed.
func (d *Dienst) lies() {
	wait := time.Second / 2
	for d.ctx.Err() == nil {
		d.mu.Lock()
		q := d.quelle
		ctx, cancel := context.WithCancel(d.ctx)
		d.qStop = cancel
		d.mu.Unlock()
		begin := time.Now()
		err := q.Lies(ctx, d.vert)
		cancel()
		s := "nicht_da"
		for _, e := range []error{ErrCodeFehlt, ErrCodeFalsch, ErrNichtPrivat, ErrKeinBild, ErrKeinVRX} {
			if errors.Is(err, e) {
				s = e.Error()
			}
		}
		if time.Since(begin) > 10*time.Second {
			wait = time.Second / 2
		}
		again := time.After(wait)
		if s == "code_fehlt" || s == "code_falsch" || s == "nicht_privat" {
			again = nil // only the host can help; asking on would lock the VRX
		}
		d.setStand(s)
		select {
		case <-d.ctx.Done():
		case <-d.wechsel:
			d.setStand("verbindet")
			wait = time.Second / 2
		case <-again:
			wait = min(wait*2, 4*time.Second)
		}
	}
}

// NeueQuelle: another address or code while it runs; the viewers stay.
func (d *Dienst) NeueQuelle(q Quelle, vrx string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.quelle, d.vrx = q, vrx
	select {
	case d.wechsel <- struct{}{}:
	default:
	}
	if d.qStop != nil {
		d.qStop()
	}
	if d.tonStop != nil {
		d.tonStop()
		d.tonStop = nil
	}
	d.tonSchalten()
}

func (d *Dienst) setStand(s string) {
	d.mu.Lock()
	other := d.stand != s
	if other {
		d.stand, d.standAb = s, time.Now()
	}
	d.mu.Unlock()
	if other {
		d.melde()
	}
}

// zaehle: the rates, and whether pictures come at all.
func (d *Dienst) zaehle() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	last := time.Now()
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-t.C:
		}
		d.vert.mu.Lock()
		z, seen, pause := d.vert.zaehler, d.vert.letztes, d.vert.pause
		d.vert.zaehler = [2]int{}
		d.vert.mu.Unlock()
		s := time.Since(last).Seconds()
		last = time.Now()
		d.mu.Lock()
		d.rate = [2]float64{float64(z[0]) / s, float64(z[1]) * 8 / s / 1e6}
		now, since := d.stand, d.standAb
		d.mu.Unlock()
		if pause.After(seen) && time.Since(pause) < stillBild && (now == "live" || now == "wlan_schwach" || pause.After(since)) {
			d.setStand("wlan_schwach")
		} else if time.Since(seen) < 2*time.Second && (now == "live" || seen.After(since)) {
			d.setStand("live")
		} else if now == "live" || now == "wlan_schwach" {
			d.setStand("verbindet")
		}
	}
}

// tonSchalten starts or ends the reading of the prompts. Called with mu held.
func (d *Dienst) tonSchalten() {
	q, can := d.quelle.(Ansager)
	if d.werte.Ton && can && d.tonStop == nil {
		ctx, stop := context.WithCancel(d.ctx)
		d.tonStop = stop
		go func() {
			for ctx.Err() == nil {
				d.mu.Lock()
				live := d.stand == "live" // the picture goes first: it also does the login
				d.mu.Unlock()
				if live {
					q.Ansagen(ctx, func(a Ansage) {
						if ctx.Err() == nil {
							d.vert.sage(a)
						}
					})
				}
				select {
				case <-ctx.Done():
				case <-time.After(2 * time.Second):
				}
			}
		}()
	} else if !d.werte.Ton && d.tonStop != nil {
		d.tonStop()
		d.tonStop = nil
	}
}

// SetWerte changes limit, delay and sound while it runs. A lower limit sends nobody away,
// it only lets nobody new in.
func (d *Dienst) SetWerte(w Werte) error {
	w, err := w.geprueft()
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.werte = w
	d.tonSchalten()
	d.mu.Unlock()
	d.vert.setVerz(time.Duration(w.Verz) * time.Second)
	d.melde()
	return nil
}

// NeuerCode: for new viewers; whoever is in stays in. Devices sent away may come back with it.
func (d *Dienst) NeuerCode() error {
	c, err := neuerCode()
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.code = c
	d.gesperrt = map[netip.Addr]bool{}
	d.falsch = map[netip.Addr]*versuche{}
	return nil
}

// Trenne sends one viewer away, with all its device has open. The device stays out until
// there is a new code.
func (d *Dienst) Trenne(nr int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var ip netip.Addr
	for _, g := range d.gaeste {
		if g.nr == nr {
			ip = g.ip
		}
	}
	if !ip.IsValid() {
		return errors.New("nicht_da")
	}
	for k, g := range d.gaeste {
		if g.ip == ip {
			g.cancel()
			delete(d.gaeste, k)
		}
	}
	d.gesperrt[ip] = true
	return nil
}

// Zustand for the host's page.
func (d *Dienst) Zustand() Zustand {
	d.mu.Lock()
	vrx := d.vrx
	d.mu.Unlock()
	adr := adressen(vrx, d.port)
	d.vert.mu.Lock()
	codec := d.vert.codec
	d.vert.mu.Unlock()
	d.mu.Lock()
	defer d.mu.Unlock()
	z := Zustand{An: d.ctx.Err() == nil, Port: d.port, Adressen: adr, Code: d.code, Quelle: d.stand,
		BilderS: d.rate[0], Mbit: d.rate[1], Codec: codec, Werte: d.werte, Gesperrt: len(d.gesperrt), Zuschauer: []Zuschauer{}}
	for _, g := range d.gaeste {
		for a := range g.stroeme {
			b, l, h := a.stand()
			z.Zuschauer = append(z.Zuschauer, Zuschauer{Nr: g.nr, Geraet: g.geraet, Adresse: g.ip.String(),
				Seit: int(time.Since(g.seit).Seconds()), Bilder: b, Verloren: l, Hinten: max(0, int(h.Milliseconds())-d.werte.Verz*1000)})
		}
	}
	z.Zahl = len(z.Zuschauer)
	sort.Slice(z.Zuschauer, func(i, j int) bool { return z.Zuschauer[i].Nr < z.Zuschauer[j].Nr })
	return z
}

// Livebild serves the host's own picture, without the delay and not counted. Only for the
// patcher's page on 127.0.0.1, behind its token.
func (d *Dienst) Livebild(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer context.AfterFunc(d.ctx, cancel)()
	a := neuesAbo()
	d.vert.dazu(a, true)
	defer d.vert.weg(a)
	sende(ctx, w, a)
}

// ---- the code -----------------------------------------------------------------

func neuerCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// klopfe: a device gives a code. The cookie, or how long it has to wait (0: just wrong).
// Five wrong ones from a device: a minute, then longer. Forty within a minute from all
// together: nobody new until the minute is over.
func (d *Dienst) klopfe(ip netip.Addr, code, geraet string) (cookie string, wait time.Duration, weg bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	if d.gesperrt[ip] {
		return "", 0, true
	}
	if now.Sub(d.alleSeit) > time.Minute {
		d.alle, d.alleSeit = versuche{}, now
	}
	v := d.falsch[ip]
	if v == nil {
		v = &versuche{}
	}
	if now.Before(v.zu) {
		return "", v.zu.Sub(now), false
	}
	if d.alle.falsch >= 40 {
		return "", d.alleSeit.Add(time.Minute).Sub(now), false
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(d.code)) != 1 {
		if len(d.falsch) > 4096 {
			d.falsch = map[netip.Addr]*versuche{}
		}
		d.falsch[ip] = v
		d.alle.falsch++
		if v.falsch++; v.falsch%5 == 0 {
			v.zu = now.Add(time.Duration(min(v.falsch/5, 30)) * time.Minute)
			return "", v.zu.Sub(now), false
		}
		return "", 0, false
	}
	delete(d.falsch, ip)
	if len(d.gaeste) >= 1000 { // who is not watching makes room
		for k, g := range d.gaeste {
			if len(g.stroeme) == 0 {
				g.cancel()
				delete(d.gaeste, k)
			}
		}
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", 0, false
	}
	cookie = hex.EncodeToString(b)
	d.nr++
	g := &gast{nr: d.nr, geraet: geraet, ip: ip, seit: now, stroeme: map[*abo]context.CancelFunc{}}
	g.ctx, g.cancel = context.WithCancel(d.ctx)
	d.gaeste[cookie] = g
	return cookie, 0, false
}

func geraet(ua string) string {
	for _, k := range []string{"iPhone", "iPad", "Android", "Windows", "Macintosh", "CrOS", "Linux"} {
		if strings.Contains(ua, k) {
			return strings.Replace(k, "Macintosh", "Mac", 1)
		}
	}
	return "?"
}

// platz: a picture connection for this viewer, if there is room. A device that is back
// before its old connection was noticed as dead takes the old one's place.
func (d *Dienst) platz(g *gast, a *abo, cancel context.CancelFunc) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := 0
	for _, o := range d.gaeste {
		n += len(o.stroeme)
	}
	if n >= d.werte.Max || len(g.stroeme) >= 2 {
		if len(g.stroeme) == 0 || n > d.werte.Max {
			return false
		}
		for o, stop := range g.stroeme {
			stop()
			delete(g.stroeme, o)
			break
		}
	}
	g.stroeme[a] = cancel
	return true
}

// ---- the networks -------------------------------------------------------------

type stummT struct{}

func (stummT) Write(b []byte) (int, error) { return len(b), nil }

// adressen: this PC's private addresses, the one towards the VRX first. The USB network to
// a receiver (192.168.3.x) is no way for viewers.
func adressen(vrx string, port int) []string {
	first := ""
	if h, _, err := net.SplitHostPort(vrx); err == nil {
		vrx = h
	}
	if ip, err := netip.ParseAddr(vrx); err == nil && !ip.IsLoopback() {
		if c, err := net.Dial("udp4", net.JoinHostPort(vrx, "9")); err == nil { // UDP: nothing is sent
			first = c.LocalAddr().(*net.UDPAddr).IP.String()
			c.Close()
		}
	}
	out := []string{} // none is [] for the page, not null
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip, ok := netip.AddrFromSlice(n.IP)
			if ip = ip.Unmap(); !ok || !ip.Is4() || !ip.IsPrivate() || usb.Contains(ip) {
				continue
			}
			u := fmt.Sprintf("http://%s:%d/", ip, port)
			virtual := strings.Contains(i.Name, "vEthernet") || strings.Contains(i.Name, "VirtualBox") || strings.Contains(i.Name, "VMware")
			if ip.String() == first {
				out = append([]string{u}, out...)
			} else if !virtual {
				out = append(out, u)
			}
		}
	}
	return out
}

var usb = netip.MustParsePrefix("192.168.3.0/24")

// nurPrivat drops everybody outside the private ranges before a byte is read, and whoever
// opens far more connections than a browser needs.
func nurPrivat(l net.Listener) net.Listener {
	return &tuer{Listener: l, je: map[netip.Addr]int{}}
}

type tuer struct {
	net.Listener
	mu  sync.Mutex
	je  map[netip.Addr]int
	all int
}

const (
	maxVerbindungen = 4*MaxZuschauer + 100
	maxJeGeraet     = 40
)

func (t *tuer) Accept() (net.Conn, error) {
	for {
		c, err := t.Listener.Accept()
		if err != nil {
			return nil, err
		}
		ip := adresseVon(c.RemoteAddr().String())
		if !privat(ip) || !privat(adresseVon(c.LocalAddr().String())) || !t.rein(ip) {
			c.Close()
			continue
		}
		// Small, so that a slow viewer's backlog shows here and not in the system's buffers.
		c.(*net.TCPConn).SetWriteBuffer(128 << 10)
		return &gezaehlt{Conn: c, raus: func() { t.raus(ip) }}, nil
	}
}

func (t *tuer) rein(ip netip.Addr) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.all >= maxVerbindungen || t.je[ip] >= maxJeGeraet {
		return false
	}
	t.all++
	t.je[ip]++
	return true
}

func (t *tuer) raus(ip netip.Addr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.all--
	if t.je[ip]--; t.je[ip] <= 0 {
		delete(t.je, ip)
	}
}

type gezaehlt struct {
	net.Conn
	einmal sync.Once
	raus   func()
}

func (c *gezaehlt) Close() error { c.einmal.Do(c.raus); return c.Conn.Close() }

func adresseVon(s string) netip.Addr {
	ap, err := netip.ParseAddrPort(s)
	if err != nil {
		return netip.Addr{}
	}
	return ap.Addr().Unmap()
}
