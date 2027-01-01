// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os/exec"
	"syscall"
)

// ownConsole: the new patcher in a console window of its own (CREATE_NEW_CONSOLE),
// so the old one's window closes when the old one ends (1.7 test: sharing it
// kept the old window open).
func ownConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000010}
}
