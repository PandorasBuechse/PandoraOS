// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// "Perhaps half written" outlives the program and goes only when told so.
func TestWritingMark(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	defer func() { writeMark = map[string]bool{} }()
	say := func(body string) error {
		_, err := apiWriting(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/writing", strings.NewReader(body)))
		return err
	}
	loadWriting()
	if m := writing(); m["avrx"] || m["air"] || m["air-sends"] || m["nexus"] || m["nexus-sends"] || m["cx10"] || len(m) != 6 {
		t.Fatal("fresh start:", m)
	}
	if err := say(`{"unit":"avrx","on":true}`); err != nil {
		t.Fatal(err)
	}
	writeMark = map[string]bool{} // the program starts again
	loadWriting()
	if m := writing(); !m["avrx"] || m["air"] {
		t.Fatal("after a restart:", m)
	}
	if say(`{"unit":"../x","on":true}`) == nil || say(`nonsense`) == nil {
		t.Error("accepted")
	}
	if err := say(`{"unit":"avrx","on":false}`); err != nil {
		t.Fatal(err)
	}
	loadWriting()
	if writing()["avrx"] {
		t.Error("still there")
	}
	// cannot be kept: said before anything is written, and remembered while the program runs
	if err := os.MkdirAll(writeFile("air"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := say(`{"unit":"air","on":true}`); err != errMark || !writing()["air"] {
		t.Error(err, writing())
	}
}

// The version an air image brings: PandoraOS's own, Caddx's, or none.
func TestAirApp(t *testing.T) {
	if airApp([]byte("x")) != "" || airApp(make([]byte, airUbiOffset+ubiPEB)) != "" {
		t.Error("made up a version")
	}
	if f := os.Getenv("PATCHER_TEST_ZIP"); f != "" {
		b, err := zipMember(f, "Ascent_V18.21.10/Ascent_H_Sky_18_21_10.img")
		if err != nil {
			t.Fatal(err)
		}
		if v := airApp(b); v != airStock {
			t.Errorf("Caddx: %q", v)
		}
	}
	if f := os.Getenv("PATCHER_TEST_AIR_IMG"); f != "" { // version=path
		want, p, _ := strings.Cut(f, "=")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if v := airApp(b); v != want {
			t.Errorf("%q, want %q", v, want)
		}
	}
}
