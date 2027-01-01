// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows && !handy

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The VRX Pro image's first 34 sectors (its partition table) on a sparse 8 GiB
// "card": p4 goes where the VRX's S35dvrpart would put it. DVRPART_IMAGE: the
// image (vrx...img); the result is left in DVRPART_OUT for sfdisk to check.
func TestDvrPartition(t *testing.T) {
	img := os.Getenv("DVRPART_IMAGE")
	if img == "" {
		t.Skip("DVRPART_IMAGE not set")
	}
	src, err := os.Open(img)
	if err != nil {
		t.Fatal(err)
	}
	head := make([]byte, 34*sector)
	src.ReadAt(head, 0)
	src.Close()
	card := os.Getenv("DVRPART_OUT")
	if card == "" {
		card = filepath.Join(t.TempDir(), "card.img")
	}
	f, err := os.Create(card)
	if err != nil {
		t.Fatal(err)
	}
	f.Truncate(8 << 30)
	f.WriteAt(head, 0)
	dev := fileDisk{f, 8 << 30}
	p, err := addDvrPartition(dev)
	if err != nil {
		t.Fatal(err)
	}
	if p.Offset != 2131968*sector || p.Size != (16777182-2131968+1)*sector || !p.Fresh {
		t.Fatalf("p4 at %d, %d bytes, fresh %v", p.Offset/sector, p.Size/sector, p.Fresh)
	}
	// once more: it is there now
	if _, err := addDvrPartition(dev); err != errHasDvr {
		t.Fatalf("second time: %v", err)
	}
	f.Close()
	// a card that had recordings: the exFAT boot sector stays, nothing to format
	f2, _ := os.Create(filepath.Join(t.TempDir(), "old.img"))
	defer f2.Close()
	f2.Truncate(8 << 30)
	f2.WriteAt(head, 0)
	boot := make([]byte, sector)
	copy(boot[3:], "EXFAT   ")
	f2.WriteAt(boot, 2131968*sector)
	p2, err := addDvrPartition(fileDisk{f2, 8 << 30})
	if err != nil || p2.Fresh {
		t.Fatalf("old card: %v fresh %v", err, p2.Fresh)
	}
	b := make([]byte, sector)
	f2.ReadAt(b, 2131968*sector)
	if !bytes.Equal(b[3:11], []byte("EXFAT   ")) {
		t.Fatal("the recordings' boot sector was touched")
	}
	// not a VRX Pro card: left alone
	f3, _ := os.Create(filepath.Join(t.TempDir(), "other.img"))
	defer f3.Close()
	f3.Truncate(8 << 30)
	if _, err := addDvrPartition(fileDisk{f3, 8 << 30}); err != errNotVrxPro {
		t.Fatalf("blank card: %v", err)
	}
}
