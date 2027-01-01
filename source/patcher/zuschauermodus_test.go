// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// cx10Zip: a package that reads as one of the goggles', with this label. Its finished firmware is "x".
func cx10Zip(t *testing.T, label, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	sum := func(s string) map[string]any {
		return map[string]any{"part": s, "size": len(s), "sha256": sha256hex([]byte(s))}
	}
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(map[string]any{"format": "pandora-p1", "v": 2, "device": "cx10", "version": "2.1", "label": label, "name": name,
		"base": map[string]any{"sha256": p1Bases["cx10"].sha}, "out": map[string]any{"size": 1, "sha256": sha256hex([]byte("x"))},
		"kernel": sum("kernel"), "dtb": sum("dtb"),
		"files": []any{map[string]any{"path": "a", "part": "ours", "size": 14, "sha256": "",
			"caddx": map[string]any{"member": caddxGogglesMember, "image_sha256": caddxGogglesSHA, "insert": 5, "size": 10}}}})
	for _, n := range []string{"kernel", "dtb", "ours"} {
		w, _ = z.Create(n)
		w.Write([]byte(n))
	}
	z.Close()
	return b.Bytes()
}

const (
	watchPack = "PandoraOS-2.1-AscentGoggles-Spectator.pandora-p1"
	flyPack   = "PandoraOS-2.1-AscentGoggles.pandora-p1"
)

// The spectator package is offered as itself, and nowhere else.
func TestWatchNeverAnUpdate(t *testing.T) {
	for what, re := range assetRe {
		if re.MatchString(watchPack) != (what == watchKey) {
			t.Error(what, "and", watchPack)
		}
	}
	if assetRe[watchKey].MatchString(flyPack) || assetRe[watchKey].MatchString("PandoraOS-2.1-Spectator-AscentGoggles.pandora-p1") {
		t.Error("a normal name passes for the spectator mode")
	}
	// the pattern of the public patchers up to 2.0.1, as it stands there
	if regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-AscentGoggles\.pandora-p1$`).MatchString(watchPack) {
		t.Error("2.0.1 would offer it as an update")
	}
	p1Is(t, true)
	opts := func(call func(string, string) (int, string)) map[string][]Option {
		_, s := call("/api/state", "")
		var st struct{ Options map[string][]Option }
		if err := json.Unmarshal([]byte(s), &st); err != nil {
			t.Fatal(err)
		}
		return st.Options
	}
	only := relOf("v2.1", false, watchPack)
	if o := opts(switchedOff(t, only, only)); len(o["cx10"]) != 0 || len(o[watchKey]) != 1 || o[watchKey][0].File != watchPack {
		t.Error("only the spectator mode there:", o)
	}
	none := relOf("v2.1", false, flyPack)
	call := switchedOff(t, none, none)
	if o := opts(call); len(o["cx10"]) != 1 || len(o[watchKey]) != 0 {
		t.Error("no spectator mode there:", o)
	}
	for _, b := range []string{`{"board":"cx10","tag":"v2.1","watch":true}`, `{"board":"p1-gnd","tag":"v2.1","watch":true}`, `{"board":"cx10-watch","tag":"v2.1"}`} {
		if c, s := call("/api/p1/build", b); c == 200 {
			t.Error(b, s)
		}
	}
}

// Next to the patcher, with the switch on: built as what it was chosen as, or refused.
func TestWatchBuild(t *testing.T) {
	call := switchedOff(t, nil)
	beta.Store(true)
	dir := t.TempDir()
	t.Setenv("PATCHER_BESIDE", dir)
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("PATCHER_FPVOS_BASE", "http://127.0.0.1:1/")
	const fwu = "PandoraOS-2.1-AscentGoggles-Spectator.fwu"
	out := filepath.Join(cacheDir(), "gebaut", sha256hex([]byte("x"))[:16])
	os.MkdirAll(out, 0o755)
	for _, n := range []string{fwu, "PandoraOS-2.1-AscentGoggles.fwu"} { // built before: no base is fetched
		os.WriteFile(filepath.Join(out, n), []byte("x"), 0o644)
	}
	build := func(file string, watch bool) string {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"board": "cx10", "file": file, "watch": watch})
		if c, s := call("/api/p1/build", string(b)); c != 200 {
			return s
		}
		for range 500 {
			mu.Lock()
			j := job.copied()
			mu.Unlock()
			if j.Finished {
				return j.Error
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("hangs")
		return ""
	}
	put := func(name string, b []byte) { os.WriteFile(filepath.Join(dir, name), b, 0o644) }
	watch := cx10Zip(t, "PandoraOS 2.1 Spectator", fwu)
	fly := cx10Zip(t, "PandoraOS 2.1", "PandoraOS-2.1-AscentGoggles.fwu")
	put(watchPack, watch)
	put(flyPack, fly)
	mu.Lock()
	a, b := options("cx10"), options(watchKey)
	mu.Unlock()
	if len(a) != 1 || a[0].File != flyPack || len(b) != 1 || b[0].File != watchPack {
		t.Fatal(a, b)
	}
	if e := build(watchPack, true); e != "" {
		t.Fatal(e)
	}
	if c, _ := call("/api/p1/firmware?board=cx10", ""); c == 200 {
		t.Error("the spectator mode is handed out as the normal version")
	}
	if c, s := call("/api/p1/firmware?board=cx10&watch=1", ""); c != 200 || s != "x" {
		t.Error(c, s)
	}
	if e := build(flyPack, false); e != "" {
		t.Error(e)
	}
	if e := build(watchPack, false); !strings.Contains(e, "nicht mehr neben dem Patcher") {
		t.Error("taken as an update:", e)
	}
	if e := build(flyPack, true); !strings.Contains(e, "nicht mehr neben dem Patcher") {
		t.Error("taken as the spectator mode:", e)
	}
	put(flyPack, watch) // renamed, or packed under the wrong name
	if e := build(flyPack, false); !strings.Contains(e, "kein normales Update") {
		t.Error(e)
	}
	for want, b := range map[string][]byte{
		"nicht den Zuschauermodus": fly,
		"beschädigt":               watch[:len(watch)/2],
	} {
		put(watchPack, b)
		if e := build(watchPack, true); !strings.Contains(e, want) {
			t.Error(want, "|", e)
		}
	}
	put(watchPack, bytes.Replace(watch, []byte("kernel"), []byte("kernex"), -1))
	if e := build(watchPack, true); e == "" {
		t.Error("damaged inside, and taken")
	}
	other := bytes.Buffer{} // another device's, said to be the spectator mode
	z := zip.NewWriter(&other)
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(map[string]any{"format": "pandora-p1", "v": 1, "device": "vr04", "version": "2.1", "label": "PandoraOS 2.1 Spectator", "name": fwu,
		"base": map[string]any{"sha256": p1Bases["vr04"].sha}, "out": map[string]any{"size": 1, "sha256": sha256hex([]byte("x"))}})
	z.Close()
	put(watchPack, other.Bytes())
	if e := build(watchPack, true); !strings.Contains(e, "anderes Gerät") {
		t.Error(e)
	}
	os.Remove(filepath.Join(dir, watchPack)) // finished ones: by the label in their header
	head := func(label string) []byte { return append(append(make([]byte, 24), label...), make([]byte, 500)...) }
	put(fwu, head("PandoraOS 2.1"))
	if e := build(fwu, true); !strings.Contains(e, "nicht den Zuschauermodus") {
		t.Error(e)
	}
	put(fwu, head("PandoraOS 2.1 Spectator"))
	if e := build(fwu, true); e != "" {
		t.Error(e)
	}
}
