// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/ulikunitz/xz"
)

// nullCard: a card of 4 GB that keeps nothing.
type nullCard struct{}

func (nullCard) WriteAt(p []byte, _ int64) (int, error) { return len(p), nil }
func (nullCard) ReadAt(p []byte, _ int64) (int, error)  { return len(p), nil }
func (nullCard) Size() int64                            { return 4 << 30 }
func (nullCard) Close() error                           { return nil }

// An .img.xz cut off anywhere must never count as written.
func TestWriteCutXz(t *testing.T) {
	raw := make([]byte, blk+blk/2+100)
	rand.New(rand.NewSource(1)).Read(raw)
	var b bytes.Buffer
	x, err := xz.NewWriter(&b)
	if err != nil {
		t.Fatal(err)
	}
	x.Write(raw)
	x.Close()
	write := func(n int) (int64, error) {
		p := filepath.Join(t.TempDir(), "a.img.xz")
		os.WriteFile(p, b.Bytes()[:n], 0o644)
		off, _, err := writeImage(p, nullCard{}, func(string, int64, int64) {})
		return off, err
	}
	all := b.Len()
	if off, err := write(all); err != nil || off != int64(len(raw)) {
		t.Fatalf("the whole file: %d %v", off, err)
	}
	for _, n := range []int{all / 3, all / 2, all - 5000, all - 40, all - 13, all - 12, all - 5, all - 1} {
		if off, err := write(n); err == nil {
			t.Errorf("cut to %d of %d: taken as written, %d bytes", n, all, off)
		} else if n < all-40 && err != errCut {
			t.Errorf("cut to %d of %d: %v", n, all, err)
		} else {
			t.Log(n-all, err)
		}
	}
}
