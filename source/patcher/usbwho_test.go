// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"slices"
	"testing"
)

func TestUsbWho(t *testing.T) {
	d := func(ids ...string) (l []usbDev) {
		for _, id := range ids {
			l = append(l, usbDev{ID: id})
		}
		return
	}
	mtp := []usbDev{{ID: usbP1Stock + `&MI_00\7`, Compat: []string{`USB\Class_06`}}, {ID: usbP1Stock + `&MI_01\7`, Compat: []string{`USB\Class_02`}}}
	for name, c := range map[string]struct {
		devs []usbDev
		want []string
	}{
		"nothing":              {nil, []string{}},
		"flight controller":    {d(`USB\VID_0483&PID_5740\1`), []string{}},
		"goggles":              {d(`USB\VID_1D6E&PID_0101\1`), []string{"cx10"}},
		"goggles, interfaces":  {d(`USB\VID_1D6E&PID_0101\1`, `USB\VID_1D6E&PID_0101&MI_00\2`), []string{"cx10"}},
		"air unit, lower case": {d(`usb\vid_1d76&pid_0101\1`), []string{"air"}},
		"VRX and air unit":     {d(`USB\VID_1D75&PID_0101\1`, `USB\VID_1D76&PID_0101\1`), []string{"avrx", "air"}},
		"VRX Pro":              {d(`USB\VID_1D77&PID_A4A2\1`), []string{"pro"}},
		"VRX on fpvOS":         {d(usbFpvos + `\FPVOS-AR9311`), []string{"avrx"}},
		"goggles on PandoraOS": {d(usbFpvos + `\fpvos-ascent-f401`), []string{"cx10"}},
		"P1 on fpvOS":          {d(usbFpvos + `\fpvos-p1-gnd`), []string{"p1-gnd"}},
		"P1 stock":             {mtp, []string{"p1-gnd"}},
		"unknown fpvOS name":   {d(usbFpvos + `\FPVOS-NEW`), []string{}},
		"OpenIPC":              {d(usbFpvos + `\OPENIPC-AR9311`), []string{}},
		"loader, radio chip":   {d(usbLoader+`\1`, usbBridge+`\1`, usbSDStock+`\1`), []string{}},
	} {
		if got := usbWho(c.devs); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
