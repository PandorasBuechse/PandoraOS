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

// 1.8-avrx1 (test): the standard Ascent VRX (AR9311). Back to Caddx's firmware
// takes Caddx's own VRX image, Ascent_G_Gnd_18_21_10.img, out of the same
// Caddx zip (cached, or downloaded from Caddx like for building). The page
// then makes the kernel/DTB restoration bundle from it with the fpvOS
// Flasher's code and checks that it goes with the stock system the VRX keeps.
const (
	caddxVrxMember = "Ascent_V18.21.10/Ascent_G_Gnd_18_21_10.img"
	caddxVrxSHA    = "3ed3fc66b5ef4176021c5b05385e2f52e1a6bbc8597b2d05a1cf1054308de1bd"
)

var vrxCaddxPath string

// /api/caddx/vrx (POST): a job; when it is done /api/vrx/caddx-file has the image.
func apiCaddxVrx(w http.ResponseWriter, r *http.Request) (any, error) {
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
			var derr error
			zipPath, derr = downloadCaddx(caddxSHA, caddxURLs, func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
			if derr != nil {
				log.Println("Caddx-Download:", derr)
			}
		}
		if zipPath == "" {
			mu.Lock()
			j.Finished, j.Need, j.Page = true, "caddx", caddxPage
			j.Error = "Die Original-Firmware von Caddx konnte nicht automatisch geladen werden."
			mu.Unlock()
			return
		}
		img, err := zipMember(zipPath, caddxVrxMember)
		if err == nil && sha256hex(img) != caddxVrxSHA {
			err = errors.New("die VRX-Firmware in der Caddx-ZIP ist nicht die erwartete")
		}
		if err != nil {
			finishJob(j, err)
			return
		}
		p := filepath.Join(cacheDir(), "caddx-vrx", "Ascent_G_Gnd_18_21_10.img")
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, img, 0o644); err != nil {
			finishJob(j, err)
			return
		}
		mu.Lock()
		vrxCaddxPath = p
		j.Finished, j.Result = true, "Ascent_G_Gnd_18_21_10.img"
		mu.Unlock()
	}()
	return j, nil
}

// /api/vrx/caddx-file: the Caddx VRX image the job above took out of the zip.
func apiVrxCaddxFile(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	p := vrxCaddxPath
	mu.Unlock()
	if p == "" {
		return nil, errors.New("die Caddx-VRX-Firmware ist noch nicht geladen")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if sha256hex(b) != caddxVrxSHA {
		return nil, errors.New("die zwischengespeicherte Caddx-VRX-Firmware ist beschädigt")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-File-Name", "Ascent_G_Gnd_18_21_10.img")
	w.Write(b)
	return nil, nil
}
