// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// Settings and race tracks onto the card, and the card made empty for the Caddx firmware:
// what the PC does through Windows, here through handy_fatwrite.go.

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var errNoFiles = errors.New("Auf der Karte ist kein Bereich für Dateien. Die Karte mit dieser App beschreiben oder einmal im VRX starten, dann nochmal.")

var errCardBad = errors.New("die Karte enthält nicht, was geschrieben wurde: Karte defekt oder gefälscht? Bitte eine andere Karte nehmen")

// cardJob: the card is opened, f works on it, everything written is read back.
func cardJob(r *http.Request, q any, d *diskReq, text string, write bool, f func(j *Job, dev Device) (done string, err error)) (any, error) {
	if q != nil {
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(q); err != nil {
			return nil, err
		}
	}
	c, err := findCard(d.Disk, d.Size)
	if err != nil {
		return nil, err
	}
	if write && c.Protected {
		return nil, errors.New("Die Karte ist schreibgeschützt. Bitte den Schieber am Adapter prüfen.")
	}
	mu.Lock()
	defer mu.Unlock()
	j, err := startJob("card", text)
	if err != nil {
		return nil, err
	}
	if j.Art = "schreiben"; !write {
		j.Art = "laden"
	}
	ctx := loadCtx()
	go func() {
		done, err := onCard(j, c, ctx, write, f)
		mu.Lock()
		defer mu.Unlock()
		j.Finished = true
		if err != nil {
			log.Println("card:", err)
			if isFull(err) {
				err = errFull
			}
			j.Error = err.Error()
			return
		}
		j.Phase, j.Text, j.Result = "done", done, "ok"
	}()
	return j.copied(), nil
}

func onCard(j *Job, c *phoneCard, ctx context.Context, write bool, f func(j *Job, dev Device) (string, error)) (string, error) {
	card, err := openCard(c, write)
	if err != nil {
		return "", err
	}
	defer closeCard(c)
	defer card.Close()
	if !write {
		return f(j, stopDev{card, ctx})
	}
	// not to be stopped by a tap: a few seconds, and half of it would help nobody
	nd := &syncNote{noteDev{Device: card}, card}
	done, err := f(j, nd)
	if err != nil {
		return "", err
	}
	if err := card.Sync(); err != nil {
		return "", err
	}
	setJob(j, func(j *Job) { j.Art, j.Text, j.Done, j.Total = "pruefen", "Prüfe die Karte", 0, 0 })
	card.SetDirect(true)
	for _, p := range nd.wrote {
		b, err := readN(card, p.off, len(p.b))
		if err != nil {
			return "", err
		}
		if !bytes.Equal(b, p.b) {
			return "", errCardBad
		}
	}
	return done, card.Close()
}

type syncNote struct {
	noteDev
	c *BlockClient
}

func (d *syncNote) Sync() error { return d.c.Sync() }

// WriteAt: what is written over later counts as it is then.
func (d *syncNote) WriteAt(p []byte, off int64) (int, error) {
	for _, o := range d.wrote {
		if a, z := max(off, o.off), min(off+int64(len(p)), o.off+int64(len(o.b))); a < z {
			copy(o.b[a-o.off:z-o.off], p[a-off:z-off])
		}
	}
	return d.noteDev.WriteAt(p, off)
}

// dvrPlace: the recordings' partition of a VRX Pro card that has never been in the VRX,
// and so has no file system yet.
func dvrPlace(dev Device) (off, n int64) {
	h, err := readN(dev, 0, 34*sector)
	if err != nil || !bytes.Equal(h[sector:sector+8], []byte("EFI PART")) {
		return 0, 0
	}
	le := binary.LittleEndian
	for i, w := range vrxProLayout {
		if e := h[2*sector+128*i:]; le.Uint64(e[32:]) != w.first || le.Uint64(e[40:]) != w.last {
			return 0, 0
		}
	}
	e := h[2*sector+128*len(vrxProLayout):]
	a, z := le.Uint64(e[32:]), le.Uint64(e[40:])
	if !bytes.Equal(e[:16], basicDataType) || utf16Name(e[56:128]) != "dvr" || a <= vrxProLayout[2].last || z < a || z >= uint64(dev.Size()/sector) {
		return 0, 0
	}
	return int64(a) * sector, int64(z-a+1) * sector
}

// cardFiles: where the user's files are. has: rather the volume that has this one.
func cardFiles(j *Job, dev Device, has string, make bool) (*fatVol, error) {
	vs, err := cardVolumes(dev)
	if len(vs) == 0 && err == nil && make {
		if off, n := dvrPlace(dev); off > 0 {
			// the same the VRX would do at its first start; it keeps what it finds
			setJob(j, func(j *Job) { j.Text = "Lege den Aufnahme-Bereich an" })
			if err := formatExfat(dev, off, n, "dvr", func(a, b int64) { setJob(j, func(j *Job) { j.Done, j.Total = a, b }) }); err != nil {
				return nil, err
			}
			setJob(j, func(j *Job) { j.Done, j.Total = 0, 0 })
			vs, err = cardVolumes(dev)
		}
	}
	if len(vs) == 0 {
		if err == nil {
			err = errNoFiles
		}
		return nil, err
	}
	for _, v := range vs {
		if f, _ := v.at(has); f != nil {
			return v, nil
		}
	}
	return vs[0], nil
}

