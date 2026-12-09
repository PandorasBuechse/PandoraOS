package main

import (
	"os"
	"testing"
)

func load(t *testing.T, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Skip(p)
	}
	return b
}

func TestAirGood(t *testing.T) {
	for _, p := range []string{"/home/claude/air/pack116/Ascent_H_Sky_18_21_10.img",
		"/home/claude/gh/release-v1.2.1/Ascent_H_Sky_18_21_10.img"} {
		v := checkAirImage("Ascent_H_Sky_18_21_10.img", load(t, p))
		if !v.OK {
			t.Fatalf("%s should pass: %+v", p, v.Checks)
		}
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
	b := append([]byte(nil), load(t, "/home/claude/air/pack116/Ascent_H_Sky_18_21_10.img")...)
	b[9000000] ^= 0x55
	if checkAirImage("Ascent_H_Sky_18_21_10.img", b).OK {
		t.Fatal("damaged image must fail (CRC)")
	}
	if checkAirImage("Ascent_H_Sky_18_21_10 (1).img", load(t, "/home/claude/air/pack116/Ascent_H_Sky_18_21_10.img")).OK {
		t.Fatal("renamed file must fail")
	}
	if checkAirImage("Ascent_H_Sky_18_21_10.img", b[:1000]).OK {
		t.Fatal("truncated must fail")
	}
}
