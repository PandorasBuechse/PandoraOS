package main

// The Caddx firmware zip (Ascent_V18.21.10.zip) that every recipe builds on.
// PandoraOS does not host it: the patcher downloads it from Caddx's own
// download link, or the user downloads it and drops it in. Either way it is
// checked against its SHA-256 and kept in the cache for next time.

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"crypto/sha256"
	"encoding/hex"
)

// the Caddx firmware every PandoraOS recipe so far builds on: Ascent_V18.21.10.zip
const caddxSHA = "833dc686a71e8e834096bdd97d8fc1392eee550e04bd219d1d6e04dd435a7997"

var errCaddxNeeded = errors.New("caddx-needed")

func caddxPath(want string) string {
	return filepath.Join(cacheDir(), "caddx", want[:16], "Ascent_V18.21.10.zip")
}

// haveCaddx: the cached zip, if it is the right one (hashing 366 MB takes a
// moment, so the result is remembered for the session).
var caddxOK = map[string]string{}

func haveCaddx(want string) string {
	if p, ok := caddxOK[want]; ok {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	p := caddxPath(want)
	if sha256File(p) == want {
		caddxOK[want] = p
		return p
	}
	return ""
}

// downloadCaddx tries Caddx's links in turn.
func downloadCaddx(want string, urls []string, prog func(done, total int64)) (string, error) {
	dst := caddxPath(want)
	os.MkdirAll(filepath.Dir(dst), 0o755)
	var last error
	for _, u := range urls {
		if err := downloadTo(u, dst+".part", want, prog); err != nil {
			last = err
			continue
		}
		os.Remove(dst)
		if err := os.Rename(dst+".part", dst); err != nil {
			return "", err
		}
		caddxOK[want] = dst
		return dst, nil
	}
	if last == nil {
		last = errors.New("kein Download-Link")
	}
	return "", last
}

func downloadTo(url, tmp, want string, prog func(done, total int64)) error {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	resp, err := httpc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	h := sha256.New()
	buf := make([]byte, 256<<10)
	var n int64
	first := true
	for {
		m, rerr := resp.Body.Read(buf)
		if m > 0 {
			if first && (m < 2 || string(buf[:2]) != "PK") { // a Drive quota or login page, not the zip
				f.Close()
				os.Remove(tmp)
				return errors.New("Google Drive hat keine ZIP geliefert")
			}
			first = false
			f.Write(buf[:m])
			h.Write(buf[:m])
			n += int64(m)
			prog(n, resp.ContentLength)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return rerr
		}
	}
	f.Close()
	if hex.EncodeToString(h.Sum(nil)) != want {
		os.Remove(tmp)
		return errors.New("Prüfsumme der Caddx-ZIP stimmt nicht")
	}
	return nil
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
			return "", err
		}
		os.Remove(src)
	}
	caddxOK[want] = dst
	return dst, nil
}
