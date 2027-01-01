// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12.4: "it has been written to this unit, and nobody has seen it finish".
// Said by the page before it sends a firmware, taken back only once the unit has
// proven the result. Until then no text may tell the user to cut the power, so it
// outlives a reload of the page and a restart of the patcher (a file next to the
// language). A VRX in its updater does not tell its serial number: one mark for
// each kind of unit.

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

var writeUnits = map[string]bool{"avrx": true, "cx10": true, "air": true, "air-sends": true, "nexus": true, "nexus-sends": true} // air-sends: not all of it sent yet, so nothing is written

var (
	writeMu   sync.Mutex
	writeMark = map[string]bool{}
)

func writeFile(unit string) string {
	if f := langFile(); f != "" {
		return filepath.Join(filepath.Dir(f), "schreibt-"+unit)
	}
	return ""
}

func loadWriting() {
	writeMu.Lock()
	defer writeMu.Unlock()
	for u := range writeUnits {
		_, err := os.Stat(writeFile(u))
		writeMark[u] = err == nil || !os.IsNotExist(err) // cannot tell: better one warning too many
		if writeFile(u) == "" {
			writeMark[u] = false
		}
	}
}

func writing() map[string]bool {
	writeMu.Lock()
	defer writeMu.Unlock()
	m := map[string]bool{}
	for u := range writeUnits {
		m[u] = writeMark[u]
	}
	return m
}

var errMark = errors.New("Der Patcher kann auf dem PC nichts speichern. Platz auf Laufwerk C: schaffen und nochmal versuchen. Es wurde nichts verändert.")

// /api/writing {"unit":"avrx","on":bool}
func apiWriting(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Unit string `json:"unit"`
		On   bool   `json:"on"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !writeUnits[q.Unit] {
		return nil, errors.New("unknown unit")
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	f := writeFile(q.Unit)
	if q.On {
		writeMark[q.Unit] = true // held in memory even if the file cannot be written
		if f == "" {
			return nil, errMark
		}
		os.MkdirAll(filepath.Dir(f), 0o755)
		if err := markFile(f); err != nil {
			p1Log("writing mark: " + err.Error())
			return nil, errMark
		}
		return map[string]bool{"on": true}, nil
	}
	if f != "" {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	writeMark[q.Unit] = false
	return map[string]bool{"on": false}, nil
}

// markFile: on the disk before anything goes to the unit, the PC may crash as well.
func markFile(f string) error {
	h, err := os.Create(f)
	if err != nil {
		return err
	}
	_, err = h.WriteString("1\n")
	if e := h.Sync(); err == nil {
		err = e
	}
	if e := h.Close(); err == nil {
		err = e
	}
	return err
}
