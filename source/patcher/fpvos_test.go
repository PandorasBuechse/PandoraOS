// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// A recipe of format 2: most of the image out of fpvOS's packed one.
type fpvosCase struct {
	recipe      string
	packed, img []byte
	name        string
}

func newFpvosCase(t *testing.T, format int) *fpvosCase {
	rnd := rand.New(rand.NewSource(5))
	base := make([]byte, 10<<20+777) // three parts of 4 MiB
	rnd.Read(base[:300<<10])
	rnd.Read(base[4<<20-5000 : 4<<20+5000])
	rnd.Read(base[10<<20:])
	var z bytes.Buffer
	w, err := xz.NewWriter(&z)
	if err != nil {
		t.Fatal(err)
	}
	w.Write(base)
	w.Close()
	img := make([]byte, 9<<20)
	rnd.Read(img[2<<20 : 2<<20+4000]) // ours
	skel := bytes.Clone(img)
	fills := []Fill{ // not in the order of the source, one piece used twice, one over the edge of a part
		{O: 8 << 20, N: 700, SO: 10<<20 + 77},
		{O: 5 << 20, N: 10000, SO: 4<<20 - 5000},
		{O: 0, N: 300 << 10, SO: 0},
		{O: 7 << 20, N: 5000, SO: 100},
	}
	for i := range fills {
		fills[i].S, fills[i].M = "fpvos.vrx", "copy"
		copy(img[fills[i].O:], base[fills[i].SO:fills[i].SO+fills[i].N])
	}
	r := Recipe{Format: format, Kind: "vrx", Name: "PandoraOS-Test-VRXPro.img", Fills: fills,
		Sources: map[string]RecipeSource{"fpvos.vrx": {Kind: "fpvos", Path: "fpvos-test.img.xz", SHA256: sha256hex(z.Bytes()), Size: int64(z.Len())}}}
	r.Out.Size, r.Out.SHA256 = int64(len(img)), sha256hex(img)
	js, _ := json.Marshal(r)
	e, _ := zstd.NewWriter(nil)
	b := binary.LittleEndian.AppendUint32([]byte("PNDR1\n"), uint32(len(js)))
	p := filepath.Join(t.TempDir(), "PandoraOS-Test-VRXPro.pandora")
	if err := os.WriteFile(p, e.EncodeAll(skel, append(b, js...)), 0o644); err != nil {
		t.Fatal(err)
	}
	return &fpvosCase{p, z.Bytes(), img, "fpvos-test.img.xz"}
}

func (c *fpvosCase) build(t *testing.T, url, cache, out string) ([]string, error) {
	r, err := readRecipe(c.recipe)
	if err != nil {
		t.Fatal(err)
	}
	s := r.Sources["fpvos.vrx"]
	s.URL = url
	r.Sources["fpvos.vrx"] = s
	var bar []string
	err = r.assemble("", cache, out, func(p string, d, n int64) {
		if d < 0 || n > 0 && d > n {
			t.Error("bar", p, d, n)
		}
		if len(bar) == 0 || bar[len(bar)-1] != p {
			bar = append(bar, p)
		}
	})
	b, e := os.ReadFile(out)
	if err == nil && !bytes.Equal(b, c.img) {
		t.Error("not the image that was tested")
	}
	if err != nil && e == nil {
		t.Error("an image in spite of the error")
	}
	if _, e := os.Stat(out + ".part"); e == nil {
		t.Error("a half image stays behind")
	}
	return bar, err
}

