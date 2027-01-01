// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"strings"
	"testing"
)

func TestP1Check(t *testing.T) {
	stock := usbDev{ID: usbP1Stock + `\123`}
	f := func(mi, class string) usbDev {
		return usbDev{ID: usbP1Stock + `&MI_` + mi + `\6&1`, Compat: []string{`USB\Class_` + class + `&SubClass_02&Prot_01`}}
	}
	air := []usbDev{stock, f("00", "E0"), f("02", "02")}
	gnd := append([]usbDev{f("04", "06")}, air...)
	unk := []usbDev{stock}
	ftdi := usbDev{ID: `USB\VID_0403&PID_6001\A1`}
	for i, c := range []struct {
		d     []usbDev
		board string
		ok    bool
	}{
		{air, "p1-air", true}, {air, "p1-gnd", false}, {gnd, "p1-gnd", true}, {gnd, "p1-air", false},
		{unk, "p1-air", true}, {unk, "p1-gnd", true}, {append([]usbDev{ftdi}, air...), "p1-air", true},
		{nil, "p1-air", false}, {[]usbDev{{ID: usbLoader + `\1`}}, "p1-air", false},
		{append([]usbDev{{ID: usbLoader + `\1`}}, air...), "p1-air", false},
		{append([]usbDev{{ID: usbSDStock + `\1`}}, air...), "p1-air", false},
		{[]usbDev{{ID: usbSDStock + `\1`}}, "p1-gnd", false},
		{append([]usbDev{{ID: usbFpvos + `\1`}}, air...), "p1-air", false},
	} {
		if err := p1Check(c.d, c.board); (err == nil) != c.ok {
			t.Errorf("%d: %v", i, err)
		}
	}
}
func TestP1Up(t *testing.T) {
	old, lim := p1USB, p1UpLimit
	defer func() { p1USB, p1UpLimit = old, lim }()
	p1UpLimit = 0
	p1USB = func() ([]usbDev, error) { return nil, nil }
	if p1Up() == nil {
		t.Error("nothing on USB counted as ready")
	}
	p1USB = func() ([]usbDev, error) { return []usbDev{{ID: usbFpvos + `\FPVOS-P1-GND`}}, nil }
	if err := p1Up(); err != nil {
		t.Error(err)
	}
}

// The driver may still turn up after "W"; without it the job ends with the driver message.
func TestP1DriverGrace(t *testing.T) {
	p, _, set := p1Fake(t, `printf 'W\tno driver\n' >> "$3"; sleep 0.4; printf 'S\tBootloader is WinUSB-bound\n' >> "$3"; sleep 1; printf 'D\t0\n' >> "$3"; exit 0`)
	if err := p1Run(p, "p1-air", set); err != nil {
		t.Error("driver bound late:", err)
	}
}

func TestP1Messages(t *testing.T) {
	for script, want := range map[string]string{
		`printf 'S\tRebooting into the bootloader via COM5\nF\tThe bootloader (1d6b:0100) did not appear. Power-cycle the unit and retry.\n' >> "$3"; exit 1`: "nicht im Lademodus aufgetaucht",
		`printf 'F\tCould not reboot: Could not open COM5 (error 5). Close any other program using it.\n' >> "$3"; exit 1`:                                    "anderen Programm",
	} {
		p, _, set := p1Fake(t, script)
		if err := p1Run(p, "p1-air", set); err == nil || !strings.Contains(err.Error(), want) {
			t.Error(want, "<-", err)
		}
	}
}
