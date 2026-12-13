package main

// 1.5.1: back to the Caddx firmware on an air unit whose second bank no longer
// holds it: Ascent_H_Sky_18_21_10.img out of the Caddx zip (cached, or
// downloaded from Caddx like for building), checked, and made the air image to
// flash.

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const (
	caddxAirMember = "Ascent_V18.21.10/Ascent_H_Sky_18_21_10.img"
	caddxAirSHA    = "78d9e73ce8ffe3b42991b12cdecca0b7b1140c3f8cbbba484deeedae51301907"
	caddxPage      = "https://wiki.caddxfpv.com/en/Download/Ascent-HD-Firmware"
)

var caddxURLs = []string{"https://drive.usercontent.google.com/download?id=1_IXl5OaJPVny78kg80CSn3FpWzYXQg3U&export=download&confirm=t"}

// /api/caddx/air (POST): a job; when it is done the air image is the Caddx one.
func apiCaddxAir(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	j, err := startJob("build", "Prüfe die Caddx-Firmware im Zwischenspeicher …")
	if err != nil {
		mu.Unlock()
		return nil, err
	}
	j.Phase = "caddx"
	mu.Unlock()
	go func() {
		zipPath := haveCaddx(caddxSHA)
		if zipPath == "" && os.Getenv("PATCHER_NO_CADDX_DOWNLOAD") == "" {
			setJob(j, func(j *Job) { j.Text = "Lade die Original-Firmware von Caddx (Ascent_V18.21.10.zip, ca. 350 MB) …" })
			zipPath, err = downloadCaddx(caddxSHA, caddxURLs, func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
			if err != nil {
				log.Println("Caddx-Download:", err)
			}
		}
		if zipPath == "" {
			mu.Lock()
			j.Finished, j.Need, j.Page = true, "caddx", caddxPage
			j.Error = "Die Original-Firmware von Caddx konnte nicht automatisch geladen werden."
			mu.Unlock()
			return
		}
		img, err := zipMember(zipPath, caddxAirMember)
		if err == nil && sha256hex(img) != caddxAirSHA {
			err = errors.New("die Air-Firmware in der Caddx-ZIP ist nicht die erwartete")
		}
		if err != nil {
			finishJob(j, err)
			return
		}
		p := filepath.Join(cacheDir(), "caddx-air", "Ascent_H_Sky_18_21_10.img")
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, img, 0o644); err != nil {
			finishJob(j, err)
			return
		}
		mu.Lock()
		airSrc = &Source{From: "file", Name: "Ascent_H_Sky_18_21_10.img", Path: p}
		j.Finished, j.Result = true, airSrc.Name
		mu.Unlock()
	}()
	return j, nil
}
