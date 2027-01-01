// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Caddx's image and our recipe and image are not in the repository:
// NEXUS_CADDX, NEXUS_REZEPT, NEXUS_IMAGE name them.
func nexusFile(t *testing.T, env string) []byte {
	p := os.Getenv(env)
	if p == "" {
		t.Skip(env + " not set")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func nexusZip(t *testing.T, member string, b []byte) []byte {
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	f, _ := w.Create("Ascent_V18.21.18/Ascent_G_Gnd_18_21_18.img")
	f.Write(bytes.Repeat([]byte("goggle"), 1<<20))
	f, _ = w.Create(member)
	f.Write(b)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return z.Bytes()
}

func nexusServe(t *testing.T, h http.HandlerFunc) {
	s := httptest.NewServer(h)
	old, pause, tries := nexusLinks, fetchPause, fetchTries
	fetchPause, fetchTries = time.Millisecond, 3
	nexusLinks = nil
	for _, m := range []string{"/18", "/17"} {
		nexusLinks = append(nexusLinks, struct{ url, member string }{s.URL + m, "Ascent_V18.21.18/Ascent_H_Sky_18_21_18.img"})
	}
	t.Cleanup(func() { s.Close(); nexusLinks, fetchPause, fetchTries = old, pause, tries })
	t.Setenv("TMPDIR", t.TempDir())                                            // the cache
	if b, err := os.ReadFile(work("legal/hisi/libs.tgz")); err == nil { // not from the net
		os.MkdirAll(filepath.Join(cacheDir(), "quellen"), 0o755)
		os.WriteFile(filepath.Join(cacheDir(), "quellen", sha256hex(b)), b, 0o644)
	}
	t.Setenv("PATCHER_NO_CADDX_DOWNLOAD", "")
}

// Only the pieces with the image are fetched, a broken line is tried again, and the
// second link is taken when the first one is of no use.
func TestNexusStockOverRanges(t *testing.T) {
	b := nexusFile(t, "NEXUS_CADDX")
	z := nexusZip(t, "Ascent_V18.21.18/Ascent_H_Sky_18_21_18.img", b)
	n, asked := 0, 0
	nexusServe(t, func(w http.ResponseWriter, r *http.Request) {
		asked++
		if r.URL.Path == "/18" { // Google's page instead of the file
			w.Write([]byte("<html>"))
			return
		}
		if n++; n%4 == 2 {
			w.WriteHeader(503)
			return
		}
		http.ServeContent(w, r, "x.zip", time.Time{}, bytes.NewReader(z))
	})
	got, err := nexusStock(func(int64, int64) {})
	if err != nil || sha256hex(got) != nexusStockSHA {
		t.Fatal(err)
	}
	asked = 0
	if _, err := nexusStock(func(int64, int64) {}); err != nil || asked != 0 {
		t.Fatal("not kept", err, asked)
	}
}

func TestNexusStockRefused(t *testing.T) {
	bad := nexusZip(t, "Ascent_V18.21.18/Ascent_H_Sky_18_21_18.img", make([]byte, nexusStockSize))
	nexusServe(t, func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "x.zip", time.Time{}, bytes.NewReader(bad))
	})
	if _, err := nexusStock(func(int64, int64) {}); err != errNexusZip {
		t.Fatal(err)
	}
	if _, err := os.Stat(nexusStockPath()); err == nil {
		t.Fatal("a wrong image was kept")
	}
}

func badOnes(v AirVerdict) string {
	s := ""
	for _, c := range v.Checks {
		if !c.OK {
			s += c.Name + ","
		}
	}
	return s
}

