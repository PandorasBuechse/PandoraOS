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
