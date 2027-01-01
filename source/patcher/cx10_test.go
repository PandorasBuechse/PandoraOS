// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Ascent Goggles' package is put together from fpvOS's package for the Ascent VRX, our part and
// Caddx's own image of the goggles. PANDORA_CX10: a folder with base/, done/ (tools/p1/pack_cx10.py)
// and Caddx's Ascent_V18.21.10.zip; none of it is ours to put here.
func cx10Files(t *testing.T) (part string, base, want, image []byte) {
	d := os.Getenv("PANDORA_CX10")
	if d == "" {
		t.Skip("PANDORA_CX10 not set")
	}
	l, _ := filepath.Glob(d + "/done/PandoraOS-*-AscentGoggles.pandora-p1")
	if len(l) != 1 {
		t.Fatal(l)
	}
	base, _ = os.ReadFile(d + "/base/" + p1Bases["cx10"].name)
	want, _ = os.ReadFile(strings.TrimSuffix(l[0], ".pandora-p1") + ".fwu")
	image, err := zipMember(d+"/Ascent_V18.21.10.zip", caddxGogglesMember)
	if err != nil {
		t.Fatal(err)
	}
	return l[0], base, want, image
}

func TestGogglesBitForBit(t *testing.T) {
	part, base, want, image := cx10Files(t)
	read := func() *p1Manifest {
		m, err := p1ReadManifest(part)
		if err != nil {
			t.Fatal(err)
		}
		m.image = image
		return m
	}
	got, err := p1Assemble(read(), base, func(int64, int64) {})
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal(err, len(got), len(want))
	}
	if _, err := fwuParse(got, boardF401); err != nil {
		t.Error(err)
	}
	if _, err := fwuParse(got, p1Bases["avrx"].board); err == nil {
		t.Error("the package passes for one for the Ascent VRX")
	}
	bent := bytes.Clone(image)
	bent[len(bent)/2] ^= 1
	for name, bend := range map[string]func(m *p1Manifest){
		"image":    func(m *p1Manifest) { m.image = bent },
		"no image": func(m *p1Manifest) { m.image = nil },
		"insert":   func(m *p1Manifest) { m.caddx().Insert++ },
		"edit":     func(m *p1Manifest) { m.caddx().Edits[0].Put = "\"auto\"" },
		"edit at":  func(m *p1Manifest) { m.caddx().Edits[1].At++ },
		"file":     func(m *p1Manifest) { m.caddx().File = "fpv/none" },
		"exists": func(m *p1Manifest) {
			for i := range m.Files {
				if m.Files[i].Mode != 0 {
					m.Files[i].Path = "etc/inittab"
				}
			}
		},
		"dtb":   func(m *p1Manifest) { m.parts[m.Dtb.Part] = []byte("x") },
		"label": func(m *p1Manifest) { m.Label += "x" },
	} {
		m := read()
		bend(m)
		if out, err := p1Assemble(m, base, func(int64, int64) {}); err == nil || out != nil {
			t.Error("not refused:", name)
		}
	}
}

// Nothing of Caddx's may be in what we publish: neither its radio settings nor its decoder's program.
func TestGogglesPartHoldsNothingOfCaddx(t *testing.T) {
	part, _, _, image := cx10Files(t)
	m, _ := p1ReadManifest(part)
	c := m.caddx()
	raw, err := otraPart(image, c.Partition)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := openUBIFS(memBlob(raw))
	theirs, err := u.file(c.File)
	if err != nil {
		t.Fatal(err)
	}
	for n, b := range m.parts {
		for o := 0; o+200 <= len(theirs); o += 200 {
			if bytes.Contains(b, theirs[o:o+200]) {
				t.Fatal(n, "holds a piece of Caddx's file")
			}
		}
	}
}

