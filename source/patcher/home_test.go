// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"path/filepath"
)

// work: a file of the working folder (PANDORA_HOME, else three folders above this tree) that
// some tests use when it is there.
func work(p string) string {
	h := os.Getenv("PANDORA_HOME")
	if h == "" {
		h = "../../.."
	}
	return filepath.Join(h, p)
}
