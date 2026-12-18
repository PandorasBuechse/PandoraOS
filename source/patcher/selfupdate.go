package main

// PandoraOS Patcher 1.7: the patcher updates itself. At start it already fetches
// the newest release (release.go); when that is newer than this patcher and
// carries a PandoraOS-Patcher.exe, the page offers it. On "update" the new
// exe is downloaded, checked against the release's SHA256SUMS.txt, put in
// place of this one (Windows lets a running exe be renamed, not replaced:
// this one becomes .old and is removed at the next start) and started; this
// one then ends. Nothing happens without the user's click.

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const patcherAsset = "PandoraOS-Patcher.exe"

// verParts reads "v1.6.1", "1.6" or "PandoraOS 1.6.1" into its numbers.
func verParts(s string) []int {
	s = strings.TrimSpace(s)
	i := strings.IndexFunc(s, func(r rune) bool { return r >= '0' && r <= '9' })
	if i < 0 {
		return nil
	}
	s = s[i:]
	var out []int
	for _, f := range strings.Split(s, ".") {
		j := 0
		for j < len(f) && f[j] >= '0' && f[j] <= '9' {
			j++
		}
		if j == 0 {
			break
		}
		n, _ := strconv.Atoi(f[:j])
		out = append(out, n)
		if j < len(f) { // "1-rc2" and the like: stop at the first non-digit
			break
		}
	}
	return out
}

// newer: a newer than b (1.6.1 > 1.6, 1.10 > 1.9).
func newer(a, b string) bool {
	pa, pb := verParts(a), verParts(b)
	if len(pa) == 0 || len(pb) == 0 {
		return false
	}
	for i := 0; i < len(pa) || i < len(pb); i++ {
		x, y := 0, 0
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// patcherUpdate: the release's patcher, when it is newer than this one and
// this one can replace itself (Windows, the exe). Caller holds mu.
func patcherUpdate() *Asset {
	// 1.8-avrx4: never in the testers' build - the release's patcher (for
	// everyone) has the devices in test locked, and would replace it.
	if testerBuild == "1" {
		return nil
	}
	if rel == nil || (runtime.GOOS != "windows" && os.Getenv("PATCHER_SELFUPDATE_ANYOS") == "") || os.Getenv("PATCHER_NO_SELFUPDATE") != "" {
		return nil
	}
	if !newer(rel.Tag, version) {
		return nil
	}
	for i := range rel.Assets {
		if rel.Assets[i].Name == patcherAsset {
			return &rel.Assets[i]
		}
	}
	return nil
}

// The .old a previous update left behind (it may still be closing).
func cleanupOldExe() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	old := exe + ".old"
	if _, err := os.Stat(old); err != nil {
		return
	}
	go func() {
		for i := 0; i < 20; i++ {
			if e := os.Remove(old); e == nil || os.IsNotExist(e) {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

func apiSelfUpdate(w http.ResponseWriter, r *http.Request) (any, error) {
	if r.Method != "POST" {
		return nil, errors.New("POST")
	}
	mu.Lock()
	a := patcherUpdate()
	release := rel
	if a == nil {
		mu.Unlock()
		return nil, errors.New("keine neuere Patcher-Version im Release")
	}
	j, err := startJob("selfupdate", "Lade Patcher "+release.Tag+" …")
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	asset := *a
	go func() {
		fail := func(e error) {
			setJob(j, func(j *Job) { j.Text = "✖ " + e.Error(); j.Error = e.Error(); j.Finished = true })
		}
		exe, err := os.Executable()
		if err != nil {
			fail(err)
			return
		}
		if p, err := filepath.EvalSymlinks(exe); err == nil {
			exe = p
		}
		// Downloaded and checked into the cache first (release.download).
		got, err := release.download(&asset, cacheDir(), func(done, total int64) {
			setJob(j, func(j *Job) { j.Done, j.Total = done, total })
		})
		if err != nil {
			fail(err)
			return
		}
		setJob(j, func(j *Job) { j.Text = "Neue Version wird eingesetzt …" })
		// Next to this exe, so the rename below stays on one drive.
		next := exe + ".new"
		if err := copyFile(got, next, func(int64) {}); err != nil {
			fail(fmt.Errorf("Der Patcher kann in seinem Ordner nicht schreiben (Schreibrechte?): %w", err))
			return
		}
		os.Chmod(next, 0o755) // runnable where that matters (a test on Linux)
		old := exe + ".old"
		os.Remove(old)
		if err := os.Rename(exe, old); err != nil {
			os.Remove(next)
			fail(fmt.Errorf("Der Patcher kann sich nicht ersetzen: %w", err))
			return
		}
		if err := os.Rename(next, exe); err != nil {
			os.Rename(old, exe) // put this one back
			os.Remove(next)
			fail(fmt.Errorf("Der Patcher kann die neue Version nicht einsetzen: %w", err))
			return
		}
		cmd := exec.Command(exe)
		cmd.Dir = filepath.Dir(exe)
		ownConsole(cmd) // its own window; this one's closes as this one ends
		if err := cmd.Start(); err != nil {
			// The new one is in place; it starts by hand.
			fail(fmt.Errorf("Neue Version eingesetzt, aber nicht gestartet – bitte den Patcher neu öffnen (%v)", err))
			return
		}
		setJob(j, func(j *Job) {
			j.Text = "✔ Patcher " + release.Tag + " gestartet – er öffnet sich in einem neuen Fenster."
			j.Finished = true
		})
		time.Sleep(2 * time.Second) // the page reads the last state
		os.Exit(0)
	}()
	return map[string]bool{"ok": true}, nil
}
