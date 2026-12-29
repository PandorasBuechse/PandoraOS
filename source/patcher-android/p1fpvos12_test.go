package main

import (
	"os/exec"
	"testing"
)

// fpvOS 2026.12 refuses our P1 packages, and the way round needs Windows: the page stops before
// it writes. tools/test_seite_fpvos12.py, in Chromium.
func TestP1FpvOS12(t *testing.T) {
	if exec.Command("python3", "-c", "import playwright").Run() != nil {
		t.Skip("no playwright")
	}
	if out, err := exec.Command("python3", "tools/test_seite_fpvos12.py").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
