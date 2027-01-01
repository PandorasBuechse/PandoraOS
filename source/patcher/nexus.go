// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Caddx Nexus X5 / X5S (the "Nexus 5XS AIO"), a beta. An Ascent Lite+ and a flight
// controller on one board, with its own radio calibration: it takes its own image
// and never the Lite+'s, and the other way round.
//   - PandoraOS: our recipe (kind "nexus"), put together with Caddx's own image.
//   - Caddx's image for it (18.21.17; 18.21.18 holds the same file) lies in a zip
//     of some 360 MB. Only the 16 MB needed are read out of it, at Caddx's own
//     link, and checked against their SHA-256.
//   - The way back and the rescue: Caddx's image, with boot loader and environment
//     marked "do not write". They are the same as on the unit, and the only parts
//     whose loss would leave it unable to start.
// The flight controller is another chip; nothing here can write to it.

import (
	"archive/zip"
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
)

const (
	nexusStockSHA  = "711de2e0b6e0d325e80c1c3a2b82d914236716eb8656b08581967e97ea9184f4"
	nexusStockSize = 15643553
	nexusStockName = "Nexus_Ascent_H_Sky_18_21_17-Caddx.img"
)

// where Caddx's zips hold it, newest first
var nexusLinks = []struct{ url, member string }{
	{"https://drive.usercontent.google.com/download?id=1foKrQRBRfX7V_UBNnhA4D1bjzIbRYguC&export=download&confirm=t", "Ascent_V18.21.18/Ascent_H_Sky_18_21_18.img"},
	{"https://drive.usercontent.google.com/download?id=1UDTUDsWCq43LN-h0F7S7MYFAmleHUda9&export=download&confirm=t", "Ascent_V18.21.17/Ascent_H_Sky_18_21_17.img"},
}

var (
	nexusRe     = regexp.MustCompile(`^PandoraOS-Nexus-(\d[\w.-]*)\.pandora$`)
	nexusNameRe = regexp.MustCompile(`^Nexus_Ascent_H_Sky_\d+_\d+_\d+\.img$`)
	nexusBuilt  *Source // the image to flash; under mu
)

var errNexusZip = errors.New("Die Original-Firmware von Caddx konnte nicht automatisch geladen werden.")

// ------------------------------------------------------- Caddx's image ----

// webFile reads a file on a server piece by piece (HTTP ranges).
type webFile struct {
	url  string
	size int64
	at   int64
	buf  []byte
}

const webPiece = 1 << 20

func (f *webFile) fetch(from, to int64) (b []byte, size int64, err error) {
	for i := 0; i < fetchTries; i++ {
		if i > 0 {
			time.Sleep(fetchPause)
		}
		b, size, err = f.once(from, to)
		var no errHTTP
		if err == nil || errors.As(err, &no) {
			return
		}
		if loadCtx().Err() != nil {
			return nil, 0, errStopped
		}
	}
	return
}

func (f *webFile) once(from, to int64) ([]byte, int64, error) {
	ctx, cancel := context.WithTimeout(loadCtx(), fetchStall)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", f.url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, to))
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 || resp.StatusCode == 429 {
		return nil, 0, errors.New(resp.Status)
	}
	var a, e, size int64
	if n, _ := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &a, &e, &size); resp.StatusCode != 206 || n != 3 || a != from || e > to {
		return nil, 0, errHTTP("der Server hat eine andere Datei geliefert")
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, e-a+1))
	if err == nil && int64(len(b)) != e-a+1 {
		err = io.ErrUnexpectedEOF
	}
	return b, size, err
}

func (f *webFile) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		o := off + int64(n)
		if o >= f.size {
			return n, io.EOF
		}
		if o < f.at || o >= f.at+int64(len(f.buf)) {
			b, _, err := f.fetch(o, min(o+webPiece, f.size)-1)
			if err != nil {
				return n, err
			}
			f.at, f.buf = o, b
		}
		n += copy(p[n:], f.buf[o-f.at:])
	}
	return n, nil
}

// nexusFrom: Caddx's image out of a zip, checked.
func nexusFrom(r io.ReaderAt, size int64, member string, prog func(done, total int64)) ([]byte, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name != member && (member != "" || !strings.HasPrefix(filepath.Base(f.Name), "Ascent_H_Sky_")) || f.UncompressedSize64 != nexusStockSize {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		var b bytes.Buffer
		for {
			_, err := io.CopyN(&b, rc, 256<<10)
			prog(int64(b.Len()), nexusStockSize)
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}
			if b.Len() > nexusStockSize {
				return nil, errors.New("die Datei ist zu groß")
			}
		}
		if sha256hex(b.Bytes()) == nexusStockSHA {
			return b.Bytes(), nil
		}
	}
	return nil, errors.New("in dieser ZIP ist nicht die Caddx-Firmware für den Nexus")
}

func nexusStockPath() string { return filepath.Join(cacheDir(), "caddx-nexus", nexusStockName) }

