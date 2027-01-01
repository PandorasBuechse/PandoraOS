// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build handy

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A card as a file with holes. With HANDY_FSCK=<root of the VRX's system> its own fsck.exfat
// and mkfs.exfat judge, with HANDY_MOUNT=1 (root) the Linux kernel reads and writes too.
type cutDev struct {
	*os.File
	n    int64
	left int64 // the cable is pulled after so many writes; -1: never
}

func (f *cutDev) Size() int64 { return f.n }
func (f *cutDev) Sync() error { return nil }
func (f *cutDev) WriteAt(p []byte, off int64) (int, error) {
	if f.left == 0 {
		return 0, &BlockError{Code: BlockRemoved, Text: "weg"}
	}
	f.left--
	return f.File.WriteAt(p, off)
}

func newCutDev(t *testing.T, n int64) *cutDev {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "karte"))
	if err != nil {
		t.Fatal(err)
	}
	f.Truncate(n)
	t.Cleanup(func() { f.Close() })
	return &cutDev{f, n, -1}
}

func volOf(t *testing.T, d Device) *fatWriter {
	t.Helper()
	vs, err := cardVolumes(d)
	if err != nil || len(vs) != 1 {
		t.Fatal(vs, err)
	}
	w, err := newFatWriter(vs[0], d)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func filesOf(t *testing.T, v *fatVol) map[string]string {
	t.Helper()
	m := map[string]string{}
	v.walk(func(p string, err error) { t.Error(p, err) }, func(p string, f fatFile) error {
		var b bytes.Buffer
		if err := v.copyTo(&b, f, func(int64) {}); err != nil {
			t.Error(p, err)
		}
		if _, twice := m[p]; twice {
			t.Error("twice:", p)
		}
		m[p] = b.String()
		return nil
	})
	return m
}

// lost: clusters marked as used that belong to nothing, and used ones marked as free.
func lost(t *testing.T, w *fatWriter) (n int) {
	t.Helper()
	is := map[uint32]bool{}
	mark := func(f fatFile) {
		rs, err := w.runs(f)
		if err != nil {
			t.Error(f.name, err)
		}
		for _, r := range rs {
			for c := uint32((r.off-w.heap)/w.cluster) + 2; w.place(c) < r.off+r.n; c++ {
				if is[c] {
					t.Errorf("cluster %d twice", c)
				}
				is[c] = true
				if w.free(c) {
					t.Errorf("cluster %d of %s is marked free", c, f.name)
				}
			}
		}
	}
	var in func(d fatFile)
	in = func(d fatFile) {
		mark(d)
		l, err := w.list(d)
		if err != nil {
			t.Error(err)
		}
		for _, f := range l {
			if f.dir {
				in(f)
			} else {
				mark(f)
			}
		}
	}
	in(fatFile{dir: true, first: w.root, size: -1})
	for _, r := range w.usedAt {
		for c := uint32((r.off-w.heap)/w.cluster) + 2; w.place(c) < r.off+r.n; c++ {
			is[c] = true
		}
	}
	for c := uint32(2); c-2 < w.clusters; c++ {
		if !w.free(c) && !is[c] {
			n++
		}
	}
	if w.ex {
		n -= int((int64(len(exUpcase)) + w.cluster - 1) / w.cluster)
	}
	return n
}

func fsck(t *testing.T, d *cutDev, off, n int64) {
	t.Helper()
	root := os.Getenv("HANDY_FSCK")
	if root == "" {
		return
	}
	l, err := exec.Command("losetup", "-f", "--show", "-r", "-o", fmt.Sprint(off), "--sizelimit", fmt.Sprint(n), d.Name()).Output()
	if err != nil {
		t.Fatal(err)
	}
	p := strings.TrimSpace(string(l))
	defer exec.Command("losetup", "-d", p).Run()
	b, err := exec.Command("qemu-aarch64-static", "-L", root, root+"/usr/sbin/fsck.exfat", "-n", p).CombinedOutput()
	if err != nil || !strings.Contains(string(b), "clean") || strings.Contains(strings.ToLower(string(b)), "error") {
		t.Fatalf("fsck: %v\n%s", err, b)
	}
}

func mounted(t *testing.T, d *cutDev, off, n int64, typ string, f func(dir string)) {
	t.Helper()
	if os.Getenv("HANDY_MOUNT") == "" {
		return
	}
	dir := t.TempDir()
	if b, err := exec.Command("mount", "-t", typ, "-o", fmt.Sprintf("loop,offset=%d,sizelimit=%d", off, n), d.Name(), dir).CombinedOutput(); err != nil {
		t.Fatalf("mount: %v %s", err, b)
	}
	defer func() {
		if b, err := exec.Command("umount", dir).CombinedOutput(); err != nil {
			t.Fatalf("umount: %v %s", err, b)
		}
	}()
	f(dir)
}

func TestHandyFormat(t *testing.T) {
	for _, gb := range []int64{1, 8, 32, 64, 512, 2000} {
		t.Run(itoa(int(gb)), func(t *testing.T) {
			d := newCutDev(t, gb*1e9/sector*sector)
			d.WriteAt(bytes.Repeat([]byte("EFI PART"), 512), 512)
			d.WriteAt(bytes.Repeat([]byte("EFI PART"), 64), d.n-512)
			last := int64(0)
			if err := formatCard(d, func(a, b int64) {
				if a < last || a > b {
					t.Error(a, b)
				}
				last = a
			}); err != nil {
				t.Fatal(err)
			}
			w := volOf(t, d)
			n := (d.n - 1<<20) >> 20 << 20
			fsck(t, d, 1<<20, n)
			for i := range 30 {
				if err := w.put(fmt.Sprintf("PandoraOS/Tracks/strecke-mit-langem-namen-%d.json", i), bytes.Repeat([]byte{byte(i)}, i*7000)); err != nil {
					t.Fatal(err)
				}
			}
			w.put("PandoraOS/settings.yaml", []byte("a: 1\n"))
			if l := lost(t, w); l != 0 {
				t.Error("lost clusters", l)
			}
			fsck(t, d, 1<<20, n)
			mounted(t, d, 1<<20, n, "exfat", func(dir string) {
				if b, _ := os.ReadFile(dir + "/pandoraos/SETTINGS.YAML"); string(b) != "a: 1\n" {
					t.Errorf("the kernel reads %q", b)
				}
				os.WriteFile(dir+"/PandoraOS/vom-kern.txt", []byte("k"), 0o644)
				os.Remove(dir + "/PandoraOS/Tracks/strecke-mit-langem-namen-3.json")
			})
			w = volOf(t, d)
			w.put("PandoraOS/settings.yaml", []byte("b: 2\n"))
			w.put("PandoraOS/Tracks/neu.json", []byte("x"))
			fsck(t, d, 1<<20, n)
			m := filesOf(t, w.fatVol)
			if m["PandoraOS/settings.yaml"] != "b: 2\n" || m["PandoraOS/Tracks/strecke-mit-langem-namen-29.json"] != strings.Repeat("\x1d", 29*7000) {
				t.Error("content")
			}
			if os.Getenv("HANDY_MOUNT") != "" && (m["PandoraOS/vom-kern.txt"] != "k" || len(m) != 32) {
				t.Error(len(m))
			}
		})
	}
}

// fat32: as mkfs.vfat lays it out.
func fat32(d Device, off, n int64, spc int) {
	b := make([]byte, 512)
	copy(b, "\xEB\x58\x90MSDOS5.0")
	put := func(at, v, l int) {
		for i := range l {
			b[at+i] = byte(v >> (8 * i))
		}
	}
	sec := int(n / 512)
	fl := (sec/spc*4 + 511) / 512
	put(11, 512, 2)
	put(13, spc, 1)
	put(14, 32, 2)
	put(16, 2, 1)
	put(21, 0xF8, 1)
	put(28, int(off/512), 4)
	put(32, sec, 4)
	put(36, fl, 4)
	put(44, 2, 4)
	put(48, 1, 2)
	put(50, 6, 2)
	put(66, 0x29, 1)
	copy(b[71:], "NO NAME    FAT32   ")
	b[510], b[511] = 0x55, 0xAA
	d.WriteAt(b, off)
	clear(b)
	copy(b, "RRaA")
	copy(b[484:], "rrAa")
	put(488, 5, 4)
	put(508, 0xAA550000, 4)
	d.WriteAt(b, off+512)
	for k := range 2 {
		d.WriteAt([]byte("\xF8\xFF\xFF\x0F\xFF\xFF\xFF\x0F\xFF\xFF\xFF\x0F"), off+int64(32+k*fl)*512)
	}
}

func TestHandyFat32Write(t *testing.T) {
	d := newCutDev(t, 4e9)
	fat32(d, 0, d.n, 8)
	w := volOf(t, d)
	for i := range 100 { // the folders grow over several clusters
		for _, dir := range []string{"", "PandoraOS/Tracks/"} {
			if err := w.put(fmt.Sprintf("%sstrecke-mit-langem-namen-%d.json", dir, i), bytes.Repeat([]byte{byte(i)}, i*300)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := range 5 {
		w.put("PandoraOS/settings.yaml", bytes.Repeat([]byte{'a' + byte(i)}, 9000-i*2000))
	}
	if l := lost(t, w); l != 0 {
		t.Error("lost clusters", l)
	}
	mounted(t, d, 0, d.n, "vfat", func(dir string) {
		l, _ := os.ReadDir(dir + "/PandoraOS/Tracks")
		b, _ := os.ReadFile(dir + "/PandoraOS/Tracks/strecke-mit-langem-namen-99.json")
		s, _ := os.ReadFile(dir + "/pandoraos/settings.yaml")
		if len(l) != 100 || string(b) != strings.Repeat("c", 29700) || string(s) != strings.Repeat("e", 1000) {
			t.Error("the kernel reads something else", len(l), len(b), len(s))
		}
		os.Remove(dir + "/PandoraOS/Tracks/strecke-mit-langem-namen-7.json")
		os.WriteFile(dir+"/PandoraOS/Vom Kern.txt", []byte("k"), 0o644)
	})
	w = volOf(t, d)
	w.put("PandoraOS/Tracks/z.json", []byte("z"))
	if l := lost(t, w); l != 0 {
		t.Error("lost clusters after the kernel", l)
	}
	if m := filesOf(t, w.fatVol); m["PandoraOS/settings.yaml"] != strings.Repeat("e", 1000) || m["PandoraOS/Tracks/z.json"] != "z" {
		t.Error("content", len(m))
	}
}

// The cable is pulled at every single write: what was there stays whole, the new file is
// there completely or not at all, and the next try works.
func TestHandyPulled(t *testing.T) {
	for _, typ := range []string{"exfat", "vfat"} {
		d := newCutDev(t, 600e6)
		if typ == "vfat" {
			fat32(d, 0, d.n, 8)
		} else if err := formatCard(d, func(int64, int64) {}); err != nil {
			t.Fatal(err)
		}
		w := volOf(t, d)
		w.put("PandoraOS/settings.yaml", bytes.Repeat([]byte("alt"), 5000))
		w.put("DCIM/film.mp4", bytes.Repeat([]byte("film"), 100000))
		n, cut := 0, 0
		for ; ; n++ {
			d.left = int64(n)
			w = volOf(t, d)
			err := w.put("PandoraOS/settings.yaml", bytes.Repeat([]byte{byte('A' + n%20)}, 20000))
			if err == nil {
				err = w.put("PandoraOS/Tracks/t"+itoa(n)+".json", []byte("strecke"))
			}
			d.left = -1
			w = volOf(t, d)
			lost(t, w) // lost ones are allowed, used ones marked as free are not
			m := filesOf(t, w.fatVol)
			s := m["PandoraOS/settings.yaml"]
			if m["DCIM/film.mp4"] != strings.Repeat("film", 100000) || s != strings.Repeat("alt", 5000) && (len(s) != 20000 || s != strings.Repeat(s[:1], 20000)) {
				t.Fatal(typ, n, len(s))
			}
			if g, there := m["PandoraOS/Tracks/t"+itoa(n)+".json"]; there && g != "strecke" {
				t.Fatal(typ, n, g)
			}
			if err == nil {
				break
			}
			cut++
		}
		t.Log(typ, "pulled at", cut, "places")
		if cut < 8 {
			t.Error("too few")
		}
	}
}

func TestHandyCardFull(t *testing.T) {
	d := newCutDev(t, 200e6)
	if err := formatCard(d, func(int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	w := volOf(t, d)
	if err := w.put("a", make([]byte, 150e6)); err != nil {
		t.Fatal(err)
	}
	if err := volOf(t, d).put("b", make([]byte, 60e6)); err != errCardFull {
		t.Fatal(err)
	}
	for _, n := range []string{"../x", "a/../../x", "ü", "a:b", ""} {
		if err := volOf(t, d).put(n, []byte("x")); err == nil {
			t.Error(n)
		}
	}
}
