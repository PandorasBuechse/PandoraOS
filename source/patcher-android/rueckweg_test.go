// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"os/exec"
	"testing"
)

// The way back of the Ascent VRX: tools/test_rueckweg.mjs, with node from the
// path or NODE.
func TestVrxWayBackKernel(t *testing.T) {
	node := os.Getenv("NODE")
	if node == "" {
		node, _ = exec.LookPath("node")
	}
	if node == "" {
		t.Skip("no node")
	}
	if out, err := exec.Command(node, "tools/test_rueckweg.mjs").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
