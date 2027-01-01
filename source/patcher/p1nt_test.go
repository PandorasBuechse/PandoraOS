// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The P1 Air Unit's package for both cameras. With PANDORA_P1NT=DIR (the two packages of fpvOS, our .pandora-p1, the
// finished .fwu, PandoraOS-1.12.4-P1-Air.pandora-p1) the real thing is put together as well.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func p1NtZip(t *testing.T, m map[string]any, parts map[string][]byte) string {
	p := filepath.Join(t.TempDir(), "PandoraOS-9-P1-Air.pandora-p1")
	f, _ := os.Create(p)
	z := zip.NewWriter(f)
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(m)
	for n, b := range parts {
		w, _ = z.Create(n)
		w.Write(b)
	}
	z.Close()
	f.Close()
	return p
}

func TestP1NtManifest(t *testing.T) {
	part := []byte("x")
	type o = map[string]any
	ours := func(path string, mode int) o {
		f := o{"path": path, "part": "parts/0", "size": 1, "sha256": sha256hex(part)}
		if mode != 0 {
			f["mode"] = mode
		}
		return f
	}
	nt := p1AirMay[p1NtDir+"/nt99235.ko"]
	theirs := func(change o) o {
		f := o{"path": p1NtDir + "/nt99235.ko", "mode": nt.mode, "from": nt.from, "size": 37928, "sha256": nt.sha}
		for k, v := range change {
			f[k] = v
		}
		return f
	}
	read := func(change o) error {
		m := o{"format": "pandora-p1", "v": 3, "device": "p1-air", "label": "PandoraOS Air 9", "name": "PandoraOS-9-P1-Air.fwu", "mtime": 1,
			"base": o{"sha256": p1Bases["p1-air"].sha}, "more": o{"sha256": p1Bases["p1-aio"].sha}, "out": o{"size": 1, "sha256": sha256hex(part)},
			"files": []any{ours("etc/inittab", 0), o{"path": p1NtDir, "mode": 0o40755}, theirs(nil), ours("usr/libexec/pandora-limit", 0o100755)}}
		for k, v := range change {
			m[k] = v
			if v == nil {
				delete(m, k)
			}
		}
		_, err := p1ReadManifest(p1NtZip(t, m, map[string][]byte{"parts/0": part}))
		return err
	}
	if err := read(nil); err != nil {
		t.Fatal(err)
	}
	if err := read(o{"v": 1, "more": nil, "mtime": nil, "files": []any{ours("usrdata/fpv/air/kestrel-air", 0)}}); err != nil {
		t.Error("version 1:", err)
	}
	one := func(f ...any) o { return o{"files": f} }
	for name, c := range map[string]o{
		"no second package":          {"more": nil},
		"another second package":     {"more": o{"sha256": p1Bases["p1-air"].sha}},
		"version 4":                  {"v": 4},
		"version 2":                  {"v": 2},
		"another unit":               {"device": "p1-gnd", "base": o{"sha256": p1Bases["p1-gnd"].sha}},
		"version 1 with new files":   {"v": 1, "more": nil},
		"something removed":          {"remove": []string{"etc/inittab"}},
		"a kernel":                   {"kernel": o{"part": "parts/0", "size": 1, "sha256": sha256hex(part)}},
		"no time":                    {"mtime": nil},
		"a path not on the list":     one(ours("etc/passwd", 0)),
		"out of the tree":            one(ours("../etc/inittab", 0)),
		"twice":                      one(ours("etc/inittab", 0), ours("./etc/inittab", 0)),
		"another mode":               one(ours("usr/libexec/pandora-limit", 0o104755)),
		"new where it is changed":    one(ours("etc/inittab", 0o100644)),
		"changed where it is new":    one(ours("usr/libexec/pandora-limit", 0)),
		"fpvOS's file brought along": one(ours(p1NtDir+"/nt99235.ko", 0o100644)),
		"the tuning brought along":   one(ours("lib/firmware/artosyn/"+p1NtTuning, 0o100644)),
		"another file of fpvOS's":    one(theirs(o{"from": "etc/passwd"})),
		"another checksum":           one(theirs(o{"sha256": sha256hex(part)})),
		"ours out of fpvOS's":        one(o{"path": "usr/libexec/pandora-limit", "mode": 0o100755, "from": "usr/bin/ar9311-aed"}),
		"a directory with something": one(o{"path": p1NtDir, "mode": 0o40755, "part": "parts/0"}),
		"a part's wrong checksum":    one(o{"path": "etc/inittab", "part": "parts/0", "size": 1, "sha256": nt.sha}),
		"a part that is not there":   one(o{"path": "etc/inittab", "part": "parts/1", "size": 1, "sha256": sha256hex(part)}),
	} {
		if err := read(c); err == nil {
			t.Error("not refused:", name)
		} else if newer := strings.Contains(err.Error(), "neueren Patcher"); newer != (strings.HasPrefix(name, "version 4") || name == "version 2" || name == "another unit" || name == "another second package" || name == "a path not on the list" || name == "out of the tree") {
			t.Error(name, err)
		}
	}
}