func TestGogglesManifestRefused(t *testing.T) {
	x := []byte("x")
	s := map[string]any{"part": "parts/0", "size": 1, "sha256": sha256hex(x)}
	c := map[string]any{"member": caddxGogglesMember, "partition": "usr_data0", "file": "a", "image_size": 1, "image_sha256": caddxGogglesSHA, "insert": 5, "size": 9, "sha256": sha256hex(x)}
	file := map[string]any{"path": "a", "part": "parts/0", "size": 10, "sha256": sha256hex(x), "caddx": c}
	good := map[string]any{"format": "pandora-p1", "v": 2, "device": "cx10", "label": "PandoraOS 1", "name": "PandoraOS-1-AscentGoggles.fwu",
		"base": map[string]any{"sha256": p1Bases["cx10"].sha}, "out": s, "kernel": s, "dtb": s, "files": []any{file}}
	with := func(m map[string]any, k string, v any) map[string]any {
		o := map[string]any{k: v}
		for a, b := range m {
			if a != k {
				o[a] = b
			}
		}
		return o
	}
	read := func(m map[string]any) error {
		p := filepath.Join(t.TempDir(), "x")
		f, _ := os.Create(p)
		z := zip.NewWriter(f)
		w, _ := z.Create("manifest.json")
		json.NewEncoder(w).Encode(m)
		w, _ = z.Create("parts/0")
		w.Write(x)
		z.Close()
		f.Close()
		_, err := p1ReadManifest(p)
		return err
	}
	if err := read(good); err != nil {
		t.Fatal(err)
	}
	for name, m := range map[string]map[string]any{
		"v 1":              with(good, "v", 1),
		"no kernel":        with(good, "kernel", nil),
		"no device tree":   with(good, "dtb", nil),
		"device tree":      with(good, "dtb", with(s, "sha256", strings.Repeat("0", 64))),
		"for the VRX":      with(good, "device", "avrx"),
		"for the P1":       with(good, "device", "p1-gnd"),
		"nothing of Caddx": with(good, "files", []any{}),
		"twice":            with(good, "files", []any{file, file}),
		"other image":      with(good, "files", []any{with(file, "caddx", with(c, "image_sha256", caddxVrxSHA))}),
		"other member":     with(good, "files", []any{with(file, "caddx", with(c, "member", caddxVrxMember))}),
		"place":            with(good, "files", []any{with(file, "caddx", with(c, "insert", 9))}),
		"edit too far":     with(good, "files", []any{with(file, "caddx", with(c, "edits", []any{[]any{8, 2, "yy"}}))}),
		"edits crossed":    with(good, "files", []any{with(file, "caddx", with(c, "edits", []any{[]any{6, 1, "y"}, []any{2, 1, "y"}}))}),
		"edit over ours":   with(good, "files", []any{with(file, "caddx", with(c, "edits", []any{[]any{4, 2, "yy"}}))}),
		"edit not one":     with(good, "files", []any{with(file, "caddx", with(c, "edits", []any{[]any{4, 1}}))}),
		"edit longer":      with(good, "files", []any{with(file, "caddx", with(c, "edits", []any{[]any{1, 1, "yy"}}))}),
		"mode":             with(good, "files", []any{file, map[string]any{"path": "b", "part": "parts/0", "size": 1, "sha256": sha256hex(x), "mode": 0o104755}}),
	} {
		if read(m) == nil {
			t.Error("not refused:", name)
		}
	}
}

func TestCaddxEditsAndInsert(t *testing.T) {
	for _, x := range []struct {
		insert int
		edits  []p1Edit
		want   string
	}{{3, nil, "012OURS3456789"}, {3, []p1Edit{{1, 1, "ab"}, {3, 2, "c"}, {9, 1, ""}}, "0ab2OURSc5678"}, {8, []p1Edit{{0, 1, "x"}, {5, 3, "y"}}, "x1234yOURS89"}} {
		c := p1Caddx{Insert: x.insert, Edits: x.edits, p1Sum: p1Sum{Size: 10}}
		got := string(c.put([]byte("0123456789"), []byte("OURS")))
		if n, ok := c.grown(4); got != x.want || !ok || int64(len(got)) != 10+n {
			t.Errorf("%v: %s, %d %v", x, got, n, ok)
		}
	}
}
