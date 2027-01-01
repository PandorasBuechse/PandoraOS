// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"strconv"
	"strings"
)

// usbDev: a present USB device or function: its instance id (upper case) and compatible ids.
type usbDev struct {
	ID     string
	Compat []string
}

const (
	usbP1Stock = `USB\VID_1D6B&PID_0101`
	usbSDStock = `USB\VID_1D6B&PID_0210`
	usbLoader  = `USB\VID_1D6B&PID_0100`
	usbFpvos   = `USB\VID_1D6B&PID_0104`
)

var (
	errSeveral = errors.New("Es stecken mehrere Geräte am PC. Nur das eine P1 angesteckt lassen und nochmal versuchen.")
	errOtherP1 = errors.New("Das angesteckte P1 ist das andere Gerät (VRX, Air Unit und P1 AIO sind verschiedene Geräte). Oben das richtige auswählen.")
)

// p1Kind: the companion's own rule (engine.rs, stock_p1): MTP = ground unit,
// only network and serial = air unit, "" = the interfaces do not say.
func p1Kind(devs []usbDev) string {
	var classes []int64
	for _, d := range devs {
		if !strings.HasPrefix(d.ID, usbP1Stock+"&MI_") {
			continue
		}
		c := int64(0)
		for _, s := range d.Compat {
			if _, r, ok := strings.Cut(strings.ToUpper(s), "CLASS_"); ok && len(r) >= 2 {
				c, _ = strconv.ParseInt(r[:2], 16, 32)
				break
			}
		}
		classes = append(classes, c)
	}
	serial, known := false, len(classes) >= 2
	for _, c := range classes {
		switch c {
		case 0x06:
			return "p1-gnd"
		case 0x02:
			serial = true
		case 0x0a, 0xe0, 0xef:
		default:
			known = false
		}
	}
	if serial && known {
		return "p1-air"
	}
	return ""
}

// p1Check: may the helper be started for board? It takes the board as given.
func p1Check(devs []usbDev, board string) error {
	n := map[string]int{}
	for _, d := range devs {
		for _, id := range []string{usbP1Stock, usbSDStock, usbLoader, usbFpvos} {
			if strings.HasPrefix(d.ID, id+`\`) {
				n[id]++
			}
		}
	}
	switch {
	case n[usbP1Stock]+n[usbSDStock]+n[usbLoader]+n[usbFpvos] > 1:
		return errSeveral
	case n[usbSDStock] > 0:
		return errors.New("Das angesteckte Gerät ist ein SteadyDigital, kein P1.")
	case n[usbLoader] > 0:
		return errors.New("Das Gerät ist schon im Lademodus, da ist nicht zu erkennen, welches es ist. Gerät stromlos machen, wieder anstecken, ganz starten lassen und nochmal versuchen.")
	case n[usbP1Stock] == 0:
		return p1Error("did not appear")
	}
	if k := p1Kind(devs); k != "" && k != p1Usb(board) && !(k == "p1-air" && board == "p1-aio") { // an AIO's interfaces are the air unit's
		return errOtherP1
	}
	return nil
}
