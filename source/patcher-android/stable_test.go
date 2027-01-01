// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"fmt"
	"slices"
	"testing"
)

// 1.12.5 as the finished version for the VRX Pro and the Lite+: with the switch off it alone is on
// offer, with it on the betas and 1.12.3 below it, whatever the dates say. Every patcher before it
// is offered the new one, and the new one offers itself nothing.
func TestStable1125(t *testing.T) {
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	as := func(n ...string) (l []Asset) {
		for _, x := range append(n, patcherAsset) {
			l = append(l, Asset{Name: x, Size: 1})
		}
		return
	}
	all := []*Release{{Tag: "v1.12.3", Published: "2026-12-20", Assets: as("PandoraOS-1.12.3-VRXPro.pandora", "PandoraOS-Air-1.12.pandora")}}
	for i := 1; i <= 3; i++ {
		v := fmt.Sprintf("1.12.5-beta%d", i)
		all = append(all, &Release{Tag: "v" + v, Prerelease: true, Published: fmt.Sprintf("2026-12-2%d", 3+i),
			Assets: as("PandoraOS-"+v+"-VRXPro.pandora", "PandoraOS-Air-1.14.pandora", "PandoraOS-Nexus-1.14.pandora", "PandoraOS-"+v+"-P1-HD-VRX.pandora-p1")})
	}
	fin := &Release{Tag: "v1.12.5", Published: "2026-12-26", Assets: as("PandoraOS-1.12.5-VRXPro.pandora", "PandoraOS-Air-1.14.pandora")}
	all = append(all, fin)
	mu.Lock()
	defer mu.Unlock()
	or, orl, ob := rel, rels, beta.Load()
	defer func() { rel, rels = or, orl; beta.Store(ob) }()
	tags := func(what string) (l []string) {
		for _, o := range options(what) {
			l = append(l, o.Tag)
		}
		return
	}
	rel = fin
	for _, on := range []bool{false, true} {
		beta.Store(on)
		if rels = sortReleases(all); !on {
			rels = []*Release{fin}
		}
		want := []string{"v1.12.5"}
		if on {
			want = []string{"v1.12.5", "v1.12.5-beta3", "v1.12.5-beta2", "v1.12.5-beta1", "v1.12.3"}
		}
		for _, w := range []string{"sd", "air"} {
			if g := tags(w); !slices.Equal(g, want) {
				t.Error(on, w, g)
			}
		}
		if g := tags("p1-gnd"); on && !slices.Equal(g, want[1:4]) || !on && g != nil {
			t.Error(on, "p1", g)
		}
		for _, have := range []string{"1.12.3", "1.12.4", "1.12.5-beta1", "1.12.5-beta2", "1.12.5-beta3"} {
			if r, _ := patcherUpdateFor(have); r != fin {
				t.Error(on, have, r)
			}
		}
		if r, _ := patcherUpdateFor("1.12.5"); r != nil {
			t.Error("offers itself", r.Tag)
		}
	}
}
