// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func p1Fake(t *testing.T, script string) (string, *Job, func(func(*Job))) {
	t.Helper()
	ownCache(t)
	os.MkdirAll(cacheDir(), 0o755)
	p := filepath.Join(t.TempDir(), "helper")
	os.WriteFile(p, []byte("#!/bin/sh\n# $1 --worker, $3 the status file, $5 the board\n"+script), 0o755)
	j := &Job{}
	return p, j, func(f func(*Job)) { f(j) }
}

func TestP1Prepared(t *testing.T) {
	p, j, set := p1Fake(t, `[ "$1 $2 $4 $5" = "--worker --status --board p1-gnd" ] || exit 9
printf 'S\tVerifying the bootloader\n' >> "$3"; sleep 0.3
printf 'P\trecovery kernel\t50\t' >> "$3"; sleep 0.3; printf '200\r\nD\t0\n' >> "$3"`)
	if err := p1Run(p, "p1-gnd", set); err != nil {
		t.Fatal(err)
	}
	if j.Done != 50 || j.Total != 200 {
		t.Fatalf("progress %d of %d", j.Done, j.Total)
	}
}

func TestP1Failures(t *testing.T) {
	p1BindGrace = time.Second
	for script, want := range map[string]string{
		`printf 'F\tThe bootloader (1d6b:0100) did not appear. x\n' >> "$3"; exit 1`: "Kein P1",
		`printf 'W\tHidUsb\n' >> "$3"; exec sleep 60`:                                "USB-Treiber",
		`printf 'D\t1\n' >> "$3"`:                                                    "nicht gestartet",
		`printf 'S\tVerifying\n' >> "$3"; exit 0`:                                    "vorzeitig",
		`printf 'F\tfingerprint mismatch\n' >> "$3"`:                                 "fingerprint mismatch",
	} {
		p, _, set := p1Fake(t, script)
		t0 := time.Now()
		err := p1Run(p, "p1-air", set)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", script, err)
		}
		if time.Since(t0) > 5*time.Second {
			t.Errorf("%s: waited %v", script, time.Since(t0))
		}
	}
	old := p1StepLimit
	p1StepLimit = 500 * time.Millisecond
	defer func() { p1StepLimit = old }()
	p, _, set := p1Fake(t, "exec sleep 60")
	if err := p1Run(p, "p1-air", set); err == nil || !strings.Contains(err.Error(), "zu lange") {
		t.Fatal(err)
	}
}

func TestP1Unpack(t *testing.T) {
	os.MkdirAll(cacheDir(), 0o755)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("../../fpvOS Flasher Companion.exe")
	f.Write([]byte("MZ"))
	z.Close()
	p, err := p1Unpack(b.Bytes())
	if err != nil || filepath.Dir(p) != cacheDir() {
		t.Fatal(p, err)
	}
	b.Reset()
	zip.NewWriter(&b).Close()
	if _, err := p1Unpack(b.Bytes()); err == nil {
		t.Fatal("a zip without a program")
	}
}
