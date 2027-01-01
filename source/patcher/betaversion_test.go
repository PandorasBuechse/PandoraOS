// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// The beta patcher is 1.12.4-beta1, its release v1.12.4-beta: who is offered
// which patcher, and do tag, file names and addresses fit together?
func TestBetaPatcher(t *testing.T) {
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	exe := func(tag string, pre bool) *Release {
		return &Release{Tag: tag, Prerelease: pre, Published: tag, Assets: []Asset{{Name: patcherAsset, Size: 1}}}
	}
	old, beta1, beta2, final := exe("v1.12.3", false), exe("v1.12.4-beta", true), exe("v1.12.4-beta2", true), exe("v1.12.4", false)
	for _, c := range []struct {
		what, have string
		rels       []*Release // as loadRelease leaves them: without the switch only the newest stable one
		want       string
	}{
		{"1.12.3, switch off", "1.12.3", []*Release{old}, ""},
		{"1.12.3, switch on", "1.12.3", []*Release{beta1, old}, "v1.12.4-beta"},
		{"beta1, its own release", "1.12.4-beta1", []*Release{beta1, old}, ""},
		{"beta1, switch off, 1.12.3 is the stable one", "1.12.4-beta1", []*Release{old}, ""},
		{"beta1, beta2 is out", "1.12.4-beta1", []*Release{beta2, beta1, old}, "v1.12.4-beta2"},
		{"beta1, beta2 is out, switch off", "1.12.4-beta1", []*Release{old}, ""},
		{"beta1, 1.12.4 is out, switch off", "1.12.4-beta1", []*Release{final}, "v1.12.4"},
		{"beta1, 1.12.4 is out, switch on", "1.12.4-beta1", []*Release{final, beta2, beta1, old}, "v1.12.4"},
		{"1.12.4, switch off", "1.12.4", []*Release{final}, ""},
		{"1.12.4, switch on", "1.12.4", []*Release{final, beta2, beta1, old}, ""},
	} {
		rels = c.rels
		got := ""
		if r, _ := patcherUpdateFor(c.have); r != nil {
			got = r.Tag
		}
		if got != c.want {
			t.Errorf("%s: offered %q, want %q", c.what, got, c.want)
		}
	}
	rels = nil
}

func TestBetaRelease(t *testing.T) {
	files := map[string]string{}
	for _, n := range []string{"PandoraOS-1.12.4-beta-VRXPro.pandora", "PandoraOS-Air-1.12.4-beta.pandora", "PandoraOS-1.12.4-beta-P1-HD-VRX.pandora-p1",
		"PandoraOS-1.12.4-beta-VR04-HD.pandora-p1", "PandoraOS-1.12.4-beta-VR04-HD-Pro.pandora-p1",
		"PandoraOS-1.12.4-beta-P1-Air.pandora-p1", "PandoraOS-1.12.4-beta-SteadyDigital.pandora-p1", "PandoraOS-1.12.4-beta-Draco.pandora-p1",
		"PandoraOS-1.12.4-beta-P1-AIO.pandora-p1",
		"PandoraOS-1.12.4-beta-AscentVRX.pandora-p1", "PandoraOS-1.12.4-beta-AscentGoggles.pandora-p1", "PandoraOS-1.12.4-beta-AscentGoggles-Spectator.pandora-p1", "PandoraOS-Nexus-1.12.4-beta.pandora", patcherAsset} {
		files[n] = "content of " + n
	}
	var asked []string
	mux := http.NewServeMux()
	s := httptest.NewServer(mux)
	defer s.Close()
	const dir = "/PandorasBuechse/PandoraOS/releases/download/v1.12.4-beta/" // GitHub's address for the tag
	var sums strings.Builder
	assets := []map[string]any{}
	for n, b := range files {
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256([]byte(b)), n)
		assets = append(assets, map[string]any{"name": n, "size": len(b), "browser_download_url": s.URL + dir + n})
	}
	files["SHA256SUMS.txt"] = sums.String()
	assets = append(assets, map[string]any{"name": "SHA256SUMS.txt", "size": sums.Len(), "browser_download_url": s.URL + dir + "SHA256SUMS.txt"})
	mux.HandleFunc(dir, func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		b, ok := files[strings.TrimPrefix(r.URL.Path, dir)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, b)
	})
	mux.HandleFunc("/all", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{
			{"tag_name": "v1.12.3", "published_at": "2026-12-23", "assets": []any{}},
			{"tag_name": "v1.12.4-beta", "prerelease": true, "published_at": "2026-12-25", "assets": assets}})
	})
	t.Setenv("PATCHER_RELEASES_API", s.URL+"/all")
	r, l, err := fetchReleases(true)
	if err != nil || r == nil || r.Tag != "v1.12.3" || len(l) != 2 || l[0].Tag != "v1.12.4-beta" {
		t.Fatal(r, l, err)
	}
	rel, rels = r, l
	defer func() { rel, rels = nil, nil }()
	newLoad()
	cache := t.TempDir()
	for what := range assetRe {
		if checkOnly[what] { // nurpruefen_test.go
			continue
		}
		var o *Option
		for _, x := range options(what) {
			if !x.Local && o == nil {
				o = &x
			}
		}
		if o == nil || !o.Beta || o.Tag != "v1.12.4-beta" {
			t.Errorf("%s: not offered: %+v", what, o)
			continue
		}
		rl, a, err := pickRelease(what, o.Tag)
		if err != nil {
			t.Error(what, err)
			continue
		}
		p, err := rl.download(a, cache, func(int64, int64) {})
		if err != nil || filepath.Base(p) != a.Name || filepath.Base(filepath.Dir(p)) != "v1.12.4-beta" {
			t.Error(what, p, err)
		}
	}
	for _, p := range asked {
		if !strings.HasPrefix(p, dir) {
			t.Error("asked for", p)
		}
	}
}
