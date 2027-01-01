// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// PATCHER_TEST_RECIPES=dir with vrx.pandora / air.pandora, PATCHER_TEST_ZIP=Caddx zip
func TestAssemble(t *testing.T) {
	dir, zp := os.Getenv("PATCHER_TEST_RECIPES"), os.Getenv("PATCHER_TEST_ZIP")
	if dir == "" || zp == "" {
		t.Skip("no test recipes")
	}
	for _, n := range []string{"air.pandora", "vrx.pandora"} {
		r, err := readRecipe(filepath.Join(dir, n))
		if err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(t.TempDir(), r.Name)
		if err := r.assemble(zp, t.TempDir(), out, func(string, int64, int64) {}); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if sha256File(out) != r.Out.SHA256 {
			t.Fatal("sha")
		}
		t.Logf("%s ok -> %s", n, r.Name)
	}
}
