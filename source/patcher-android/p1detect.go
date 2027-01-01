// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
)

// What runs on the P1 at the PC, as far as USB says it. Reads only the list of
// devices, sends nothing to any.
//
//	none   no P1 there (yet)
//	stock  BETAFPV's firmware (1d6b:0101)
//	fpvos  fpvOS or PandoraOS: both keep fpvOS's USB name, "fpvos-p1-gnd" or "fpvos-p1-air"
//	other  the same USB id under another name: OpenIPC (its host name) or something
//	       unknown. Who it is has to be asked: apiP1Openipc without go.
//	loader P1 AIO only: BETAFPV's USB loader
//	stop   nothing to go on with; Text says why
type p1State struct {
	State string `json:"state"`
	Text  string `json:"text,omitempty"`
	Sure  bool   `json:"sure"`           // USB itself says that this is the unit chosen
	Twin  bool   `json:"twin,omitempty"` // BETAFPV's firmware on the P1 Air Unit or the P1 AIO: USB cannot tell these two apart
}

// fpvOS with its radio chip on USB ("bridge mode"): first its boot ROM, then the running chip.
const (
	usbBridgeRom = `USB\VID_4152&PID_8030`
	usbBridge    = `USB\VID_1D6B&PID_8030`
)

func p1Detect(devs []usbDev, board string) p1State {
	stop := func(err error) p1State { return p1State{State: "stop", Text: err.Error()} }
	var id, name string
	n := 0
	for _, d := range devs {
		for _, i := range []string{usbP1Stock, usbSDStock, usbLoader, usbFpvos, usbBridgeRom, usbBridge} {
			if v, ok := strings.CutPrefix(d.ID, i+`\`); ok {
				id, name, n = i, v, n+1
			}
		}
	}
	if skyBoards[board] {
		return skyDetect(n, id, name, board)
	}
	switch {
	case n == 0:
		return p1State{State: "none"}
	case board == "p1-aio" && n == 1 && id == usbLoader: // the way back works there (p1aio.go)
		return p1State{State: "loader"}
	case n > 1 || id == usbSDStock || id == usbLoader || id == usbP1Stock:
		if err := p1Check(devs, board); err != nil {
			return stop(err)
		}
		if n > 1 { // two that p1Check does not count
			return stop(errSeveral)
		}
		if p1Kind(devs) == "p1-air" { // the P1 AIO's interfaces are the same (p1Check)
			return p1State{State: "stock", Twin: true}
		}
		return p1State{State: "stock", Sure: p1Kind(devs) == p1Usb(board)}
	case id == usbBridgeRom || id == usbBridge:
		return p1State{State: "fpvos"} // the unit says itself which it is, once connected
	case airOpenIPC(devs):
		return stop(errAirOpenIPC)
	case !strings.HasPrefix(name, "FPVOS-"):
		return p1State{State: "other"}
	case name == "FPVOS-"+strings.ToUpper(p1Usb(board)):
		return p1State{State: "fpvos", Sure: true}
	case name == "FPVOS-P1-GND" || name == "FPVOS-P1-AIR" || name == "FPVOS-P1-AIO":
		return stop(errOtherP1)
	}
	return stop(errors.New("Das angesteckte Gerät ist kein P1."))
}

// OpenIPC on Caddx's air units (Ascent Lite, Lite+): a network adapter with the P1's USB id,
// told apart by the host name, which has the chip in it. A P1's says "openipc-ar9311".
const usbAirOpenIPC = usbFpvos + `\OPENIPC-HI3516`

var errAirOpenIPC = errors.New("Das angesteckte Gerät ist eine Air Unit von Caddx mit OpenIPC, kein P1. Es wurde nichts verändert.")

func airOpenIPC(devs []usbDev) bool {
	return slices.ContainsFunc(devs, func(d usbDev) bool { return strings.HasPrefix(strings.ToUpper(d.ID), usbAirOpenIPC) })
}

// /api/air/openipc: the browser's list does not show such a unit, so the page asks here.
// Reads only the list of USB devices; without one the answer is no.
func apiAirOpenIPC(w http.ResponseWriter, r *http.Request) (any, error) {
	devs, err := p1USB()
	return map[string]any{"openipc": err == nil && airOpenIPC(devs)}, nil
}

// p1There: which P1 it is, as far as USB says it.
func p1There(devs []usbDev) string {
	for _, d := range devs {
		if n, ok := strings.CutPrefix(d.ID, usbFpvos+`\FPVOS-`); ok {
			return strings.ToLower(n)
		}
	}
	return p1Kind(devs)
}

// /api/p1/detect {board}
func apiP1Detect(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board string `json:"board"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !p1Boards[q.Board] && !skyBoards[q.Board] {
		return nil, errors.New("unbekanntes Gerät")
	}
	devs, err := p1USB()
	if err != nil {
		p1Log("USB devices: " + err.Error())
		return nil, errors.New("Windows verrät dem Patcher nicht, welche USB-Geräte angesteckt sind. Den PC neu starten und nochmal versuchen. Es wurde nichts verändert.")
	}
	st := p1Detect(devs, q.Board)
	if st.Text == errOtherP1.Error() {
		st.Text = betaHint(errOtherP1, p1There(devs)).Error()
	}
	return st, nil
}
