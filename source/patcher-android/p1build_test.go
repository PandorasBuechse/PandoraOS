// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// PANDORA_P1 names a folder with fpvOS's public packages (base/) and finished
// packages of p1/pack.py (done/, one per unit). They are not ours to put here.
func p1Real(t *testing.T) map[string][3]string {
	d := os.Getenv("PANDORA_P1")
	if d == "" {
		t.Skip("PANDORA_P1 not set")
	}
	out := map[string][3]string{}
	for board, end := range p1End {
		if board == aioBoardRe || board == "cx10" {
			continue // built another way: TestAioAssemble, TestGogglesBitForBit
		}
		done, _ := filepath.Glob(d + "/done/PandoraOS-*" + end + ".fwu")
		if len(done) != 1 {
			t.Fatal(board, done)
		}
		base := d + "/base/" + p1Bases[board].name
		ours := filepath.Join(t.TempDir(), strings.Replace(strings.TrimSuffix(filepath.Base(done[0]), ".fwu"), "PandoraOS-Air-", "PandoraOS-", 1)+".pandora-p1")
		if made := strings.TrimSuffix(done[0], ".fwu") + ".pandora-p1"; sha256File(made) != "" {
			ours = made // the Ascent VRX's: tools/p1/make_part_avrx.py in the VRX tree
		} else if b, err := exec.Command("python3", "-I", "tools/make-pandora-p1.py", base, done[0], ours).CombinedOutput(); err != nil {
			t.Fatal(string(b))
		}
		out[board] = [3]string{base, done[0], ours}
	}
	return out
}

func TestP1BitForBit(t *testing.T) {
	for board, f := range p1Real(t) {
		m, err := p1ReadManifest(f[2])
		if err != nil {
			t.Fatal(err)
		}
		base, _ := os.ReadFile(f[0])
		want, _ := os.ReadFile(f[1])
		t0, last := time.Now(), int64(0)
		got, err := p1Assemble(m, base, func(d, n int64) {
			if d < last || d > n {
				t.Error("progress", d, n)
			}
			last = d
		})
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal(board, err)
		}
		if m.Kernel != nil { // a base with another kernel than the one it stands for
			was := m.Kernel.Before
			m.Kernel.Before = m.Kernel.SHA
			if _, err := p1Assemble(m, base, func(int64, int64) {}); err == nil {
				t.Error("kernel: not refused")
			}
			m.Kernel.Before = was
		}
		t.Log(board, len(got), time.Since(t0))
		// anything else than what was tested must end in an error, never in a file
		for name, bend := range map[string]func(m *p1Manifest, base []byte){
			"base": func(_ *p1Manifest, b []byte) { b[len(b)-9] ^= 1 },
			"part": func(m *p1Manifest, _ []byte) {
				m.parts[m.Files[0].Part] = append([]byte("#"), m.parts[m.Files[0].Part]...)
			},
			"path":     func(m *p1Manifest, _ []byte) { m.Files[0].Path = "etc/none" },
			"before":   func(m *p1Manifest, _ []byte) { m.Files[0].Before = m.Files[0].SHA },
			"remove":   func(m *p1Manifest, _ []byte) { m.Remove = append(m.Remove, "etc/none") },
			"remove 1": func(m *p1Manifest, _ []byte) { m.Remove = append(m.Remove, m.Files[0].Path) },
			"label":    func(m *p1Manifest, _ []byte) { m.Label += "x" },
		} {
			m, _ := p1ReadManifest(f[2])
			b := bytes.Clone(base)
			bend(m, b)
			out, err := p1Assemble(m, b, func(int64, int64) {})
			if p1Spliced(board) && err == nil && bytes.Equal(out, want) {
				continue // its system is a squashfs: the list of files is not used, and nothing else came out
			}
			if err == nil || out != nil {
				t.Error("not refused:", board, name)
			}
		}
	}
}

// The test versions that never start on the Ascent VRX: nowhere on offer, taken by no way in.
func TestDeadAvrx(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATCHER_BESIDE", d)
	for _, n := range []string{"PandoraOS-1.8-avrx3-AscentVRX.fwu", "PandoraOS-1.8-avrx3-AscentVRX.pandora-p1", "PandoraOS-1.12.4-AscentVRX.pandora-p1"} {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0o644)
	}
	if l := p1Local("avrx"); len(l) != 1 || l[0].File != "PandoraOS-1.12.4-AscentVRX.pandora-p1" {
		t.Error(l)
	}
	if err := p1Finish(&Job{}, "avrx", filepath.Join(d, "PandoraOS-1.8-avrx3-AscentVRX.fwu")); err != errDeadAvrx {
		t.Error(err)
	}
	js := []byte(`{"format":1,"kind":"avrx","name":"PandoraOS-1.8-avrx3-AscentVRX.fwu","out":{"size":1,"sha256":"` + strings.Repeat("0", 64) + `"}}`)
	p := filepath.Join(d, "x.pandora")
	os.WriteFile(p, append(append([]byte("PNDR1\n"), byte(len(js)), byte(len(js)>>8), 0, 0), js...), 0o644)
	if _, err := readRecipe(p); err != errDeadAvrx {
		t.Error(err)
	}
}

