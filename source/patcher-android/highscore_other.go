// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows && !android && !handy

package main

// For trying it on Linux (disk_other.go): the drives are what PATCHER_FAKE_DISKS says at
// the moment, and PATCHER_HS_URL names a stand-in for the highscore server.

import "os"

func init() {
	if u := os.Getenv("PATCHER_HS_URL"); u != "" {
		hsURL = u
	}
}

func hsMark() string {
	b, _ := os.ReadFile(os.Getenv("PATCHER_FAKE_DISKS"))
	return string(b) + os.Getenv("PATCHER_FAKE_DISK")
}
