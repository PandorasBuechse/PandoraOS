// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"testing"
)

// LITE_IMAGE names a finished Lite+ image of ours; it is not in the repository.
func load(t *testing.T, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Skip(p)
	}
	return b
}

func TestAirGood(t *testing.T) {
	if v := checkAirImage("Ascent_H_Sky_18_21_10.img", load(t, os.Getenv("LITE_IMAGE"))); !v.OK {
		t.Fatalf("should pass: %+v", v.Checks)
	}
}

func TestAirNoFixup(t *testing.T) {
	v := checkAirImage("Ascent_H_Sky_18_21_10.img", load(t, "/tmp/bad.img"))
	if v.OK {
		t.Fatal("image without space fixup must fail")
	}
	last := v.Checks[len(v.Checks)-1]
	if last.OK {
		t.Fatalf("space fixup check should fail: %+v", last)
	}
}

func TestAirDamaged(t *testing.T) {
	b := append([]byte(nil), load(t, os.Getenv("LITE_IMAGE"))...)
	b[9000000] ^= 0x55
	if checkAirImage("Ascent_H_Sky_18_21_10.img", b).OK {
		t.Fatal("damaged image must fail (CRC)")
	}
	if checkAirImage("Ascent_H_Sky_18_21_10 (1).img", load(t, os.Getenv("LITE_IMAGE"))).OK {
		t.Fatal("renamed file must fail")
	}
	if checkAirImage("Ascent_H_Sky_18_21_10.img", b[:1000]).OK {
		t.Fatal("truncated must fail")
	}
}
