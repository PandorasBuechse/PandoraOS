// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http"
	"slices"
	"strings"
)

// The devices of ours at the PC's USB, as far as their ids and names say it for sure. The page uses it to
// point at the right place when another device is plugged in than the one chosen (web/app.js, SEEN).
// Left out on purpose: the radio chip's own ids and the loaders, which any of several devices may be,
// and the original firmware of the SteadyDigital and the Draco VRX, which look the same.
var usbCaddx = map[string]string{
	`USB\VID_1D76&PID_0101`: "air", // Ascent Lite, Lite+, Nexus
	`USB\VID_1D6E&PID_0101`: "cx10",
	`USB\VID_1D75&PID_0101`: "avrx",
	`USB\VID_1D77&PID_A4A2`: "pro",
}

// fpvOS's and PandoraOS's USB names.
var usbNamed = map[string]string{
	"AR9311": "avrx", "P1-GND": "p1-gnd", "P1-AIR": "p1-air", "P1-AIO": "p1-aio",
	"STEADYDIGITAL": "steadydigital", "DRACO": "draco", "ASCENT-F401": "cx10",
}

func usbWho(devs []usbDev) []string {
	out := []string{}
	add := func(id string) {
		if id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	for _, d := range devs {
		id := strings.ToUpper(d.ID)
		if n, ok := strings.CutPrefix(id, usbFpvos+`\FPVOS-`); ok {
			add(usbNamed[n])
			continue
		}
		if p := strings.SplitN(id, `\`, 3); len(p) == 3 { // without the interfaces (&MI_), which name the same device again
			add(usbCaddx[p[0]+`\`+p[1]])
		}
	}
	add(p1Kind(devs)) // BETAFPV's firmware
	return out
}

// /api/usb/who: reads only the list of USB devices, sends nothing to any.
func apiUsbWho(w http.ResponseWriter, r *http.Request) (any, error) {
	devs, err := p1USB()
	if err != nil {
		devs = nil
	}
	return map[string]any{"devices": usbWho(devs)}, nil
}