// nexusStock: from the cache, else from Caddx.
func nexusStock(prog func(done, total int64)) ([]byte, error) {
	if b, err := os.ReadFile(nexusStockPath()); err == nil && sha256hex(b) == nexusStockSHA {
		return b, nil
	}
	if os.Getenv("PATCHER_NO_CADDX_DOWNLOAD") != "" {
		return nil, errNexusZip
	}
	for _, l := range nexusLinks {
		f := &webFile{url: l.url}
		_, size, err := f.fetch(0, 0)
		if err == nil {
			var b []byte
			f.size = size
			if b, err = nexusFrom(f, size, l.member, prog); err == nil {
				return b, nexusKeep(b)
			}
		}
		log.Println("Caddx-Download (Nexus):", err)
		if loadCtx().Err() != nil {
			return nil, errStopped
		}
	}
	return nil, errNexusZip
}

func nexusKeep(b []byte) error {
	p := nexusStockPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p+".part", b, 0o644); err != nil {
		return err
	}
	os.Remove(p)
	return os.Rename(p+".part", p)
}

// uploadNexus: Caddx's zip, chosen by the user when the download failed.
func uploadNexus(w http.ResponseWriter, r *http.Request) (any, error) {
	dir := filepath.Dir(nexusStockPath())
	os.MkdirAll(dir, 0o755)
	f, err := os.CreateTemp(dir, "zip-*.part")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, 2<<30))
	if err != nil {
		return nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	b, err := nexusFrom(f, n, "", func(int64, int64) {})
	if err != nil {
		return nil, errors.New("Das ist nicht die richtige Caddx-ZIP. Gebraucht wird Ascent V18.21.18 oder V18.21.17.")
	}
	return map[string]bool{"ok": true}, nexusKeep(b)
}

// ----------------------------------------------------------- the checks ----

// nexusApp: PandoraOS's version in an image for the Nexus, "" for any other image.
func nexusApp(b []byte) string {
	if v := airApp(b); strings.Contains(v, "Nexus") {
		return v
	}
	return ""
}

// checkNexusImage: everything that is asked of an air image, and what keeps this unit
// able to start. An image without it is not flashed, there is no override.
func checkNexusImage(b []byte) AirVerdict {
	v := checkAir("Ascent_H_Sky_18_21_17.img", b)
	add := func(n string, ok bool, text string) { v.Checks = append(v.Checks, Check{n, ok, text}) }
	if len(b) <= airUbiOffset {
		add("Modell", false, "kein Image für den Nexus X5 / X5S")
		return finish(v)
	}
	ver := binary.LittleEndian.Uint32
	add("Version", ver(b[8:]) == 18 && ver(b[12:]) == 21 && ver(b[16:]) == 17, fmt.Sprintf("%d.%d.%d", ver(b[8:]), ver(b[12:]), ver(b[16:])))
	add("Bootlader", b[0x15] == 0 && b[0x21] == 0, map[bool]string{true: "wird nicht angefasst", false: "würde überschrieben"}[b[0x15] == 0 && b[0x21] == 0])
	add("Kernel und System", sha256hex(b[0x80:airUbiOffset]) == nexusSystemSHA, "müssen genau die von Caddx sein")
	if raw := append([]byte(nil), b...); len(b) == nexusStockSize {
		raw[0x15], raw[0x21] = 1, 1
		if sha256hex(raw) == nexusStockSHA { // Caddx's own
			v.App = airStock
			add("Modell", true, "Original-Firmware von Caddx für den Nexus X5 / X5S")
			return finish(v)
		}
	}
	v.App = nexusApp(b)
	t, err := readUBIFS(b[airUbiOffset:])
	own := err == nil && v.App != "" && bytes.Contains(t["fpv/air/start.sh"], []byte("bb_config_sky_cx4722.json")) && len(t["fpv/boot_ar8030/bb_config_sky_cx4722.json"]) > 0
	add("Modell", own, map[bool]string{true: "PandoraOS für den Nexus X5 / X5S", false: "kein Image für den Nexus X5 / X5S"}[own])
	trial := err == nil && len(t["fpv/air/trial-boot"]) > 0 && bytes.Contains(t["fpv/ar_fpvhs_upgrade"], []byte("fpv/air/trial-boot"))
	add("Probestart", trial, map[bool]string{true: "startet es nicht richtig, kommt die alte Firmware zurück", false: "fehlt"}[trial])
	return finish(v)
}

// boot loader, environment, kernel and root file system of Caddx's image
const nexusSystemSHA = "aad41eb9bb74641fff3044acfa0cc3a3f0ed25b7723c0e8e5bd7d2b3dea1ea06"

// nexusBack: Caddx's image as it is flashed. The checksum in its head does not cover the marks.
func nexusBack(b []byte) []byte {
	b = append([]byte(nil), b...)
	b[0x15], b[0x21] = 0, 0
	return b
}

// ------------------------------------------------------------- the page ----

// nexusLocal: a recipe next to the patcher, for test builds.
func nexusLocal() []Option {
	var out []Option
	l, _ := filepath.Glob(filepath.Join(besideUs(), "PandoraOS-Nexus-*.pandora"))
	for _, p := range l {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && nexusRe.MatchString(filepath.Base(p)) && filepath.Base(p) != deadNexus {
			out = append(out, Option{File: filepath.Base(p), Size: st.Size(), Beta: true, Local: true})
		}
	}
	return out
}