func TestP1ManifestRefused(t *testing.T) {
	part := []byte("x")
	good := map[string]any{"format": "pandora-p1", "v": 1, "device": "p1-gnd", "label": "PandoraOS 1", "name": "PandoraOS-1-P1-HD-VRX.fwu",
		"base": map[string]any{"sha256": p1Bases["p1-gnd"].sha}, "out": map[string]any{"size": 1, "sha256": sha256hex(part)},
		"files": []any{map[string]any{"path": "a", "part": "parts/0", "size": 1, "sha256": sha256hex(part)}}}
	read := func(change map[string]any, part []byte) error {
		m := map[string]any{}
		for k, v := range good {
			m[k] = v
		}
		for k, v := range change {
			m[k] = v
		}
		p := filepath.Join(t.TempDir(), "x")
		f, _ := os.Create(p)
		z := zip.NewWriter(f)
		w, _ := z.Create("manifest.json")
		json.NewEncoder(w).Encode(m)
		w, _ = z.Create("parts/0")
		w.Write(part)
		z.Close()
		f.Close()
		_, err := p1ReadManifest(p)
		return err
	}
	if err := read(nil, part); err != nil {
		t.Fatal(err)
	}
	for i, c := range []map[string]any{{"format": "x"}, {"v": 2}, {"device": "p1-aio"}, {"device": "p1-air"}, {"name": "../PandoraOS-1.fwu"}, {"name": "PandoraOS-/../x.fwu"}, {"label": "fpvOS"}, {"label": "PandoraOS " + strings.Repeat("1", 60)}, {"out": map[string]any{}}} {
		if read(c, part) == nil {
			t.Error("not refused:", i, c)
		}
	}
	// v 2: the Ascent VRX's kernel, never another unit's, and never left out
	k := func(sha string) map[string]any {
		return map[string]any{"part": "parts/0", "size": 1, "sha256": sha, "base_sha256": sha}
	}
	avrx := map[string]any{"v": 2, "device": "avrx", "base": map[string]any{"sha256": p1Bases["avrx"].sha}, "kernel": k(sha256hex(part))}
	if err := read(avrx, part); err != nil {
		t.Error(err)
	}
	for i, c := range []map[string]any{{"v": 1}, {"v": 3}, {"device": "p1-gnd", "base": good["base"]}, {"kernel": nil}, {"kernel": k(sha256hex(nil))}, {"kernel": map[string]any{"part": "parts/9"}}} {
		for n, v := range avrx {
			if _, ok := c[n]; !ok {
				c[n] = v
			}
		}
		if read(c, part) == nil {
			t.Error("kernel: not refused:", i, c)
		}
	}
	// v 2 of the P1 AIO is another one: a spliced squashfs, no kernel
	super := bytes.Repeat([]byte("x"), 96)
	sum := map[string]any{"part": "parts/0", "size": 96, "sha256": sha256hex(super)}
	aio := map[string]any{"v": 2, "device": "p1-aio", "name": "PandoraOS-1-P1-AIO.fwu", "base": map[string]any{"sha256": p1Bases["p1-aio"].sha},
		"splice": map[string]any{"section": aioNames[2], "keep": 97, "super": sum, "tail": sum}}
	if err := read(aio, super); err != nil {
		t.Error(err)
	}
	for i, c := range []map[string]any{{"v": 1}, {"splice": nil}, {"kernel": k(sha256hex(super))}, {"device": "avrx", "base": avrx["base"]}, {"device": "p1-air", "base": map[string]any{"sha256": p1Bases["p1-air"].sha}}} {
		for n, v := range aio {
			if _, ok := c[n]; !ok {
				c[n] = v
			}
		}
		if read(c, super) == nil {
			t.Error("P1 AIO: not refused:", i, c)
		}
	}
	// ... and the Ascent VRX's v 1, as in 1.12.5 Beta 1, still goes
	if err := read(map[string]any{"device": "avrx", "base": avrx["base"]}, part); err != nil {
		t.Error(err)
	}
	if read(nil, []byte("y")) == nil {
		t.Error("a part with a wrong checksum")
	}
}

