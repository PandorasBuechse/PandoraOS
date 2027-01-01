// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// With Caddx's 18.21.10 VRX image on the build machine (AVRX_TEST_IMG): the
// partition, the UBI volume and the decoder file's LZ4 blocks as the tools
// that made the recipe saw them.
func TestAvrxChain(t *testing.T) {
	p := os.Getenv("AVRX_TEST_IMG")
	if p == "" {
		t.Skip("AVRX_TEST_IMG not set")
	}
	img, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	part, err := otraPart(img, "userapp0")
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256hex(part); got != "e2b238c45d930d1b94a8e9c31385fb6e7d95b7e863926f9cf1f5ae5f8188cc0a" {
		t.Fatalf("userapp0 %s", got)
	}
	vol, err := ubiVolume(part, "userapp")
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256hex(vol); got != "370318e68839a8295e9bd55dca8922cc10bcafc7ab2e3fd2d60428fe00a7c858" {
		t.Fatalf("userapp volume %s (%d bytes)", got, len(vol))
	}
	var file []byte
	for _, b := range [][2]int{{5883994, 93493}, {5977487, 90687}, {6068174, 21085}} {
		d, err := lz4Block(vol[b[0]:b[0]+b[1]], 131072)
		if err != nil {
			t.Fatal(err)
		}
		file = append(file, d...)
	}
	file = append(file, make([]byte, 998144-len(file))...)
	if got := sha256hex(file); got != "99bc74cdf1e7ded785c2b65440c983f4e128727eb2bbdf309b14ddde668fd8ac" {
		t.Fatalf("chagall.bin %s", got)
	}
}

func TestLz4Bad(t *testing.T) {
	for _, b := range [][]byte{{}, {0x10}, {0x00, 0x00}, {0x0f, 0x01, 0x00}} {
		if _, err := lz4Block(b, 16); err == nil {
			t.Fatalf("%x accepted", b)
		}
	}
}

// The whole recipe (AVRX_TEST_RECIPE), put together as the patcher does it on a
// user's PC: the Caddx image from a zip, fpvOS's bundle from the cache.
func TestAvrxRecipe(t *testing.T) {
	img, rec, fp := os.Getenv("AVRX_TEST_IMG"), os.Getenv("AVRX_TEST_RECIPE"), os.Getenv("AVRX_TEST_FPVOS")
	if img == "" || rec == "" || fp == "" {
		t.Skip("AVRX_TEST_IMG / AVRX_TEST_RECIPE / AVRX_TEST_FPVOS not set")
	}
	dir := t.TempDir()
	zp := filepath.Join(dir, "Ascent_V18.21.10.zip")
	zf, _ := os.Create(zp)
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("Ascent_V18.21.10/Ascent_G_Gnd_18_21_10.img")
	b, _ := os.ReadFile(img)
	w.Write(b)
	zw.Close()
	zf.Close()
	r, err := readRecipe(rec)
	if err != nil {
		t.Fatal(err)
	}
	if r.Kind != "avrx" || r.needsCaddx() != true {
		t.Fatalf("kind %s", r.Kind)
	}
	fb, _ := os.ReadFile(fp)
	q := filepath.Join(dir, "quellen", sha256hex(fb))
	os.MkdirAll(filepath.Dir(q), 0o755)
	os.WriteFile(q, fb, 0o644)
	out := filepath.Join(dir, r.Name)
	if err := r.assemble(zp, dir, out, func(string, int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	if got := sha256File(out); got != r.Out.SHA256 {
		t.Fatalf("built %s", got)
	}
	// a single wrong byte in the Caddx image: nothing is written
	b[len(b)-1] ^= 1
	os.Remove(zp)
	zf, _ = os.Create(zp)
	zw = zip.NewWriter(zf)
	w, _ = zw.Create("Ascent_V18.21.10/Ascent_G_Gnd_18_21_10.img")
	w.Write(b)
	zw.Close()
	zf.Close()
	r2, _ := readRecipe(rec)
	out2 := filepath.Join(dir, "x", r.Name)
	if err := r2.assemble(zp, dir, out2, func(string, int64, int64) {}); err == nil {
		t.Fatal("a damaged Caddx image was accepted")
	}
	if _, err := os.Stat(out2); err == nil {
		t.Fatal("a file was left after a failed build")
	}
}
