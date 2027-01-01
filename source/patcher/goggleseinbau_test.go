// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "testing"

// The first package for the goggles is no longer offered; the other devices keep that release.
func TestGogglesFirstPackage(t *testing.T) {
	mu.Lock()
	defer mu.Unlock()
	old, oldRel, on := rels, rel, beta.Load()
	defer func() { rels, rel = old, oldRel; beta.Store(on) }()
	beta.Store(true)
	t.Setenv("PATCHER_BESIDE", t.TempDir())
	goggles := func(tag string) *Release {
		return &Release{Tag: tag, Prerelease: true, Assets: []Asset{{Name: "PandoraOS-" + tag[1:] + "-AscentGoggles.pandora-p1"}, {Name: "PandoraOS-" + tag[1:] + "-AscentVRX.pandora-p1"}}}
	}
	rels = []*Release{goggles("v1.13-beta1"), goggles("v1.12.6-beta1")}
	if o := options("cx10"); len(o) != 1 || o[0].Tag != "v1.13-beta1" {
		t.Error(o)
	}
	if o := options("avrx"); len(o) != 2 {
		t.Error(o)
	}
	for tag, want := range map[string]bool{"v1.12.6-beta1": false, "v1.12.6": false, "v1.13-beta1": true, "v1.13": true} {
		if newer(tag, "1.13-goggles-e1") != want {
			t.Error(tag)
		}
	}
}
