// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// What disk_other.go and disk_windows.go do on the PC. The card is not a drive of the
// system here (handy_card.go), so there is none to list.

import (
	"errors"
	"os/exec"
	"syscall"
)

func allDisks() ([]Disk, error)                                 { return nil, nil }
func volumeRoot(letter string) string                           { return "" }
func prepareDisk(n int) error                                   { return errNoDrive }
func formatDisk(n int) error                                    { return errNoDrive }
func formatDvr(n int, p dvrPart) error                          { return errNoDrive }
func refreshDisk(dev Device)                                    {}
func openDisk(n int) (Device, error)                            { return nil, errNoDrive }
func runElevated(args string) error                             { return errNoDrive }
func startHiddenPowershell(script string, args ...string) error { return nil }
func hideWindow(c *exec.Cmd)                                    {}
func openBrowser(url string)                                    {}
func openFolder(p string)                                       {}

var errNoDrive = errors.New("Das geht nur mit dem Patcher am PC.")

func isFull(err error) bool {
	return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) || errors.Is(err, syscall.EFBIG)
}
