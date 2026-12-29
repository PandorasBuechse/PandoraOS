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
