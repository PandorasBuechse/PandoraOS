// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestP1Unit(t *testing.T) {
	tree := func(s string) string { return "tree=" + s + " artosyn,proxima-9311 \n" }
	for name, c := range map[string]struct{ out, unit, vr04, p1gnd, pro string }{
		// board -> "" not sure, "ok" sure, else part of the refusal
		"HD, from memory":          {tree("betafpv,p1-gnd") + "hw=V2.0\n", "vr04", "ok", "HD ohne Pro", "HD ohne Pro"},
		"Pro, from memory":         {tree("betafpv,p1-gnd") + "hw=V2.1\n", "vr04-pro", "HD Pro", "HD Pro", "ok"},
		"VRX, from memory":         {tree("betafpv,p1-gnd") + "hw=V2.3\n", "p1-gnd", "P1 HD VRX, keine", "ok", "P1 HD VRX, keine"},
		"monitor":                  {tree("betafpv,p1-gnd") + "hw=V2.2\n", "?", "kennt der Patcher nicht", "kennt der Patcher nicht", "kennt der Patcher nicht"},
		"no note, from memory":     {tree("betafpv,p1-gnd") + "hw=\n", "", "", "", ""},
		"HD installed, no note":    {tree("betafpv,p1-goggle") + "hw=\n", "vr04", "ok", "HD ohne Pro", "HD ohne Pro"},
		"Pro installed, no note":   {tree("betafpv,p1-goggle-pro") + "hw=\n", "vr04-pro", "HD Pro", "HD Pro", "ok"},
		"Pro with the VRX package": {tree("betafpv,p1-nano-vrx") + "hw=V2.1\n", "vr04-pro", "HD Pro", "HD Pro", "ok"},
		"no answer":                {"", "", "", "", ""},
		"nonsense":                 {"hw=2.0\nx", "", "", "", ""},
	} {
		u := p1Unit(c.out)
		if u != c.unit {
			t.Errorf("%s: %q", name, u)
		}
		for board, want := range map[string]string{"vr04": c.vr04, "p1-gnd": c.p1gnd, "vr04-pro": c.pro} {
			sure, err := p1UnitCheck(u, board)
			if want == "" && (sure || err != nil) || want == "ok" && (!sure || err != nil) || want != "" && want != "ok" && (err == nil || !strings.Contains(err.Error(), want)) {
				t.Errorf("%s on %s: %v %v", name, board, sure, err)
			}
		}
	}
}

