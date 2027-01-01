// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build windows

package main

// 1.12-t8: the empty Explorer window after patching, closed. Turning AutoPlay off
// for the write (autoplay_windows.go) did not stop it: Windows opens the card's new
// recordings' area (label "dvr") in Explorer once it has its drive letter. For as
// long as a card is written and 30 s after, every Explorer window that was not open
// when it started and shows that area ("dvr (G:)", or the card's letter) is closed
// again. A window the user had open before is never touched; neither is a new tab in
// one of them (Windows 11) - only whole new windows.

import (
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32dll          = windows.NewLazySystemDLL("user32.dll")
	procGetWindowTextW = user32dll.NewProc("GetWindowTextW")
	procPostMessageW   = user32dll.NewProc("PostMessageW")
	procSendMsgTimeout = user32dll.NewProc("SendMessageTimeoutW")
	enumMu             sync.Mutex
	enumOut            map[windows.HWND]string
	enumCB             = syscall.NewCallback(func(h uintptr, _ uintptr) uintptr {
		hw := windows.HWND(h)
		var cls [64]uint16
		if n, _ := windows.GetClassName(hw, &cls[0], int32(len(cls))); n > 0 {
			c := windows.UTF16ToString(cls[:n])
			if (c == "CabinetWClass" || c == "ExploreWClass") && windows.IsWindowVisible(hw) {
				var t [260]uint16
				n, _, _ := procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)))
				enumOut[hw] = windows.UTF16ToString(t[:n])
			}
		}
		return 1
	})
)

// explorerWindows: the open Explorer windows and their titles.
func explorerWindows() map[windows.HWND]string {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumOut = map[windows.HWND]string{}
	windows.EnumWindows(enumCB, nil)
	return enumOut
}

type explorerWatch struct{ before map[windows.HWND]string }

func explorerWatchStart() *explorerWatch { return &explorerWatch{before: explorerWindows()} }

// closeNew: Explorer windows opened since the start that show the card; their titles.
func (w *explorerWatch) closeNew(letters []string) []string {
	if w == nil {
		return nil
	}
	var closed []string
	for h, t := range explorerWindows() {
		if _, had := w.before[h]; had {
			continue
		}
		w.before[h] = t // once
		if !cardWindowTitle(t, letters) {
			watchLog("new Explorer window %q (letters of the card %v): not the card's, left alone", t, letters)
			continue
		}
		r, _, err := procPostMessageW.Call(uintptr(h), 0x0010 /* WM_CLOSE */, 0, 0)
		watchLog("new Explorer window %q: told to close (%d, %v)", t, r, err)
		closed = append(closed, t)
	}
	return closed
}

// autoplayNotify: Explorer told that the AutoPlay setting changed (as the Settings app does).
func autoplayNotify() {
	s, _ := windows.UTF16PtrFromString("Software\\Microsoft\\Windows\\CurrentVersion\\Explorer\\AutoplayHandlers")
	var res uintptr
	procSendMsgTimeout.Call(0xFFFF /* HWND_BROADCAST */, 0x001A /* WM_SETTINGCHANGE */, 0, uintptr(unsafe.Pointer(s)),
		0x0002 /* SMTO_ABORTIFHUNG */, 1000, uintptr(unsafe.Pointer(&res)))
}

// open: how many Explorer windows were open at the start (for the log).
func (w *explorerWatch) open() int {
	if w == nil {
		return 0
	}
	return len(w.before)
}
