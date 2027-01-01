// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os/exec"
	"testing"
)

// fpvOS 2026.12 on the VR04 HD refuses our package: the page goes over BETAFPV's firmware by
// itself. tools/test_seite_fpvos12.py, in Chromium.
func TestVR04FpvOS12(t *testing.T) {
	if exec.Command("python3", "-c", "import playwright").Run() != nil {
		t.Skip("no playwright")
	}
	if out, err := exec.Command("python3", "tools/test_seite_fpvos12.py").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