func TestNexusBuildAndChecks(t *testing.T) {
	stock, img := nexusFile(t, "NEXUS_CADDX"), nexusFile(t, "NEXUS_IMAGE")
	z := nexusZip(t, "Ascent_V18.21.18/Ascent_H_Sky_18_21_18.img", stock)
	nexusServe(t, func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "x.zip", time.Time{}, bytes.NewReader(z))
	})
	var said []string
	say := sayer(func(art, text string, d, n int64) {
		if len(said) == 0 || said[len(said)-1] != art+": "+text {
			said = append(said, art+": "+text)
		}
	})
	s, err := nexusMake(os.Getenv("NEXUS_REZEPT"), say)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(s.Path); !bytes.Equal(b, img) {
		t.Fatal("not bit for bit the image")
	}
	t.Log(strings.Join(said, "\n"))
	if v := checkNexusImage(img); !v.OK || !strings.HasPrefix(v.App, "PandoraOS Air") {
		t.Fatal(badOnes(v), v.App)
	}
	if s, err = nexusMakeStock(say); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(s.Path); checkNexusImage(b).App != airStock || b[0x15] != 0 || b[0x21] != 0 || !bytes.Equal(b[0x22:], stock[0x22:]) {
		t.Fatal("the way back is not Caddx's image")
	}
	// what must not get through
	crc := func(b []byte) []byte { binary.LittleEndian.PutUint32(b[0x70:], crc32.ChecksumIEEE(b[0x80:])); return b }
	alter := func(f func(b []byte)) []byte { b := append([]byte(nil), img...); f(b); return crc(b) }
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"boot loader marked":     {alter(func(b []byte) { b[0x15] = 1 }), "Bootlader,"},
		"environment marked":     {alter(func(b []byte) { b[0x21] = 1 }), "Bootlader,"},
		"another kernel":         {alter(func(b []byte) { b[600000] ^= 1 }), "Kernel und System,"},
		"no trial start":         {alter(func(b []byte) { copy(b[bytes.Index(b, []byte("trial-boot")):], "trial-boox") }), "Probestart,"},
		"Caddx's, loader marked": {stock, "Bootlader,"},
		"cut off":                {img[:len(img)-ubiPEB], "Größe im Kopf,"},
	} {
		if v := checkNexusImage(c.b); v.OK || !strings.Contains(badOnes(v), c.want) {
			t.Errorf("%s: %v %s", name, v.OK, badOnes(v))
		}
	}
	if v := checkAirImage("Ascent_H_Sky_18_21_17.img", img); v.OK || badOnes(v) != "Modell," {
		t.Error("the Nexus's image passes for the Lite+:", badOnes(v))
	}
	if p := os.Getenv("LITE_IMAGE"); p != "" {
		b, _ := os.ReadFile(p)
		if v := checkNexusImage(b); v.OK || !checkAirImage("Ascent_H_Sky_18_21_10.img", b).OK {
			t.Error("the Lite+'s image:", badOnes(v))
		}
	}
}

func TestNexusRecipeKinds(t *testing.T) {
	p := os.Getenv("NEXUS_REZEPT")
	if p == "" {
		t.Skip("NEXUS_REZEPT not set")
	}
	for _, what := range []string{"sd", "air"} { // chosen by hand in another box
		j := &Job{}
		buildJob(j, what, p, "file", "")
		if j.Error != "diese Rezeptdatei ist für ein anderes Gerät" {
			t.Error(what, j.Error)
		}
	}
	if vrxRe.MatchString("PandoraOS-Nexus-1.13.pandora") || airRe.MatchString("PandoraOS-Nexus-1.13.pandora") || !nexusRe.MatchString("PandoraOS-Nexus-1.13.pandora") {
		t.Error("asset names")
	}
}

func TestCutPieces(t *testing.T) {
	b, err := cutPieces([]byte("abcdef"), 8, [][3]int64{{1, 2, 3}, {6, 0, 2}})
	if err != nil || string(b) != "\x00cde\x00\x00ab" {
		t.Fatal(b, err)
	}
	for _, p := range [][3]int64{{6, 0, 3}, {0, 4, 3}, {-1, 0, 1}, {0, -1, 1}, {0, 0, 0}, {0, 1 << 62, 1 << 62}} {
		if _, err := cutPieces([]byte("abcdef"), 8, [][3]int64{p}); err == nil {
			t.Error(p)
		}
	}
}

// The package that never got a radio link on a real X5S: not on offer, whichever release carries it, with the switch
// on or off. A later one is.
func TestNexusDeadPackage(t *testing.T) {
	mu.Lock()
	defer mu.Unlock()
	or, orl, oa, ob, on := rel, rels, airRels, beta.Load(), airNew.Load()
	defer func() { rel, rels, airRels = or, orl, oa; beta.Store(ob); airNew.Store(on) }()
	b2 := &Release{Tag: "v1.12.5-beta2", Prerelease: true, Assets: []Asset{{Name: deadNexus, Size: 1}, {Name: "PandoraOS-Air-1.14.pandora", Size: 1}}}
	next := &Release{Tag: "v2.1-beta1", Prerelease: true, Assets: []Asset{{Name: "PandoraOS-Nexus-1.15.pandora", Size: 1}}}
	for _, sw := range []bool{true, false} {
		beta.Store(sw)
		airNew.Store(!sw)
		rel, rels, airRels = nil, []*Release{b2}, []*Release{b2}
		if o := options("nexus"); len(o) != 0 {
			t.Error(sw, "on offer:", o)
		}
		if _, _, err := pickRelease("nexus", b2.Tag); err == nil {
			t.Error(sw, "taken by its tag")
		}
		if o := options("air"); len(o) != 1 {
			t.Error(sw, "the Air package of the same release is gone:", o)
		}
		rels, airRels = []*Release{next, b2}, []*Release{next, b2}
		if o := options("nexus"); len(o) != 1 || o[0].Tag != next.Tag {
			t.Error(sw, "with a later one:", o)
		}
	}
}
