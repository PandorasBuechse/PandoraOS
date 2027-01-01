// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The board's model on the hardware test bench (geraete/p1-aio/modell.py; needs root,
// qemu and its hersteller/ folder): PATCHER_AIO_MODELL=.../modell.py PATCHER_AIO_FWU=<a finished .fwu>
func aioBench(t *testing.T) (*aioModel, *aioPack) {
	py, fwu := os.Getenv("PATCHER_AIO_MODELL"), os.Getenv("PATCHER_AIO_FWU")
	if py == "" || fwu == "" {
		t.Skip("no model")
	}
	c := exec.Command("python3", "-W", "ignore", py, "dienst", "0", filepath.Join(t.TempDir(), "brett"))
	c.Stderr = os.Stderr
	o, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	l, _ := bufio.NewReader(o).ReadString('\n')
	m := &aioModel{addr: "127.0.0.1:" + strings.TrimPrefix(strings.TrimSpace(l), "bereit ")}
	oldStock, oldPrints, oldUSB, oldPause, oldErase := aioStock, aioPrints, p1USB, aioPause, aioErase
	t.Cleanup(func() {
		aioStock, aioPrints, p1USB, aioPause, aioErase = oldStock, oldPrints, oldUSB, oldPause, oldErase
		c.Process.Signal(syscall.SIGTERM) // it unmounts its flash
		c.Wait()
	})
	aioPause, aioErase = 0, 0
	p1USB = m.usb
	aioStandIns(filepath.Join(filepath.Dir(py), "../../bau/p1-aio/stock-2.1.2.md5"))
	t.Setenv("PATCHER_AIO_BACKUP", t.TempDir())
	p, err := aioRead(fwu)
	if err != nil {
		t.Fatal(err)
	}
	return m, p
}

func (m *aioModel) must(t *testing.T, q map[string]any) aioAnswer {
	t.Helper()
	a, err := m.ask(q)
	if err != nil {
		t.Fatal(q, err)
	}
	return a
}

func (m *aioModel) flash(t *testing.T) []byte {
	a := m.must(t, map[string]any{"tu": "flash", "ab": 0, "n": aioFlash})
	b, _ := base64.StdEncoding.DecodeString(a.B64)
	return b
}

func (m *aioModel) power(t *testing.T) string {
	m.must(t, map[string]any{"tu": "strom", "an": false})
	return m.must(t, map[string]any{"tu": "strom", "an": true}).Zustand
}

func (m *aioModel) form(t *testing.T, f string) string {
	return m.must(t, map[string]any{"tu": "form", "form": f}).Zustand
}

func (m *aioModel) set(t *testing.T, w map[string]any) {
	m.must(t, map[string]any{"tu": "setze", "werte": w})
}

// untouched: everything but our bank and our record is as it was.
func untouched(t *testing.T, a, b []byte, bank int) {
	t.Helper()
	a, b = bytes.Clone(a), bytes.Clone(b)
	for _, n := range []string{"kernel", "dtb", "userapp"} {
		n += map[int]string{0: "1", 1: "0"}[bank]
		clear(aioAt(a, n))
		clear(aioAt(b, n))
	}
	at := map[int]int{0: aioTail, 1: aioHead}[bank]
	clear(a[at : at+0x5000])
	clear(b[at : at+0x5000])
	if !bytes.Equal(a, b) {
		t.Fatal("something else was written")
	}
}