func TestFpvosBase(t *testing.T) {
	if alone(t) {
		return
	}
	op := fetchPause
	fetchPause = time.Millisecond
	defer func() { fetchPause = op }()
	c := newFpvosCase(t, 2)
	mode, asked, ranges := "", 0, []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		ranges = append(ranges, r.Header.Get("Range"))
		switch mode {
		case "404":
			w.WriteHeader(404)
			return
		case "wrong":
			w.Write(append([]byte("X"), c.packed[1:]...))
			return
		case "cut": // the line breaks once in the middle
			mode = ""
			w.Header().Set("Content-Length", fmt.Sprint(len(c.packed)))
			w.Write(c.packed[:len(c.packed)/2])
			return
		case "dead": // it breaks every time
			w.Header().Set("Content-Length", fmt.Sprint(len(c.packed)))
			return
		}
		http.ServeContent(w, r, "x", time.Time{}, bytes.NewReader(c.packed))
	}))
	defer srv.Close()
	out := func() string { return filepath.Join(t.TempDir(), "x.img") }

	cache := t.TempDir()
	bar, err := c.build(t, srv.URL, cache, out())
	if all := strings.Join(bar, "|"); err != nil || !strings.Contains(all, loadFpvos) || !strings.Contains(all, unpackFpvos) {
		t.Error("good:", err, all)
	}
	if artOf(loadFpvos) != "laden" || artOf(unpackFpvos) != "bauen" {
		t.Error("bar's kind")
	}
	asked = 0
	if _, err = c.build(t, "http://127.0.0.1:1/", cache, out()); err != nil || asked != 0 {
		t.Error("from the cache, without the net:", err, asked)
	}
	// broken in the cache: fetched again
	p := filepath.Join(cache, "fpvos", c.name)
	os.WriteFile(p, c.packed[:1000], 0o644)
	if _, err = c.build(t, srv.URL, cache, out()); err != nil || asked != 1 {
		t.Error("broken in the cache:", err, asked)
	}

	mode = "wrong"
	if _, err = c.build(t, srv.URL, t.TempDir(), out()); err == nil || !strings.Contains(err.Error(), "Prüfsumme") {
		t.Error("wrong checksum:", err)
	}
	mode = "404"
	if _, err = c.build(t, srv.URL, t.TempDir(), out()); err == nil || !strings.HasPrefix(err.Error(), "Die Grunddatei von fpvOS ist nicht ladbar. Wer sie schon hat") || !strings.HasSuffix(err.Error(), c.name) {
		t.Error("404:", err)
	}
	mode, ranges = "cut", nil
	if _, err = c.build(t, srv.URL, t.TempDir(), out()); err != nil || len(ranges) != 2 || !strings.HasPrefix(ranges[1], "bytes=") {
		t.Error("goes on where the line broke:", err, ranges)
	}
	mode = "dead"
	if _, err = c.build(t, srv.URL, t.TempDir(), out()); err == nil || !strings.Contains(err.Error(), "Internetverbindung prüfen") {
		t.Error("broken off:", err)
	}
	mode = ""

	// no room: while it is loaded, and while the image is put together
	free := full(t, 100<<10)
	_, err = c.build(t, srv.URL, t.TempDir(), out())
	free()
	if err == nil || plainErr(err) != errFull {
		t.Error("full while loading:", err)
	}
	free = full(t, 6<<20)
	_, err = c.build(t, "http://127.0.0.1:1/", cache, out())
	free()
	if err == nil || plainErr(err) != errFull {
		t.Error("full while building:", err)
	}
}

func TestFpvosFillsRange(t *testing.T) {
	c := newFpvosCase(t, 2)
	p := filepath.Join(t.TempDir(), c.name)
	os.WriteFile(p, c.packed, 0o644)
	f, err := os.Create(filepath.Join(t.TempDir(), "x"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, l := range []Fill{{O: -1, N: 5, M: "copy"}, {O: 95, N: 6, M: "copy"}, {O: 0, N: 0, M: "copy"}, {O: 0, N: 5, SO: -1, M: "copy"},
		{O: 0, N: 5, M: "zlib"}, {O: 0, N: 5, SO: 10<<20 + 775, M: "copy"}, {O: 0, N: 5, SO: 99 << 20, M: "copy"}} {
		if err := fpvosFills(p, []Fill{l}, f, 100, func(int64, int64) {}); err == nil {
			t.Error("taken:", l)
		}
	}
	os.WriteFile(p, c.packed[:len(c.packed)/2], 0o644)
	if err := fpvosFills(p, []Fill{{O: 0, N: 5, SO: 10 << 20, M: "copy"}}, f, 100, func(int64, int64) {}); err == nil {
		t.Error("half a file taken")
	}
}

// The numbers of the recipe: 1 as ever, 2 for this one, anything else is for a newer patcher.
func TestRecipeFormat(t *testing.T) {
	for f, ok := range map[int]bool{0: false, 1: true, 2: true, 3: false} {
		if _, err := readRecipe(newFpvosCase(t, f).recipe); (err == nil) != ok {
			t.Error(f, err)
		}
	}
	_, err := readRecipe(newFpvosCase(t, 3).recipe)
	if err == nil || !strings.Contains(err.Error(), "neueren Patcher") || errors.Is(err, errDeadAvrx) {
		t.Error(err)
	}
}
