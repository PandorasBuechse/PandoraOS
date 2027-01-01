// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"path/filepath"
	"strings"
)

// isCardWlan: the file with the key, however the copy names its path.
func isCardWlan(p string) bool {
	return strings.EqualFold(filepath.Base(p), "wlan.txt") && strings.EqualFold(filepath.Base(filepath.Dir(p)), "PandoraOS")
}
