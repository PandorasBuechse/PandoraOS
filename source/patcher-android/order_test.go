// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// GitHub as it is once 1.12.6 Beta 1 is out: v1.12.5 is the latest release, the beta knows devices
// it does not. The beta's patcher must not go back to 1.12.5, the public ones (1.12.3, Beta 3, 1.12.5)
// are offered the beta with the switch on, and whatever comes next is offered to all.
func TestBetaAfterFinished(t *testing.T) {
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	defer func(a *Release, b []*Release, on bool) { rel, rels = a, b; beta.Store(on) }(rel, rels, beta.Load())
	type gh = map[string]any
	entry := func(tag, date string, pre bool, names ...string) gh {
		as := []gh{}
		for _, n := range append(names, patcherAsset, "PandoraOS-Patcher-Android-"+tag[1:]+".apk", "SHA256SUMS.txt") {
			as = append(as, gh{"name": n, "size": 1, "browser_download_url": "http://127.0.0.1:1/" + n})
		}
		return gh{"tag_name": tag, "prerelease": pre, "published_at": date, "assets": as}
	}
	vrx := func(v string) string { return "PandoraOS-" + v + "-VRXPro.pandora" }
	fin := entry("v1.12.5", "2026-12-26T07:47:58Z", false, vrx("1.12.5"), "PandoraOS-Air-1.14.pandora")
	b1 := entry("v1.12.6-beta1", "2026-12-26T18:00:00Z", true, vrx("1.12.6-beta1"), "PandoraOS-1.12.6-beta1-P1-HD-VRX.pandora-p1", "PandoraOS-1.12.6-beta1-AscentVRX.pandora-p1")
	b3 := entry("v1.12.5-beta3", "2026-12-25T18:00:00Z", true, vrx("1.12.5-beta3"), "PandoraOS-Air-1.14.pandora", "PandoraOS-1.12.5-beta3-P1-HD-VRX.pandora-p1")
	old := entry("v1.12.3", "2026-12-20T18:00:00Z", false, vrx("1.12.3"), "PandoraOS-Air-1.12.pandora")
	b2 := entry("v1.12.6-beta2", "2026-12-28T18:00:00Z", true, vrx("1.12.6-beta2"))
	n := entry("v1.12.6", "2026-12-30T18:00:00Z", false, vrx("1.12.6"))
	// a new patcher alone, with the packages of 1.12.6
	n7 := entry("v1.12.7", "2026-12-31T18:00:00Z", false, vrx("1.12.6"))
	const me = "1.12.6-beta1"
	for _, c := range []struct {
		what   string
		latest gh
		all    []gh
		on     bool
		want   map[string]string // this patcher -> what it is offered
		sd     string            // the VRX versions on offer; the first is chosen
	}{
		{"beta 1, switch off", fin, []gh{b1, fin, b3, old}, false, map[string]string{me: "", "1.12.5": "", "1.12.5-beta3": "v1.12.5", "1.12.3": "v1.12.5"}, "v1.12.5"},
		{"beta 1, switch on", fin, []gh{b1, fin, b3, old}, true, map[string]string{me: "", "1.12.5": "v1.12.6-beta1", "1.12.5-beta3": "v1.12.6-beta1", "1.12.3": "v1.12.6-beta1"}, "v1.12.6-beta1 v1.12.5 v1.12.5-beta3 v1.12.3"},
		{"before beta 1 is out", fin, []gh{fin, b3, old}, true, map[string]string{me: "", "1.12.5": ""}, "v1.12.5 v1.12.5-beta3 v1.12.3"},
		{"beta 2, switch off", fin, []gh{b2, b1, fin, b3, old}, false, map[string]string{me: ""}, "v1.12.5"},
		{"beta 2, switch on", fin, []gh{b2, b1, fin, b3, old}, true, map[string]string{me: "v1.12.6-beta2", "1.12.6-beta2": ""}, "v1.12.6-beta2 v1.12.6-beta1 v1.12.5 v1.12.5-beta3 v1.12.3"},
		{"1.12.6, switch off", n, []gh{n, b1, fin, b3, old}, false, map[string]string{me: "v1.12.6"}, "v1.12.6"},
		{"1.12.6, switch on", n, []gh{n, b1, fin, b3, old}, true, map[string]string{me: "v1.12.6", "1.12.6": ""}, "v1.12.6 v1.12.6-beta1 v1.12.5"},
		// the finished version for everybody who is on something else, test builds' patchers among them; 1.13 in their
		// name is the coming version, not a newer one than what is out (none was ever released)
		{"1.12.6 out", n, []gh{n, b1, fin, b3, old}, false, map[string]string{"1.12.3": "v1.12.6", "1.12.5": "v1.12.6", "1.12.5-beta4": "v1.12.6", "1.12.3-p1t7": "v1.12.6",
			"1.13-goggles3": "", "1.13-t6": ""}, "v1.12.6"},
		{"1.12.6 out, switch on", n, []gh{n, b1, fin, b3, old}, true, map[string]string{"1.12.3": "v1.12.6", "1.12.5": "v1.12.6", "1.12.5-beta3": "v1.12.6", "1.12.6": ""}, "v1.12.6 v1.12.6-beta1 v1.12.5"},
		{"1.12.7 out", n7, []gh{n7, n, b1, fin, b3, old}, false, map[string]string{"1.12.5": "v1.12.7", "1.12.6": "v1.12.7", me: "v1.12.7", "1.12.7": ""}, "v1.12.7"},
		// 1.12.6 has the same file: not twice, and the way back to 1.12.5 stays
		{"1.12.7 out, switch on", n7, []gh{n7, n, b1, fin, b3, old}, true, map[string]string{"1.12.6": "v1.12.7", "1.12.7": ""}, "v1.12.7 v1.12.6-beta1 v1.12.5"},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/latest" {
				json.NewEncoder(w).Encode(c.latest)
			} else {
				json.NewEncoder(w).Encode(c.all)
			}
		}))
		t.Setenv("PATCHER_RELEASE_API", s.URL+"/latest")
		t.Setenv("PATCHER_RELEASES_API", s.URL+"/all")
		r, l, err := fetchReleases(c.on)
		s.Close()
		if err != nil {
			t.Fatal(c.what, err)
		}
		beta.Store(c.on)
		rel, rels = r, l
		if rel.Tag != c.latest["tag_name"] {
			t.Errorf("%s: the finished one is %s", c.what, rel.Tag)
		}
		for have, want := range c.want {
			got := ""
			if r, _ := patcherUpdateFor(have); r != nil {
				got = r.Tag
			}
			if got != want {
				t.Errorf("%s: %s is offered %q, want %q", c.what, have, got, want)
			}
		}
		var sd []string
		for _, o := range options("sd") {
			sd = append(sd, o.Tag)
		}
		if !slices.Equal(sd, strings.Fields(c.sd)) {
			t.Errorf("%s: VRX %v, want %s", c.what, sd, c.sd)
		}
	}
}
