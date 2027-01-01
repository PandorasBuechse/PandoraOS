// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// The card in a USB reader at the phone. The app (Java) holds the reader and numbers
// what it finds: another card, or the same one put in again, gets another number, so
// nothing can be written to a card that was not the one confirmed.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type phoneCard struct {
	ID        int    `json:"number"`
	State     string `json:"state"` // ok, wait, empty, ask (Android must allow it), no
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Protected bool   `json:"protected,omitempty"`
	Text      string `json:"text,omitempty"` // why not
	Doubt     bool   `json:"doubt,omitempty"`
}

func phoneCards() ([]phoneCard, error) {
	f, err := app.ask(40*time.Second, "cards")
	if err != nil {
		return nil, err
	}
	out := []phoneCard{}
	for ; len(f) >= 6; f = f[6:] {
		c := phoneCard{State: f[1], Name: strings.TrimSpace(f[2]), Protected: f[4] == "1", Text: f[5]}
		c.ID, _ = strconv.Atoi(f[0])
		c.Size, _ = strconv.ParseInt(f[3], 10, 64)
		c.Doubt = c.Size > 270e9 || hardName.MatchString(c.Name)
		out = append(out, c)
	}
	noteCards(out)
	return out, nil
}

func cardState() (any, error) {
	l, err := phoneCards()
	if err != nil {
		return nil, err
	}
	m := map[string]any{"cards": l, "battery": -1}
	if b, err := app.ask(5*time.Second, "battery"); err == nil && len(b) == 2 {
		m["battery"], _ = strconv.Atoi(b[0])
		m["charging"] = b[1] == "1"
	}
	return m, nil
}

// apiAllow: Android asks the user whether this app may use the reader.
func apiAllow(w http.ResponseWriter, r *http.Request) (any, error) {
	_, err := app.ask(5*time.Second, "allow", r.URL.Query().Get("card"))
	return map[string]bool{"ok": err == nil}, err
}

var errOtherCard = errors.New("die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen")

func findCard(id int, size int64) (*phoneCard, error) {
	l, err := phoneCards()
	if err != nil {
		return nil, err
	}
	for _, c := range l {
		if c.ID == id && c.State == "ok" && c.Size == size {
			return &c, nil
		}
	}
	return nil, errOtherCard
}

// openCard is for the card jobs: the search for highscores lets go of the card first.
func openCard(c *phoneCard, write bool) (*BlockClient, error) {
	hsQuiet()
	return takeCard(c, write)
}

func takeCard(c *phoneCard, write bool) (*BlockClient, error) {
	how := "read"
	if write {
		how = "write"
	}
	f, err := app.ask(40*time.Second, "open", itoa(c.ID), how)
	if err != nil {
		return nil, err
	}
	if len(f) != 2 {
		return nil, errOtherCard
	}
	b, err := DialBlock(f[0], f[1])
	if err != nil {
		closeCard(c)
		return nil, err
	}
	if b.Size() != c.Size || b.Writable() != write {
		b.Close()
		closeCard(c)
		return nil, errOtherCard
	}
	return b, nil
}

func closeCard(c *phoneCard) { app.ask(20*time.Second, "close", itoa(c.ID)) }

// stopDev: nothing more is written once the user has said stop.
type stopDev struct {
	Device
	ctx context.Context
}

var errCardStopped = errors.New("Abgebrochen.")

func (d stopDev) WriteAt(p []byte, off int64) (int, error) {
	if d.ctx.Err() != nil {
		return 0, errCardStopped
	}
	return d.Device.WriteAt(p, off)
}

func (d stopDev) ReadAt(p []byte, off int64) (int, error) {
	if d.ctx.Err() != nil {
		return 0, errCardStopped
	}
	return d.Device.ReadAt(p, off)
}

// noteDev remembers what was written, to look for it on the card afterwards.
type noteDev struct {
	Device
	wrote []piece
}

func (d *noteDev) WriteAt(p []byte, off int64) (int, error) {
	d.wrote = append(d.wrote, piece{off, append([]byte(nil), p...)})
	return d.Device.WriteAt(p, off)
}

