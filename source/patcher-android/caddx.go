// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The Caddx firmware zip (Ascent_V18.21.10.zip) that every recipe builds on.
// PandoraOS does not host it: the patcher downloads it from Caddx's own
// download link, or the user downloads it and drops it in. Either way it is
// checked against its SHA-256 and kept in the cache for next time.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// the Caddx firmware every PandoraOS recipe so far builds on: Ascent_V18.21.10.zip
const caddxSHA = "833dc686a71e8e834096bdd97d8fc1392eee550e04bd219d1d6e04dd435a7997"

var errCaddxNeeded = errors.New("caddx-needed")

func caddxPath(want string) string {
	return filepath.Join(cacheDir(), "caddx", want[:16], "Ascent_V18.21.10.zip")
}

// caddxOK: the zips found right in this session (hashing 366 MB takes a moment).
var (
	caddxMu sync.Mutex
	caddxOK = map[string]string{}
)

func caddxKnown(want string) string {
	caddxMu.Lock()
	defer caddxMu.Unlock()
	return caddxOK[want]
}

func caddxFound(want, p string) {
	caddxMu.Lock()
	caddxOK[want] = p
	caddxMu.Unlock()
}

func caddxForget(want string) {
	caddxMu.Lock()
	delete(caddxOK, want)
	caddxMu.Unlock()
}

// haveCaddx: the cached zip, if it is the right one.
func haveCaddx(want string) string {
	if p := caddxKnown(want); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	p := caddxPath(want)
	if sha256File(p) == want {
		caddxFound(want, p)
		return p
	}
	return ""
}

// downloadCaddx tries Caddx's links in turn. The size is not known for certain, and
// Google Drive may answer with a page of its own instead of the zip.
func downloadCaddx(want string, urls []string, prog func(done, total int64)) (string, error) {
	dst := caddxPath(want)
	var last error
	for _, u := range urls {
		if last = fetchAs(u, dst, want, 0, 2<<30, "PK", prog); last == nil {
			caddxFound(want, dst)
			return dst, nil
		}
		if isFull(last) || loadCtx().Err() != nil {
			return "", last
		}
	}
	if last == nil {
		last = errors.New("kein Download-Link")
	}
	return "", last
}

// acceptCaddx takes a zip the user chose, if it is the right one.
func acceptCaddx(src, want string) (string, error) {
	if sha256File(src) != want {
		return "", fmt.Errorf("das ist nicht die Caddx-Firmware V18.21.10 (Prüfsumme passt nicht) - bitte genau diese ZIP aus dem Caddx-Wiki laden")
	}
	dst := caddxPath(want)
	os.MkdirAll(filepath.Dir(dst), 0o755)
	os.Remove(dst)
	if err := os.Rename(src, dst); err != nil {
		if err := copyFile(src, dst, func(int64) {}); err != nil {
			os.Remove(dst)
			return "", err
		}
		os.Remove(src)
	}
	caddxFound(want, dst)
	return dst, nil
}
