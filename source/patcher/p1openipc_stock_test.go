// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The way for a P1 without its original firmware, with BETAFPV's real files and
// OpenIPC's real sysupgrade scripts and image reader. PANDORA_BETAFPV_STOCK
// names the folder with the two files (not ours, never in this repository) and
// for each unit a folder with what is in it: loader, vendor, userapp0 and
// sdk_version.json. The scripts and readers lie in PANDORA_OPENIPC_SIM.

// noStock: OpenIPC on both banks, and sysupgrade ready to run.
func (v *fakeP1) noStock() {
	v.t.Helper()
	dir := os.Getenv("PANDORA_BETAFPV_STOCK")
	if dir == "" {
		v.t.Skip("PANDORA_BETAFPV_STOCK is not set")
	}
	kind := v.unit.file.kind
	v.set("other", "rootfs\n")
	v.set(v.num["kernel"+v.oth], strings.Repeat("openipc", 999))
	link := func(from, to string) {
		os.Remove(v.dir + "/" + to)
		if err := os.Symlink(from, v.dir+"/"+to); err != nil {
			v.t.Fatal(err)
		}
	}
	link(dir+"/"+kind, "image")
	link(dir+"/"+kind+"/loader", v.num["spl0"])
	link(dir+"/"+kind+"/vendor", v.num["vendor"])
	link(v.sim+"/arto-"+kind, "bin/arto")
	for n, m := range v.num {
		size := "786432"
		if strings.HasPrefix(n, "kernel") {
			size = "6291456"
		}
		for k, s := range map[string]string{"size": size, "bad_blocks": "0", "erasesize": "131072"} {
			v.set("sys/class/mtd/"+m+"/"+k, s+"\n")
		}
	}
	b, err := os.ReadFile(v.sim + "/sysupgrade-" + kind)
	if err != nil {
		v.t.Fatal(err)
	}
	s := string(b)
	for _, p := range []string{"/proc/", "/sys/", "/tmp/sysupgrade"} {
		s = strings.ReplaceAll(s, p, v.dir+p)
	}
	s = strings.ReplaceAll(s, `-e "$1"`, `-e "`+v.dir+`$1"`)
	if kind == "gnd" {
		s = strings.ReplaceAll(s, "/etc/default/p1-gnd", v.sim+"/p1-gnd.default")
	}
	v.set("bin/sysupgrade", s)
}

