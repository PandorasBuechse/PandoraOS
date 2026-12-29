package main

import "golang.org/x/sys/windows"

// osLangs: the languages Windows shows itself in, the user's first choice first.
func osLangs() []string {
	l, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return l
}
