// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"io/fs"
	"os/exec"
	"strings"
	"testing"
)

func TestP1Detect(t *testing.T) {
	d := func(ids ...string) (l []usbDev) {
		for _, i := range ids {
			l = append(l, usbDev{ID: i})
		}
		return
	}
	stock := usbP1Stock + `\0123`
	mi := func(class string) usbDev {
		return usbDev{ID: usbP1Stock + `&MI_00\6&1`, Compat: []string{`USB\Class_` + class}}
	}
	gnd := append(d(stock), mi("06"), mi("E0"), mi("02"))
	air := append(d(stock), mi("E0"), mi("02"))
	for name, c := range map[string]struct {
		devs  []usbDev
		board string
		state string
		sure  bool
		text  string
	}{
		"nothing":            {d(`USB\VID_0403&PID_6001\A1`), "p1-gnd", "none", false, ""},
		"stock VRX":          {gnd, "p1-gnd", "stock", true, ""},
		"stock air":          {air, "p1-air", "stock", false, ""}, // could be a P1 AIO
		"stock AIO":          {air, "p1-aio", "stock", false, ""},
		"stock, no telling":  {d(stock), "p1-gnd", "stock", false, ""},
		"stock, other unit":  {air, "p1-gnd", "stop", false, "andere Gerät"},
		"fpvOS VRX":          {d(usbFpvos+`\FPVOS-P1-GND`, usbFpvos+`&MI_00\6&2`), "p1-gnd", "fpvos", true, ""},
		"fpvOS air":          {d(usbFpvos + `\FPVOS-P1-AIR`), "p1-air", "fpvos", true, ""},
		"fpvOS, other unit":  {d(usbFpvos + `\FPVOS-P1-AIR`), "p1-gnd", "stop", false, "andere Gerät"},
		"fpvOS, Ascent VRX":  {d(usbFpvos + `\FPVOS-AR9311`), "p1-gnd", "stop", false, "kein P1"},
		"fpvOS, bridge mode": {d(usbBridge + `\X`), "p1-air", "fpvos", false, ""},
		"OpenIPC":            {d(usbFpvos + `\OPENIPC-P1-GND`), "p1-gnd", "other", false, ""},
		"OpenIPC, P1":        {d(usbFpvos + `\OPENIPC-AR9311`), "p1-aio", "other", false, ""},
		"OpenIPC, Lite+":     {d(usbAirOpenIPC + `CV6XX`), "p1-air", "stop", false, "Air Unit von Caddx"},
		"OpenIPC, Lite+/AIO": {d(usbAirOpenIPC + `CV6XX`), "p1-aio", "stop", false, "Air Unit von Caddx"},
		"no serial number":   {d(usbFpvos + `\6&1A2B&0&3`), "p1-air", "other", false, ""},
		"two on fpvOS":       {d(usbFpvos+`\FPVOS-P1-GND`, usbFpvos+`\FPVOS-P1-AIR`), "p1-gnd", "stop", false, "mehrere"},
		"stock and bridge":   {append(air, d(usbBridge+`\X`)...), "p1-air", "stop", false, "mehrere"},
		"loader":             {d(usbLoader + `\1`), "p1-gnd", "stop", false, "Lademodus"},
		"SteadyDigital":      {d(usbSDStock + `\1`), "p1-gnd", "stop", false, "SteadyDigital"},
	} {
		s := p1Detect(c.devs, c.board)
		if s.Twin != (c.state == "stock" && p1Kind(c.devs) == "p1-air") {
			t.Errorf("%s: twin %v", name, s.Twin)
		}
		if s.State != c.state || s.Sure != c.sure || !strings.Contains(s.Text, c.text) || (s.Text == "") != (c.text == "") {
			t.Errorf("%s: %+v", name, s)
		}
	}
}

// OpenIPC on a Caddx air unit has the P1's USB id: known by its name, taken for no P1.
func TestAirOpenIPC(t *testing.T) {
	was := p1USB
	defer func() { p1USB = was }()
	for id, want := range map[string]bool{usbAirOpenIPC + `CV6XX`: true, usbFpvos + `\openipc-hi3516cv610`: true, usbFpvos + `\OPENIPC-AR9311`: false,
		usbFpvos + `\FPVOS-P1-AIR`: false, `USB\VID_1D76&PID_0101\CX24`: false} {
		p1USB = func() ([]usbDev, error) { return []usbDev{{ID: id}}, nil }
		if r, err := apiAirOpenIPC(nil, nil); err != nil || r.(map[string]any)["openipc"] != want {
			t.Error(id, r, err)
		}
		if r, _ := apiUsbWho(nil, nil); want && len(r.(map[string]any)["devices"].([]string)) != 0 {
			t.Error("a P1?", id)
		}
		if err := openipcUSB([]usbDev{{ID: id}}); (err == errAirOpenIPC) != want {
			t.Error(id, err)
		}
	}
	p1USB = func() ([]usbDev, error) { return nil, errors.New("x") }
	if r, err := apiAirOpenIPC(nil, nil); err != nil || r.(map[string]any)["openipc"] != false {
		t.Error(r, err)
	}
}

// The packages hold BETAFPV's and Artosyn's parts: none in git, none in the program.
func TestP1FirmwareStaysOut(t *testing.T) {
	if out, err := exec.Command("git", "ls-files", "*.fwu", "*.pandora-p1").Output(); err == nil && len(out) > 0 {
		t.Error("in git:", string(out))
	}
	fs.WalkDir(webFS, ".", func(p string, _ fs.DirEntry, _ error) error {
		if strings.HasSuffix(p, ".fwu") {
			t.Error("in the program:", p)
		}
		return nil
	})
}
