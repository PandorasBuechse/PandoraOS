// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"bufio"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// Windows only. For the tests PATCHER_P1_MODEL names the address of the board's
// model (hardware test bench: geraete/p1-aio/modell.py dienst), which then is the unit;
// PATCHER_P1_MODEL_PASSWORD its password, else "modell" (a unit whose owner changed it).
func (aioReal) network(sayFunc) error { return errors.New("dieser Schritt geht nur unter Windows") }

func (aioReal) loader(sayFunc, time.Duration) (aioPort, error) {
	return nil, errors.New("dieser Schritt geht nur unter Windows")
}

func (aioReal) restart([]byte) error { return errors.New("dieser Schritt geht nur unter Windows") }

// restart: the SteadyDigital's and the Draco's serial port (hardware test bench: werkzeug/sky_lader.py).
func (m *aioModel) restart(p []byte) error {
	_, err := m.ask(map[string]any{"tu": "seriell", "in": base64.StdEncoding.EncodeToString(p)})
	return err
}

func init() {
	if a := os.Getenv("PATCHER_SKY_MODEL"); a != "" {
		m := &aioModel{addr: a}
		skyPlatform = func() skyHost { return m }
		p1USB = m.usb
		skyStandIns()
	}
	if a := os.Getenv("PATCHER_P1_MODEL"); a != "" {
		m := &aioModel{addr: a, pw: os.Getenv("PATCHER_P1_MODEL_PASSWORD")}
		aioPlatform = func() aioHost { return m }
		p1USB = m.usb
		aioStandIns(os.Getenv("PATCHER_AIO_STOCK"))
	}
}

// aioStandIns: BETAFPV's files are not on the test bench; the checksums (list) of what stands in for them.
func aioStandIns(list string) {
	if b, err := os.ReadFile(list); err == nil {
		aioStock = b
	}
	aioPrints = append(aioPrints[:0:0], aioPrints...)
	for i := range aioPrints {
		aioPrints[i].sha = sha256hex([]byte(string(rune('1'+i)) + strings.Repeat(" Ersatzcode des Modells ", 3))[:64])
	}
}

// skyStandIns: nor is the bootloader's code.
func skyStandIns() {
	skyPrints = append(skyPrints[:0:0], skyPrints...)
	for i := range skyPrints {
		skyPrints[i].sha = sha256hex([]byte(string(rune('1'+i)) + strings.Repeat(" Ersatzcode des Modells ", 3))[:64])
	}
}

type aioModel struct {
	addr string
	pw   string
	mu   sync.Mutex
	c    net.Conn
	r    *bufio.Reader
}

type aioAnswer struct {
	USB, Zustand, Fehler, B64 string
	Info, Status, Starts      int
	Antworten, Log            []string
}

func (m *aioModel) ask(q map[string]any) (a aioAnswer, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.c == nil {
		if m.c, err = net.Dial("tcp", m.addr); err != nil {
			return
		}
		m.r = bufio.NewReader(m.c)
	}
	b, _ := json.Marshal(q)
	if _, err = m.c.Write(append(b, '\n')); err != nil {
		return
	}
	l, err := m.r.ReadBytes('\n')
	if err == nil {
		err = json.Unmarshal(l, &a)
	}
	if err == nil && a.Fehler != "" {
		err = errors.New(a.Fehler)
	}
	return
}

func (m *aioModel) usb() ([]usbDev, error) {
	a, err := m.ask(map[string]any{"tu": "usb"})
	if err != nil || a.USB == "" {
		return nil, err
	}
	id := `USB\VID_1D6B&PID_` + strings.TrimPrefix(a.USB, "1d6b:")
	switch {
	case a.Zustand == "stock":
		return []usbDev{{ID: id + `\ARTOSYN`}, {ID: id + `&MI_00\1`, Compat: []string{`USB\CLASS_E0`}}, {ID: id + `&MI_02\1`, Compat: []string{`USB\CLASS_02`}}}, nil
	case strings.HasPrefix(a.Zustand, "fpvos-"): // the unit's own name
		return []usbDev{{ID: id + `\` + strings.ToUpper(a.Zustand)}}, nil
	case a.Zustand == "pandora":
		return []usbDev{{ID: id + `\FPVOS-P1-AIO`}}, nil
	}
	return []usbDev{{ID: id + `\1`}}, nil
}

func (m *aioModel) network(sayFunc) error { return nil }
func (m *aioModel) Close() error          { return nil }

func (m *aioModel) shell(password string, _ time.Duration) (aioShell, error) {
	if password != cmp.Or(m.pw, "modell") {
		return nil, errAioPassword
	}
	return m, nil
}

func (m *aioModel) run(cmd string, in io.Reader, out io.Writer) (int, error) {
	var b []byte
	if in != nil {
		b, _ = io.ReadAll(in)
	}
	a, err := m.ask(map[string]any{"tu": "shell", "befehl": cmd, "in": base64.StdEncoding.EncodeToString(b)})
	if err != nil {
		return -1, err
	}
	o, _ := base64.StdEncoding.DecodeString(a.B64)
	out.Write(o)
	return a.Status, nil
}

type aioModelPort struct {
	m *aioModel
	q [][]byte
}

func (m *aioModel) loader(_ sayFunc, wait time.Duration) (aioPort, error) {
	for end := time.Now().Add(wait); ; time.Sleep(200 * time.Millisecond) {
		if a, err := m.ask(map[string]any{"tu": "usb"}); err == nil && a.Zustand == "lader" {
			return &aioModelPort{m: m}, nil
		}
		if time.Now().After(end) {
			return nil, errAioLoader
		}
	}
}

func (p *aioModelPort) Close() error { return nil }
func (p *aioModelPort) drain()       { p.q = nil }
func (p *aioModelPort) out(frames [][]byte) error {
	var l []string
	for _, f := range frames {
		l = append(l, base64.StdEncoding.EncodeToString(f))
	}
	a, err := p.m.ask(map[string]any{"tu": "hid", "rahmen": l})
	for _, x := range a.Antworten {
		b, _ := base64.StdEncoding.DecodeString(x)
		p.q = append(p.q, b)
	}
	return err
}

func (p *aioModelPort) next(time.Duration) ([]byte, error) {
	if len(p.q) == 0 {
		return nil, errors.New("no reply")
	}
	b := p.q[0]
	p.q = p.q[1:]
	return b, nil
}
