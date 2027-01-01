// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTidyBuilt(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "gebaut")
	id := func(c string) string { return strings.Repeat(c, 16) }
	day := 0
	put := func(folder string, names ...string) { // each newer than the one before
		os.MkdirAll(filepath.Join(dir, folder), 0o755)
		day++
		for _, n := range names {
			p := filepath.Join(dir, folder, n)
			os.WriteFile(p, []byte("x"), 0o644)
			at := time.Now().Add(time.Duration(day-1000) * time.Hour)
			os.Chtimes(p, at, at)
		}
	}
	put(id("0"), "vrx112.img", "vrx112.img.eingestellt") // in use, the oldest of all
	put(id("1"), "vrx1121.img")
	put(id("2"), "vrx1122.img", "vrx1122.img.eingestellt")
	put(id("3"), "vrx1123.img")
	put(id("4"), "Ascent_H_Sky_18_21_10.img")
	put(id("5"), "Ascent_H_Sky_18_21_10.img")
	put(id("6"), "Ascent_H_Sky_18_21_10.img")
	put(id("7"), "PandoraOS-1-P1-HD-VRX.fwu") // a P1 does not push out a VRX Pro
	// not ours, whatever their age
	put(id("8"), "vrx1.img", "holiday.jpg")
	put(id("9"))
	put("Bilder", "vrx1.img")
	put(strings.ToUpper(id("a")), "vrx1.img")
	put(id("b")+"0", "vrx1.img")
	os.MkdirAll(filepath.Join(dir, id("c"), "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, id("d")), nil, 0o644)
	// links: to a folder elsewhere, and to a file in one of our folders
	other := filepath.Join(top, "elsewhere")
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(other, "vrx0.img"), []byte("x"), 0o644)
	old := time.Now().Add(-9999 * time.Hour)
	os.Chtimes(filepath.Join(other, "vrx0.img"), old, old)
	os.Symlink(other, filepath.Join(dir, id("e")))
	os.MkdirAll(filepath.Join(dir, id("f")), 0o755)
	os.Symlink(filepath.Join(other, "vrx0.img"), filepath.Join(dir, id("f"), "vrx0.img"))

	tidyBuilt(dir, map[string]bool{id("0"): true})
	for c, stays := range map[string]bool{"0": true, "1": false, "2": false, "3": true, "4": false, "5": true, "6": true, "7": true, "8": true, "9": true, "c": true, "d": true, "e": true, "f": true} {
		if _, err := os.Lstat(filepath.Join(dir, id(c))); (err == nil) != stays {
			t.Errorf("%s: there %v, want %v", c, err == nil, stays)
		}
	}
	for _, p := range []string{filepath.Join(dir, "Bilder"), filepath.Join(dir, strings.ToUpper(id("a"))), filepath.Join(dir, id("b")+"0"), filepath.Join(other, "vrx0.img")} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}

	// one that cannot be removed stops nothing
	if os.Getuid() != 0 {
		t.Log("not root: the refusal is tested too")
		put(id("1"), "vrx1.img")
		os.Chtimes(filepath.Join(dir, id("1"), "vrx1.img"), old, old)
		os.Chmod(filepath.Join(dir, id("1")), 0o555)
		defer os.Chmod(filepath.Join(dir, id("1")), 0o755)
		put(id("2"), "Ascent_H_Sky_18_21_10.img")
		tidyBuilt(dir, nil)
	}
	// gebaut itself a link, or not there: nothing happens
	link := filepath.Join(top, "link")
	os.Symlink(dir, link)
	put(id("1"), "vrx9.img")
	tidyBuilt(link, nil)
	if _, err := os.Stat(filepath.Join(dir, id("0"))); err != nil {
		t.Error("followed a link")
	}
	tidyBuilt(filepath.Join(top, "none"), nil)
}

// What is being used is known to the program, and nothing goes while a job runs.
func TestTidyAfterWrite(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	oldSrc, oldJob := sdSrc, job
	defer func() { sdSrc, job = oldSrc, oldJob }()
	mk := func(c string, age int) string {
		p := filepath.Join(cacheDir(), "gebaut", strings.Repeat(c, 16), "vrx.img")
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
		at := time.Now().Add(-time.Duration(age) * time.Hour)
		os.Chtimes(p, at, at)
		return p
	}
	p := []string{mk("1", 1), mk("2", 2), mk("3", 3), mk("4", 4)}
	sdSrc = &Source{Path: p[3] + ".eingestellt", Checked: p[3]}
	left := func() (s string) {
		for i, f := range p {
			if _, err := os.Stat(f); err == nil {
				s += string(rune('1' + i))
			}
		}
		return
	}
	job = &Job{}
	if tidyAfterWrite(); left() != "1234" {
		t.Error("while a job runs:", left())
	}
	job.Finished = true
	if tidyAfterWrite(); left() != "14" {
		t.Error("left:", left())
	}
}

func TestTidyKnowsWatch(t *testing.T) {
	for _, n := range []string{"PandoraOS-2.1-AscentGoggles.fwu", "PandoraOS-2.1-AscentGoggles-Spectator.fwu"} {
		if k := builtKind(n); k != "cx10" {
			t.Error(n, k)
		}
	}
}
