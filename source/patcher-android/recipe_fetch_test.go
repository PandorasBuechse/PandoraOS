// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The HiSilicon libraries (also those that are an edit of the SDK's) come from the
// net by themselves: with a bar, and with a plain sentence when there is no net.
// PATCHER_TEST_AIR=recipe PATCHER_TEST_HISI=the SDK package PATCHER_TEST_ZIP=Caddx zip:
// the whole image as well.
func TestFetchSources(t *testing.T) {
	op := fetchPause
	fetchPause = time.Millisecond
	defer func() { fetchPause = op }()
	air, hisi, zp := os.Getenv("PATCHER_TEST_AIR"), os.Getenv("PATCHER_TEST_HISI"), os.Getenv("PATCHER_TEST_ZIP")
	if air == "" || hisi == "" || zp == "" {
		t.Skip("PATCHER_TEST_AIR / PATCHER_TEST_HISI / PATCHER_TEST_ZIP not set")
	}
	pack, err := os.ReadFile(hisi)
	if err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int32
	var mode atomic.Value
	mode.Store("")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		switch mode.Load() {
		case "404":
			w.WriteHeader(404)
		case "damaged":
			w.Write(append([]byte("X"), pack[1:]...))
		default:
			http.ServeFile(w, r, hisi)
		}
	}))
	defer s.Close()
	build := func(cache string, url string) ([]string, string, error) {
		r, err := readRecipe(air)
		if err != nil {
			t.Fatal(err)
		}
		hs := r.Sources["hisi.tgz"]
		hs.URL = url
		r.Sources["hisi.tgz"] = hs
		var bar []string
		out := filepath.Join(t.TempDir(), r.Name)
		err = r.assemble(zp, cache, out, func(p string, d, n int64) {
			if strings.HasPrefix(p, "Lade ") {
				if n != 0 && d > n || n != 0 && n != int64(len(pack)) {
					t.Error("progress", d, n)
				}
				if d == n && n > 0 {
					p += " 100 %"
				}
			}
			if len(bar) == 0 || bar[len(bar)-1] != p {
				bar = append(bar, p)
			}
		})
		if err == nil && sha256File(out) != r.Out.SHA256 {
			t.Error("not the image that was tested")
		}
		if _, e := os.Stat(out); err != nil && e == nil {
			t.Error("an image in spite of the error")
		}
		return bar, out, err
	}
	cache := t.TempDir()
	bar, _, err := build(cache, s.URL)
	if all := strings.Join(bar, "|"); err != nil || asked.Load() != 1 || !strings.Contains(all, "Lade die HiSilicon-Bibliotheken 100 %|Prüfe die Caddx-Firmware …") {
		t.Fatal(err, asked.Load(), all)
	}
	if _, _, err = build(cache, "http://127.0.0.1:1/"); err != nil || asked.Load() != 1 {
		t.Error("the second time without the net:", err)
	}
	for m, want := range map[string]string{"404": "HiSilicon-Bibliotheken nicht ladbar: Download fehlgeschlagen: 404", "damaged": "HiSilicon-Bibliotheken nicht ladbar: Prüfsumme"} {
		mode.Store(m)
		if _, _, err = build(t.TempDir(), s.URL); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Error(m, err)
		}
	}
	for _, u := range []string{"http://127.0.0.1:1/x", "http://no-such-host.invalid/x"} {
		if _, _, err = build(t.TempDir(), u); err == nil || err.Error() != "Die HiSilicon-Bibliotheken konnte der Patcher nicht laden. Internetverbindung prüfen und nochmal versuchen." {
			t.Error("offline:", err)
		}
	}
}