// at: the file of this path, nil if there is none.
func (v *fatVol) at(name string) (*fatFile, error) {
	w := fatWriter{fatVol: v}
	d := &fatFile{dir: true, first: v.root, size: -1}
	for _, p := range strings.Split(name, "/") {
		if !d.dir {
			return nil, nil
		}
		f, err := w.find(*d, p)
		if f == nil || err != nil {
			return nil, err
		}
		d = f
	}
	return d, nil
}

// putAll: the files, and the date for the VRX, which has no clock of its own.
func putAll(v *fatVol, dev Device, names []string, data [][]byte) error {
	w, err := newFatWriter(v, dev)
	if err != nil {
		return err
	}
	for i, n := range names {
		if err := w.put(n, data[i]); err != nil {
			return err
		}
	}
	return w.put("PandoraOS/date.txt", []byte(time.Now().Format("2006-01-02")+"\n"))
}

// /api/card/save {disk, size}: the card's settings into the phone's Download folder.
func apiCardSave(w http.ResponseWriter, r *http.Request) (any, error) {
	if _, err := app.ask(3*time.Minute, "storage"); err != nil {
		return nil, err
	}
	var q diskReq
	return cardJob(r, &q, &q, "Lese die Einstellungen", false, func(j *Job, dev Device) (string, error) {
		v, err := cardFiles(j, dev, cardSettings, false)
		if err != nil {
			return "", err
		}
		f, err := v.at(cardSettings)
		if err != nil {
			return "", err
		}
		if f == nil || f.dir || f.size > 1<<20 {
			return "", errors.New("auf der Karte liegt keine Einstellungsdatei (PandoraOS/settings.yaml): sie entsteht ab PandoraOS 1.4, sobald der VRX einmal mit der Karte gelaufen ist")
		}
		dst, now := "", time.Now()
		for i := 1; dst == "" || exists(dst); i++ {
			dst = filepath.Join(settingsDir(), stamp(now, i)+".yaml")
		}
		if err := v.save(dst, *f, func(int64) {}); err != nil {
			os.Remove(dst)
			return "", err
		}
		return "Einstellungen gesichert: Download/PandoraOS/" + filepath.Base(settingsDir()) + "/" + filepath.Base(dst), nil
	})
}

var yamlLine = regexp.MustCompile(`(?m)^\s*[A-Za-z_][\w.-]*\s*:`)

