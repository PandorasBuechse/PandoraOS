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