func apiHandyWrite(w http.ResponseWriter, r *http.Request) (any, error) {
	var q diskReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !q.Sure {
		return nil, errors.New("Ohne Bestätigung wird die Karte nicht beschrieben.")
	}
	c, err := findCard(q.Disk, q.Size)
	if err != nil {
		return nil, err
	}
	if c.Protected {
		return nil, errors.New("Die Karte ist schreibgeschützt. Bitte den Schieber am Adapter prüfen.")
	}
	mu.Lock()
	defer mu.Unlock()
	if sdSrc == nil {
		return nil, errors.New("noch kein VRX-Image gewählt")
	}
	if fileSize(sdSrc.Path) != sdSrc.size {
		sdSrc = nil
		return nil, errShort
	}
	if c.Size < sdSrc.size+2<<20 || c.Size < 2<<30 {
		return nil, fmt.Errorf("Die Karte ist zu klein (%d MB).", c.Size>>20)
	}
	j, err := startJob("sd", "Karte wird vorbereitet")
	if err != nil {
		return nil, err
	}
	j.Phase, j.Art = "prepare", "schreiben"
	src, ctx := *sdSrc, loadCtx()
	go func() {
		// if the phone dies or the app is ended meanwhile, the next start says so
		had := exists(openMark()) // from a write that ended halfway, and no card was finished since
		os.WriteFile(openMark(), []byte("1\n"), 0o600)
		n, begun, err := writeCard(j, c, src, ctx)
		if err == nil || !begun && !had {
			os.Remove(openMark())
		}
		mu.Lock()
		defer mu.Unlock()
		j.Finished = true
		if err != nil {
			log.Println("card:", err)
			j.Error = err.Error()
			if begun {
				j.Phase = "half" // the page adds: not finished, not usable
			}
			return
		}
		halfCard.Store(false)
		j.Phase, j.Done, j.Total, j.Result = "done", n, n, "ok"
		j.Text = "Fertig: PandoraOS ist auf der Karte und geprüft"
	}()
	return j.copied(), nil
}

// overlay: b is what the image has at off; the pieces take their places in it.
func overlay(over []piece, b []byte, off int64) {
	for _, p := range over {
		if a, z := max(off, p.off), min(off+int64(len(b)), p.off+int64(len(p.b))); a < z {
			copy(b[a-off:z-off], p.b[a-p.off:z-p.off])
		}
	}
}

func openMark() string { return filepath.Join(handyHome(), "karte-offen") }

// writeCard: begun says whether anything may have been changed on the card.
func writeCard(j *Job, c *phoneCard, s Source, ctx context.Context) (n int64, begun bool, err error) {
	card, err := openCard(c, true)
	if err != nil {
		return 0, false, err
	}
	defer closeCard(c)
	defer card.Close()
	dev := stopDev{card, ctx}
	step := func(phase, art, text string) Progress {
		return func(_ string, d, t int64) {
			setJob(j, func(j *Job) { j.Phase, j.Art, j.Text, j.Done, j.Total = phase, art, text, d, t })
		}
	}
	// what is read from the phone must still be the checked image; the settings go in after that
	was := sha256.New()
	change := func(b []byte, off int64) {
		was.Write(b)
		overlay(s.over, b, off)
	}
	n, sum, err := writeImageBy(s.Path, change, dev, step("write", "schreiben", "Schreibe PandoraOS auf die Karte"))
	if err != nil {
		return n, true, err
	}
	if s.sum != "" && hex.EncodeToString(was.Sum(nil)) != s.sum {
		return n, true, errShort
	}
	if err := card.Sync(); err != nil {
		return n, true, err
	}
	card.SetDirect(true) // from the card, not from the reader's memory
	if err := verifyImage(dev, n, sum, step("verify", "pruefen", "Prüfe die Karte")); err != nil {
		return n, true, err
	}
	card.SetDirect(false)
	// The recordings partition's place in the table. The VRX formats it at its first
	// start: p4 begins inside the image, whose zeros there have just taken away any older
	// exFAT start, and without one S35dvrpart makes a new one.
	step("table", "schreiben", "Lege den Aufnahme-Bereich an")("", 0, 0)
	nd := &noteDev{Device: card}
	_, err = addDvrPartition(nd)
	if err != nil && len(nd.wrote) == 0 && !cardFailed(err) {
		log.Println("dvr partition:", err) // the VRX makes it itself
		return n, true, card.Close()
	}
	if err != nil {
		return n, true, err
	}
	if err := card.Sync(); err != nil {
		return n, true, err
	}
	card.SetDirect(true)
	for _, p := range last(nd.wrote) {
		b, err := readN(card, p.off, len(p.b))
		if err != nil {
			return n, true, err
		}
		if !bytes.Equal(b, p.b) {
			return n, true, errors.New("die Karte enthält nicht, was geschrieben wurde: Karte defekt oder gefälscht? Bitte eine andere Karte nehmen")
		}
	}
	return n, true, card.Close()
}

// last: a write that is not followed by another one to the same place.
func last(l []piece) (out []piece) {
	for i, p := range l {
		later := false
		for _, q := range l[i+1:] {
			later = later || q.off < p.off+int64(len(p.b)) && p.off < q.off+int64(len(q.b))
		}
		if !later {
			out = append(out, p)
		}
	}
	return out
}

func cardFailed(err error) bool {
	return !errors.Is(err, errNotVrxPro) && !errors.Is(err, errHasDvr) && !strings.HasPrefix(err.Error(), "die Karte ist zu klein") && !strings.HasPrefix(err.Error(), "auf der Karte ist kein Platz")
}

// apiHandyStop: ends a download, a backup or the writing. Not the building: that is over soon.
func apiHandyStop(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	defer mu.Unlock()
	if busy() {
		loading.Load().stop()
	}
	return map[string]bool{"ok": true}, nil
}

// ------------------------------------------------------------- the backup --

