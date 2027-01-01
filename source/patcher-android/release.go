// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The newest PandoraOS release from GitHub: its VRX Pro image and air image,
// downloaded into the cache and checked against its SHA256SUMS.txt.

import (
	"bufio"
	"context"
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

// With the beta switch on: all of them, pre-releases too.
const releasesAPI = "https://api.github.com/repos/PandorasBuechse/PandoraOS/releases?per_page=30"

type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type Release struct {
	Tag    string  `json:"tag_name"`
	Name   string  `json:"name"`
	Assets []Asset `json:"assets"`
	// 1.12.4: for the pre-releases
	Prerelease bool   `json:"prerelease"`
	Draft      bool   `json:"draft"`
	Published  string `json:"published_at"`
	sums       map[string]string
	same       bool // its patcher is this very file, whatever the tag says (selfupdate.go)
}

var (
	vrxRe = regexp.MustCompile(`^PandoraOS-\d[\w.-]*-VRXPro\.pandora$`)
	airRe = regexp.MustCompile(`^PandoraOS-Air-\d[\w.-]*\.pandora$`)
)

var httpc = &http.Client{} // no limit for the whole: a slow line may take its time, a dead one ends by fetchStall

// fetchReleases: the newest stable release and what is on offer, newest first.
func fetchReleases(all bool) (*Release, []*Release, error) {
	if !all {
		r := &Release{}
		if err := getJSON(releaseAPI, "PATCHER_RELEASE_API", r); err != nil {
			return nil, nil, err
		}
		return r, []*Release{r}, nil
	}
	var l []*Release
	if err := getJSON(releasesAPI, "PATCHER_RELEASES_API", &l); err != nil {
		return nil, nil, err
	}
	l = sortReleases(l)
	for _, r := range l {
		if !r.Prerelease {
			return r, l, nil
		}
	}
	return nil, l, nil
}

func getJSON(api, env string, v any) error {
	if e := os.Getenv(env); e != "" { // tests: a local copy
		api = e
	}
	req, _ := http.NewRequest("GET", api, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("GitHub nicht erreichbar: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("GitHub antwortet %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// want: the checksum of a file, from the release's SHA256SUMS.txt.
func (r *Release) want(name string) (string, error) {
	mu.Lock()
	sums := r.sums
	mu.Unlock()
	if sums == nil {
		for _, a := range r.Assets {
			if a.Name != "SHA256SUMS.txt" {
				continue
			}
			b, err := get(a.URL)
			if err != nil {
				return "", fmt.Errorf("Download fehlgeschlagen: %w", err)
			}
			sums = map[string]string{}
			sc := bufio.NewScanner(strings.NewReader(string(b)))
			for sc.Scan() {
				f := strings.Fields(sc.Text())
				if len(f) == 2 && len(f[0]) == 64 { // the SHA-256 lines (not the MD5 one)
					sums[strings.TrimPrefix(f[1], "*")] = strings.ToLower(f[0])
				}
			}
			mu.Lock()
			r.sums = sums
			mu.Unlock()
		}
	}
	if sums[name] == "" {
		return "", fmt.Errorf("%s steht nicht in SHA256SUMS.txt des Releases", name)
	}
	return sums[name], nil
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
	want, err := r.want(a.Name)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(dir, r.Tag, a.Name)
	return dst, fetchFile(a.URL, dst, want, a.Size, prog)
}

// How a download is retried; variables for the tests.
var (
	fetchTries = 4
	fetchPause = 2 * time.Second
	fetchStall = 45 * time.Second // nothing arrives for this long: a dead connection
)

type errHTTP string // the server's no: another try would not change it

func (e errHTTP) Error() string { return "Download fehlgeschlagen: " + string(e) }

// errDisk: the PC could not keep what arrived; the line is not to blame.
type errDisk struct{ error }

func (e errDisk) Unwrap() error { return e.error }

// fetchFile: url into dst, unless it is there already. What has arrived stays in
// dst.part, so that a broken download goes on where it stopped, now or after the
// next click. Only a file with the checksum becomes dst.
func fetchFile(url, dst, want string, size int64, prog func(done, total int64)) error {
	most := size
	if size == 0 { // not known: the server says it
		most = 100 << 20
	}
	return fetchAs(url, dst, want, size, most, "", prog)
}

// fetchAs: most is the size it may have, magic how the file must begin.
func fetchAs(url, dst, want string, size, most int64, magic string, prog func(done, total int64)) error {
	if sha256File(dst) == want {
		prog(size, size)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".part"
	var last error
	damaged := false
	for i := 0; i < fetchTries; i++ {
		if i > 0 {
			time.Sleep(fetchPause)
		}
		err := fetchPart(url, tmp, size, most, magic, prog)
		var no errHTTP
		var disk errDisk
		if errors.As(err, &no) || errors.As(err, &disk) {
			return err // what has arrived stays, for when there is room again
		}
		if loadCtx().Err() != nil {
			return errStopped // what is there stays for the next time
		}
		if last = err; err != nil {
			continue
		}
		if sha256File(tmp) == want {
			os.Remove(dst)
			return os.Rename(tmp, dst)
		}
		os.Remove(tmp) // from the start, once more
		if damaged {
			break
		}
		damaged = true
	}
	if last != nil {
		return fmt.Errorf("Download abgebrochen: %w. Internetverbindung prüfen und nochmal versuchen, es geht an derselben Stelle weiter.", last)
	}
	return fmt.Errorf("Prüfsumme von %s stimmt nicht (Download beschädigt), bitte erneut versuchen", filepath.Base(dst))
}

func fetchPart(url, tmp string, size, most int64, magic string, prog func(done, total int64)) error {
	f, err := os.OpenFile(tmp, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return errDisk{err}
	}
	defer f.Close()
	n, _ := f.Seek(0, io.SeekEnd)
	if n > 0 && n == size {
		return nil
	}
	if n > most {
		n = 0
	}
	ctx, cancel := context.WithCancel(loadCtx())
	defer cancel()
	stall := time.AfterFunc(fetchStall, cancel)
	defer stall.Stop()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "PandoraOS-Patcher")
	if n > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", n))
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == 206 && strings.HasPrefix(resp.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", n)):
	case resp.StatusCode == 200:
		n = 0
	case resp.StatusCode >= 500 || resp.StatusCode == 429: // not now: what is there is still good
		return errors.New(resp.Status)
	case resp.StatusCode == 206 || resp.StatusCode == 416: // the part does not go with this file
		f.Truncate(0)
		return errors.New(resp.Status)
	default:
		return errHTTP(resp.Status)
	}
	body := bufio.NewReaderSize(resp.Body, 256<<10)
	if n == 0 && magic != "" {
		if b, _ := body.Peek(len(magic)); string(b) != magic {
			return errHTTP("der Server hat eine andere Datei geliefert")
		}
	}
	if resp.ContentLength > 0 && size > 0 && n+resp.ContentLength != size {
		f.Truncate(0) // nothing of another file may stay for the next try to go on with
		return errors.New("der Server hat eine andere Datei geliefert")
	}
	if err := f.Truncate(n); err != nil {
		return errDisk{err}
	}
	f.Seek(n, io.SeekStart)
	if size == 0 && resp.ContentLength > 0 {
		size = n + resp.ContentLength
	}
	buf := make([]byte, 256<<10)
	for {
		stall.Reset(fetchStall)
		m, rerr := body.Read(buf)
		stall.Stop() // a slow disk is not a dead line
		if m > 0 {
			if n += int64(m); n > most {
				f.Truncate(0)
				return errors.New("die Datei ist zu groß")
			}
			if _, err := f.Write(buf[:m]); err != nil {
				return errDisk{err}
			}
			prog(n, size)
		}
		if rerr == io.EOF {
			if n < size {
				return io.ErrUnexpectedEOF
			}
			if err := f.Close(); err != nil {
				return errDisk{err}
			}
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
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
