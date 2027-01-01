// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.13: the WiFi at home, entered on the PC. The VRX Pro takes PandoraOS/wlan.txt
// from the card at its next start, keeps it in its own memory and deletes the file.
// What is written is the name and the WPA2 key made from the password (PBKDF2, as
// every WiFi device makes it), never the password itself; nothing of it goes into a
// message, a log, a backup or a copy of the logs.

import (
	"crypto/pbkdf2"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const cardWlan = "PandoraOS/wlan.txt"

// isCardWlan: the file with the key, however the copy names its path.
func isCardWlan(p string) bool {
	return strings.EqualFold(filepath.Base(p), "wlan.txt") && strings.EqualFold(filepath.Base(filepath.Dir(p)), "PandoraOS")
}

func wlanLine(name, key string) (string, error) {
	if len(name) < 1 || len(name) > 32 {
		return "", errors.New("der Name des WLANs hat 1 bis 32 Zeichen")
	}
	psk := "-"
	if key != "" {
		if len(key) < 8 || len(key) > 63 || strings.IndexFunc(key, func(r rune) bool { return r < 32 || r > 126 }) >= 0 {
			return "", errors.New("das WLAN-Kennwort hat 8 bis 63 Zeichen, ohne Umlaute")
		}
		k, err := pbkdf2.Key(sha1.New, key, []byte(name), 4096, 32)
		if err != nil {
			return "", err
		}
		psk = hex.EncodeToString(k)
	}
	return "NET=" + hex.EncodeToString([]byte(name)) + " " + psk, nil
}

// wlanMerge: the new one first, an older line of the same name out, three at most.
func wlanMerge(old, line string) string {
	out := []string{line}
	for _, l := range strings.Split(old, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "NET=") && strings.Fields(l)[0] != strings.Fields(line)[0] && len(out) < 3 {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n") + "\n"
}

// /api/wlan {disk, serial, size, name, key}: onto the card. {remove: true}: the file away.
func apiWlan(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		diskReq
		Name   string `json:"name"`
		Key    string `json:"key"`
		Remove bool   `json:"remove"`
	}
	if r.Method != "POST" {
		return nil, errors.New("POST")
	}
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		return nil, errors.New("die Eingabe war nicht lesbar") // never the decoder's words: they can quote it
	}
	line := ""
	if !q.Remove {
		var err error
		if line, err = wlanLine(q.Name, q.Key); err != nil {
			return nil, err
		}
	}
	d, err := findDisk(q.Disk, q.Serial, q.Size)
	if err != nil {
		return nil, err
	}
	if len(d.Letters) == 0 {
		return nil, errors.New("auf dieser Karte ist keine Partition lesbar")
	}
	root := volumeRoot(d.Letters[0])
	for _, l := range d.Letters { // the recordings' partition, where PandoraOS keeps its files
		if exists(filepath.Join(volumeRoot(l), "PandoraOS")) {
			root = volumeRoot(l)
			break
		}
	}
	return nil, writeWlan(filepath.Join(root, filepath.FromSlash(cardWlan)), line)
}

func writeWlan(p, line string) error {
	if line == "" {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	old, _ := os.ReadFile(p)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(wlanMerge(string(old), line))
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if isFull(err) {
		return errCardFull
	}
	return err
}
