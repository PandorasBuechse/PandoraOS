// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// 1.12.3: the BETAFPV P1 (HD VRX and Air), for testers.
//
// A P1 on stock firmware first has to load fpvOS's installer into its memory,
// over a USB loader no browser on Windows can talk to. fpvOS's own "Flasher
// Companion" (GPL v3, github.com/gehee/fpvOS_flasher_companion) does that step:
// the patcher runs it without a window, in its worker mode, and reads its
// progress from a file. That step writes nothing to the unit's flash. The page
// then installs the .fwu over Web Serial.
//
// The very file is pinned: 0.1.3 carries the recovery of fpvOS 2026.11.beta1,
// which the P1 builds are made from.
const (
	p1HelperZip  = "fpvOS-Flasher-Companion-win.zip"
	p1HelperURL  = "https://github.com/gehee/fpvOS_flasher_companion/releases/download/flasher-companion-v0.1.3/" + p1HelperZip
	p1HelperMax  = 40 << 20
	p1HelperSize = 14876797
)

// The zip's SHA-256; a variable only so that a test build can name its stand-in.
var p1HelperSHA = "16feac717189de650969263d5f6f73a17538b7d21ca8d3f6e82da8ae5d5aaae6"

// How long the whole first step may take: the kernel goes over in small frames.
var p1StepLimit = 15 * time.Minute

// How long the driver may still turn up after the helper asked for it by hand.
var p1BindGrace = 10 * time.Second

// p1UpLimit: how long fpvOS's installer may take to show up on USB.
var p1UpLimit = 60 * time.Second

var p1USB = usbDevices // replaced by the tests

