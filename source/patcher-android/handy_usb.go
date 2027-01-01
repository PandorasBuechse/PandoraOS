// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// The units on the phone's USB port. Android has no serial ports and its WebView no Web
// Serial, so the app itself drives them (Geraete.java, UsbLeitung.java) and hands the bytes
// to us over 127.0.0.1; the page gets them through /api/serial/, behind web/handy-serial.js,
// which looks to the page like the browser's own Web Serial.

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type usbUnit struct {
	ID      string  `json:"id"`
	Vendor  int64   `json:"vendor"`
	Product int64   `json:"product"`
	Allowed bool    `json:"allowed"`
	Name    string  `json:"name"`
	Serial  string  `json:"-"`
	Classes []int64 `json:"-"`
	Port    bool    `json:"port"` // has a serial port
}

func usbUnits() ([]usbUnit, error) {
	f, err := app.ask(10*time.Second, "usb")
	if err != nil {
		return nil, err
	}
	l := []usbUnit{}
	for ; len(f) >= 7; f = f[7:] {
		u := usbUnit{ID: f[0], Allowed: f[3] == "1", Name: f[4], Serial: f[5]}
		u.Vendor, _ = strconv.ParseInt(f[1], 16, 32)
		u.Product, _ = strconv.ParseInt(f[2], 16, 32)
		for _, s := range strings.Split(f[6], ",") {
			if c, err := strconv.ParseInt(s, 16, 32); err == nil {
				u.Classes = append(u.Classes, c)
			}
		}
		u.Port = slices.Contains(u.Classes, 2) && slices.Contains(u.Classes, 10)
		l = append(l, u)
	}
	return l, nil
}

