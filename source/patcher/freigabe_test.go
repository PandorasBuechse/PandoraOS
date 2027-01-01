// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// The list in web/freigabe.js, which is the program's too: the P1's line with and without its two slashes.
func TestReleasedLists(t *testing.T) {
	b, err := webFS.ReadFile("web/freigabe.js")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(regexp.MustCompile(`(?m)^  (// )?'p1-gnd', //`).FindAll(b, -1)); n != 1 {
		t.Error("the P1's line:", n)
	}
	for d := range released {
		if assetRe[d] == nil {
			t.Error("released, but no package in a release:", d)
		}
	}
	want := []string{"air", "cx10", "sd", "vr04"}
	if released["p1-gnd"] {
		want = []string{"air", "cx10", "p1-gnd", "sd", "vr04"}
	}
	if !slices.Equal(slices.Sorted(maps.Keys(released)), want) {
		t.Error("released has changed: README, web page and this line too")
	}
}

// p1Is: the test runs with the P1 released, or not, whatever the list says.
func p1Is(t *testing.T, on bool) {
	old := maps.Clone(released)
	t.Cleanup(func() { released = old })
	released = maps.Clone(old)
	if on {
		released["p1-gnd"] = true
	} else {
		delete(released, "p1-gnd")
	}
}

// The P1 as a beta: closed with the switch off like every other device in test, open with it on, and an
// own file is taken then, a package of 1.12.6 as well as a test build.
func TestP1Beta(t *testing.T) {
	p1Is(t, false)
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("PATCHER_FPVOS_BASE", "http://127.0.0.1:9/")
	fin := relOf("v1.12.6", false, "PandoraOS-1.12.6-VRXPro.pandora", "PandoraOS-Air-1.14.pandora", "PandoraOS-1.12.6-P1-HD-VRX.pandora-p1")
	call := switchedOff(t, fin, fin, relOf("v1.12.6-beta1", true, "PandoraOS-1.12.6-beta1-P1-HD-VRX.pandora-p1"), relOf("v1.12.5", false, "PandoraOS-1.12.5-VRXPro.pandora", "PandoraOS-Air-1.14.pandora"))
	const q = `{"board":"p1-gnd","tag":"v1.12.6"}`
	for _, p := range []string{"/api/p1/detect", "/api/p1/unit", "/api/p1/build", "/api/p1/prepare", "/api/p1/openipc", "/api/p1/firmware?board=p1-gnd", "/api/upload?what=p1&board=p1-gnd&name=x.pandora-p1"} {
		if c, s := call(p, q); c == 200 || s != errBetaOff.Error() {
			t.Error(p, c, s)
		}
	}
	if _, s := call("/api/state", ""); strings.Contains(s, `"p1-gnd":`) {
		t.Error("the P1 is on the list", s)
	}
	beta.Store(true)
	mu.Lock()
	rels = sortReleases([]*Release{relOf("v1.12.6-beta1", true, "PandoraOS-1.12.6-beta1-P1-HD-VRX.pandora-p1"), fin})
	o := options("p1-gnd")
	mu.Unlock()
	if len(o) == 0 || o[0].Tag != "v1.12.6" || o[0].Beta {
		t.Error("on offer:", o)
	}
	if c, s := call("/api/p1/detect", q); c != 200 {
		t.Error(c, s)
	}
	if c, s := call("/api/upload?what=p1&board=p1-gnd&name=PandoraOS-1.12.6-P1-HD-VRX.pandora-p1", string(p1Zip("p1-gnd"))); c != 200 {
		t.Error("own file:", c, s)
	}
	for i := 0; ; i++ { // its job must not run on into the next test
		mu.Lock()
		j := job.copied()
		mu.Unlock()
		if j.Finished {
			break
		}
		if i > 6000 {
			t.Fatal("hangs")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A package whose manifest gives a wrong size: an error, not the end of the program.
func TestP1PackDamagedSize(t *testing.T) {
	for _, n := range []int64{-1, 0, 1, 1 << 60} {
		m := &p1Manifest{Device: "p1-gnd", Label: "x"}
		m.Out.Size, m.Out.SHA = n, "x"
		if _, err := p1Pack(m, make([]byte, fwuHead), []*fwuPart{{bytes: []byte("x")}}); err == nil {
			t.Error(n, "taken")
		}
	}
}

var testBoards = []string{"vr04-pro", "avrx", "p1-aio", "p1-air", "nexus", "steadydigital", "draco"}

// switchedOff: the program with the switch off, fin on GitHub, and nothing of this PC's.
func switchedOff(t *testing.T, fin *Release, all ...*Release) func(path, body string) (int, string) {
	t.Helper()
	mu.Lock()
	or, orl, ob, oj, on := rel, rels, beta.Load(), job, airNew.Load()
	rel, rels, job = fin, sortReleases(all), nil
	beta.Store(false)
	airNew.Store(false)
	shown()
	mu.Unlock()
	usb, ask, help := p1USB, p1UnitAsk, p1HelperPath
	p1USB = func() ([]usbDev, error) { return nil, nil }
	p1UnitAsk = func() (string, error) { return "", io.EOF }
	p1HelperPath = func(func(int64, int64)) (string, error) { t.Error("fpvOS's helper started"); return "", io.EOF }
	t.Cleanup(func() {
		p1USB, p1UnitAsk, p1HelperPath = usb, ask, help
		mu.Lock()
		rel, rels, job = or, orl, oj
		clear(p1Built)
		mu.Unlock()
		beta.Store(ob)
		airNew.Store(on)
	})
	h := routes(1234)
	return func(path, body string) (int, string) {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:1234"+path, strings.NewReader(body))
		r.Header.Set("X-Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var e struct{ Error string }
		if w.Code != 200 {
			json.Unmarshal(w.Body.Bytes(), &e)
			return w.Code, e.Error
		}
		return w.Code, w.Body.String()
	}
}

func relOf(tag string, pre bool, names ...string) *Release {
	r := &Release{Tag: tag, Prerelease: pre, Published: "2026-12-27"}
	for _, n := range names {
		r.Assets = append(r.Assets, Asset{Name: n, Size: 1})
	}
	return r
}

func TestSwitchOffAPI(t *testing.T) {
	p1Is(t, true)
	v := func(v, end string) string { return "PandoraOS-" + v + end }
	fin := relOf("v1.12.6", false, v("1.12.6", "-VRXPro.pandora"), "PandoraOS-Air-1.14.pandora", v("1.12.6", "-P1-HD-VRX.pandora-p1"), v("1.12.6", "-VR04-HD.pandora-p1"), v("1.12.6", "-AscentGoggles.pandora-p1"), v("1.12.6", "-AscentVRX.pandora-p1"))
	pre := relOf("v1.12.7-beta1", true, v("1.12.7-beta1", "-P1-HD-VRX.pandora-p1"), v("1.12.7-beta1", "-AscentGoggles.pandora-p1"))
	call := switchedOff(t, fin, fin, pre)
	off := errBetaOff.Error()
	refused := func(path, body string) {
		t.Helper()
		if c, s := call(path, body); c == 200 || s != off {
			t.Errorf("%s %s: %d %s", path, body, c, s)
		}
	}
	passes := []string{"/api/p1/detect", "/api/p1/unit", "/api/p1/build", "/api/p1/prepare", "/api/p1/openipc"}
	for _, b := range append(testBoards, "", "P1-GND", "p1-gnd ", "x") {
		for _, p := range passes {
			refused(p, fmt.Sprintf(`{"board":%q,"tag":"v1.12.6"}`, b))
			refused(p+"?board=p1-gnd", fmt.Sprintf(`{"board":%q}`, b))
			refused(p+"?board="+url.QueryEscape(b), `{"board":"p1-gnd"}`)
		}
		refused("/api/p1/firmware?board="+url.QueryEscape(b), "")
		refused("/api/p1/firmware?board=p1-gnd&board="+url.QueryEscape(b), "")
		for _, w := range []string{"p1", "betafpv"} {
			refused("/api/upload?what="+w+"&board="+url.QueryEscape(b)+"&name=x.pandora-p1", "x")
		}
	}
	for _, p := range passes {
		refused(p, "")
		refused(p, "{")
	}
	refused("/api/p1/firmware", "")
	refused("/api/upload?what=nexus&name=x.zip", "x")
	for _, p := range []string{"/api/p1/aio/install", "/api/p1/aio/select", "/api/p1/sky", "/api/caddx/vrx", "/api/vrx/caddx-file"} {
		refused(p, `{"board":"p1-gnd"}`)
	}
	// Caddx's firmware for the way back: the goggles' alone
	for _, p := range []string{"/api/caddx/vrx", "/api/vrx/caddx-file"} {
		for _, u := range []string{"", "?unit=", "?unit=avrx", "?unit=CX10", "?unit=avrx&unit=cx10", "?board=cx10"} {
			refused(p+u, "")
		}
	}
	mu.Lock()
	was, had := vrxCaddxPath["cx10"]
	delete(vrxCaddxPath, "cx10")
	job = &Job{Kind: "build"} // one at work: past the switch, and nothing is fetched
	mu.Unlock()
	if c, s := call("/api/vrx/caddx-file?unit=cx10", ""); c == 200 || !strings.Contains(s, "noch nicht geladen") {
		t.Error("the goggles' way back:", c, s)
	}
	if c, s := call("/api/caddx/vrx?unit=cx10", ""); c == 200 || !strings.Contains(s, "läuft schon") {
		t.Error("the goggles' way back:", c, s)
	}
	mu.Lock()
	job = nil
	if had {
		vrxCaddxPath["cx10"] = was
	}
	mu.Unlock()

	// what the page is told: the released devices, in the finished release alone
	_, s := call("/api/state", "")
	var st struct {
		Beta    bool
		Options map[string][]Option
	}
	if err := json.Unmarshal([]byte(s), &st); err != nil || st.Beta {
		t.Fatal(err, s)
	}
	if g := slices.Sorted(maps.Keys(st.Options)); !slices.Equal(g, []string{"air", "cx10", "cx10-watch", "p1-gnd", "sd", "vr04"}) {
		t.Error("options for", g)
	}
	if o := st.Options["p1-gnd"]; len(o) != 1 || o[0].Tag != "v1.12.6" || o[0].Beta {
		t.Error("P1:", o)
	}
	if o := st.Options["cx10"]; len(o) != 1 || o[0].Tag != "v1.12.6" || o[0].Beta {
		t.Error("goggles:", o)
	}
	if c, s := call("/api/p1/detect", `{"board":"p1-gnd"}`); c != 200 || !strings.Contains(s, `"none"`) {
		t.Error(c, s)
	}
	if c, s := call("/api/p1/unit", `{"board":"p1-gnd"}`); c != 200 || !strings.Contains(s, "false") {
		t.Error(c, s)
	}
	// a pre-release, and a file next to the patcher
	if c, s := call("/api/p1/build", `{"board":"p1-gnd","tag":"v1.12.7-beta1"}`); c == 200 || !strings.Contains(s, "fehlt im Release") {
		t.Error(c, s)
	}
	t.Setenv("PATCHER_BESIDE", t.TempDir())
	os.WriteFile(filepath.Join(os.Getenv("PATCHER_BESIDE"), "PandoraOS-9-P1-HD-VRX.fwu"), []byte("x"), 0o644)
	refused("/api/p1/build", `{"board":"p1-gnd","file":"PandoraOS-9-P1-HD-VRX.fwu"}`)
	mu.Lock()
	n := len(options("p1-gnd"))
	mu.Unlock()
	if n != 1 {
		t.Error("the file next to the patcher is on offer")
	}
}

// Another device at the cable, or one that says what it is: a clear word, and nothing started.
func TestSwitchOffOtherDevice(t *testing.T) {
	p1Is(t, true)
	call := switchedOff(t, nil)
	t.Setenv("PATCHER_P1_ANYOS", "1")
	hint := "noch Beta: unter „Weitere Optionen“"
	for name, d := range map[string][]usbDev{
		"air unit, fpvOS": {{ID: usbFpvos + `\FPVOS-P1-AIR`}},
		"AIO, fpvOS":      {{ID: usbFpvos + `\FPVOS-P1-AIO`}},
		"air unit, stock": {{ID: usbP1Stock + `\0123`}, {ID: usbP1Stock + `&MI_00\6&1`, Compat: []string{`USB\Class_E0`}}, {ID: usbP1Stock + `&MI_01\6&1`, Compat: []string{`USB\Class_02`}}},
	} {
		p1USB = func() ([]usbDev, error) { return d, nil }
		if c, s := call("/api/p1/detect", `{"board":"p1-gnd"}`); c != 200 || !strings.Contains(s, `"stop"`) || !strings.Contains(s, hint) || strings.Contains(s, "Oben das richtige") {
			t.Error(name, c, s)
		}
		if c, s := call("/api/p1/prepare", `{"board":"p1-gnd"}`); c == 200 {
			t.Error(name, "prepared", s)
		} else if name == "air unit, stock" && !strings.Contains(s, hint) {
			t.Error(name, s)
		}
	}
	p1USB = func() ([]usbDev, error) { return nil, nil }
	for hw, want := range map[string]string{"V2.0": "VR04 HD ohne Pro", "V2.1": "VR04 HD Pro", "V2.2": "kennt der Patcher nicht"} {
		p1UnitAsk = func() (string, error) { return "tree=betafpv,p1-gnd\nhw=" + hw + "\n", nil }
		c, s := call("/api/p1/unit", `{"board":"p1-gnd"}`)
		if c == 200 || !strings.Contains(s, want) || strings.Contains(s, hint) != (hw == "V2.1") {
			t.Error(hw, c, s)
		}
	}
	p1UnitAsk = func() (string, error) { return "tree=betafpv,p1-gnd\nhw=V2.3\n", nil }
	if c, s := call("/api/p1/unit", `{"board":"p1-gnd"}`); c != 200 || !strings.Contains(s, "true") {
		t.Error("the P1 HD VRX itself:", c, s)
	}
	// ... and with the switch on where to find it: at the top
	beta.Store(true)
	p1UnitAsk = func() (string, error) { return "tree=betafpv,p1-gnd\nhw=V2.0\n", nil }
	if _, s := call("/api/p1/unit", `{"board":"p1-gnd"}`); !strings.Contains(s, "Oben das richtige Gerät auswählen.") {
		t.Error(s)
	}
}

func p1Zip(device string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(map[string]any{"format": "pandora-p1", "v": 1, "device": device, "version": "1.12.6", "label": "PandoraOS 1", "name": "PandoraOS-1-P1.fwu",
		"base": map[string]any{"sha256": p1Bases[device].sha}, "out": map[string]any{"size": 1, "sha256": sha256hex([]byte("x"))}, "files": []any{}})
	z.Close()
	return b.Bytes()
}

// watchOnly: as p1Zip, labelled as the spectator mode.
func watchOnly(device, version string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(map[string]any{"device": device, "version": version, "label": "PandoraOS " + version + " Spectator"})
	z.Close()
	return b.Bytes()
}

// A package of the goggles', handed in as the P1's: refused by what is in it.
func TestSwitchOffForeignPackage(t *testing.T) {
	p1Is(t, true)
	call := switchedOff(t, nil)
	c, s := call("/api/upload?what=p1&board=p1-gnd&name=PandoraOS-1-P1-HD-VRX.pandora-p1", string(p1Zip("vr04")))
	if c != 200 {
		t.Fatal(c, s)
	}
	for i := 0; ; i++ {
		mu.Lock()
		j := job.copied()
		mu.Unlock()
		if j.Finished {
			if !strings.Contains(j.Error, "anderes Gerät") {
				t.Error(j.Error)
			}
			break
		}
		if i > 500 {
			t.Fatal("hangs")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if c, s := call("/api/p1/firmware?board=p1-gnd", ""); c == 200 || s != "Die Firmware ist noch nicht gebaut." {
		t.Error(c, s)
	}
}

// 1.12.5 has no package for the P1: said so, no beta instead of it.
func TestSwitchOffReleaseWithoutP1(t *testing.T) {
	p1Is(t, true)
	fin := relOf("v1.12.5", false, "PandoraOS-1.12.5-VRXPro.pandora", "PandoraOS-Air-1.14.pandora")
	call := switchedOff(t, fin, fin, relOf("v1.12.6-beta1", true, "PandoraOS-1.12.6-beta1-P1-HD-VRX.pandora-p1"))
	for _, tag := range []string{"v1.12.5", "v1.12.6-beta1"} {
		if c, s := call("/api/p1/build", `{"board":"p1-gnd","tag":"`+tag+`"}`); c == 200 || !strings.Contains(s, "fehlt im Release") {
			t.Error(tag, c, s)
		}
	}
	if _, s := call("/api/state", ""); !strings.Contains(s, `"p1-gnd":[]`) {
		t.Error(s)
	}
}

// What a finished release holds: tools/release_pruefen.py lets none out without a package for every released device.
func TestReleaseComplete(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	src := func(name string) []byte {
		var b bytes.Buffer
		g := gzip.NewWriter(&b)
		w := tar.NewWriter(g)
		w.WriteHeader(&tar.Header{Name: name, Size: 1, Mode: 0o644})
		w.Write([]byte("x"))
		w.Close()
		g.Close()
		return b.Bytes()
	}
	good := map[string][]byte{"PandoraOS-1.12.6-VRXPro.pandora": []byte("x"), "PandoraOS-Air-1.14.pandora": []byte("x"), "PandoraOS-1.12.6-P1-HD-VRX.pandora-p1": p1Zip("p1-gnd"), "PandoraOS-1.12.6-VR04-HD.pandora-p1": p1Zip("vr04"), "PandoraOS-1.12.6-AscentGoggles.pandora-p1": p1Zip("cx10"),
		patcherAsset: []byte("MZ"), "PandoraOS-1.12.6-Quellcode-Patches.tar.gz": src("a/b.c")}
	run := func(change map[string][]byte, sums func(string) string, args ...string) (string, bool) {
		d := t.TempDir()
		m := maps.Clone(good)
		maps.Copy(m, change)
		list := ""
		for n, b := range m {
			if b != nil {
				os.WriteFile(filepath.Join(d, n), b, 0o644)
				list += sha256hex(b) + "  " + n + "\n"
			}
		}
		if sums != nil {
			list = sums(list)
		}
		os.WriteFile(filepath.Join(d, "SHA256SUMS.txt"), []byte(list), 0o644)
		out, err := exec.Command("python3", append([]string{"-I", "tools/release_pruefen.py", d}, args...)...).CombinedOutput()
		return string(out), err == nil
	}
	if s, ok := run(nil, nil); !ok {
		t.Fatal(s)
	}
	for d := range released { // every released device's package is missed (the tool reads the list itself)
		c := map[string][]byte{}
		for n := range good {
			if assetRe[d].MatchString(n) {
				c[n] = nil
			}
		}
		if s, ok := run(c, nil); len(c) != 1 || ok || !strings.Contains(s, "Paket für "+d+": fehlt") {
			t.Error(d, c, s)
		}
		if s, ok := run(c, nil, "--beta"); !ok {
			t.Error(d, s)
		}
	}
	// the goggles' spectator mode: may be there, under its own name only
	if s, ok := run(map[string][]byte{"PandoraOS-2.1-AscentGoggles-Spectator.pandora-p1": watchOnly("cx10", "2.1")}, nil); !ok {
		t.Error(s)
	}
	for want, c := range map[string]map[string][]byte{
		"gehört nicht":     {"PandoraOS-1.12.6-P1-HD-VRX.fwu": []byte("x")},
		"Herstellerdatei":  {"PandoraOS-1.12.6-VRXPro.pandora": []byte("FPVOSUP1x")},
		"darin a/x.fwu":    {"PandoraOS-1.12.6-Quellcode-Patches.tar.gz": src("a/x.fwu")},
		"ist für vr04":     {"PandoraOS-1.12.6-P1-HD-VRX.pandora-p1": p1Zip("vr04")},
		"(Zuschauermodus)": {"PandoraOS-1.12.6-AscentGoggles.pandora-p1": watchOnly("cx10", "1.12.6")},
		"ist für avrx":     {"PandoraOS-2.1-AscentGoggles-Spectator.pandora-p1": watchOnly("avrx", "2.1")},
		"nicht lesbar":     {"PandoraOS-1.12.6-P1-HD-VRX.pandora-p1": []byte("x")},
		"Vorabversion":     {"PandoraOS-1.12.6-beta1-VR04-HD.pandora-p1": p1Zip("vr04")},
		"Patcher fehlt":    {patcherAsset: nil},
		"nur geprüft":      {"PandoraOS-1.12.6-P1-AIO.pandora-p1": p1Zip("p1-aio")},
		"Quellpaket fehlt": {"PandoraOS-1.12.6-Quellcode-Patches.tar.gz": nil},
	} {
		if s, ok := run(c, nil); ok || !strings.Contains(s, want) {
			t.Error(want, "|", s)
		}
	}
	for want, f := range map[string]func(string) string{
		"nicht in SHA256SUMS": func(string) string { return "" },
		"Summe stimmt nicht":  func(s string) string { return strings.ReplaceAll(s, sha256hex([]byte("MZ")), sha256hex(nil)) },
		"aber nicht da":       func(s string) string { return s + sha256hex(nil) + "  PandoraOS-x.pandora\n" },
	} {
		if s, ok := run(nil, f); ok || !strings.Contains(s, want) {
			t.Error(want, "|", s)
		}
	}
}
