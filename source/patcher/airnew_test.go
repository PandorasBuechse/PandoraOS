// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Caddx's newer software at the PC, the beta switch off: the pre-releases for the air units alone.
func TestAirNew(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"tag_name":"v1.12.6-beta1","prerelease":true,"published_at":"2026-12-26","assets":[{"name":"PandoraOS-Air-1.14.pandora"},{"name":"PandoraOS-Nexus-1.15.pandora"},{"name":"PandoraOS-1.12.6-beta1-VRXPro.pandora"},{"name":"PandoraOS-1.12.6-beta1-AscentVRX.pandora-p1"}]},
			{"tag_name":"v1.12.3","published_at":"2026-12-20","assets":[{"name":"PandoraOS-Air-1.12.pandora"},{"name":"PandoraOS-1.12.3-VRXPro.pandora"}]}]`))
	}))
	defer s.Close()
	t.Setenv("PATCHER_RELEASES_API", s.URL)
	was, wasRel, wasRels := beta.Load(), rel, rels
	defer func() { beta.Store(was); airNew.Store(false); rel, rels, airRels = wasRel, wasRels, nil }()
	beta.Store(false)
	stable := &Release{Tag: "v1.12.3", Assets: []Asset{{Name: "PandoraOS-Air-1.12.pandora"}, {Name: "PandoraOS-1.12.3-VRXPro.pandora"}}}
	rel, rels = stable, []*Release{stable}
	ask := func(on string) {
		if _, err := apiAirNew(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"on":`+on+`}`))); err != nil {
			t.Fatal(err)
		}
	}
	guarded := func() bool {
		_, err := nexusOnly(func(http.ResponseWriter, *http.Request) (any, error) { return nil, nil })(nil, nil)
		return err != nil
	}
	first := func(what string) string {
		mu.Lock()
		defer mu.Unlock()
		if o := options(what); len(o) > 0 {
			return o[0].File
		}
		return ""
	}
	if first("air") != "PandoraOS-Air-1.12.pandora" || !guarded() {
		t.Error("before:", first("air"))
	}
	ask("true")
	if first("air") != "PandoraOS-Air-1.14.pandora" || first("nexus") == "" || guarded() {
		t.Error("not on offer:", first("air"), first("nexus"))
	}
	if first("sd") != "PandoraOS-1.12.3-VRXPro.pandora" || first("avrx") != "" || beta.Load() {
		t.Error("more than the air units:", first("sd"), first("avrx"))
	}
	mu.Lock()
	_, a, err := pickRelease("air", "v1.12.6-beta1")
	_, _, sd := pickRelease("sd", "v1.12.6-beta1")
	mu.Unlock()
	if err != nil || a.Name != "PandoraOS-Air-1.14.pandora" || sd == nil {
		t.Error("pick:", err, sd)
	}
	if u, _ := patcherUpdate(); u != nil {
		t.Error("a patcher update from it")
	}
	ask("false")
	if first("air") != "PandoraOS-Air-1.12.pandora" || !guarded() {
		t.Error("after:", first("air"))
	}
}