// p1Up: "D 0" only says that the boot command went out. Done is when the
// installer (1d6b:0104) is on USB.
func p1Up() error {
	for end := time.Now().Add(p1UpLimit); ; time.Sleep(time.Second) {
		devs, err := p1USB()
		if err != nil {
			return nil // cannot look: connecting shows it
		}
		for _, d := range devs {
			if strings.HasPrefix(d.ID, usbFpvos+`\`) {
				return nil
			}
		}
		if time.Now().After(end) {
			return errors.New("Das Installationsprogramm wurde geladen, meldet sich aber nicht am USB. Gerät stromlos machen und wieder anstecken, dann startet die Original-Firmware.")
		}
	}
}

var p1Boards = map[string]bool{"p1-gnd": true, "p1-air": true, "p1-aio": true, "vr04": true, "vr04-pro": true}

// p1Usb: the unit a board shows itself as on USB, and to fpvOS's helper. The VR04 HD and HD Pro
// goggles carry the P1 HD VRX's board and say the same (p1unit.go asks them which they are).
func p1Usb(board string) string {
	if board == "vr04" || board == "vr04-pro" {
		return "p1-gnd"
	}
	return board
}

// p1HelperPath: replaced by the tests.
var p1HelperPath = p1Helper

// p1Helper: the helper program, taken from the zip next to the patcher, from
// the cache, or from fpvOS's release; the checksum decides in every case.
func p1Helper(prog func(done, total int64)) (string, error) {
	from := []string{filepath.Join(besideUs(), p1HelperZip)}
	from = append(from, filepath.Join(cacheDir(), p1HelperZip))
	for _, p := range from {
		if st, err := os.Stat(p); err != nil || st.Size() > p1HelperMax {
			continue
		}
		if b, err := os.ReadFile(p); err == nil && sha256hex(b) == p1HelperSHA {
			return p1Unpack(b)
		}
	}
	dst := filepath.Join(cacheDir(), p1HelperZip)
	if err := fetchFile(p1HelperURL, dst, p1HelperSHA, p1HelperSize, prog); err != nil {
		return "", err
	}
	b, err := os.ReadFile(dst)
	if err != nil {
		return "", err
	}
	return p1Unpack(b)
}

// p1Unpack: the one .exe of the (checked) zip, written fresh each time.
func p1Unpack(z []byte) (string, error) {
	r, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if err != nil {
		return "", err
	}
	for _, f := range r.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".exe") {
			continue
		}
		rd, err := f.Open()
		if err != nil {
			return "", err
		}
		b, err := io.ReadAll(io.LimitReader(rd, 100<<20))
		rd.Close()
		if err != nil {
			return "", err
		}
		dst := filepath.Join(cacheDir(), "fpvOS-Flasher-Companion-0.1.3.exe")
		if have, err := os.ReadFile(dst); err == nil && bytes.Equal(have, b) {
			return dst, nil // already there; while it runs Windows refuses the write
		}
		return dst, os.WriteFile(dst, b, 0o755)
	}
	return "", errors.New("im Hilfsprogramm von fpvOS fehlt die .exe")
}

// /api/p1/prepare {board}: stock P1 -> fpvOS's installer, running from memory.
func apiP1Prepare(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board string `json:"board"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !p1Boards[q.Board] || q.Board == aioBoardRe {
		return nil, errors.New("unbekanntes Gerät")
	}
	if runtime.GOOS != "windows" && os.Getenv("PATCHER_P1_ANYOS") == "" {
		return nil, errors.New("dieser Schritt geht nur unter Windows")
	}
	if devs, err := p1USB(); err != nil {
		p1Log("USB devices: " + err.Error())
	} else if err := p1Check(devs, q.Board); err == errOtherP1 {
		return nil, betaHint(err, p1There(devs))
	} else if err != nil {
		return nil, err
	} else if p1Kind(devs) == "" {
		p1Log("the interfaces do not say which P1 this is; going by the choice")
	}
	mu.Lock()
	defer mu.Unlock()
	j, err := startJob("download", "Hole das Hilfsprogramm von fpvOS")
	if err != nil {
		return nil, err
	}
	go func() {
		exe, err := p1HelperPath(func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
		if err == nil {
			setJob(j, func(j *Job) { j.Kind, j.Done, j.Total, j.Text = "p1", 0, 0, "Starte das Gerät im Lademodus" })
			err = p1Run(exe, p1Usb(q.Board), func(f func(*Job)) { setJob(j, f) })
		}
		finishJob(j, err)
	}()
	return j.copied(), nil
}

// p1Run runs the helper's worker and turns its lines into the job's progress.
// It counts as done only when the helper says so (D 0), not when it just ends.
func p1Run(exe, board string, set func(func(*Job))) error {
	dir, err := os.MkdirTemp(cacheDir(), "p1-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "status.txt")
	ctx, cancel := context.WithTimeout(context.Background(), p1StepLimit)
	defer cancel()
	c := exec.CommandContext(ctx, exe, "--worker", "--status", path, "--board", board)
	c.Dir = dir
	hideWindow(c)
	if err := c.Start(); err != nil {
		return fmt.Errorf("das Hilfsprogramm von fpvOS startet nicht: %w", err)
	}
	defer tieToUs(c)()
	ended := make(chan struct{}) // closed, so every wait below sees it
	go func() { c.Wait(); close(ended) }()
	var seen int
	var over, done, sent bool
	var bound time.Time // after "W": how long the driver may still turn up
	var failed, noDriver error
	read := func() {
		b, err := os.ReadFile(path)
		if err != nil || len(b) <= seen {
			return
		}
		b = b[seen:]
		end := bytes.LastIndexByte(b, '\n')
		if end < 0 {
			return // a line still being written
		}
		seen += end + 1
		for _, line := range strings.Split(string(b[:end]), "\n") {
			switch u, v, _ := strings.Cut(strings.TrimRight(line, "\r"), "\t"); u {
			case "S":
				p1Log(v)
				sent = sent || strings.HasPrefix(v, "Rebooting")
				if strings.Contains(v, "WinUSB-bound") {
					bound = time.Time{}
				}
				if t := p1Text(v); t != "" {
					set(func(j *Job) { j.Text, j.Done, j.Total = t, 0, 0 })
				}
			case "P":
				if f := strings.Split(v, "\t"); len(f) == 3 {
					d, e1 := strconv.ParseInt(f[1], 10, 64)
					t, e2 := strconv.ParseInt(f[2], 10, 64)
					if e1 == nil && e2 == nil && t > 0 {
						set(func(j *Job) { j.Text, j.Done, j.Total = "Lade das Installationsprogramm in den Arbeitsspeicher", d, t })
					}
				}
			case "W": // the driver did not go in, and the helper would now wait for another program to do it
				p1Log("driver: " + v)
				bound = time.Now().Add(p1BindGrace)
				noDriver = errors.New("Windows hat den USB-Treiber für den Lademodus nicht bekommen. Gerät stromlos machen, wieder anstecken, nochmal versuchen und die Windows-Frage mit „Ja“ beantworten.")
			case "F", "C":
				p1Log("failed: " + v)
				over, failed = true, p1Error(v)
				if sent && strings.Contains(v, "did not appear") {
					failed = errors.New("Das Gerät hat den Neustart-Befehl bekommen, ist aber nicht im Lademodus aufgetaucht. Gerät stromlos machen, wieder anstecken, ganz starten lassen und nochmal versuchen.")
				}
			case "D":
				over, done = true, strings.TrimSpace(v) == "0"
			}
		}
	}
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for !over {
		select {
		case <-ended:
			read()
			if !over {
				if ctx.Err() != nil {
					return errors.New("das Vorbereiten hat zu lange gedauert. Gerät stromlos machen, wieder anstecken und nochmal versuchen.")
				}
				return errors.New("das Hilfsprogramm von fpvOS hat sich vorzeitig beendet. Gerät stromlos machen, wieder anstecken und nochmal versuchen.")
			}
		case <-tick.C:
			read()
			if !over && !bound.IsZero() && time.Now().After(bound) {
				over, failed = true, noDriver
			}
		}
	}
	if failed != nil {
		cancel()
	}
	select { // gone before its folder is removed
	case <-ended:
	case <-time.After(5 * time.Second):
		cancel()
		<-ended
	}
	if failed != nil {
		return failed
	}
	if !done {
		return errors.New("das Hilfsprogramm von fpvOS hat das Gerät nicht gestartet")
	}
	return p1Up()
}

func p1Log(s string) { fmt.Println("P1:", s) }

// p1Text: the helper's English status lines worth showing, in German (the
// page translates them); "" for the others.
func p1Text(s string) string {
	switch {
	case strings.HasPrefix(s, "Rebooting"), strings.HasPrefix(s, "Waiting for"):
		return "Das Gerät startet in den Lademodus"
	case strings.HasPrefix(s, "Installing the WinUSB"):
		return "Windows fragt nach dem USB-Treiber: mit <b>Ja</b> bestätigen (blinkt vielleicht nur unten in der Taskleiste)"
	case strings.HasPrefix(s, "Verifying"):
		return "Prüfe den Bootloader"
	case strings.HasPrefix(s, "Booting"):
		return "Starte das Installationsprogramm"
	}
	return ""
}

// p1Error: the usual failures in plain words, the helper's own text for the rest.
func p1Error(s string) error {
	switch {
	case strings.Contains(s, "did not take the restart command"):
		return errors.New("Das Gerät hat auf den Neustart-Befehl nicht reagiert. Ist es ein P1 AIO, dann oben „BETAFPV P1 AIO“ auswählen (noch Beta). Sonst: USB und Strom abziehen, wieder anstecken, ganz starten lassen und nochmal versuchen.")
	case strings.Contains(s, "did not appear"):
		return errors.New("Kein P1 mit Original-Firmware gefunden. USB-Datenkabel und Strom prüfen, Gerät ganz starten lassen, dann nochmal.")
	case strings.Contains(s, "Close any other program"):
		return errors.New("Der USB-Anschluss des Geräts ist von einem anderen Programm oder Browser-Tab belegt. Das schließen und nochmal versuchen.")
	case s == "":
		return errors.New("abgebrochen")
	}
	return errors.New("Vorbereiten fehlgeschlagen. Gerät stromlos machen und wieder anstecken, dann startet die Original-Firmware. Meldung: " + s)
}
