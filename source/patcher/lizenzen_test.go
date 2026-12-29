package main

import (
	"os"
	"strings"
	"testing"
)

// What is linked into the exe or carried by it is named on the licence page, with its text.
func TestLicencePage(t *testing.T) {
	b, _ := os.ReadFile("web/lizenzen.txt")
	for _, s := range []string{"\nglibc 2.39 ", "GNU LESSER GENERAL PUBLIC LICENSE", "\nBusyBox 1.37.0", "A note on GPL versions", "\nmusl, ", "\nfpvos-update ", "\nSchrift Chakra Petch", "\nSchrift Share Tech Mono", "\ngithub.com/rasky/go-lzo "} {
		if !strings.Contains(string(b), s) {
			t.Error("missing:", s)
		}
	}
}
