// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The BETAFPV ground units (P1 HD VRX, VR04 HD, VR04 HD Pro) look alike on USB, and fpvOS's
// installer takes the package of any of them. The wrong one leaves the screen black. So the
// installer, running from memory, is asked over its USB network which unit it is on.

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

//go:embed tools/p1-unit.sh
var p1UnitSh string

var p1UnitWait = 20 * time.Second // its network comes up after its serial port

// p1UnitAsk: replaced by the tests.
var p1UnitAsk = func() (string, error) { return unitSh(p1UnitSh) }

// unitSh: what a script prints on the unit, over its USB network.
func unitSh(script string) (string, error) { return unitShFor(script, p1UnitWait, 30*time.Second) }

// wait: for its network. limit: for the script.
func unitShFor(script string, wait, limit time.Duration) (string, error) {
	var last error
	for end := time.Now().Add(wait); ; time.Sleep(time.Second) {
		c, err := net.DialTimeout("tcp4", "192.168.3.1:22", 4*time.Second)
		if err == nil {
			return unitRun(c, script, limit)
		}
		if last = err; time.Now().After(end) {
			return "", last
		}
	}
}

// unitRun: the script over a fresh connection, which it closes.
func unitRun(c net.Conn, script string, limit time.Duration) (string, error) {
	c.SetDeadline(time.Now().Add(limit))
	conn, ch, rq, err := ssh.NewClientConn(c, c.RemoteAddr().String(), &ssh.ClientConfig{User: "root", // fpvOS's published login
		Auth: []ssh.AuthMethod{ssh.Password("root")}, HostKeyCallback: ssh.InsecureIgnoreHostKey()})
	if err != nil {
		c.Close()
		return "", err
	}
	cl := ssh.NewClient(conn, ch, rq)
	defer cl.Close()
	s, err := cl.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	s.Stdin = strings.NewReader(script)
	var out bytes.Buffer
	s.Stdout = &out
	err = s.Run("sh")
	return out.String(), err
}

var p1HwRe = regexp.MustCompile(`(?m)^hw=(V\d\.\d)`)

// p1Unit: the script's answer as a board: p1-gnd, vr04, vr04-pro, "?" for a ground unit
// nobody here knows, "" when the unit does not say. The factory's note counts before the
// device tree: that one is only what was installed, and may have been the wrong one.
func p1Unit(out string) string {
	if m := p1HwRe.FindStringSubmatch(out); m != nil {
		if b, ok := map[string]string{"V2.0": "vr04", "V2.1": "vr04-pro", "V2.3": "p1-gnd"}[m[1]]; ok {
			return b
		}
		return "?"
	}
	for _, l := range strings.Split(out, "\n") {
		if t, ok := strings.CutPrefix(l, "tree="); ok {
			for _, f := range strings.Fields(t) { // whole names: the goggles are not the Pro
				if b, ok := map[string]string{"betafpv,p1-goggle": "vr04", "betafpv,p1-goggle-pro": "vr04-pro", "betafpv,p1-nano-vrx": "p1-gnd"}[f]; ok {
					return b
				}
			}
		}
	}
	return ""
}

var errUnit = map[string]error{
	"vr04":     errors.New("Das ist eine VR04 HD ohne Pro. Oben das richtige Gerät auswählen."),
	"vr04-pro": errors.New("Das ist eine VR04 HD Pro. Oben das richtige Gerät auswählen."),
	"p1-gnd":   errors.New("Das ist ein P1 HD VRX, keine Brille. Oben das richtige Gerät auswählen."),
	"?":        errors.New("Dieses Gerät von BETAFPV kennt der Patcher nicht."),
}

// p1UnitCheck: may board's package go onto the unit that answered? sure: the unit said so itself.
func p1UnitCheck(unit, board string) (sure bool, err error) {
	if unit == "" || unit == board {
		return unit != "", nil
	}
	return false, errUnit[unit]
}

// /api/p1/unit {board}: asked between the installer's start and the writing. Changes nothing.
func apiP1Unit(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct{ Board string }
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if p1Usb(q.Board) != "p1-gnd" {
		return nil, errors.New("unbekanntes Gerät")
	}
	out, err := p1UnitAsk()
	if err != nil {
		p1Log("which unit: " + err.Error())
	}
	unit := p1Unit(out)
	p1Log("which unit: " + strings.Join(strings.Fields(out), " ") + " -> " + unit)
	sure, err := p1UnitCheck(unit, q.Board)
	if err != nil {
		return nil, betaHint(err, unit)
	}
	return map[string]bool{"sure": sure}, nil
}
