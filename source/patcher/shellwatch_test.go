// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os"
	"strings"
	"testing"
)

// 1.12.1-t1: the Explorer watch starts and stops without a Windows (nothing to watch) and writes its log.
func TestShellWatchLog(t *testing.T) {
	os.Remove(watchLogPath())
	done := shellWatchStart(3)
	watchLog("test %d", 1)
	done()
	done() // twice is fine
	b, err := os.ReadFile(watchLogPath())
	if err != nil || !strings.Contains(string(b), "patcher: test 1") {
		t.Fatalf("log: %v %q", err, b)
	}
	if s, err := os.ReadFile(cacheDir() + "/explorer-watch.ps1"); err != nil || !strings.Contains(string(s), "Shell.Application") {
		t.Fatalf("script: %v", err)
	}
	for _, c := range shellWatchPS {
		if c > 127 {
			t.Fatalf("script not ASCII: %q", c)
		}
	}
}
