// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build windows

package main

// 1.12-t7: no empty Explorer window after patching. Writing the card makes Windows
// see new partitions, and the recordings' one (exFAT "dvr", empty when it is new)
// gets a drive letter at the end: with AutoPlay set to "open folder" Explorer
// opens it - an empty window. For as long as the patcher writes a card, AutoPlay
// is off for this user (Settings > Bluetooth & devices > AutoPlay, the same
// switch: HKCU ...\Explorer\AutoplayHandlers DisableAutoplay = 1), and as it was
// again some seconds after the card is done. What it was is kept in a file
// first, so a patcher closed on the way puts it back at its next start.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sys/windows/registry"
)

const autoplayKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\AutoplayHandlers`

type autoplaySaved struct {
	Had   bool   `json:"had"`
	Value uint32 `json:"value"`
}

var autoplayMu sync.Mutex

func autoplayMarker() string { return filepath.Join(cacheDir(), "autoplay-aus.json") }

// autoplayHold: AutoPlay off (what it was saved first, unless a hold before was never released).
func autoplayHold() {
	autoplayMu.Lock()
	defer autoplayMu.Unlock()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, autoplayKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if _, err := os.Stat(autoplayMarker()); err != nil {
		var s autoplaySaved
		if v, _, err := k.GetIntegerValue("DisableAutoplay"); err == nil {
			s = autoplaySaved{Had: true, Value: uint32(v)}
		}
		b, _ := json.Marshal(s)
		os.MkdirAll(cacheDir(), 0o755)
		if os.WriteFile(autoplayMarker(), b, 0o644) != nil {
			return // nothing saved: leave AutoPlay alone
		}
	}
	k.SetDWordValue("DisableAutoplay", 1)
}

// autoplayRelease: AutoPlay as it was before the hold (nothing to do without a saved one).
func autoplayRelease() {
	autoplayMu.Lock()
	defer autoplayMu.Unlock()
	b, err := os.ReadFile(autoplayMarker())
	if err != nil {
		return
	}
	var s autoplaySaved
	if json.Unmarshal(b, &s) != nil {
		os.Remove(autoplayMarker())
		return
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, autoplayKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if s.Had {
		err = k.SetDWordValue("DisableAutoplay", s.Value)
	} else {
		err = k.DeleteValue("DisableAutoplay")
		if err == registry.ErrNotExist {
			err = nil
		}
	}
	if err == nil {
		os.Remove(autoplayMarker())
	}
}
