// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "strings"

// cardWindowTitle: an Explorer window's title that shows the card's recordings' area -
// its label "dvr" ("dvr (G:)", "dvr (G:) - File Explorer"), or one of the card's letters.
func cardWindowTitle(title string, letters []string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "dvr" || strings.HasPrefix(t, "dvr (") || strings.HasPrefix(t, "dvr -") {
		return true
	}
	for _, l := range letters {
		if len(l) == 1 && strings.Contains(t, "("+strings.ToLower(l)+":)") {
			return true
		}
	}
	return false
}
