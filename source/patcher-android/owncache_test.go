// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "testing"

// ownCache: an empty folder for what the patcher keeps. The PC finds it by TMPDIR, the app by PATCHER_HOME.
func ownCache(t *testing.T) {
	d := t.TempDir()
	t.Setenv("TMPDIR", d)
	t.Setenv("PATCHER_HOME", d)
}

// pcDisks: tests that need Windows' list of drives. The app has none: it writes and
// reads the card itself (handy_card.go, handy_files.go), with tests of its own.
func pcDisks(t *testing.T) {
	if volumeRoot("E") == "" && prepareDisk(0) != nil {
		t.Skip("only on the PC")
	}
}