func TestAioWay(t *testing.T) {
	m, p := aioBench(t)
	for _, f := range []string{"werk", "updater", "zweites", "bank1", "bank1-werk", "openipc1-zurueck"} {
		if s := m.form(t, f); s != "stock" {
			t.Fatal(f, s)
		}
		before := m.flash(t)
		_, bank, _ := aioChosen(before)
		steps := map[string]bool{}
		file, err := aioInstall(m, p, "modell", func(s string, _, _ int64) { steps[s] = true })
		if err != nil {
			t.Fatal(f, err)
		}
		if b, _ := os.ReadFile(file); !bytes.Equal(b, before) {
			t.Fatal(f, "backup")
		}
		if a := m.must(t, map[string]any{"tu": "usb"}); a.Zustand != "pandora" {
			t.Fatal(f, a)
		}
		if s := m.power(t); s != "stock" { // nothing selects it yet
			t.Fatal(f, s)
		}
		if _, err := aioSelect(m, p, "modell", quiet); err != nil {
			t.Fatal(f, err)
		}
		if s := m.power(t); s != "pandora" {
			t.Fatal(f, s)
		}
		untouched(t, before, m.flash(t), bank)
		if len(steps) < 10 {
			t.Error("steps", steps)
		}
		// three crashes, then BETAFPV's loader, and back from there
		m.set(t, map[string]any{"kernel_kaputt": true})
		if s := m.power(t); s != "lader" {
			t.Fatal(f, s)
		}
		l, err := aioOpen(m, quiet, time.Second)
		if err != nil {
			t.Fatal(f, err)
		}
		if had, err := l.backToStock(quiet); err != nil || !had {
			t.Fatal(f, had, err)
		}
		if had, err := l.backToStock(quiet); err != nil || had { // again: nothing to do
			t.Fatal(f, had, err)
		}
		m.set(t, map[string]any{"kernel_kaputt": false})
		if s := m.power(t); s != "stock" {
			t.Fatal(f, s)
		}
		untouched(t, before, m.flash(t), bank)
	}
}

func TestAioRefuses(t *testing.T) {
	m, p := aioBench(t)
	// a tester's board as last reported: OpenIPC selected on bank 1, BETAFPV only on bank 0
	if s := m.form(t, "openipc1"); s != "fremd" {
		t.Fatal(s)
	}
	if err := aioOnly("stock"); err == nil {
		t.Fatal("OpenIPC taken for BETAFPV")
	}
	state := string(aioMtd) + "root=/dev/mtdblock17 part_info=5463\n\"2.1.2.rel\""
	if _, err := aioJudge(m.flash(t), state); err == nil || !strings.Contains(err.Error(), "OpenIPC") {
		t.Fatal(err)
	}
	m.form(t, "werk")
	before := m.flash(t)
	if _, err := aioInstall(m, p, "falsch", quiet); !errors.Is(err, errAioPassword) {
		t.Fatal(err)
	}
	for _, n := range []string{"spl0", "spl1", "uboot0", "kernel0", "dtb0", "userapp0"} {
		b := bytes.Clone(before)
		aioAt(b, n)[9000] ^= 1
		if _, err := aioJudge(b, string(aioMtd)+"root=/dev/mtdblock16 part_info=2735\n\"2.1.2.rel\""); err == nil {
			t.Fatal(n)
		}
	}
	for _, s := range []string{"root=/dev/mtdblock17 part_info=2735", "root=/dev/mtdblock16 part_info=5463", "root=/dev/mtdblock16 "} {
		if _, err := aioJudge(before, string(aioMtd)+s+" "); err == nil {
			t.Fatal(s)
		}
	}
	if !bytes.Equal(before, m.flash(t)) {
		t.Fatal("written")
	}
}

