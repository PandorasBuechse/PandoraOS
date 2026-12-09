package main

// The newest PandoraOS release from GitHub: its VRX Pro image and air image,
// downloaded into the cache and checked against its SHA256SUMS.txt.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const releaseAPI = "https://api.github.com/repos/PandorasBuechse/PandoraOS/releases/latest"

type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type Release struct {
	Tag    string  `json:"tag_name"`
	Name   string  `json:"name"`
	Assets []Asset `json:"assets"`
	sums   map[string]string
}

var (
	vrxRe = regexp.MustCompile(`^PandoraOS-[\d.]+-VRXPro\.pandora$`)
	airRe = regexp.MustCompile(`^PandoraOS-Air-[\d.]+\.pandora$`)
)

var httpc = &http.Client{Timeout: 30 * time.Minute}

func fetchRelease() (*Release, error) {
	api := releaseAPI
	if v := os.Getenv("PATCHER_RELEASE_API"); v != "" { // tests: a local copy
		api = v
	}
	req, _ := http.NewRequest("GET", api, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub nicht erreichbar: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub antwortet %s", resp.Status)
	}
	var r Release
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	r.sums = map[string]string{}
	for _, a := range r.Assets {
		if a.Name == "SHA256SUMS.txt" {
			if b, err := get(a.URL); err == nil {
				sc := bufio.NewScanner(strings.NewReader(string(b)))
				for sc.Scan() {
					f := strings.Fields(sc.Text())
					if len(f) == 2 && len(f[0]) == 64 { // the SHA-256 lines (not the MD5 one)
						r.sums[f[1]] = strings.ToLower(f[0])
					}
				}
			}
		}
	}
	return &r, nil
}

func get(url string) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func (r *Release) find(re *regexp.Regexp) *Asset {
	for i := range r.Assets {
		if re.MatchString(r.Assets[i].Name) {
			return &r.Assets[i]
		}
	}
	return nil
}

// download fetches a into dir (kept between runs; fetched again only if its
// checksum is not right) and checks it against the release's SHA256SUMS.txt.
func (r *Release) download(a *Asset, dir string, prog func(done, total int64)) (string, error) {
	want := r.sums[a.Name]
	if want == "" {
		return "", fmt.Errorf("%s steht nicht in SHA256SUMS.txt des Releases", a.Name)
	}
	dst := filepath.Join(dir, r.Tag, a.Name)
	if sha256File(dst) == want {
		prog(a.Size, a.Size)
		return dst, nil
	}
	os.MkdirAll(filepath.Dir(dst), 0o755)
	req, _ := http.NewRequest("GET", a.URL, nil)
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	resp, err := httpc.Do(req)
	if err != nil {
		return "", fmt.Errorf("Download fehlgeschlagen: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Download fehlgeschlagen: %s", resp.Status)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	buf := make([]byte, 256<<10)
	var n int64
	for {
		m, rerr := resp.Body.Read(buf)
		if m > 0 {
			f.Write(buf[:m])
			h.Write(buf[:m])
			n += int64(m)
			prog(n, a.Size)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", fmt.Errorf("Download abgebrochen: %w", rerr)
		}
	}
	f.Close()
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		os.Remove(tmp)
		return "", fmt.Errorf("Prüfsumme von %s stimmt nicht (Download beschädigt), bitte erneut versuchen", a.Name)
	}
	os.Remove(dst)
	return dst, os.Rename(tmp, dst)
}

func sha256File(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}