// /api/nexus/build {tag, file} or {stock:true}: the image to flash, put together
// and checked. Touches no device.
func apiNexusBuild(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Tag, File string
		Stock     bool
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	src := ""
	var rl *Release
	var a *Asset
	switch {
	case q.Stock:
	case q.Tag == "":
		for _, o := range nexusLocal() {
			if o.File == q.File {
				src = filepath.Join(besideUs(), o.File)
			}
		}
		if src == "" {
			return nil, errors.New("diese Datei liegt nicht mehr neben dem Patcher")
		}
	default:
		var err error
		if rl, a, err = pickRelease("nexus", q.Tag); err != nil {
			return nil, err
		}
	}
	j, old, err := startLoad(fmt.Sprint("nexus ", q.Stock, " ", q.Tag, " ", q.File), "nexus", "Prüfe die Caddx-Firmware im Zwischenspeicher …")
	if err != nil || old {
		return j.copied(), err
	}
	nexusBuilt = nil
	go func() {
		say := func(art, text string, d, t int64) {
			setJob(j, func(j *Job) { j.Art, j.Text, j.Done, j.Total = art, text, d, t })
		}
		var out *Source
		var err error
		if q.Stock {
			out, err = nexusMakeStock(say)
		} else {
			if rl != nil {
				src, err = rl.download(a, cacheDir(), func(d, t int64) { say("laden", "Lade PandoraOS für den Nexus", d, t) })
			}
			if err == nil {
				out, err = nexusMake(src, say)
			}
		}
		mu.Lock()
		if err == nil {
			nexusBuilt, j.Result = out, out.Name
		}
		if errors.Is(err, errNexusZip) {
			j.Need, j.Page = "nexus", caddxPage
		}
		mu.Unlock()
		finishJob(j, err)
	}()
	return j.copied(), nil
}

type sayer func(art, text string, done, total int64)

func (say sayer) stock() ([]byte, error) {
	say("pruefen", "Prüfe die Caddx-Firmware im Zwischenspeicher …", 0, 0)
	return nexusStock(func(d, t int64) { say("laden", "Lade die Original-Firmware des Nexus von Caddx", d, t) })
}

func nexusMakeStock(say sayer) (*Source, error) {
	b, err := say.stock()
	if err != nil {
		return nil, err
	}
	b = nexusBack(b)
	p := filepath.Join(cacheDir(), "caddx-nexus", "Nexus_Ascent_H_Sky_18_21_17.img")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		return nil, err
	}
	return nexusChecked(p, say)
}

func nexusMake(src string, say sayer) (*Source, error) {
	say("pruefen", "Prüfe die PandoraOS-Datei", 0, 0)
	rc, err := readRecipe(src)
	if err != nil {
		return nil, err
	}
	if rc.Kind != "nexus" {
		return nil, errors.New("diese Rezeptdatei ist für ein anderes Gerät")
	}
	out := filepath.Join(cacheDir(), "gebaut", rc.Out.SHA256[:16], rc.Name)
	if sha256File(out) != rc.Out.SHA256 {
		if _, err := say.stock(); err != nil { // before anything else: it may have to be asked for
			return nil, err
		}
		err := rc.assemble("", cacheDir(), out, func(phase string, d, t int64) { say(artOf(phase), phase, d, t) })
		if err != nil {
			return nil, err
		}
	}
	return nexusChecked(out, say)
}

func nexusChecked(p string, say sayer) (*Source, error) {
	say("pruefen", "Prüfe die fertige Firmware", 0, 0)
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if v := checkNexusImage(b); !v.OK {
		for _, c := range v.Checks {
			if !c.OK {
				log.Println("Nexus:", c.Name, c.Text)
			}
		}
		return nil, errors.New("Brick-Schutz: dieses Image wird nicht geflasht")
	}
	return &Source{From: "nexus", Name: filepath.Base(p), Path: p, Checked: p, size: int64(len(b))}, nil
}

// /api/nexus/check and /api/nexus/firmware: the image built last, looked at again each time.
func nexusRead() (*Source, []byte, AirVerdict, error) {
	mu.Lock()
	s := nexusBuilt
	mu.Unlock()
	if s == nil {
		return nil, nil, AirVerdict{}, errors.New("Die Firmware ist noch nicht gebaut.")
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, nil, AirVerdict{}, err
	}
	return s, b, checkNexusImage(b), nil
}

func apiNexusCheck(w http.ResponseWriter, r *http.Request) (any, error) {
	_, _, v, err := nexusRead()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func apiNexusFirmware(w http.ResponseWriter, r *http.Request) (any, error) {
	s, b, v, err := nexusRead()
	if err != nil {
		return nil, err
	}
	if !v.OK {
		return nil, errors.New("Brick-Schutz: dieses Image wird nicht geflasht")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-File-Name", s.Name)
	w.Write(b)
	return nil, nil
}