// A server that breaks off, lies and comes back.
func TestFetchFile(t *testing.T) {
	op, os2 := fetchPause, fetchStall
	fetchPause, fetchStall = time.Millisecond, 2*time.Second
	defer func() { fetchPause, fetchStall = op, os2 }()
	data := bytes.Repeat([]byte("PandoraOS "), 50000)
	var mode string
	var ranges []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ranges = append(ranges, r.Header.Get("Range"))
		n := len(ranges)
		switch {
		case mode == "404":
			w.WriteHeader(404)
		case mode == "busy" && n < 3:
			w.WriteHeader(503)
		case mode == "cut" && n < 3, mode == "dead":
			from := 0
			fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &from)
			w.Header().Set("Content-Length", fmt.Sprint(len(data)-from))
			if from > 0 {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(data)-1, len(data)))
				w.WriteHeader(206)
			}
			w.Write(data[from : from+100000])
		case mode == "stall" && n == 1:
			w.Write(data[:1000])
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		case mode == "damaged" && n == 1, mode == "always damaged":
			w.Write(append([]byte("X"), data[1:]...))
		case mode == "no range":
			if n == 1 {
				w.Header().Set("Content-Length", fmt.Sprint(len(data)))
				w.Write(data[:7])
				return
			}
			w.Write(data)
		case mode == "too long":
			w.Write(append(data, 'x'))
		default:
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
		}
	}))
	defer s.Close()
	for m, want := range map[string]string{"": "", "cut": "", "busy": "", "stall": "", "damaged": "", "no range": "",
		"404": "404", "always damaged": "Prüfsumme", "dead": "", "too long": "zu groß"} {
		mode, ranges = m, nil
		dst := filepath.Join(t.TempDir(), "d", "f")
		err := fetchFile(s.URL, dst, sha256hex(data), int64(len(data)), func(d, n int64) {
			if d > n {
				t.Error("progress", d, n)
			}
		})
		_, there := os.Stat(dst)
		if m == "dead" { // 4 x 100000 of 500000: broken off, and the next click goes on from what arrived (the last bytes may be lost with the line)
			if err == nil || there == nil || !strings.Contains(err.Error(), "derselben Stelle") {
				t.Error(m, err)
			}
			mode, ranges = "", nil
			if err = fetchFile(s.URL, dst, sha256hex(data), int64(len(data)), func(int64, int64) {}); err != nil || !strings.HasPrefix(ranges[0], "bytes=") || ranges[0] < "bytes=300000-" {
				t.Error(m, err, ranges)
			}
			continue
		}
		if want == "" && (err != nil || sha256File(dst) != sha256hex(data)) || want != "" && (err == nil || !strings.Contains(err.Error(), want) || there == nil) {
			t.Errorf("%q: %v", m, err)
		}
		if m == "cut" && (len(ranges) != 3 || ranges[1] != "bytes=100000-" || ranges[2] != "bytes=200000-") {
			t.Error("not gone on:", ranges)
		}
		mode, ranges = "404", nil // there already: not fetched again
		if want == "" {
			if err := fetchFile(s.URL, dst, sha256hex(data), int64(len(data)), func(int64, int64) {}); err != nil || ranges != nil {
				t.Error("again:", err, ranges)
			}
		}
	}
}

