// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build handy && !android

package main

import "os"

// Test bench only (android/test), never in the APK: the highscore server, and for aio.py the checksums of what stands in there for BETAFPV's files.
func init() {
	if u := os.Getenv("PATCHER_HS_URL"); u != "" { // a stand-in for the highscore server (highscore.py)
		hsURL = u
	}
	if f := os.Getenv("PATCHER_AIO_STOCK"); f != "" {
		aioStandIns(f)
	}
}
