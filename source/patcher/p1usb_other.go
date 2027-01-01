// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Windows only. For the tests in a browser PATCHER_P1_USB names a file that says
// what is plugged in: a device per line, its instance id and compatible ids, tabs between.
func usbDevices() ([]usbDev, error) {
	b, err := os.ReadFile(os.Getenv("PATCHER_P1_USB"))
	if err != nil {
		return nil, errors.New("Windows only")
	}
	var l []usbDev
	for _, s := range strings.Split(string(b), "\n") {
		if f := strings.Split(strings.TrimSpace(s), "\t"); f[0] != "" {
			l = append(l, usbDev{ID: strings.ToUpper(f[0]), Compat: f[1:]})
		}
	}
	return l, nil
}

func tieToUs(c *exec.Cmd) func() { return func() {} }