// The squashfs reader against mksquashfs: blocks, fragments, holes, a directory too large for the short inode.
func TestSquashFile(t *testing.T) {
	if _, err := exec.LookPath("mksquashfs"); err != nil {
		t.Skip(err)
	}
	d := t.TempDir()
	r := rand.New(rand.NewSource(1))
	noise := make([]byte, 300000)
	r.Read(noise)
	files := map[string][]byte{"a/empty": {}, "a/small": []byte("small"), "a/noise": noise, "a/two": bytes.Repeat([]byte("ab"), 131072),
		"a/hole": append(make([]byte, 262144), 'x'), "zero": make([]byte, 131072)}
	for i := range 1500 {
		files[fmt.Sprintf("many/file-with-a-long-name-%04d", i)] = fmt.Append(nil, i)
	}
	for n, b := range files {
		p := filepath.Join(d, "in", n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, opt := range [][]string{nil, {"-noI", "-noD", "-noF"}, {"-no-fragments"}, {"-always-use-fragments"}} {
		img := filepath.Join(d, "img")
		os.Remove(img)
		if b, err := exec.Command("mksquashfs", append([]string{filepath.Join(d, "in"), img, "-comp", "xz", "-processors", "2"}, opt...)...).CombinedOutput(); err != nil {
			t.Fatal(string(b))
		}
		b, _ := os.ReadFile(img)
		s, err := squashOpen(b)
		if err != nil {
			t.Fatal(err)
		}
		for n, want := range files {
			if strings.HasPrefix(n, "many/") && !strings.HasSuffix(n, "99") {
				continue
			}
			if got, err := s.file(n); err != nil || !bytes.Equal(got, want) {
				t.Fatal(opt, n, len(got), len(want), err)
			}
		}
		for _, n := range []string{"", "a", "a/nothing", "a/small/x", "nothing"} {
			if _, err := s.file(n); err == nil {
				t.Error("found", n)
			}
		}
		for range 60 { // damaged: an error, never a crash
			c := bytes.Clone(b)
			for range 20 {
				c[96+r.Intn(len(c)-96)] ^= byte(1 + r.Intn(255))
			}
			for i := 0; i < 8; i++ {
				c[r.Intn(8)+64+8*r.Intn(3)] ^= byte(r.Intn(4))
			}
			if s, err := squashOpen(c); err == nil {
				s.file("a/small")
				s.file("many/file-with-a-long-name-1499")
			}
		}
	}
}

func TestP1NtBuild(t *testing.T) {
	d := os.Getenv("PANDORA_P1NT")
	if d == "" {
		t.Skip("PANDORA_P1NT not set")
	}
	both, old := filepath.Join(d, "PandoraOS-1.14-nt1-P1-Air.pandora-p1"), filepath.Join(d, "PandoraOS-1.12.4-P1-Air.pandora-p1")
	done, err := os.ReadFile(filepath.Join(d, "PandoraOS-1.14-nt1-P1-Air.fwu"))
	if err != nil {
		t.Fatal(err)
	}
	air, aio := p1Bases["p1-air"], p1Bases[p1NtBase]
	op, os2 := fetchPause, fetchStall
	fetchPause, fetchStall = time.Millisecond, 2*time.Second
	defer func() {
		fetchPause, fetchStall = op, os2
		mu.Lock()
		job = nil
		mu.Unlock()
	}()
	t.Setenv("PATCHER_BESIDE", t.TempDir())
	var mode string
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		asked = append(asked, name)
		b, err := os.ReadFile(filepath.Join(d, name))
		if err != nil || name == aio.name && mode == "missing" {
			w.WriteHeader(404)
			return
		}
		if name == aio.name && mode == "damaged" {
			b[len(b)/2] ^= 1
		}
		if name == aio.name && mode == "cut" {
			w.Header().Set("Content-Length", fmt.Sprint(len(b)))
			w.Write(b[:len(b)/5])
			return
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
	}))
	defer srv.Close()
	var bars []string
	run := func(src string) error { // as from the page, with every text the bar shows
		mu.Lock()
		delete(p1Built, "p1-air")
		mu.Unlock()
		asked, bars = nil, nil
		j := &Job{}
		mu.Lock()
		job = j // the one the page sees
		mu.Unlock()
		stop, end := make(chan bool), make(chan bool)
		go func() {
			for {
				mu.Lock()
				s := j.Art + ": " + j.Text
				if j.Done > j.Total {
					t.Error("progress", s, j.Done, j.Total)
				}
				mu.Unlock()
				if len(bars) == 0 || bars[len(bars)-1] != s {
					bars = append(bars, s)
				}
				select {
				case <-stop:
					close(end)
					return
				case <-time.After(20 * time.Microsecond):
				}
			}
		}()
		err := p1Finish(j, "p1-air", src)
		close(stop)
		<-end
		return err
	}
	built := func() string { mu.Lock(); defer mu.Unlock(); return p1Built["p1-air"] }
	fresh := func(m string) {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		t.Setenv("PATCHER_FPVOS_BASE", srv.URL+"/")
		mode = m
	}
	good := func(what, src string) {
		t.Helper()
		if err := run(src); err != nil {
			t.Fatal(what, err)
		}
	}

	fresh("")
	good("both cameras", both)
	got, _ := os.ReadFile(built())
	if !bytes.Equal(got, done) || sha256hex(got) != "82591ff03079d87f5da65609d8589290510f994e11112211d57dd3c2bcbcbedf" {
		t.Fatal("not 1.14-nt1:", sha256hex(got))
	}
	mu.Lock()
	cams := strings.Join(p1Cams["p1-air"], " ")
	mu.Unlock()
	if cams != "sc231ai nt99235" || strings.Join(asked, " ") != air.name+" "+aio.name {
		t.Error(cams, asked)
	}
	at := 0
	for _, want := range []string{"laden: " + loadFpvos, "laden: " + loadP1Nt, "bauen: Baue die Firmware zusammen", "pruefen: Prüfe die fertige Firmware"} {
		i := strings.Index(strings.Join(bars, "|")[at:], want)
		if i < 0 {
			t.Error("the bar never said, or too late:", want, bars)
			break
		}
		at += i
	}
	good("again", both)
	if asked != nil {
		t.Error("fetched again:", asked)
	}

	for m, want := range map[string]string{"damaged": "Prüfsumme", "missing": "404", "cut": "derselben Stelle"} {
		fresh(m)
		err := run(both)
		if err == nil || !strings.Contains(err.Error(), want) || built() != "" {
			t.Error(m, err, built())
		}
		if l, _ := filepath.Glob(filepath.Join(cacheDir(), "gebaut", "*", "*")); len(l) != 0 {
			t.Error(m, "left behind:", l)
		}
		if bars[len(bars)-1] != "laden: "+loadP1Nt {
			t.Error(m, bars)
		}
		mode = "" // the next click
		good("after "+m, both)
		if strings.Join(asked, " ") != aio.name {
			t.Error("after", m, asked)
		}
	}

	fresh("")
	t.Setenv("PATCHER_FPVOS_BASE", "http://127.0.0.1:9/") // no internet
	if err := run(both); err == nil || built() != "" {
		t.Error("no internet:", err)
	} else {
		t.Log("no internet:", err)
	}
	for _, b := range []*p1BaseFile{air, aio} { // but both files next to the patcher
		x, _ := os.ReadFile(filepath.Join(d, b.name))
		os.WriteFile(filepath.Join(besideUs(), b.name), x, 0o644)
	}
	good("no internet, both files at hand", both)
	os.Remove(filepath.Join(besideUs(), air.name))
	os.Remove(filepath.Join(besideUs(), aio.name))

	fresh("missing") // an old package needs the first file only
	good("1.12.4", old)
	if strings.Join(asked, " ") != air.name {
		t.Error("1.12.4:", asked)
	}
	m, err := p1ReadManifest(old)
	if err != nil || sha256File(built()) != m.Out.SHA {
		t.Error("1.12.4:", err)
	}

	m, err = p1ReadManifest(both)
	if err != nil {
		t.Fatal(err)
	}
	base, _ := os.ReadFile(filepath.Join(d, air.name))
	for _, more := range [][]byte{nil, base} {
		m.more = more
		if _, err := p1Assemble(m, base, func(int64, int64) {}); err == nil || !strings.Contains(err.Error(), "Kameradateien") {
			t.Error("without the second file:", err)
		}
	}
	for n, b := range m.parts {
		for p, f := range p1AirMay {
			if f.sha != "" && sha256hex(b) == f.sha {
				t.Error("in our package:", n, p)
			}
		}
	}
}
