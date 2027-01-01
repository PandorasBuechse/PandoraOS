// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// "Check only" of the Ascent Goggles: tools/test_nurpruefen.mjs, with node from the
// path or NODE.
func TestGogglesCheckOnly(t *testing.T) {
	node := os.Getenv("NODE")
	if node == "" {
		node, _ = exec.LookPath("node")
	}
	if node == "" {
		t.Skip("no node")
	}
	if out, err := exec.Command(node, "tools/test_nurpruefen.mjs").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// This version only checks the Ascent Goggles: no package for them by any way, not the published
// ones of 1.12.6 Beta 1 either and none of the user's own. The way back to Caddx stays.
func TestGogglesInstallLocked(t *testing.T) {
	if !checkOnly["cx10"] {
		t.Skip("CHECK_ONLY in web/freigabe.js: the installation is open")
	}
	if len(checkOnly) != 2 || !checkOnly["p1-aio"] {
		t.Error(checkOnly)
	}
	const pkg = "PandoraOS-1.12.6-beta1-AscentGoggles.pandora-p1"
	mu.Lock()
	old, oldRel, on, built := rels, rel, beta.Load(), p1Built["cx10"]
	beta.Store(true)
	rel = nil
	rels = []*Release{{Tag: "v1.12.6-beta1", Prerelease: true, Assets: []Asset{{Name: pkg}, {Name: "PandoraOS-1.12.6-beta1-AscentVRX.pandora-p1"}}}}
	if o := options("cx10"); len(o) != 0 {
		t.Error(o)
	}
	if o := options("avrx"); len(o) != 1 {
		t.Error("Ascent VRX", o)
	}
	p1Built["cx10"] = "left over"
	mu.Unlock()
	defer func() {
		mu.Lock()
		rels, rel = old, oldRel
		beta.Store(on)
		delete(p1Built, "cx10")
		if built != "" {
			p1Built["cx10"] = built
		}
		mu.Unlock()
	}()
	for _, tag := range []string{"v1.12.6-beta1", ""} {
		r := httptest.NewRequest("POST", "/api/p1/build", strings.NewReader(`{"board":"cx10","tag":"`+tag+`","file":"`+pkg+`"}`))
		if _, err := boardOnly(apiP1Build)(httptest.NewRecorder(), r); !errors.Is(err, errCheckOnly) {
			t.Error(tag, err)
		}
	}
	if _, err := boardOnly(apiP1Firmware)(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/p1/firmware?board=cx10", nil)); !errors.Is(err, errCheckOnly) {
		t.Error(err)
	}
	if _, err := uploadP1(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/upload?what=p1&board=cx10", strings.NewReader("x")), pkg); !errors.Is(err, errCheckOnly) {
		t.Error(err)
	}
	for _, n := range []string{pkg, "x.fwu"} {
		p := filepath.Join(t.TempDir(), n)
		os.WriteFile(p, []byte("x"), 0o644)
		if err := p1Finish(&Job{}, "cx10", p); !errors.Is(err, errCheckOnly) {
			t.Error(n, err)
		}
	}
	// a package for the goggles handed in as one for the Ascent VRX
	p := filepath.Join(t.TempDir(), "x.pandora-p1")
	os.WriteFile(p, p1Zip("cx10"), 0o644)
	if err := p1Finish(&Job{}, "avrx", p); err == nil {
		t.Error("taken for the Ascent VRX")
	}
	if caddxGnd["cx10"].sha != caddxGogglesSHA || caddxUnit(httptest.NewRequest("POST", "/api/caddx/vrx?unit=cx10", nil)) != "cx10" {
		t.Error("the way back")
	}
}

// 1.12.8: nothing is installed on the P1 AIO by any way, the switch on or off: not the published package of
// 1.12.5 Beta 2, none of the user's own, neither half of its own installation. The way back stays, and so do the others.
func TestAioInstallLocked(t *testing.T) {
	const pkg = "PandoraOS-1.12.5-beta2-P1-AIO.pandora-p1"
	mu.Lock()
	old, oldRel, on, built := rels, rel, beta.Load(), p1Built["p1-aio"]
	beta.Store(true)
	rel = nil
	rels = []*Release{{Tag: "v1.12.5-beta2", Prerelease: true, Assets: []Asset{{Name: pkg}, {Name: "PandoraOS-1.12.5-beta2-P1-Air.pandora-p1"}}}}
	if o := options("p1-aio"); len(o) != 0 {
		t.Error(o)
	}
	if o := options("p1-air"); len(o) != 1 {
		t.Error("P1 Air", o)
	}
	p1Built["p1-aio"] = "left over"
	mu.Unlock()
	defer func() {
		mu.Lock()
		rels, rel = old, oldRel
		beta.Store(on)
		delete(p1Built, "p1-aio")
		if built != "" {
			p1Built["p1-aio"] = built
		}
		mu.Unlock()
	}()
	for _, tag := range []string{"v1.12.5-beta2", ""} {
		r := httptest.NewRequest("POST", "/api/p1/build", strings.NewReader(`{"board":"p1-aio","tag":"`+tag+`","file":"`+pkg+`"}`))
		if _, err := boardOnly(apiP1Build)(httptest.NewRecorder(), r); !errors.Is(err, errAioLocked) {
			t.Error(tag, err)
		}
	}
	if _, err := boardOnly(apiP1Firmware)(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/p1/firmware?board=p1-aio", nil)); !errors.Is(err, errAioLocked) {
		t.Error(err)
	}
	if _, err := uploadP1(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/upload?what=p1&board=p1-aio", strings.NewReader("x")), pkg); !errors.Is(err, errAioLocked) {
		t.Error(err)
	}
	for _, n := range []string{pkg, "x.fwu"} {
		p := filepath.Join(t.TempDir(), n)
		os.WriteFile(p, []byte("x"), 0o644)
		if err := p1Finish(&Job{}, "p1-aio", p); !errors.Is(err, errAioLocked) {
			t.Error(n, err)
		}
	}
	// the two halves of the installation as the page reaches them; the rescue answers with its own words
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"betaOnly(unlocked(aioBoardRe, apiP1AioInstall))", "betaOnly(unlocked(aioBoardRe, apiP1AioSelect))", "betaOnly(apiP1AioRescue)"} {
		if !strings.Contains(string(src), h) {
			t.Error(h)
		}
	}
	for _, h := range []func(http.ResponseWriter, *http.Request) (any, error){apiP1AioInstall, apiP1AioSelect} {
		if _, err := betaOnly(unlocked(aioBoardRe, h))(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader("{}"))); !errors.Is(err, errAioLocked) {
			t.Error(err)
		}
	}
	if lockedErr("p1-air") != nil || lockedErr("p1-gnd") != nil || lockedErr("cx10") != nil {
		t.Error("the other devices")
	}
}
