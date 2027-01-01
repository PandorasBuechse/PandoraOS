// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build handy

package main

// HANDY_EXFAT: an exFAT image made by mkfs.exfat and filled by the Linux kernel;
// next to it <name>.sha with "sha256  ./path" of every file.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type memDev struct{ b []byte }

func (m *memDev) ReadAt(p []byte, off int64) (int, error)  { return copy(p, m.b[off:]), nil }
func (m *memDev) WriteAt(p []byte, off int64) (int, error) { return copy(m.b[off:], p), nil }
func (m *memDev) Size() int64                              { return int64(len(m.b)) }
func (m *memDev) Close() error                             { return nil }

type fileDev struct {
	*os.File
	n int64
}

func (f fileDev) Size() int64 { return f.n }

func TestHandyExfat(t *testing.T) {
	p := os.Getenv("HANDY_EXFAT")
	if p == "" {
		t.Skip("HANDY_EXFAT not set")
	}
	want := map[string]string{}
	l, err := os.ReadFile(strings.TrimSuffix(p, ".bin") + ".sha")
	if err != nil {
		t.Fatal(err)
	}
	for sc := bufio.NewScanner(bytes.NewReader(l)); sc.Scan(); {
		h, n, _ := strings.Cut(sc.Text(), "  ./")
		want[n] = h
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := f.Stat()
	vs, err := cardVolumes(fileDev{f, st.Size()})
	if err != nil || len(vs) != 1 {
		t.Fatal(vs, err)
	}
	broken := 0
	err = vs[0].walk(func(p string, err error) { t.Error("bad", p, err) }, func(p string, e fatFile) error {
		if rs, _ := vs[0].runs(e); len(rs) > 1 {
			broken++
		}
		h := sha256.New()
		if err := vs[0].copyTo(h, e, func(int64) {}); err != nil {
			return err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != want[p] {
			t.Errorf("%q: %s, want %s", p, got, want[p])
		}
		delete(want, p)
		return nil
	})
	if err != nil || len(want) != 0 {
		t.Fatal(err, "missing:", want)
	}
	t.Log("files in pieces:", broken)
}

func TestHandyDamagedCard(t *testing.T) {
	// nothing a card holds may crash the program or lead out of the folder
	for _, s := range []string{"..", ".", "", " ", "a/b", `a\b`, "x\x00y"} {
		if n := safeName(s); n == "" || n == "." || n == ".." || strings.ContainsAny(n, "/\\\x00") {
			t.Errorf("%q -> %q", s, n)
		}
	}
	p := os.Getenv("HANDY_EXFAT")
	if p == "" {
		return
	}
	f, _ := os.Open(p)
	head := make([]byte, 64<<20)
	f.ReadAt(head, 0)
	seed := uint32(1)
	next := func(n int) int { seed = seed*1664525 + 1013904223; return int(seed>>8) % n }
	for i := 0; i < 60; i++ {
		m := &memDev{append([]byte(nil), head...)}
		for k := 0; k < 40; k++ {
			m.b[next(4096)] = byte(next(256))
			m.b[next(len(m.b))] = byte(next(256))
		}
		copy(m.b[510:], []byte{0x55, 0xAA})
		copy(m.b[3:], "EXFAT   ")
		vs, _ := cardVolumes(m)
		for _, v := range vs {
			n := 0
			v.walk(func(string, error) {}, func(string, fatFile) error {
				if n++; n > 5000 {
					return errors.New("enough")
				}
				return nil
			})
		}
	}
}

func TestHandyPieces(t *testing.T) {
	// the settings put in while writing give the same bytes as the PC's copy of the image
	img := bytes.Repeat([]byte("0123456789abcdef"), (9<<20)/16)
	yaml := bytes.Repeat([]byte("Y"), 3000)
	p := &Preset{Size: 3000, Ranges: [][2]int64{{4<<20 - 1000, 2000}, {8<<20 + 17, 1000}}}
	dir := t.TempDir()
	os.WriteFile(dir+"/a.img", img, 0o644)
	if err := p.write(dir+"/a.img", dir+"/b.img", yaml, func(int64) {}); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(dir + "/b.img")
	over, err := p.pieces(yaml)
	if err != nil {
		t.Fatal(err)
	}
	got := append([]byte(nil), img...)
	for off := 0; off < len(got); off += blk {
		overlay(over, got[off:min(off+blk, len(got))], int64(off))
	}
	if !bytes.Equal(got, want) || bytes.Equal(got, img) {
		t.Fatal("not the same")
	}
}

func TestHandyTableReadBack(t *testing.T) {
	d := &noteDev{Device: &memDev{make([]byte, 4096)}}
	d.WriteAt([]byte("aaaa"), 0)
	d.WriteAt([]byte("bb"), 100)
	d.WriteAt([]byte("cccc"), 2)
	if l := last(d.wrote); len(l) != 2 || l[0].off != 100 || l[1].off != 2 {
		t.Fatal(l)
	}
	ctx, stop := context.WithCancel(context.Background())
	s := stopDev{d, ctx}
	if _, err := s.WriteAt([]byte("x"), 0); err != nil {
		t.Fatal(err)
	}
	stop()
	if _, err := s.WriteAt([]byte("x"), 0); err != errCardStopped {
		t.Fatal(err)
	}
}

func TestHandyFat32(t *testing.T) {
	b := make([]byte, 40<<20)
	le := binary.LittleEndian
	copy(b[82:], "FAT32   ")
	b[510], b[511] = 0x55, 0xAA
	le.PutUint16(b[11:], 512)
	b[13], b[16] = 1, 2
	le.PutUint16(b[14:], 32)
	le.PutUint32(b[36:], 600)
	le.PutUint32(b[32:], 80000)
	le.PutUint32(b[44:], 2)
	fat := func(c, n uint32) { le.PutUint32(b[32*512+4*c:], n) }
	at := func(c uint32) []byte { return b[(32+1200+int(c)-2)*512:] }
	fat(2, 0x0FFFFFFF)
	fat(5, 9)
	fat(9, 0x0FFFFFFF)
	copy(at(2), "LOG     TXT")
	le.PutUint16(at(2)[26:], 5)
	le.PutUint32(at(2)[28:], 600)
	for i := range 512 {
		at(5)[i], at(9)[i] = 'a', 'b'
	}
	vs, err := cardVolumes(&memDev{b})
	if err != nil || len(vs) != 1 {
		t.Fatal(vs, err)
	}
	var out bytes.Buffer
	vs[0].walk(func(p string, err error) { t.Error(p, err) }, func(p string, f fatFile) error {
		if p != "LOG.TXT" {
			t.Error(p)
		}
		return vs[0].copyTo(&out, f, func(int64) {})
	})
	if out.String() != strings.Repeat("a", 512)+strings.Repeat("b", 88) {
		t.Fatal(out.Len())
	}
}

func TestHandyDoors(t *testing.T) {
	token = "geheim"
	h := handyRoutes(4711)
	ask := func(path, host, tok string) int {
		r := httptest.NewRequest("POST", "http://"+host+path, strings.NewReader("{}"))
		r.Header.Set("X-Token", tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range []struct {
		path, host, tok string
		code            int
	}{
		{"/geheim/handy.html", "127.0.0.1:4711", "", 200},
		{"/handy.html", "127.0.0.1:4711", "", 403},
		{"/falsch/handy.html", "127.0.0.1:4711", "", 403},
		{"/geheim/handy.html", "boese.example:4711", "", 403},
		{"/api/state", "127.0.0.1:4711", "geheim", 200},
		{"/api/state", "127.0.0.1:4711", "", 403},
		{"/api/sd/write", "127.0.0.1:4711", "falsch", 403},
		{"/api/helper/task", "127.0.0.1:4711", "geheim", 403},
		{"/api/selfupdate", "127.0.0.1:4711", "geheim", 403},
		{"/api/air/file", "127.0.0.1:4711", "geheim", 400}, // nothing built yet
		{"/api/uncrashed/list", "127.0.0.1:4711", "geheim", 403},
		{"/api/p1/install", "127.0.0.1:4711", "geheim", 403},
		{"/api/p1/unit", "127.0.0.1:4711", "geheim", 400}, // the page asks before it writes a P1
	} {
		if got := ask(c.path, c.host, c.tok); got != c.code {
			t.Errorf("%s %s %q: %d, want %d", c.host, c.path, c.tok, got, c.code)
		}
	}
}

// With the beta switch off the phone does the P1 HD VRX if it is released (web/freigabe.js), and no other P1.
func TestHandyReleased(t *testing.T) {
	switchedOff(t, nil)
	token = "geheim"
	h := handyRoutes(4711)
	for board, ok := range map[string]bool{"p1-gnd": released["p1-gnd"], "p1-air": false, "p1-aio": false, "avrx": false, "vr04": false} {
		for _, path := range []string{"/api/p1/detect", "/api/p1/unit", "/api/p1/build", "/api/p1/firmware?board=" + board} {
			r := httptest.NewRequest("POST", "http://127.0.0.1:4711"+path, strings.NewReader(`{"board":"`+board+`"}`))
			r.Header.Set("X-Token", token)
			w := httptest.NewRecorder()
			if ok && path == "/api/p1/detect" {
				continue // asks Android
			}
			h.ServeHTTP(w, r)
			if strings.Contains(w.Body.String(), "noch Beta") == ok && !(ok && path == "/api/p1/build") || w.Code == 403 {
				t.Error(board, path, w.Code, w.Body.String())
			}
		}
	}
}

// Both pages are hidden until they are in their language, load nothing from elsewhere
// and hold no script of their own, which handyRoutes' rules would not run.
func TestHandyPages(t *testing.T) {
	unit, err := unitPage()
	if err != nil {
		t.Fatal(err)
	}
	card, _ := webFS.ReadFile("web/handy.html")
	css, _ := webFS.ReadFile("web/handy.css")
	for name, s := range map[string]string{"geraete.html": string(unit), "handy.html": string(card) + string(css)} {
		if strings.Contains(s, "<script>") || strings.Contains(s, "googleapis") || strings.Contains(s, "gstatic") {
			t.Error(name, "script inside or fonts from elsewhere")
		}
		if !strings.Contains(s, `<script src="bereit.js">`) || strings.Count(s, " body>*{visibility:hidden}") != 1 {
			t.Error(name, "is not hidden at first")
		}
		for _, m := range regexp.MustCompile(`url\((fonts/[^)]+)\)`).FindAllStringSubmatch(s, -1) {
			if _, err := webFS.ReadFile("web/" + m[1]); err != nil {
				t.Error(name, err)
			}
		}
	}
	for l := range uiLangs { // the list is there before any script has run
		if !strings.Contains(string(card), `<option value="`+l+`">`) {
			t.Error("handy.html: not in the list:", l)
		}
	}
	if !strings.Contains(string(unit), ":root:not(.unit) body>*") {
		t.Error("geraete.html shows before geraete.js is done")
	}
}

func TestHandyPrivate(t *testing.T) {
	token = "geheim"
	got := private(`open /storage/emulated/0/Download/Max Muster.mp4: no; read tcp 192.168.1.5:4000->[2a02:8108::1]:443: x https://a.example/f.zip?sig=abc geheim`)
	for _, s := range []string{"Max", "192.168", "2a02", "sig", "geheim"} {
		if strings.Contains(got, s) {
			t.Errorf("%s in %q", s, got)
		}
	}
}

// The app goes by the version in its file name, the PC by the release's: which version is offered.
func TestAppVersion(t *testing.T) {
	defer func(p bool, f func(string) bool) { onPhone, isPatcher, rels = p, f, nil }(onPhone, isPatcher)
	type rl struct{ tag, app string }
	for _, c := range []struct {
		what, have string
		beta       bool
		list       []rl // newest first, as GitHub sends them
		app, pc    string
	}{
		{"its own release", "2.0", false, []rl{{"v2.0", "2.0"}}, "", ""},
		{"its own release, switch on", "2.0", true, []rl{{"v2.0", "2.0"}, {"v1.12.8.1", "1.12.8.1"}}, "", ""},
		{"an old app in a newer release", "1.12.8.1", false, []rl{{"v2.0", "1.12.8.1"}}, "", "v2.0"},
		{"an even older one", "2.0", false, []rl{{"v2.1", "1.12.8.1"}}, "", "v2.1"},
		{"a newer app", "1.12.8.1", false, []rl{{"v2.0", "2.0"}}, "v2.0", "v2.0"},
		{"a newer app with a version of its own", "2.0", false, []rl{{"v2.1", "2.0.1"}}, "v2.0.1", "v2.1"},
		{"a newer app in the release of the same version", "2.0", false, []rl{{"v2.0", "2.0.0.1"}}, "v2.0.0.1", ""},
		{"no app in the release", "1.12.8.1", false, []rl{{"v2.0", ""}}, "", "v2.0"},
		{"no app in the newest, switch on", "1.12.8", true, []rl{{"v2.1", ""}, {"v2.0", "2.0"}, {"v1.12.8.1", "1.12.8.1"}}, "v2.0", "v2.1"},
		{"the best app is not in the newest release", "1.12.8", true, []rl{{"v2.1", "1.12.8.1"}, {"v2.0", "2.0"}}, "v2.0", "v2.1"},
		{"a beta, switch off", "1.12.8.1", false, []rl{{"v2.0-beta1", "2.0-beta1"}, {"v1.12.8.1", "1.12.8.1"}}, "", ""},
		{"a beta, switch on", "1.12.8.1", true, []rl{{"v2.0-beta1", "2.0-beta1"}, {"v1.12.8.1", "1.12.8.1"}}, "v2.0-beta1", "v2.0-beta1"},
		{"the beta of the version there is", "2.0", true, []rl{{"v2.0-beta1", "2.0-beta1"}, {"v2.0", "2.0"}}, "", ""},
		{"beta to finished", "2.0-beta1", false, []rl{{"v2.0", "2.0"}}, "v2.0", "v2.0"},
		{"beta to beta", "2.0-beta1", true, []rl{{"v2.0-beta2", "2.0-beta2"}, {"v2.0-beta1", "2.0-beta1"}}, "v2.0-beta2", "v2.0-beta2"},
		{"four figures", "1.12.8", false, []rl{{"v1.12.8.1", "1.12.8.1"}}, "v1.12.8.1", "v1.12.8.1"},
		{"four figures, a beta", "1.12.8.1", true, []rl{{"v1.12.8.2-beta1", "1.12.8.2-beta1"}, {"v1.12.8.1", "1.12.8.1"}}, "v1.12.8.2-beta1", "v1.12.8.2-beta1"},
		{"an old beta", "1.12.5-beta1", false, []rl{{"v2.0", "2.0"}}, "v2.0", "v2.0"},
		{"a name without a version", "1.12.8.1", false, []rl{{"v2.0", "?"}}, "", "v2.0"},
	} {
		for _, turned := range []bool{false, true} {
			var l []*Release
			for i, x := range c.list {
				r := &Release{Tag: x.tag, Prerelease: strings.Contains(x.tag, "-"), Published: fmt.Sprintf("2026-12-%02dT00:00:00Z", 28-i), Assets: []Asset{{Name: "PandoraOS-Patcher.exe"}}}
				switch x.app {
				case "":
				case "?":
					r.Assets = append(r.Assets, Asset{Name: "PandoraOS-Patcher.apk"})
				default:
					r.Assets = append(r.Assets, Asset{Name: "PandoraOS-Patcher-Android-" + x.app + ".apk"})
				}
				if r.Prerelease && !c.beta {
					continue // fetchReleases leaves them out
				}
				l = append(l, r)
			}
			if turned {
				slices.Reverse(l)
			}
			rels = l
			for _, phone := range []bool{true, false} {
				onPhone, isPatcher = phone, isApp
				want := c.app
				if !phone {
					t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
					isPatcher, want = func(n string) bool { return n == patcherAsset }, c.pc
				}
				got := ""
				if r, a := patcherUpdateFor(c.have); a != nil {
					got = patcherTag(r, a)
				}
				if got != want {
					t.Errorf("%s (phone %v, turned %v): offered %q, want %q", c.what, phone, turned, got, want)
				}
			}
		}
	}
}

// The release holds the PC's patcher and the app: each finds its own.
func TestAppUpdate(t *testing.T) {
	defer func(p bool, f func(string) bool) { onPhone, isPatcher, rels = p, f, nil }(onPhone, isPatcher)
	app, exe := "PandoraOS-Patcher-Android-1.12.5-beta3.apk", "PandoraOS-Patcher.exe"
	rels = []*Release{{Tag: "v1.12.5-beta3", Prerelease: true, Assets: []Asset{{Name: exe}, {Name: app}, {Name: "PandoraOS-Patcher-1.12.5-beta3-Quellcode.tar.gz"}}}}
	onPhone, isPatcher = true, isApp
	if _, a := patcherUpdateFor("1.12.5-beta2"); a == nil || a.Name != app {
		t.Error("app:", a)
	}
	if _, a := patcherUpdateFor("1.12.5-beta3"); a != nil {
		t.Error("offered its own version")
	}
	onPhone = false
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	isPatcher = func(n string) bool { return n == exe }
	if _, a := patcherUpdateFor("1.12.5-beta2"); a == nil || a.Name != exe {
		t.Error("PC:", a)
	}
}

// The devices for the PC alone: not on offer, and the program does nothing for them.
func TestPCOnly(t *testing.T) {
	a, b, s, p := maps.Clone(assetRe), maps.Clone(p1Boards), maps.Clone(skyBoards), maps.Clone(p1Bases)
	ask := p1UnitAsk
	defer func(on bool) {
		assetRe, p1Boards, skyBoards, p1Bases, p1UnitAsk = a, b, s, p, ask
		beta.Store(on)
	}(beta.Load())
	noPCDevices()
	beta.Store(true)
	for _, d := range pcOnly {
		if assetRe[d] != nil {
			t.Error("on offer:", d)
		}
		q := func() *strings.Reader { return strings.NewReader(`{"board":"` + d + `","file":"x.pandora-p1"}`) }
		if _, err := apiP1Detect(httptest.NewRecorder(), httptest.NewRequest("POST", "/", q())); err == nil {
			t.Error("detect:", d)
		}
		if _, err := apiP1Build(httptest.NewRecorder(), httptest.NewRequest("POST", "/", q())); err == nil {
			t.Error("build:", d)
		}
		if _, err := apiP1Prepare(httptest.NewRecorder(), httptest.NewRequest("POST", "/", q())); err == nil {
			t.Error("prepare:", d)
		}
	}
	for _, d := range []string{"p1-gnd", "p1-air", "p1-aio", "avrx", "nexus", "air", "sd"} {
		if assetRe[d] == nil {
			t.Error("gone:", d)
		}
	}
}

// A card whose files cannot be read is not an empty card.
func TestHandyBackupResult(t *testing.T) {
	for _, c := range []struct {
		files, missed int
		text, err     string
	}{{0, 0, "Keine Dateien auf der Karte", ""}, {0, 2, "", errNoneRead.Error()}, {3, 1, "3 Dateien gesichert", ""}} {
		j := &Job{Missed: c.missed}
		if j.backedUp(c.files, "/d"); j.Text != c.text || j.Error != c.err || (j.Result != "") != (c.files > 0) {
			t.Errorf("%d read, %d missed: %q %q %q", c.files, c.missed, j.Text, j.Error, j.Result)
		}
	}
}