func TestOptions(t *testing.T) {
	as := func(l ...string) (a []Asset) {
		for _, n := range l {
			a = append(a, Asset{Name: n})
		}
		return
	}
	l := []Release{
		{Tag: "v1.12.4", Published: "2026-12-25", Assets: as("PandoraOS-1.12.4-VRXPro.pandora", "PandoraOS-Air-1.12.4.pandora", "PandoraOS-Patcher.exe")},
		{Tag: "v1.12.5-beta2", Published: "2026-12-27", Prerelease: true, Assets: as("PandoraOS-1.12.5-beta2-VRXPro.pandora", "PandoraOS-1.12.5-beta2-P1-HD-VRX.pandora-p1", "PandoraOS-Patcher.exe")},
		{Tag: "v9", Published: "2026-12-29", Draft: true, Assets: as("PandoraOS-9-VRXPro.pandora")},
		{Tag: "v1.12.5-beta1", Published: "2026-12-26", Prerelease: true, Assets: as("PandoraOS-1.12.5-beta1-P1-HD-VRX.pandora-p1", "PandoraOS-1.12.5-beta1-P1-Air.pandora-p1")},
		{Tag: "v1.12.4-beta1", Published: "2026-12-24", Prerelease: true, Assets: as("PandoraOS-1.12.4-beta1-VRXPro.pandora", "PandoraOS-1.12.4-beta1-P1-Air.pandora-p1")},
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			json.NewEncoder(w).Encode(l[0])
		} else {
			json.NewEncoder(w).Encode(l)
		}
	}))
	defer s.Close()
	t.Setenv("PATCHER_RELEASE_API", s.URL+"/latest")
	t.Setenv("PATCHER_RELEASES_API", s.URL+"/all")
	t.Setenv("PATCHER_BESIDE", t.TempDir())
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	defer func(a *Release, b []*Release) { rel, rels = a, b; beta.Store(false) }(rel, rels)
	set := func(on bool) {
		if _, err := apiBeta(nil, httptest.NewRequest("POST", "/", strings.NewReader(fmt.Sprintf(`{"on":%v}`, on)))); err != nil || relErr != "" {
			t.Fatal(err, relErr)
		}
		loadBeta()
		if beta.Load() != on {
			t.Fatal("not kept")
		}
	}
	tags := func(what string) string {
		var o []string
		for _, x := range options(what) {
			o = append(o, x.Tag)
		}
		return strings.Join(o, " ")
	}
	loadBeta()
	if beta.Load() {
		t.Fatal("must be off unless switched on")
	}
	set(false)
	if tags("sd") != "v1.12.4" || tags("air") != "v1.12.4" || tags("p1-gnd") != "" {
		t.Error("off:", tags("sd"), tags("air"), tags("p1-gnd"))
	}
	if _, _, err := pickRelease("sd", "v1.12.5-beta2"); err == nil {
		t.Error("a pre-release with the switch off")
	}
	if _, err := betaOnly(apiP1Build)(nil, httptest.NewRequest("POST", "/", strings.NewReader(`{"Board":"p1-gnd","Tag":"v1.12.5-beta2"}`))); err != errBetaOff {
		t.Error(err)
	}
	set(true)
	if tags("sd") != "v1.12.5-beta2 v1.12.4" || tags("air") != "v1.12.4" || tags("p1-gnd") != "v1.12.5-beta2 v1.12.5-beta1" || tags("p1-air") != "v1.12.5-beta1 v1.12.4-beta1" {
		t.Error("on:", tags("sd"), "|", tags("air"), "|", tags("p1-gnd"), "|", tags("p1-air"))
	}
	for tag, want := range map[string]string{"": "v1.12.4", "v1.12.5-beta2": "v1.12.5-beta2", "v1.12.4-beta1": "", "v9": ""} {
		r, _, err := pickRelease("sd", tag)
		if (err == nil) != (want != "") || err == nil && r.Tag != want {
			t.Error(tag, r, err)
		}
	}
	if r, _ := patcherUpdateFor("1.12.5-beta1"); r == nil || r.Tag != "v1.12.5-beta2" {
		t.Error("patcher:", r)
	}
	if r, _ := patcherUpdateFor("1.12.5-beta2"); r != nil {
		t.Error("the same patcher offered again:", r)
	}
	set(false)
	if tags("sd") != "v1.12.4" {
		t.Error("off again:", tags("sd"))
	}
	if r, _ := patcherUpdateFor("1.12.4"); r != nil {
		t.Error("patcher with the switch off:", r)
	}
}

// The Ascent Goggles have no way into the app at all, whatever the beta switch says: only the
// patcher on the PC checks them.
func TestNoGoggles(t *testing.T) {
	on := beta.Load()
	beta.Store(true)
	defer beta.Store(on)
	if p1Bases["cx10"] != nil || assetRe["cx10"] != nil {
		t.Error("offered")
	}
	if _, err := boardOnly(apiP1Build)(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/p1/build", strings.NewReader(`{"board":"cx10","tag":"v1.12.6-beta1"}`))); err == nil {
		t.Error("built")
	}
	if _, err := uploadP1(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/upload?what=p1&board=cx10", strings.NewReader("x")), "x.pandora-p1"); err == nil {
		t.Error("taken")
	}
	p := filepath.Join(t.TempDir(), "x.pandora-p1") // handed in as one for the Ascent VRX
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("manifest.json")
	json.NewEncoder(w).Encode(map[string]any{"format": "pandora-p1", "v": 2, "device": "cx10", "label": "PandoraOS 1", "name": "PandoraOS-1-AscentGoggles.fwu",
		"base": map[string]any{"sha256": p1Bases["avrx"].sha}, "out": map[string]any{"size": 1, "sha256": sha256hex([]byte("x"))}, "files": []any{}})
	z.Close()
	os.WriteFile(p, b.Bytes(), 0o644)
	if err := p1Finish(&Job{}, "avrx", p); err == nil {
		t.Error("taken for the Ascent VRX")
	}
}
