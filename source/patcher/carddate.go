// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Patcher 1.12: today's date on the card, PandoraOS/date.txt ("YYYY-MM-DD"),
// whenever the patcher puts something there itself (a race track, saved
// settings). The VRX has no clock that runs while it is off; it takes the
// date for the start screen's season greeting from there (base/season.hpp),
// as from the phone when its web page is opened. Best effort: an error here
// never fails the copy it rides on.

import (
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"time"
)

func writeCardDate(pandoraDir string) {
	_ = os.MkdirAll(pandoraDir, 0o755)
	_ = os.WriteFile(filepath.Join(pandoraDir, "date.txt"), []byte(time.Now().Format("2006-01-02")+"\n"), 0o644)
}

// The preview picture for the VRX: a JPEG at most 640 wide (the VRX reads
// JPEG like its own thumbnails; Uncrashed's previews are big PNGs).
func writePreviewJPEG(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 2 || h < 2 {
		return errors.New("Vorschaubild zu klein")
	}
	nw := w
	if nw > 640 {
		nw = 640
	}
	nh := h * nw / w
	out := image.NewRGBA(image.Rect(0, 0, nw, nh))
	// a box filter: each output pixel the average of the input pixels under it
	for y := 0; y < nh; y++ {
		y0, y1 := y*h/nh, (y+1)*h/nh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < nw; x++ {
			x0, x1 := x*w/nw, (x+1)*w/nw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, n uint32
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, _ := img.At(b.Min.X+xx, b.Min.Y+yy).RGBA()
					r += cr >> 8
					g += cg >> 8
					bl += cb >> 8
					n++
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(bl / n), 255})
		}
	}
	o, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(o, out, &jpeg.Options{Quality: 85}); err != nil {
		o.Close()
		return err
	}
	return o.Close()
}
