// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12.5-beta2: recipes of format 2. The kernel, the device tree and the free
// programs of the VRX Pro's image are fpvOS's, unchanged. PandoraOS does not
// pass them on any more: the patcher fetches fpvOS's own public image and takes
// them out of it, as it always did with Caddx's parts and as it does for the P1.
//
// The image is 1.1 GB unpacked, so it is never held in memory nor stored: it is
// unpacked once, from the start to the end, and every piece is written to its
// place on the way.

import (
	"errors"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"slices"
)

const loadFpvos = "Lade die Grunddatei von fpvOS"
const unpackFpvos = "Setze die Teile von fpvOS ein …"

// fpvosFile: the packed image, from beside the patcher, the cache or the net.
func (a *assembler) fpvosFile(s RecipeSource) (string, error) {
	name := filepath.Base(s.Path)
	if near := filepath.Join(besideUs(), name); sha256File(near) == s.SHA256 {
		return near, nil
	}
	p := filepath.Join(a.cache, "fpvos", name)
	a.load(loadFpvos, 0, s.Size)
	err := fetchFile(s.URL, p, s.SHA256, s.Size, func(d, t int64) { a.load(loadFpvos, d, t) })
	var no errHTTP
	if errors.As(err, &no) {
		log.Println("fpvOS:", s.URL, err)
		if onPhone { // there is no folder beside the app
			return "", errors.New("Die Grunddatei von fpvOS ist nicht ladbar.")
		}
		return "", errors.New("Die Grunddatei von fpvOS ist nicht ladbar. Wer sie schon hat, legt sie neben den Patcher: " + name)
	}
	return p, err
}

// fpvosFills writes every piece that comes from the packed image at path into f.
func fpvosFills(path string, fills []Fill, f io.WriterAt, size int64, prog func(done, total int64)) error {
	fills = slices.Clone(fills)
	for _, l := range fills {
		if l.M != "copy" || l.O < 0 || l.N <= 0 || l.SO < 0 || l.O > size-l.N {
			return errors.New("Rezeptdatei beschädigt (Bereich)")
		}
	}
	slices.SortStableFunc(fills, func(x, y Fill) int {
		switch {
		case x.SO < y.SO:
			return -1
		case x.SO > y.SO:
			return 1
		}
		return 0
	})
	r, packed, total, done, err := openImage(path)
	if err != nil {
		return err
	}
	defer done()
	buf := make([]byte, 4<<20)
	var at int64
	var open []Fill // begun, and going on behind this part
	for len(fills) > 0 || len(open) > 0 {
		n, rerr := io.ReadFull(r, buf)
		end := at + int64(n)
		for len(fills) > 0 && fills[0].SO < end {
			open, fills = append(open, fills[0]), fills[1:]
		}
		rest := open[:0]
		for _, l := range open {
			from, to := max(l.SO, at), min(l.SO+l.N, end)
			if _, err := f.WriteAt(buf[from-at:to-at], l.O+from-l.SO); err != nil {
				return err
			}
			if l.SO+l.N > end {
				rest = append(rest, l)
			}
		}
		open, at = rest, end
		prog(packed.n, total)
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			return fmt.Errorf("Image beschädigt: %w", rerr)
		}
	}
	if len(fills) > 0 || len(open) > 0 {
		return errors.New("Rezeptdatei beschädigt (Quelle zu kurz)")
	}
	return nil
}