// handyBackup: the card's files (logs only: without the recordings) into the phone's
// Download folder.
func handyBackup(r *http.Request, logs bool) (any, error) {
	var q diskReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	c, err := findCard(q.Disk, q.Size)
	if err != nil {
		return nil, err
	}
	keep, folder, text := func(string) bool { return true }, "PandoraOS-Sicherung", "Sichere Dateien"
	if logs {
		keep, folder, text = smallFile, "PandoraOS-Logs", "Hole Logs und Flugberichte"
	}
	if _, err := app.ask(3*time.Minute, "storage"); err != nil { // Android 10 and older ask the user
		return nil, err
	}
	mu.Lock()
	j, err := startJob("backup", text)
	ctx := loadCtx()
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	go func() {
		dest, files, missed, err := backupCard(j, c, ctx, filepath.Join(documentsDir(), folder), keep)
		mu.Lock()
		defer mu.Unlock()
		j.Finished = true
		j.Missed, j.MissedOf = len(missed), missed[:min(len(missed), 8)]
		if err != nil {
			if isFull(err) {
				err = errFull
			}
			j.Error = "Sicherung fehlgeschlagen: " + err.Error()
			return
		}
		j.backedUp(files, dest)
	}()
	return j.copied(), nil
}

var errNoneRead = errors.New("Es wurde nichts gesichert: Auf der Karte ließ sich nicht alles lesen.")

// backedUp: a card that could not be read must not look like an empty one, or it is wiped with all that is on it.
func (j *Job) backedUp(files int, dest string) {
	switch {
	case files > 0:
		j.Text, j.Result = fmt.Sprintf("%d Dateien gesichert", files), dest
	case j.Missed > 0:
		j.Error = errNoneRead.Error()
	default:
		j.Text = "Keine Dateien auf der Karte"
	}
}

func smallFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".log", ".srt", ".gpx", ".gcsv", ".json", ".txt", ".csv", ".yaml", ".yml", ".1":
		return true
	}
	return false
}

func backupCard(j *Job, c *phoneCard, ctx context.Context, in string, keep func(string) bool) (dest string, files int, missed []string, err error) {
	want := keep
	keep = func(p string) bool { return !isCardWlan(p) && want(p) } // the key of the WiFi at home: in no copy
	card, err := openCard(c, false)
	if err != nil {
		return "", 0, nil, err
	}
	defer closeCard(c)
	defer card.Close()
	vols, err := cardVolumes(stopDev{card, ctx})
	if len(vols) == 0 {
		if err == nil {
			err = errors.New("auf dieser Karte ist keine Partition lesbar: es gibt nichts zu sichern")
		}
		return "", 0, nil, err
	}
	if err != nil {
		missed = append(missed, "?")
	}
	var total, done int64
	for _, v := range vols {
		v.walk(func(string, error) {}, func(p string, f fatFile) error {
			if keep(p) {
				total += f.size
			}
			return nil
		})
	}
	if ctx.Err() != nil {
		return "", 0, nil, errCardStopped
	}
	if err := os.MkdirAll(in, 0o755); err != nil {
		return "", 0, nil, err
	}
	if free := freeSpace(in); free >= 0 && free < total+needSpare {
		return "", 0, nil, noRoom{free, total + needSpare}
	}
	if dest, err = newFolder(in, time.Now()); err != nil {
		return "", 0, nil, err
	}
	defer func() {
		if files == 0 {
			os.Remove(dest)
		}
	}()
	tell := func(n int64) {
		done += n
		setJob(j, func(j *Job) { j.Done, j.Total = done, total })
	}
	tell(0)
	for i, v := range vols {
		to := dest
		if len(vols) > 1 {
			to = filepath.Join(dest, itoa(i+1))
		}
		bad := func(p string, _ error) { missed = append(missed, "/"+p) }
		err := v.walk(bad, func(p string, f fatFile) error {
			if !keep(p) {
				return nil
			}
			t := filepath.Join(to, filepath.FromSlash(p))
			err := v.save(t, f, tell)
			if ctx.Err() != nil {
				os.Remove(t)
				return errCardStopped
			}
			var gone *BlockError
			if errors.As(err, &gone) && (gone.Code == BlockRemoved || gone.Code == BlockChanged || gone.Code == BlockClosed) {
				os.Remove(t)
				return err
			}
			var from errSource
			if errors.As(err, &from) {
				os.Remove(t)
				bad(p, err)
				return nil
			}
			if err != nil {
				os.Remove(t)
				return err
			}
			files++
			return nil
		})
		if err != nil {
			return dest, files, missed, err
		}
	}
	if ctx.Err() != nil {
		return dest, files, missed, errCardStopped
	}
	return dest, files, missed, nil
}

func (v *fatVol) save(t string, f fatFile, add func(int64)) error {
	if err := os.MkdirAll(filepath.Dir(t), 0o755); err != nil {
		return err
	}
	o, err := os.Create(t)
	if err != nil {
		return err
	}
	err = v.copyTo(o, f, add)
	if e := o.Close(); err == nil {
		err = e
	}
	return err
}