func TestAioBroken(t *testing.T) {
	m, p := aioBench(t)
	// PandoraOS crashes in the test run: it is never selected
	m.form(t, "werk")
	before := m.flash(t)
	m.set(t, map[string]any{"kernel_kaputt": true})
	if _, err := aioInstall(m, p, "modell", quiet); err == nil || !strings.Contains(err.Error(), "abgestürzt") {
		t.Fatal(err)
	}
	if s := m.power(t); s != "stock" {
		t.Fatal(s)
	}
	untouched(t, before, m.flash(t), 0)
	// the power fails while the bank is written, then while it is selected
	m.set(t, map[string]any{"kernel_kaputt": false})
	m.must(t, map[string]any{"tu": "schnitt", "nach": 9000})
	if _, err := aioInstall(m, p, "modell", quiet); err == nil {
		t.Fatal("no error after a power cut")
	}
	if s := m.power(t); s != "stock" {
		t.Fatal(s)
	}
	if _, err := aioInstall(m, p, "modell", quiet); err != nil {
		t.Fatal(err)
	}
	m.power(t)
	m.must(t, map[string]any{"tu": "schnitt", "nach": 40})
	if _, err := aioSelect(m, p, "modell", quiet); err == nil {
		t.Fatal("no error after a power cut")
	}
	if s := m.power(t); s != "stock" {
		t.Fatal(s)
	}
	if _, err := aioSelect(m, p, "modell", quiet); err != nil {
		t.Fatal(err)
	}
	if s := m.power(t); s != "pandora" {
		t.Fatal(s)
	}
	// commands lost on the way to the loader: the erase must never hit BETAFPV's record
	installed := m.flash(t)
	m.set(t, map[string]any{"kernel_kaputt": true})
	for _, c := range []struct {
		cmd string
		nth int
	}{{"set o 1ff0000", 1}, {"set o 1ff0000", 2}, {"set o 90000", 1}, {"set l 10000", 3}, {"set k sf read", 1}, {"set k sf read", 2}, {"run k", 1}, {"run k", 2}, {"sf probe", 1}} {
		m.power(t)
		m.set(t, map[string]any{"verliere": []any{c.cmd, c.nth}})
		l, err := aioOpen(m, quiet, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		_, err = l.backToStock(quiet)
		now := m.flash(t)
		if !bytes.Equal(now[:aioTail], installed[:aioTail]) {
			t.Fatal(c, "BETAFPV's side was erased")
		}
		if err == nil && !bytes.Equal(now[aioTail:], bytes.Repeat([]byte{0xff}, 0x5000)) {
			t.Fatal(c, "says it is done, and it is not")
		}
		if err == nil { // the lost command did not matter
			t.Log(c, "harmless")
			m.set(t, map[string]any{"kernel_kaputt": false, "verliere": nil})
			if s := m.power(t); s != "stock" {
				t.Fatal(c, s)
			}
			if _, err := aioSelect(m, p, "modell", quiet); err != nil {
				t.Fatal(err)
			}
			m.set(t, map[string]any{"kernel_kaputt": true})
		}
	}
}

func TestAioOpenIPCRecordKept(t *testing.T) { // two whole records that are not ours: nothing is erased
	b := bytes.Repeat([]byte{0xff}, 0x5000)
	if _, err := aioOurs([2][]byte{b, b}, [2]bool{true, true}); err == nil {
		t.Fatal()
	}
}

func TestAioDetect(t *testing.T) {
	stock := []usbDev{{ID: usbP1Stock + `\1`}, {ID: usbP1Stock + `&MI_00\1`, Compat: []string{`USB\CLASS_E0`}}, {ID: usbP1Stock + `&MI_02\1`, Compat: []string{`USB\CLASS_02`}}}
	for _, c := range []struct {
		devs []usbDev
		want string
	}{{nil, "none"}, {stock, "stock"}, {[]usbDev{{ID: usbLoader + `\1`}}, "loader"}, {[]usbDev{{ID: usbFpvos + `\FPVOS-P1-AIO`}}, "fpvos"},
		{[]usbDev{{ID: usbFpvos + `\FPVOS-P1-AIR`}}, "stop"}, {[]usbDev{{ID: usbFpvos + `\OPENIPC`}}, "other"}, {append(stock, usbDev{ID: usbLoader + `\1`}), "stop"}} {
		if s := p1Detect(c.devs, "p1-aio"); s.State != c.want {
			t.Error(c, s)
		}
	}
	if s := p1Detect([]usbDev{{ID: usbFpvos + `\FPVOS-P1-AIO`}}, "p1-air"); s.State != "stop" {
		t.Error(s)
	}
}

func TestAioDriverPiece(t *testing.T) {
	z, err := os.ReadFile(os.Getenv("PATCHER_P1_HELPER_ZIP"))
	if err != nil {
		t.Skip("no helper")
	}
	os.MkdirAll(cacheDir(), 0o755)
	exe, err := p1Unpack(z)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := aioDriverFrom(exe); err != nil || string(b[:2]) != "MZ" {
		t.Fatal(err)
	}
}

// Our part and fpvOS's public package give the very .fwu that was tested.
func TestAioAssemble(t *testing.T) {
	part, base := os.Getenv("PATCHER_AIO_PART"), os.Getenv("PATCHER_AIO_BASE")
	if part == "" || base == "" {
		t.Skip("no package")
	}
	m, err := p1ReadManifest(part)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(base)
	if _, err := p1Assemble(m, b, func(_, _ int64) {}); err != nil {
		t.Fatal(err)
	}
	m.parts[m.Splice.Tail.Part][5] ^= 1
	if _, err := p1Assemble(m, b, func(_, _ int64) {}); err == nil {
		t.Fatal("a changed part went through")
	}
}

var _ io.Writer = (*aioSink)(nil)
