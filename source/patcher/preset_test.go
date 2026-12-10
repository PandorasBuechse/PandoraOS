package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// With PRESET_RECIPE and PRESET_IMAGE set (a VRX recipe with a preset and the
// image it builds): the composer with no choice reproduces the yaml the
// image holds, and a choice lands in exactly those bytes.
func TestPresetAgainstImage(t *testing.T) {
	rp, ip := os.Getenv("PRESET_RECIPE"), os.Getenv("PRESET_IMAGE")
	if rp == "" || ip == "" {
		t.Skip("PRESET_RECIPE / PRESET_IMAGE not set")
	}
	rc, err := readRecipe(rp)
	if err != nil || rc.Preset == nil {
		t.Fatal("recipe without preset", err)
	}
	p := rc.Preset
	img, err := os.Open(ip)
	if err != nil {
		t.Fatal(err)
	}
	defer img.Close()
	read := func(path string) []byte {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var out []byte
		for _, r := range p.Ranges {
			b := make([]byte, r[1])
			if _, err := f.ReadAt(b, r[0]); err != nil {
				t.Fatal(err)
			}
			out = append(out, b...)
		}
		return out
	}
	def, err := p.compose(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(def, read(ip)) {
		t.Fatal("the composed default yaml differs from the image's")
	}
	if err := p.validate(map[string]string{"bf_osd": "1", "tx_power_mw": "25", "pilot_name": "Test Pilot"}); err != nil {
		t.Fatal(err)
	}
	if p.validate(map[string]string{"tx_power_mw": "1000"}) == nil || p.validate(map[string]string{"pilot_name": "a;b"}) == nil || p.validate(map[string]string{"nope": "1"}) == nil {
		t.Fatal("a wrong choice was accepted")
	}
	y, err := p.compose(map[string]string{"bf_osd": "1", "screen_mode": "1280x720@100"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(y, []byte("\nbf_osd: 1\n")) || !bytes.Contains(y, []byte("\nscreen_mode: 1280x720@100\n")) || len(y) != int(p.Size) {
		t.Fatal("the choice is not in the yaml")
	}
	out := filepath.Join(t.TempDir(), "x.img")
	if err := p.write(ip, out, y); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(out), y) {
		t.Fatal("the written image does not hold the yaml")
	}
	// everything else of the image is untouched
	a, _ := os.Stat(ip)
	b, _ := os.Stat(out)
	if a.Size() != b.Size() {
		t.Fatal("size changed")
	}
	fa, _ := os.Open(ip)
	fb, _ := os.Open(out)
	defer fa.Close()
	defer fb.Close()
	ba, bb := make([]byte, 1<<20), make([]byte, 1<<20)
	var pos int64
	for {
		na, ea := fa.Read(ba)
		nb, _ := fb.Read(bb)
		if na != nb {
			t.Fatal("length")
		}
		if na == 0 {
			break
		}
		for i := 0; i < na; i++ {
			if ba[i] != bb[i] {
				in := false
				for _, r := range p.Ranges {
					if pos+int64(i) >= r[0] && pos+int64(i) < r[0]+r[1] {
						in = true
					}
				}
				if !in {
					t.Fatalf("byte %d changed outside the yaml", pos+int64(i))
				}
			}
		}
		pos += int64(na)
		if ea != nil {
			break
		}
	}
}
