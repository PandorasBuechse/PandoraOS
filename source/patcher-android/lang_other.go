// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"os"
	"strings"
)

// osLangs: the app says it (PATCHER_LANGS, "de-DE,en-US"), a Linux PC in its usual variables.
func osLangs() []string {
	if s, ok := os.LookupEnv("PATCHER_LANGS"); ok {
		return strings.Split(s, ",")
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if s := os.Getenv(k); s != "" {
			return []string{s}
		}
	}
	return nil
}