func TestP1UnitAPI(t *testing.T) {
	old := p1UnitAsk
	defer func(on bool) { p1UnitAsk = old; beta.Store(on) }(beta.Load())
	beta.Store(true)
	call := func(board string) (any, error) {
		return apiP1Unit(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"board":"`+board+`"}`)))
	}
	p1UnitAsk = func() (string, error) { return "", errors.New("no network") }
	if r, err := call("vr04"); err != nil || r.(map[string]bool)["sure"] {
		t.Error("no network must mean not sure", r, err)
	}
	p1UnitAsk = func() (string, error) { return "tree=betafpv,p1-gnd\nhw=V2.1\n", nil }
	if _, err := call("vr04"); err != errUnit["vr04-pro"] {
		t.Error(err)
	}
	if r, err := call("vr04-pro"); err != nil || !r.(map[string]bool)["sure"] {
		t.Error(r, err)
	}
	if _, err := call("p1-air"); err == nil {
		t.Error("an air unit is not asked")
	}
}

func TestVR04OnUSB(t *testing.T) {
	stock := usbDev{ID: usbP1Stock + `\0123`}
	mtp := usbDev{ID: usbP1Stock + `&MI_00\6&1`, Compat: []string{`USB\Class_06`}}
	ser := usbDev{ID: usbP1Stock + `&MI_01\6&1`, Compat: []string{`USB\Class_02`}}
	net := usbDev{ID: usbP1Stock + `&MI_00\6&1`, Compat: []string{`USB\Class_E0`}}
	if s := p1Detect([]usbDev{stock, mtp, ser}, "vr04"); s.State != "stock" || !s.Sure {
		t.Error(s)
	}
	if s := p1Detect([]usbDev{stock, net, ser}, "vr04"); s.State != "stop" {
		t.Error("an air unit taken for goggles", s)
	}
	if s := p1Detect([]usbDev{{ID: usbFpvos + `\FPVOS-P1-GND`}}, "vr04"); s.State != "fpvos" {
		t.Error(s)
	}
	if s := p1Detect([]usbDev{{ID: usbFpvos + `\FPVOS-P1-AIR`}}, "vr04"); s.State != "stop" {
		t.Error(s)
	}
	if p1Usb("vr04") != "p1-gnd" || p1Usb("vr04-pro") != "p1-gnd" || p1Usb("p1-air") != "p1-air" || p1Usb("p1-aio") != "p1-aio" {
		t.Error("p1Usb")
	}
	if builtKind("PandoraOS-1-VR04-HD.fwu") != "vr04" || builtKind("PandoraOS-1-VR04-HD-Pro.fwu") != "vr04-pro" {
		t.Error("tidy")
	}
}

// The script itself, in a made-up unit: nothing but a note that is there and readable counts.
func TestP1UnitScript(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip()
	}
	if b, err := exec.Command("sh", "-n", "tools/p1-unit.sh").CombinedOutput(); err != nil {
		t.Error(string(b))
	}
	if strings.Contains(p1UnitSh, "\r") {
		t.Error("CRLF")
	}
}

// PATCHER_VR04=<folder>: our package and fpvOS's give the tested file, bit for bit.
func TestVR04Build(t *testing.T) {
	d := os.Getenv("PATCHER_VR04")
	if d == "" {
		t.Skip("no PATCHER_VR04")
	}
	l, _ := filepath.Glob(filepath.Join(d, "aus", "PandoraOS-*-VR04-HD.pandora-p1"))
	if len(l) == 0 {
		t.Fatal("no package")
	}
	m, err := p1ReadManifest(l[0])
	if err != nil || m.Device != "vr04" {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join(d, "base", p1Bases["vr04"].name))
	if err != nil {
		t.Fatal(err)
	}
	out, err := p1Assemble(m, base, func(int64, int64) {})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(strings.TrimSuffix(l[0], ".pandora-p1") + ".fwu")
	if !bytes.Equal(out, want) {
		t.Error("not the tested file")
	}
	pro, _ := os.ReadFile(filepath.Join(d, "base", "fpvos-vr04-hd-pro-2026.11.beta1.fwu"))
	if _, err := p1Assemble(m, pro, func(int64, int64) {}); err == nil {
		t.Error("the Pro's base taken")
	}
}

func TestVR04ProBuild(t *testing.T) {
	d := os.Getenv("PATCHER_VR04")
	if d == "" {
		t.Skip("no PATCHER_VR04")
	}
	l, _ := filepath.Glob(filepath.Join(d, "aus", "PandoraOS-*-VR04-HD-Pro.pandora-p1"))
	if len(l) == 0 {
		t.Fatal("no package")
	}
	m, err := p1ReadManifest(l[0])
	if err != nil || m.Device != "vr04-pro" {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join(d, "base12", p1Bases["vr04-pro"].name))
	if err != nil {
		t.Fatal(err)
	}
	for end, f := range map[string]func() ([]byte, error){
		".fwu":         func() ([]byte, error) { return p1Assemble(m, base, func(int64, int64) {}) },
		"-Bruecke.fwu": func() ([]byte, error) { return p1Bridge(m, base) },
	} {
		out, err := f()
		if err != nil {
			t.Fatal(end, err)
		}
		if want, _ := os.ReadFile(strings.TrimSuffix(l[0], ".pandora-p1") + end); !bytes.Equal(out, want) {
			t.Error("not the tested file", end)
		}
	}
	hd, _ := os.ReadFile(filepath.Join(d, "base", p1Bases["vr04"].name))
	if _, err := p1Assemble(m, hd, func(int64, int64) {}); err == nil {
		t.Error("the HD's base taken")
	}
	m.Splice.Cut[1]-- // a piece too much
	if _, err := p1Assemble(m, base, func(int64, int64) {}); err == nil {
		t.Error("a wrong cut taken")
	}
	m.Bridge.SHA = strings.Repeat("0", 64)
	if _, err := p1Bridge(m, base); err == nil {
		t.Error("a wrong bridge taken")
	}
}
