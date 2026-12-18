package main

import (
	"os"
	"testing"
)

// 1.8-avrx4: the testers' build never offers the release's patcher (it has the
// devices in test locked); the one for everyone does, and keeps the Ascent VRX shut.
func TestTesterBuildNoSelfUpdate(t *testing.T) {
	os.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	defer os.Unsetenv("PATCHER_SELFUPDATE_ANYOS")
	old, oldRel := testerBuild, rel
	defer func() { testerBuild, rel = old, oldRel }()
	rel = &Release{Tag: "v9.9", Assets: []Asset{{Name: patcherAsset, Size: 1}}}
	testerBuild = ""
	if patcherUpdate() == nil {
		t.Fatal("the build for everyone should offer v9.9")
	}
	if avrxOpen() {
		t.Fatal("the Ascent VRX must be shut in the build for everyone")
	}
	testerBuild = "1"
	if patcherUpdate() != nil {
		t.Fatal("the testers' build must not offer an update")
	}
	if !avrxOpen() {
		t.Fatal("the testers' build opens the Ascent VRX")
	}
}