// betafpv: a stand-in for BETAFPV's Google Drive, and an empty cache.
func betafpv(t *testing.T) (loads *int) {
	t.Helper()
	dir := os.Getenv("PANDORA_BETAFPV_STOCK")
	if dir == "" || os.Getenv("PANDORA_OPENIPC_SIM") == "" {
		t.Skip("PANDORA_BETAFPV_STOCK or PANDORA_OPENIPC_SIM is not set")
	}
	loads = new(int)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*loads++
		for _, u := range openipcUnits {
			if r.URL.Query().Get("id") == u.file.id {
				http.ServeFile(w, r, dir+"/"+u.file.name)
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(s.Close)
	t.Setenv("TMPDIR", t.TempDir())
	os.MkdirAll(cacheDir(), 0o755)
	old := openipcStockURL
	openipcStockURL = s.URL + "/?id=%s"
	t.Cleanup(func() { openipcStockURL = old })
	return loads
}

// changes: the writes to the bank, in order, before the two of the switch.
func (v *fakeP1) changes() (l []string) {
	parts := []string{"kernel", "dtb"}
	if v.unit.file.kind == "air" {
		parts = []string{"uboot", "kernel", "dtb"}
	}
	name := func(p string) string { return "/dev/" + v.num[p+v.oth] }
	raw := func(p string) {
		l = append(l, "flash_erase -q "+name(p)+" 0 0", "nandwrite -p -q "+name(p))
	}
	for _, p := range parts {
		raw(p)
	}
	l = append(l, "ubiformat "+name("userapp"))
	if v.unit.file.kind == "air" {
		raw("env")
	}
	return append(l, "openipc-bsel set "+v.oth, "ubirename /dev/ubi0 rootfs userapp")
}

func TestOpenipcInstall(t *testing.T) {
	loads := betafpv(t)
	for i, board := range bothP1 {
		v := newP1(t, board, strconv.Itoa(i), "0", "3ffff")
		v.noStock()
		st, err := v.unit.do(false, quiet)
		if err != nil || st.File != v.unit.file.name || !strings.Contains(st.Why, "Auf beiden Speichern") || *loads != i {
			t.Fatal(st, err)
		}
		v.untouched("check")
		var steps []string
		full := map[string]bool{}
		st, err = v.unit.do(true, func(s string, d, n int64) {
			if len(steps) == 0 || steps[len(steps)-1] != s {
				steps = append(steps, s)
			}
			if n > 0 && d == n {
				full[s] = true
			}
		})
		if err != nil || !st.Switched || st.Stock == "" || v.starts() != "stock" || v.read(ownName) != "userapp" || *loads != i+1 {
			t.Fatal(st, err, v.read("log"))
		}
		log := strings.Split(v.read("log"), "\n")
		want := v.changes()
		if len(log) != len(want) {
			t.Fatal(log)
		}
		for k := range log {
			if !strings.HasPrefix(log[k], want[k]) {
				t.Errorf("%s: step %d: %s, not %s", board, k+1, log[k], want[k])
			}
		}
		if len(steps) != 12 || len(full) != 2 {
			t.Error("progress:", strings.Join(steps, " | "), full)
		}
		if _, err := os.Stat(v.dir + "/tmp/pandora-stock.img"); err == nil {
			t.Error("the image was left in /tmp")
		}
	}
}

// The power goes before or after every single write. Until the switch OpenIPC
// starts, from then on BETAFPV's; and starting over always gets there.
func TestOpenipcInstallCut(t *testing.T) {
	betafpv(t)
	for _, board := range bothP1 {
		if _, err := openipcUnits[board].file.file(quiet); err != nil { // one cache for all below
			t.Fatal(err)
		}
		n := len(newP1(t, board, "1", "0", "3ffff").changes())
		for cut := 1; cut <= n; cut++ {
			for _, after := range []string{"", "+"} {
				t.Run(board+"-"+strconv.Itoa(cut)+after, func(t *testing.T) {
					t.Parallel()
					v := newP1(t, board, "1", "0", "3ffff")
					v.noStock()
					v.set("cut", strconv.Itoa(cut)+after)
					if _, err := v.unit.do(true, quiet); err == nil || !strings.Contains(err.Error(), "abgerissen") {
						t.Fatal(err)
					}
					want := "openipc"
					if cut == n || cut == n-1 && after != "" {
						want = "stock"
					}
					if v.starts() != want {
						t.Fatalf("starts %q, not %q", v.starts(), want)
					}
					if want == "stock" { // it must be whole before it is chosen
						k, _ := os.ReadFile(v.dir + "/" + v.num["kernel"+v.oth])
						d, _ := os.ReadFile(v.dir + "/" + v.num["dtb"+v.oth])
						if err := openipcBoots(k, d); err != nil || v.read("other") != "userapp" {
							t.Fatal(err)
						}
						return // OpenIPC does not run any more
					}
					// powered up again: /tmp and what was attached are gone
					os.Remove(v.dir + "/cut")
					os.RemoveAll(v.dir + "/tmp")
					os.MkdirAll(v.dir+"/tmp", 0o755)
					for _, p := range []string{"sys/class/ubi/ubi7", "sys/class/ubi/ubi7_0", "dev", "mounted"} {
						os.RemoveAll(v.dir + "/" + p)
					}
					if st, err := v.unit.do(true, quiet); err != nil || !st.Switched || v.starts() != "stock" {
						t.Fatal("again:", st, err)
					}
				})
			}
		}
	}
}

func TestOpenipcInstallRefuses(t *testing.T) {
	betafpv(t)
	for name, c := range map[string]struct {
		f    func(v *fakeP1)
		want string
	}{
		"SPL differs": {func(v *fakeP1) {
			os.Remove(v.dir + "/" + v.num["spl0"])
			v.set(v.num["spl0"], strings.Repeat("x", 262144))
		}, "different loader"},
		"vendor differs": {func(v *fakeP1) {
			os.Remove(v.dir + "/" + v.num["vendor"])
			v.set(v.num["vendor"], strings.Repeat("x", 262144))
		}, "different vendor"},
		"memory":         {func(v *fakeP1) { v.set("proc/meminfo", "MemAvailable: 30000 kB\n") }, "zu wenig Arbeitsspeicher"},
		"no sysupgrade":  {func(v *fakeP1) { os.Remove(v.dir + "/bin/sysupgrade") }, "(sysupgrade)"},
		"old sysupgrade": {func(v *fakeP1) { v.set("bin/sysupgrade", "#!/bin/sh\necho Usage:; exit 1\n") }, "nicht angenommen"},
		"bad transfer":   {func(v *fakeP1) { v.set("bin/sha256sum", "#!/bin/sh\necho 00 -\n") }, "beschädigt"},
		"next start": {func(v *fakeP1) {
			v.set("bin/openipc-bsel", strings.Replace(v.read("bin/openipc-bsel"), "check_cmdline) echo \"check_cmdline: bank=0\"; exit 0", "check_cmdline) echo \"check_cmdline: bank=1\"; exit 1", 1))
			v.set("sys/class/ubi/ubi0/mtd_num", strings.TrimPrefix(v.num["userapp1"], "mtd"))
		}, "beim nächsten Start"},
	} {
		for _, board := range bothP1 {
			v := newP1(t, board, "0", "0", "3ffff")
			v.noStock()
			c.f(v)
			_, err := v.unit.do(true, quiet)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s, %s: %v", board, name, err)
			}
			v.untouched(board + ", " + name)
		}
	}
	// a write that fails: OpenIPC stays, and stays the one that starts
	v := newP1(t, "p1-gnd", "0", "0", "3ffff")
	v.noStock()
	v.set("bin/nandwrite", "#!/bin/sh\nexit 1\n")
	if _, err := v.unit.do(true, quiet); err == nil || !strings.Contains(err.Error(), "writing kernel1 failed") || v.starts() != "openipc" {
		t.Error(err, v.starts())
	}
}

// OpenIPC's video program makes room on the VRX, and comes back when it was for nothing.
func TestOpenipcStopsVideo(t *testing.T) {
	betafpv(t)
	for _, c := range []struct {
		free, broken string
		want         string
	}{{"62000", "", "stop\n"}, {"50000", "", "stop\nstart\n"}, {"62000", "nandwrite", "stop\nstart\n"}} {
		v := newP1(t, "p1-gnd", "0", "0", "3ffff")
		v.noStock()
		v.set("proc/meminfo", "MemAvailable: 49000 kB\n")
		v.set("etc/init.d/S99pixelpilot", "#!/bin/sh\ncat\necho $1 >> "+v.dir+"/video\necho 'MemAvailable: "+c.free+" kB' > "+v.dir+"/proc/meminfo\n")
		if err := os.Chmod(v.dir+"/etc/init.d/S99pixelpilot", 0o755); err != nil {
			t.Fatal(err)
		}
		if c.broken != "" {
			v.set("bin/"+c.broken, "#!/bin/sh\nexit 1\n")
		}
		_, err := v.unit.do(true, quiet)
		b, _ := os.ReadFile(v.dir + "/video")
		if string(b) != c.want || (err == nil) != (c.want == "stop\n") {
			t.Errorf("%+v: %q %v", c, b, err)
		}
	}
}

func TestOpenipcDownload(t *testing.T) {
	loads := betafpv(t)
	good := openipcStockURL
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/other" {
			w.Write([]byte("OTRA, but another file"))
			return
		}
		w.Write([]byte("<html>Quota exceeded"))
	}))
	defer s.Close()
	f := openipcUnits["p1-air"].file
	for _, u := range []string{s.URL + "/page", s.URL + "/other", "http://127.0.0.1:9/"} {
		openipcStockURL = u
		if _, err := f.file(quiet); err != errStockDownload {
			t.Error(u, err)
		}
	}
	openipcStockURL = good
	if _, err := f.file(quiet); err != nil {
		t.Error(err)
	}
	if _, err := f.file(quiet); err != nil || *loads != 1 {
		t.Error("cache", err, *loads)
	}
	for _, u := range openipcUnits { // the checksums and sizes against the files themselves
		b, err := os.ReadFile(filepath.Join(os.Getenv("PANDORA_BETAFPV_STOCK"), u.file.name))
		if err != nil || int64(len(b)) != u.file.size || sha256hex(b) != u.file.sha || u.file.arto(b) != nil {
			t.Error(u.file.name, err, u.file.arto(b))
		}
		o := openipcUnits["p1-gnd"].file
		if u.file.kind == "gnd" {
			o = openipcUnits["p1-air"].file
		}
		if o.arto(b) == nil {
			t.Error("the other unit's file passes")
		}
		b[len(b)/2] ^= 1
		if u.file.arto(b) == nil || u.file.arto(b[:9999]) == nil {
			t.Error("a damaged file passes")
		}
	}
}

// The unit's shell is busybox's: the scripts must at least parse there.
func TestOpenipcScripts(t *testing.T) {
	if _, err := exec.LookPath("busybox"); err != nil {
		t.Skip("no busybox")
	}
	for _, s := range []string{openipcCheckSh, openipcSwitchSh, openipcInstallSh, openipcRead} {
		c := exec.Command("busybox", "ash", "-n")
		c.Stdin = strings.NewReader(s)
		if out, err := c.CombinedOutput(); err != nil {
			t.Error(string(out))
		}
	}
}
