// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

// hsMark: which drives there are and which card is in them, without asking PowerShell.
// Of the other drives only the letter: a hard disk that sleeps is left asleep. An empty
// card reader has a letter too; asked for its volume it just says no (Go switches
// Windows' "no disk" message off for its programs).
func hsMark() string {
	m, err := windows.GetLogicalDrives()
	if err != nil {
		return ""
	}
	var b strings.Builder
	for i := 0; i < 26; i++ {
		if m&(1<<i) == 0 {
			continue
		}
		root, _ := windows.UTF16PtrFromString(string(rune('A'+i)) + `:\`)
		switch windows.GetDriveType(root) {
		case windows.DRIVE_FIXED:
			fmt.Fprintf(&b, "%c ", 'A'+i)
		case windows.DRIVE_REMOVABLE:
			var serial uint32
			if windows.GetVolumeInformation(root, nil, 0, &serial, nil, nil, nil, 0) == nil {
				fmt.Fprintf(&b, "%c%08x ", 'A'+i, serial)
			}
		}
	}
	return b.String()
}