// usbAsWindows: the same units as the PC's list of devices, for the checks that read it
// (p1detect.go). A unit Android has not let us at does not tell its serial number.
func usbAsWindows() ([]usbDev, error) {
	units, err := usbUnits()
	if err != nil {
		return nil, err
	}
	var l []usbDev
	for _, u := range units {
		id := fmt.Sprintf(`USB\VID_%04X&PID_%04X`, u.Vendor, u.Product)
		name := strings.ToUpper(u.Serial)
		if name == "" {
			name = u.ID
		}
		l = append(l, usbDev{ID: id + `\` + name})
		for i, c := range u.Classes {
			if len(u.Classes) > 1 {
				l = append(l, usbDev{ID: fmt.Sprintf(`%s&MI_%02X\1`, id, i), Compat: []string{fmt.Sprintf(`USB\CLASS_%02X`, c)}})
			}
		}
	}
	return l, nil
}

// ---------------------------------------------------------- one open unit --

var errUnitGone = errors.New("Das Gerät ist nicht mehr am USB.")

type usbConn struct {
	id    string
	c     net.Conn
	wmu   sync.Mutex // one writer at a time
	mu    sync.Mutex
	cond  *sync.Cond
	in    [][]byte // as the unit sent them: the AIO's loader counts on packets
	heard bool     // the page listens
	sent  uint64
	taken uint64
	end   error
}

func openUnit(id, kind string, baud int) (*usbConn, error) {
	a, err := app.ask(15*time.Second, "usbopen", id, kind, itoa(baud))
	if err != nil {
		return nil, err
	}
	if len(a) != 2 {
		return nil, errUnitGone
	}
	c, err := net.DialTimeout("tcp", a[0], 5*time.Second)
	if err == nil {
		_, err = io.WriteString(c, a[1])
	}
	if err != nil {
		if c != nil {
			c.Close()
		}
		app.ask(5*time.Second, "usbclose", id)
		return nil, err
	}
	u := &usbConn{id: id, c: c}
	u.cond = sync.NewCond(&u.mu)
	go u.receive()
	return u, nil
}

func (u *usbConn) receive() {
	r := bufio.NewReaderSize(u.c, 64<<10)
	err := func() error {
		var h [5]byte
		for {
			if _, err := io.ReadFull(r, h[:]); err != nil {
				return errUnitGone
			}
			n := binary.BigEndian.Uint32(h[1:])
			if n > 1<<20 {
				return errUnitGone
			}
			b := make([]byte, n)
			if _, err := io.ReadFull(r, b); err != nil {
				return errUnitGone
			}
			u.mu.Lock()
			switch {
			case h[0] == 0:
				u.in = append(u.in, b)
			case h[0] == 1 && n == 4:
				u.taken += uint64(binary.BigEndian.Uint32(b))
			case h[0] == 2:
				u.mu.Unlock()
				if n > 0 {
					return errors.New(string(b))
				}
				return errUnitGone
			}
			u.cond.Broadcast()
			u.mu.Unlock()
		}
	}()
	u.stop(err)
}

func (u *usbConn) stop(err error) {
	u.mu.Lock()
	if u.end == nil {
		u.end = err
	}
	u.cond.Broadcast()
	u.mu.Unlock()
	u.c.Close()
}

func (u *usbConn) Close() error {
	u.stop(net.ErrClosed)
	_, err := app.ask(5*time.Second, "usbclose", u.id)
	return err
}

// read waits for the next bytes; what came before the unit went is still handed out.
func (u *usbConn) read() ([]byte, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for len(u.in) == 0 && u.end == nil {
		u.cond.Wait()
	}
	if len(u.in) > 0 {
		b := bytes.Join(u.in, nil)
		u.in = nil
		return b, nil
	}
	return nil, u.end
}

// write returns once the unit has taken all of it. Each frame is one transfer.
func (u *usbConn) write(frames ...[]byte) error {
	u.wmu.Lock()
	defer u.wmu.Unlock()
	var b []byte
	n := uint64(0)
	for _, f := range frames {
		b = binary.BigEndian.AppendUint32(b, uint32(len(f)))
		b = append(b, f...)
		n += uint64(len(f))
	}
	u.mu.Lock()
	u.sent += n
	want := u.sent
	u.mu.Unlock()
	if _, err := u.c.Write(b); err != nil {
		u.stop(errUnitGone)
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	for u.taken < want && u.end == nil {
		u.cond.Wait()
	}
	if u.taken < want {
		return u.end
	}
	return nil
}

// ------------------------------------------------------- for the page --

var (
	unitMu   sync.Mutex
	unitOpen = map[string]*usbConn{} // by a key of its own for each opening
	unitNext int
	// what the page is doing, said by itself: the app keeps the phone awake then
	unitBusy atomic.Pointer[unitWork]
)

type unitWork struct {
	On bool `json:"on"`
	at time.Time
}

func unitByKey(r *http.Request) (*usbConn, error) {
	unitMu.Lock()
	defer unitMu.Unlock()
	if u := unitOpen[r.URL.Query().Get("key")]; u != nil {
		return u, nil
	}
	return nil, errUnitGone
}

func apiSerial(w http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	switch strings.TrimPrefix(r.URL.Path, "/api/serial/") {
	case "list":
		return usbUnits()
	case "allow":
		_, err := app.ask(10*time.Second, "usballow", q.Get("id"))
		return map[string]bool{"ok": true}, err
	case "open":
		baud, _ := strconv.Atoi(q.Get("baud"))
		if baud < 300 || baud > 4_000_000 {
			return nil, errors.New("baud")
		}
		u, err := openUnit(q.Get("id"), "serial", baud)
		if err != nil {
			return nil, err
		}
		unitMu.Lock()
		unitNext++
		key := itoa(unitNext)
		unitOpen[key] = u
		unitMu.Unlock()
		time.AfterFunc(15*time.Second, func() { // the page went away in between and will never read
			u.mu.Lock()
			heard := u.heard
			u.mu.Unlock()
			if !heard {
				dropUnit(key)
			}
		})
		return map[string]string{"key": key}, nil
	case "read": // everything the unit sends, until it or the page is gone
		u, err := unitByKey(r)
		if err != nil {
			return nil, err
		}
		u.mu.Lock()
		u.heard = true
		u.mu.Unlock()
		defer dropUnit(q.Get("key")) // a page that no longer listens does not hold the unit either
		go func() { <-r.Context().Done(); u.stop(net.ErrClosed) }()
		w.Header().Set("Content-Type", "application/octet-stream")
		c := http.NewResponseController(w)
		c.Flush()
		for {
			b, err := u.read()
			if err != nil {
				return nil, nil
			}
			if _, err := w.Write(b); err != nil {
				return nil, nil
			}
			c.Flush()
		}
	case "write":
		u, err := unitByKey(r)
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
		if err != nil {
			return nil, err
		}
		var f [][]byte
		for p := range slices.Chunk(b, 64<<10) {
			f = append(f, p)
		}
		return map[string]bool{"ok": true}, u.write(f...)
	case "close":
		dropUnit(q.Get("key"))
		return map[string]bool{"ok": true}, nil
	case "busy":
		var b unitWork
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			return nil, err
		}
		b.at = time.Now()
		unitBusy.Store(&b)
		return map[string]bool{"ok": true}, nil
	}
	return nil, errors.New("unknown")
}

func dropUnit(key string) {
	unitMu.Lock()
	u := unitOpen[key]
	delete(unitOpen, key)
	unitMu.Unlock()
	if u != nil {
		u.Close()
	}
}

// unitWorking: the page is at work on a unit. It says so every 5 s; a page that died does not.
func unitWorking() bool {
	b := unitBusy.Load()
	return b != nil && b.On && time.Since(b.at) < time.Minute
}

// ------------------------------------------------------------- the battery --

// batteryLow: a unit on the phone's USB port lives on the phone's battery as well.
func batteryLow() error {
	b, err := app.ask(5*time.Second, "battery")
	if err != nil || len(b) != 2 {
		return nil // Android does not say
	}
	if n, err := strconv.Atoi(b[0]); err == nil && n >= 0 && n < 25 && b[1] != "1" {
		return fmt.Errorf("Der Akku des Handys ist zu leer (%d %%). Bitte auf mindestens 25 %% laden und nochmal versuchen. Es wurde nichts verändert.", n)
	}
	return nil
}

// /api/battery: asked by the page right before it sends a firmware.
func apiBattery(w http.ResponseWriter, r *http.Request) (any, error) {
	return map[string]bool{"ok": true}, batteryLow()
}

// ------------------------------------------------------------------ the P1 --

// What replaces BETAFPV's or OpenIPC's firmware needs Windows: fpvOS's helper is a Windows
// program, and the AIO's way needs a fixed address in the unit's own network, which Android
// gives no app.
var errP1First = errors.New("Auf dem Gerät läuft noch nicht PandoraOS oder fpvOS. Die erste Installation geht beim P1 nur mit dem Patcher am Windows-PC. Danach gehen Updates auch am Handy.")

var (
	p1AskMu   sync.Mutex
	p1Asked   string
	p1AskedAt time.Time
)

func apiHandyP1Detect(w http.ResponseWriter, r *http.Request) (any, error) {
	units, err := usbUnits()
	if err != nil {
		return nil, err
	}
	p1AskMu.Lock()
	defer p1AskMu.Unlock()
	for _, u := range units { // it cannot say what it is before Android lets us at it
		if u.Vendor != 0x1d6b && u.Vendor != 0x4152 || u.Allowed {
			continue
		}
		if p1Asked != u.ID {
			p1Asked, p1AskedAt = u.ID, time.Now()
			app.ask(5*time.Second, "usballow", u.ID)
		} else if time.Since(p1AskedAt) > 25*time.Second {
			p1Asked = ""
			return p1State{State: "stop", Text: "Android hat den Zugriff auf das Gerät nicht erlaubt. Gerät abziehen, wieder anstecken und erlauben."}, nil
		}
		return p1State{State: "none"}, nil
	}
	v, err := apiP1Detect(w, r)
	if s, ok := v.(p1State); ok && (s.State == "stock" || s.State == "other") {
		return p1State{State: "stop", Text: errP1First.Error()}, nil
	}
	return v, err
}

// The P1 AIO in its boot loader: raw HID frames of 64 bytes.
type usbAio struct{}

func (usbAio) network(sayFunc) error { return errP1First }
func (usbAio) shell(string, time.Duration) (aioShell, error) {
	return nil, errP1First
}

func (usbAio) loader(_ sayFunc, wait time.Duration) (aioPort, error) {
	asked := ""
	for end := time.Now().Add(wait); ; time.Sleep(300 * time.Millisecond) {
		units, err := usbUnits()
		if err != nil {
			return nil, err
		}
		for _, u := range units {
			if u.Vendor != 0x1d6b || u.Product != 0x0100 {
				continue
			}
			if u.Allowed {
				c, err := openUnit(u.ID, "hid", 0)
				if err != nil {
					return nil, err
				}
				return &usbAioPort{c}, nil
			}
			if asked != u.ID {
				asked = u.ID
				app.ask(5*time.Second, "usballow", u.ID)
			}
		}
		if time.Now().After(end) {
			return nil, errAioLoader
		}
	}
}

type usbAioPort struct{ u *usbConn }

func (p *usbAioPort) Close() error { return p.u.Close() }

func (p *usbAioPort) out(frames [][]byte) error {
	t := time.AfterFunc(10*time.Second+time.Duration(len(frames))*10*time.Millisecond, func() { p.u.stop(errors.New("usb write: timeout")) })
	defer t.Stop()
	return p.u.write(frames...)
}

func (p *usbAioPort) next(limit time.Duration) ([]byte, error) {
	u, late := p.u, false
	t := time.AfterFunc(limit, func() { u.mu.Lock(); late = true; u.cond.Broadcast(); u.mu.Unlock() })
	defer t.Stop()
	u.mu.Lock()
	defer u.mu.Unlock()
	for len(u.in) == 0 && u.end == nil && !late {
		u.cond.Wait()
	}
	if len(u.in) > 0 {
		b := u.in[0]
		u.in = u.in[1:]
		return b, nil
	}
	if u.end != nil {
		return nil, errors.New("the loader left USB")
	}
	return nil, errors.New("no reply")
}

func (p *usbAioPort) drain() {
	p.u.mu.Lock()
	p.u.in = nil
	p.u.mu.Unlock()
}

// --------------------------------------------------------------- its page --

// unitPage: the PC's page, so that no check and no question is missing, with the phone's
// look and geraete.js in front of its script. Nothing is fetched from elsewhere.
func unitPage() ([]byte, error) {
	b, err := webFS.ReadFile("web/index.html")
	if err != nil {
		return nil, err
	}
	s := string(b)
	// Hidden until geraete.js is done as well, not only app.js.
	if strings.Count(s, ":root:not(.ready)") != 3 {
		return nil, errors.New("index.html")
	}
	s = strings.ReplaceAll(s, ":root:not(.ready)", ":root:not(.unit)")
	for _, r := range [][2]string{
		{`<link rel="stylesheet" href="neon.css">`, `<link rel="stylesheet" href="neon.css"><link rel="stylesheet" href="geraete.css">`},
		{`<script type="module" src="app.js">`, `<script type="module" src="geraete.js">`},
	} {
		if strings.Count(s, r[0]) != 1 {
			return nil, errors.New("index.html")
		}
		s = strings.Replace(s, r[0], r[1], 1)
	}
	// the window for the highscores is on the card's page
	a, z := strings.Index(s, `<aside class="hs"`), strings.Index(s, "</aside>")
	if a < 0 || z < a {
		return nil, errors.New("index.html")
	}
	s = s[:a] + s[z+len("</aside>"):]
	if strings.Contains(s, "fonts.g") || strings.Contains(s, "<script>") {
		return nil, errors.New("index.html")
	}
	return []byte(s), nil
}
