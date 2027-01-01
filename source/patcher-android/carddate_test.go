// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteCardDate(t *testing.T) {
	d := filepath.Join(t.TempDir(), "PandoraOS")
	writeCardDate(d)
	b, err := os.ReadFile(filepath.Join(d, "date.txt"))
	if err != nil || string(b) != time.Now().Format("2006-01-02")+"\n" {
		t.Fatalf("date.txt: %q %v", b, err)
	}
}

func TestWritePreviewJPEG(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "p.png")
	img := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	for i := range img.Pix {
		img.Pix[i] = uint8(i)
	}
	f, _ := os.Create(src)
	png.Encode(f, img)
	f.Close()
	dst := filepath.Join(d, "p.jpg")
	if err := writePreviewJPEG(src, dst); err != nil {
		t.Fatal(err)
	}
	g, _ := os.Open(dst)
	defer g.Close()
	c, format, err := image.DecodeConfig(g)
	if err != nil || format != "jpeg" || c.Width != 640 || c.Height != 360 {
		t.Fatalf("got %v %s %dx%d", err, format, c.Width, c.Height)
	}
	if writePreviewJPEG(filepath.Join(d, "none.png"), dst) == nil {
		t.Fatal("a missing picture should fail")
	}
}
