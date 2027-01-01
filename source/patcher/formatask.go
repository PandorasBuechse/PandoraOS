// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "strings"

// 1.12.2-t6: Windows' own question "You need to format the disk in drive G: before you
// can use it". Between clearing a card and its new recordings' area being there Windows
// sees a card without a file system, and Explorer asks; a card whose writing was broken
// off asks as it is put in. Yes would spoil the card. For as long as the patcher is open
// (1.12.2-t7) the question is closed as it comes (its Cancel): formatask_windows.go.

// formatQuestion: a new dialog of Explorer's with this title and these texts (its own
// buttons and labels, as far as they can be read) is that question. Its title is always
// "Microsoft Windows": the window "Format" for a drive, chosen by hand, has another. The
// buttons say it in the six languages the VRX speaks and French.
func formatQuestion(title string, texts []string) bool {
	if strings.TrimSpace(title) != "Microsoft Windows" {
		return false
	}
	readable := false
	for _, t := range texts {
		t = strings.ToLower(strings.ReplaceAll(t, "&", ""))
		if strings.TrimSpace(t) == "" {
			continue
		}
		readable = true
		for _, w := range []string{"formatier", "format disk", "format the disk", "formatear", "formatta", "formater", "格式化", "フォーマット"} {
			if strings.Contains(t, w) {
				return true
			}
		}
	}
	return !readable
}
