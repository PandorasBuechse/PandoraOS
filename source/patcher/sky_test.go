// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkyDetect(t *testing.T) {
	for name, c := range map[string]struct {
		ids                []string
		board, state, text string
		sure               bool
	}{
		"nothing":           {nil, "draco", "none", "", false},
		"stock":             {[]string{usbSDStock + `\1`}, "steadydigital", "stock", "", false},
		"stock, Draco":      {[]string{usbSDStock + `\1`}, "draco", "stock", "", false},
		"fpvOS":             {[]string{usbFpvos + `\FPVOS-STEADYDIGITAL`}, "steadydigital", "fpvos", "", true},
		"fpvOS, Draco":      {[]string{usbFpvos + `\FPVOS-DRACO`}, "draco", "fpvos", "", true},
		"the other one":     {[]string{usbFpvos + `\FPVOS-DRACO`}, "steadydigital", "stop", "anderes", false},
		"the other one 2":   {[]string{usbFpvos + `\FPVOS-STEADYDIGITAL`}, "draco", "stop", "anderes", false},
		"P1 on fpvOS":       {[]string{usbFpvos + `\FPVOS-P1-GND`}, "steadydigital", "stop", "anderes", false},
		"Ascent VRX":        {[]string{usbFpvos + `\FPVOS-AR9311`}, "draco", "stop", "anderes", false},
		"P1 stock":          {[]string{usbP1Stock + `\1`}, "draco", "stop", "anderes", false},
		"P1 loader":         {[]string{usbLoader + `\1`}, "steadydigital", "stop", "Lademodus", false},
		"OpenIPC":           {[]string{usbFpvos + `\OPENIPC-AR9311`}, "steadydigital", "stop", "anderes", false},
		"two":               {[]string{usbFpvos + `\FPVOS-DRACO`, usbSDStock + `\1`}, "draco", "stop", "mehrere", false},
		"bridge mode":       {[]string{usbBridge + `\X`}, "draco", "fpvos", "", false},
		"P1 chosen, ours":   {[]string{usbFpvos + `\FPVOS-DRACO`}, "p1-gnd", "stop", "kein P1", false},
		"P1 chosen, ours 2": {[]string{usbFpvos + `\FPVOS-STEADYDIGITAL`}, "p1-aio", "stop", "kein P1", false},
	} {
		var l []usbDev
		for _, i := range c.ids {
			l = append(l, usbDev{ID: i})
		}
		s := p1Detect(l, c.board)
		if s.State != c.state || s.Sure != c.sure || !strings.Contains(s.Text, c.text) || (s.Text == "") != (c.text == "") {
			t.Errorf("%s: %+v", name, s)
		}
	}
	for b := range skyBoards { // no way into BETAFPV's loader, and out of OpenIPC, for them
		if p1Boards[b] {
			t.Error(b)
		}
	}
}

func skyZip(t *testing.T, m map[string]any, part []byte) string {
	p := filepath.Join(t.TempDir(), "x")
	f, _ := os.Create(p)
	defer f.Close()
	z := zip.NewWriter(f)
	defer z.Close()
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(m)
	w, _ = z.Create("parts/0")
	w.Write(part)
	return p
}

func TestSkyManifest(t *testing.T) {
	super := bytes.Repeat([]byte("x"), 96)
	sum := map[string]any{"part": "parts/0", "size": 96, "sha256": sha256hex(super)}
	good := func(d string) map[string]any {
		return map[string]any{"format": "pandora-p1", "v": 2, "device": d, "label": "PandoraOS 1", "name": "PandoraOS-1" + p1End[d] + ".fwu",
			"base": map[string]any{"sha256": p1Bases[d].sha}, "out": map[string]any{"size": 1, "sha256": sha256hex(super)},
			"splice": map[string]any{"section": aioNames[2], "keep": 97, "super": sum, "tail": sum}}
	}
	other := map[string]string{"steadydigital": "draco", "draco": "steadydigital"}
	for d := range skyBoards {
		if _, err := p1ReadManifest(skyZip(t, good(d), super)); err != nil {
			t.Error(d, err)
		}
		for n, v := range map[string]any{"v": 1, "splice": nil, "device": other[d], "kernel": sum, "name": "x.fwu"} {
			m := good(d)
			m[n] = v
			if _, err := p1ReadManifest(skyZip(t, m, super)); err == nil {
				t.Error("not refused:", d, n)
			}
		}
		for f, want := range map[string]string{"PandoraOS-1" + p1End[d] + ".fwu": d, "PandoraOS-1-AscentVRX.fwu": "avrx"} {
			if builtKind(f) != want {
				t.Error(f, builtKind(f))
			}
		}
		if !assetRe[d].MatchString("PandoraOS-1.13.0-beta1" + p1End[d] + ".pandora-p1") {
			t.Error(d, "asset")
		}
	}
}

// PATCHER_SKY=<dir>: <board>.fwu (the base), <board>.pandora-p1, <board>-neu.fwu (what pack_sky.py built).
// With the test bench's stand-in for fpvOS's base; its checksum is set here and nowhere else.
func TestSkyBitForBit(t *testing.T) {
	dir := os.Getenv("PATCHER_SKY")
	if dir == "" {
		t.Skip("PATCHER_SKY not set")
	}
	for d := range skyBoards {
		base, err := os.ReadFile(filepath.Join(dir, d+".fwu"))
		if err != nil {
			t.Fatal(err)
		}
		was := *p1Bases[d]
		p1Bases[d].sha = sha256hex(base)
		defer func() { *p1Bases[d] = was }()
		m, err := p1ReadManifest(filepath.Join(dir, d+".pandora-p1"))
		if err != nil {
			t.Fatal(d, err)
		}
		got, err := p1Assemble(m, base, func(int64, int64) {})
		want, _ := os.ReadFile(filepath.Join(dir, d+"-neu.fwu"))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal(d, err, len(got), len(want))
		}
		b := bytes.Clone(base)
		b[len(b)-9] ^= 1
		if out, err := p1Assemble(m, b, func(int64, int64) {}); err == nil || out != nil {
			t.Error("not refused: base")
		}
		m.Splice.Keep++
		if out, err := p1Assemble(m, base, func(int64, int64) {}); err == nil || out != nil {
			t.Error("not refused: keep")
		}
	}
}
