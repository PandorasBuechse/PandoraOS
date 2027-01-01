// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"crypto/sha256"
	"io"
	"os"
	"testing"
)

func TestWriteVerify(t *testing.T) {
	img := work("img/PandoraOS-1.2.4-VRXPro.img.xz")
	if _, err := os.Stat(img); err != nil {
		t.Skip()
	}
	card := t.TempDir() + "/card.bin"
	f, _ := os.Create(card)
	f.Truncate(4 << 30)
	f.Close()
	os.Setenv("PATCHER_FAKE_DISK", card)
	dev, err := openDisk(7)
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	var last int64
	n, sum, err := writeImage(img, dev, func(p string, d, tot int64) { last = d })
	if err != nil {
		t.Fatal(err)
	}
	if n != 1153433600 || last == 0 {
		t.Fatalf("n=%d last=%d", n, last)
	}
	raw, _ := os.Open(work("img/PandoraOS-1.2.4-VRXPro.img"))
	h := sha256.New()
	io.Copy(h, raw)
	var want [32]byte
	copy(want[:], h.Sum(nil))
	if sum != want {
		t.Fatal("sha of decompressed stream differs from the raw image")
	}
	if err := verifyImage(dev, n, sum, func(string, int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	// a damaged card must be found
	bad := make([]byte, 512)
	for i := range bad {
		bad[i] = 0x55
	}
	dev.WriteAt(bad, 600<<20)
	if err := verifyImage(dev, n, sum, func(string, int64, int64) {}); err == nil {
		t.Fatal("verify missed a damaged sector")
	}
}
