// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v1.6.1", "1.6", true}, {"v1.6", "1.6", false}, {"1.6", "1.6.1", false},
		{"v1.10", "1.9", true}, {"v2.0", "1.9.9", true}, {"PandoraOS 1.7", "1.6", true},
		{"v1.12.5", "1.12.5-beta2", true}, {"v1.12.5-beta10", "1.12.5-beta2", true}, {"v1.12.5-beta1", "1.12.5", false}, {"v1.12.5-beta1", "1.12.5-beta1", false}, {"v1.12.5-beta1", "1.12.4", true},
		{"v1.12.6-beta1", "1.12.6-beta2-app-vorab", false}, {"v1.12.6-beta2", "1.12.6-beta2-app-vorab", true}, {"1.12.6-beta2-app-vorab", "1.12.6-beta1", true},
		{"v1.12.6-beta1", "1.12.5", true}, {"v1.12.5", "1.12.6-beta1", false}, {"v1.12.5-beta3", "1.12.6-beta1", false}, {"v1.12.6", "1.12.6-beta1", true},
		{"v1.6.1-rc2", "1.6", true}, {"", "1.6", false}, {"latest", "1.6", false},
	}
	for _, c := range cases {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}

// A release for the VRX alone, without a patcher or with the one there already is, offers no
// patcher: the update would bring the same program back, and that would offer it again.
func TestNoUpdateLoop(t *testing.T) {
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	own := sha256File(exe)
	const vrx = "PandoraOS-1.0-VRXPro.pandora"
	type rl struct {
		tag  string
		beta bool
		sum  string // of its patcher; "" without one
	}
	for _, c := range []struct {
		what, have string
		beta       bool
		list       []rl // newest first
		want       string
	}{
		{"VRX alone on top", "1.12.6-beta1", true, []rl{{"v1.12.6-beta2", true, ""}, {"v1.12.6-beta1", true, "b4"}, {"v1.12.3", false, "old"}}, ""},
		{"VRX alone on top, older patcher", "1.12.5-beta3", true, []rl{{"v1.12.6-beta2", true, ""}, {"v1.12.6-beta1", true, "b4"}, {"v1.12.3", false, "old"}}, "v1.12.6-beta1"},
		{"finished VRX alone", "1.12.6-beta1", false, []rl{{"v1.12.6", false, ""}}, ""},
		{"finished VRX alone, switch on", "1.12.6-beta1", true, []rl{{"v1.12.6", false, ""}, {"v1.12.6-beta1", true, "b4"}}, ""},
		{"the same patcher under a newer tag", "1.12.6-beta1", true, []rl{{"v1.12.6-beta2", true, own}, {"v1.12.6-beta1", true, own}}, ""},
		{"the same patcher twice, then a new one", "1.12.6-beta1", true, []rl{{"v1.12.6-beta4", true, own}, {"v1.12.6-beta3", true, "b6"}, {"v1.12.6-beta2", true, own}}, "v1.12.6-beta3"},
		{"a really new one", "1.12.6-beta1", true, []rl{{"v1.12.6-beta2", true, "b5"}}, "v1.12.6-beta2"},
	} {
		mux := http.NewServeMux()
		s := httptest.NewServer(mux)
		var list []map[string]any
		for i, x := range c.list {
			as := []map[string]any{{"name": vrx, "size": 1, "browser_download_url": s.URL + "/x"}}
			sums := strings.Repeat("0", 64) + "  " + vrx + "\n"
			if x.sum != "" {
				as = append(as, map[string]any{"name": patcherAsset, "size": 1, "browser_download_url": s.URL + "/x"})
				if len(x.sum) != 64 {
					x.sum = sha256hex([]byte(x.sum))
				}
				sums += x.sum + "  " + patcherAsset + "\n"
			}
			mux.HandleFunc("/sums/"+x.tag, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, sums) })
			as = append(as, map[string]any{"name": "SHA256SUMS.txt", "size": 1, "browser_download_url": s.URL + "/sums/" + x.tag})
			list = append(list, map[string]any{"tag_name": x.tag, "prerelease": x.beta, "published_at": fmt.Sprintf("2026-12-%02d", 25-i), "assets": as})
		}
		mux.HandleFunc("/all", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(list) })
		mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(list[0]) })
		t.Setenv("PATCHER_RELEASES_API", s.URL+"/all")
		t.Setenv("PATCHER_RELEASE_API", s.URL+"/latest")
		_, l, err := fetchReleases(c.beta)
		if err != nil {
			t.Fatal(c.what, err)
		}
		markSame(l, c.have)
		rels = l
		got := ""
		if r, _ := patcherUpdateFor(c.have); r != nil {
			got = r.Tag
		}
		if got != c.want {
			t.Errorf("%s: offered %q, want %q", c.what, got, c.want)
		}
		// the firmware itself stays on offer
		if o := options("sd"); len(o) == 0 || o[0].Tag != c.list[0].tag {
			t.Errorf("%s: VRX firmware %+v", c.what, o)
		}
		rels = nil
		s.Close()
	}
}
