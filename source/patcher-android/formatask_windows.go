// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The dialogs of Explorer's that are open, with the texts in them (under enumMu).
var (
	dialogOut map[windows.HWND]string
	dialogCB  = syscall.NewCallback(func(h uintptr, _ uintptr) uintptr {
		hw := windows.HWND(h)
		var cls [64]uint16
		if n, _ := windows.GetClassName(hw, &cls[0], int32(len(cls))); n > 0 && windows.UTF16ToString(cls[:n]) == "#32770" && windows.IsWindowVisible(hw) && ofExplorer(hw) {
			dialogOut[hw] = windowText(h)
		}
		return 1
	})
	childOut []string
	childCB  = syscall.NewCallback(func(h uintptr, _ uintptr) uintptr {
		if t := windowText(h); t != "" {
			childOut = append(childOut, t)
		}
		return 1
	})
	procEnumChildWindows = user32dll.NewProc("EnumChildWindows")
)

func windowText(h uintptr) string {
	var t [260]uint16
	n, _, _ := procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)))
	return windows.UTF16ToString(t[:n])
}

func ofExplorer(h windows.HWND) bool {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(h, &pid); err != nil || pid == 0 {
		return false
	}
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(p)
	var name [windows.MAX_PATH]uint16
	n := uint32(len(name))
	if windows.QueryFullProcessImageName(p, 0, &name[0], &n) != nil {
		return false
	}
	return strings.EqualFold(filepath.Base(windows.UTF16ToString(name[:n])), "explorer.exe")
}

// dialogs: title and texts of each.
func dialogs() (map[windows.HWND]string, map[windows.HWND][]string) {
	enumMu.Lock()
	defer enumMu.Unlock()
	dialogOut = map[windows.HWND]string{}
	windows.EnumWindows(dialogCB, nil)
	texts := map[windows.HWND][]string{}
	for h := range dialogOut {
		childOut = nil
		procEnumChildWindows.Call(uintptr(h), childCB, 0)
		texts[h] = childOut
	}
	return dialogOut, texts
}

// formatWatchRun: 4 times a second, as long as the patcher runs.
func formatWatchRun() {
	w := formatWatchStart()
	for {
		time.Sleep(250 * time.Millisecond)
		w.closeNew()
	}
}

// formatWatch: the dialogs open before the patcher are never touched.
type formatWatch struct{ seen map[windows.HWND]int }

func formatWatchStart() *formatWatch {
	w := &formatWatch{seen: map[windows.HWND]int{}}
	d, _ := dialogs()
	for h := range d {
		w.seen[h] = -1
	}
	return w
}

// closeNew: the question closed; looked at twice, as its buttons may come after its window.
func (w *formatWatch) closeNew() {
	d, texts := dialogs()
	for h := range w.seen {
		if _, open := d[h]; !open {
			delete(w.seen, h) // its number may come again for another window
		}
	}
	for h, title := range d {
		if w.seen[h] < 0 {
			continue
		}
		if w.seen[h]++; w.seen[h] < 2 {
			continue
		}
		w.seen[h] = -1
		if !formatQuestion(title, texts[h]) {
			if strings.TrimSpace(title) == "Microsoft Windows" { // others are none of the log's business
				watchLog("new Explorer dialog %q %q: left alone", title, texts[h])
			}
			continue
		}
		r, _, err := procPostMessageW.Call(uintptr(h), 0x0010 /* WM_CLOSE: its Cancel */, 0, 0)
		watchLog("Windows asks to format the card (%q %q): cancelled (%d, %v)", title, texts[h], r, err)
	}
}