// /api/card/restore {disk, size, name} or {..., text}: a saved settings file, or one chosen on the phone.
func apiCardRestore(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		diskReq
		Name string `json:"name"`
		Text string `json:"text"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&q); err != nil {
		return nil, err
	}
	b := []byte(q.Text)
	if q.Name != "" {
		if strings.ContainsAny(q.Name, `/\`) {
			return nil, errors.New("keine Einstellungsdatei gewählt")
		}
		var err error
		if b, err = os.ReadFile(filepath.Join(settingsDir(), q.Name)); err != nil {
			return nil, fmt.Errorf("%s: nicht gefunden", q.Name)
		}
	}
	if len(b) == 0 || len(b) > 1<<20 || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 || !yamlLine.Match(b) {
		return nil, errors.New("Das ist keine Einstellungsdatei von PandoraOS.")
	}
	return cardJob(r, nil, &q.diskReq, "Kopiere die Einstellungen auf die Karte", true, func(j *Job, dev Device) (string, error) {
		v, err := cardFiles(j, dev, cardSettings, true)
		if err != nil {
			return "", err
		}
		return "Die Einstellungen sind auf der Karte. Der VRX übernimmt sie beim nächsten Start.", putAll(v, dev, []string{cardSettings}, [][]byte{b})
	})
}

func trackDir() string { return filepath.Join(cacheDir(), "strecken") }

// /api/tracks/add?name=<file>[&first=1]: one of the files chosen for the tracks.
func apiTrackAdd(w http.ResponseWriter, r *http.Request) (any, error) {
	if r.URL.Query().Get("first") != "" {
		os.RemoveAll(trackDir())
	}
	if err := os.MkdirAll(trackDir(), 0o700); err != nil {
		return nil, err
	}
	f, err := os.Create(filepath.Join(trackDir(), safeName(r.URL.Query().Get("name"))))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(r.Body, 32<<20+1))
	if n > 32<<20 {
		return nil, errors.New("Die Datei ist zu groß.")
	}
	return map[string]bool{"ok": err == nil}, err
}

// chosenTracks: what of the chosen files is a track, ready for the card.
func chosenTracks() (names []string, data [][]byte, tracks []string, err error) {
	dir := trackDir()
	es, _ := os.ReadDir(dir)
	pics, maps := map[string]string{}, 0
	for _, e := range es {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".png", ".jpg", ".jpeg":
			pics[strings.ToLower(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))] = filepath.Join(dir, e.Name())
		case ".json":
			maps++
		}
	}
	taken := map[string]bool{}
	for _, e := range es {
		if !strings.EqualFold(filepath.Ext(e.Name()), ".json") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		base := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		b, e2 := os.ReadFile(p)
		if e2 != nil {
			return nil, nil, nil, e2
		}
		var t pandoraTrack
		slug, pic := "", pics[strings.ToLower(base)]
		if json.Unmarshal(b, &t); t.Format == "pandora-track/1" { // one of ours, from a card
			if len(t.Gates) < 2 || t.Name == "" {
				return nil, nil, nil, fmt.Errorf("%s: %w", e.Name(), errors.New("weniger als 2 Checkpoints"))
			}
			slug = trackSlug(base)
			if t.Preview != "" && pic == "" {
				pic = pics[strings.ToLower(strings.TrimSuffix(filepath.Base(t.Preview), filepath.Ext(t.Preview)))]
			}
		} else {
			u, race, _, e2 := readUncrashed(p)
			if e2 != nil {
				return nil, nil, nil, fmt.Errorf("%s: %w", e.Name(), e2)
			}
			var info struct{ Name string }
			if b, err := os.ReadFile(filepath.Join(dir, base+".info")); err == nil {
				json.Unmarshal(b, &info)
			}
			if info.Name == "" {
				info.Name = base
			}
			slug, t = (&ucMap{Name: info.Name, Race: race, track: u}).onCard()
		}
		if pic == "" && maps == 1 && len(pics) == 1 {
			for _, x := range pics {
				pic = x
			}
		}
		for i, s := 2, slug; taken[slug]; i++ {
			slug = s + "-" + itoa(i)
		}
		taken[slug] = true
		t.Preview = ""
		if pic != "" {
			small := filepath.Join(dir, slug+".klein")
			if writePreviewJPEG(pic, small) == nil {
				if b, err := os.ReadFile(small); err == nil {
					t.Preview = slug + ".jpg"
					names, data = append(names, "PandoraOS/Tracks/"+t.Preview), append(data, b)
				}
			}
		}
		out, _ := json.MarshalIndent(t, "", " ")
		names, data, tracks = append(names, "PandoraOS/Tracks/"+slug+".json"), append(data, out), append(tracks, t.Name)
	}
	if len(tracks) == 0 {
		return nil, nil, nil, errors.New("Unter den gewählten Dateien ist keine Strecke. Eine Strecke ist eine .json-Datei.")
	}
	return names, data, tracks, nil
}

// /api/card/tracks {disk, size}: the chosen tracks onto the card.
func apiCardTracks(w http.ResponseWriter, r *http.Request) (any, error) {
	defer os.RemoveAll(trackDir())
	names, data, tracks, err := chosenTracks()
	if err != nil {
		return nil, err
	}
	var q diskReq
	return cardJob(r, &q, &q, "Kopiere die Strecken auf die Karte", true, func(j *Job, dev Device) (string, error) {
		v, err := cardFiles(j, dev, "PandoraOS", true)
		if err != nil {
			return "", err
		}
		return "Auf der Karte: " + strings.Join(tracks, ", "), putAll(v, dev, names, data)
	})
}

// /api/card/format {disk, size, sure}: the whole card one empty exFAT.
func apiCardFormat(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		diskReq
		Sure bool `json:"sure"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !q.Sure {
		return nil, errors.New("Ohne Bestätigung wird die Karte nicht beschrieben.")
	}
	if q.Size < 1<<30 {
		return nil, fmt.Errorf("Die Karte ist zu klein (%d MB).", q.Size>>20)
	}
	return cardJob(r, nil, &q.diskReq, "Formatiere die Karte (exFAT)", true, func(j *Job, dev Device) (string, error) {
		if err := formatCard(dev, func(a, b int64) { setJob(j, func(j *Job) { j.Done, j.Total = a, b }) }); err != nil {
			return "", err
		}
		if vs, err := cardVolumes(dev); cardGone(err) {
			return "", err
		} else if err != nil || len(vs) != 1 {
			return "", errCardBad
		}
		halfCard.Store(false) // no half PandoraOS any more
		os.Remove(openMark())
		return "Fertig: Die Karte ist leer und für Aufnahmen formatiert.", nil
	})
}

func cardGone(err error) bool {
	var b *BlockError
	return errors.As(err, &b)
}
