// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"os"
	"os/exec"
)

// ownConsole: elsewhere (tests on Linux) the new one prints where this one did.
func ownConsole(cmd *exec.Cmd) {
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
}
