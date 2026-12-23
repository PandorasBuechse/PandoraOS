// PandoraOS-Patcher: puts PandoraOS on the Caddx Ascent VRX Pro's SD card and
// on the Ascent Lite+ air unit, from one program.
//
// It runs a small web server on 127.0.0.1 and opens its page in Edge or Chrome.
// The page flashes the air unit over Web Serial with the fpvOS Flasher's own
// code (web/fpvos, GPL v3, unchanged). This program fetches the release, checks
// the air image (aircheck.go: the brick protection), saves the card's files and
// writes the card - the writing in a second copy of itself started with admin
// rights (Windows asks), which reports back here.
package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const version = "1.12.2"

// 1.8-avrx4: the standard Ascent VRX (ohne Pro) is still in test. The patcher
// for everyone shows its card greyed out ("MOMENTAN IM TEST"); the testers'
// build opens it: go build -ldflags "-X main.testerBuild=1".
var testerBuild = ""

func avrxOpen() bool { return testerBuild == "1" }

var errAvrxLocked = errors.New("Der Ascent VRX (ohne Pro) ist momentan noch im Test – nur für Tester")

//go:embed web
var webFS embed.FS

type Disk struct {
	Number  int      `json:"number"`
	Name    string   `json:"name"`
	Size    int64    `json:"size"`
	Bus     string   `json:"bus"`
	Serial  string   `json:"serial"`
	Letters []string `json:"letters"`
}

type Source struct {
	From string `json:"from"` // "github" or "file"
	Name string `json:"name"`
	Tag  string `json:"tag,omitempty"`
	Path string `json:"-"`
	// 1.3: the VRX image's settings catalogue (preset.go), the checked image
	// (Path is a copy of it with the chosen settings) and what was chosen.
	Preset  *Preset           `json:"-"`
	Catalog *PresetCatalog    `json:"catalog,omitempty"`
	Checked string            `json:"-"`
	Chosen  map[string]string `json:"chosen,omitempty"`
}

type Job struct {
	Kind     string `json:"kind"` // download, backup, sd
	Phase    string `json:"phase"`
	Done     int64  `json:"done"`
	Total    int64  `json:"total"`
	Text     string `json:"text"`
	Error    string `json:"error,omitempty"`
	Finished bool   `json:"finished"`
	Result   string `json:"result,omitempty"`
	Started  int64  `json:"started"`
	Need     string `json:"need,omitempty"` // "caddx": the Caddx zip is needed (download failed)
	Warn     string `json:"warn,omitempty"` // built, but without an optional part (the NPU runtime)
	Page     string `json:"page,omitempty"`
	What     string `json:"what,omitempty"`
}

type sdTask struct {
	Disk   int    `json:"disk"`
	Serial string `json:"serial"`
	Size   int64  `json:"size"`
	Image  string `json:"image"`
	Verify bool   `json:"verify"`
	Format bool   `json:"format"` // 1.5.1: no image - the whole card one exFAT partition for recordings (the stock VRX)
}

var (
	mu      sync.Mutex
	token   string
	rel     *Release
	relErr  string
	sdSrc   *Source
	airSrc  *Source
	avrxSrc *Source // 1.8-avrx1: the standard Ascent VRX's .fwu, built from its recipe
	job     *Job
	task    *sdTask
	lastAct = time.Now()
)

func main() {
	helper := flag.Bool("sd-helper", false, "")
	port := flag.Int("port", 0, "")
	tok := flag.String("token", "", "")
	// 1.3: the image from a recipe on the command line, no browser - for a
	// Linux PC or a script: patcher -assemble REZEPT.pandora Ascent_V18.21.10.zip AUSGABE.img
	assembleTo := flag.Bool("assemble", false, "")
	flag.Parse()
	if *helper {
		runHelper(*port, *tok)
		return
	}
	if *assembleTo {
		args := flag.Args()
		if len(args) != 3 {
			fmt.Println("patcher -assemble REZEPT.pandora Ascent_V18.21.10.zip AUSGABE.img")
			os.Exit(2)
		}
		r, err := readRecipe(args[0])
		if err != nil {
			log.Fatal(err)
		}
		os.MkdirAll(cacheDir(), 0o755)
		err = r.assemble(args[1], cacheDir(), args[2], func(phase string, done, total int64) {
			if phase != "" {
				fmt.Println(phase)
			}
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("fertig:", args[2])
		return
	}
	autoplayRelease() // 1.12-t7: a patcher closed while it wrote a card left AutoPlay off: back as it was
	fmt.Printf("PANDORA//OS Patcher %s\n", version)
	lang := uiLang()
	if lang == "de" {
		fmt.Println("Dieses Fenster offen lassen, solange du patchst. Schließen beendet den Patcher.")
	} else {
		fmt.Println("Keep this window open while you patch. Closing it ends the patcher.")
	}
	b := make([]byte, 16)
	rand.Read(b)
	token = hex.EncodeToString(b)
	os.MkdirAll(cacheDir(), 0o755)
	cleanupOldExe() // 1.7: what an update left behind

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d/?lang=%s#%s", p, lang, token)
	if lang == "de" {
		fmt.Println("Oberfläche:", url)
	} else {
		fmt.Println("Page:", url)
	}
	go func() { time.Sleep(300 * time.Millisecond); openBrowser(url) }()
	go loadRelease()
	go func() { // 1.12.2-t8: closed right after a card (Windows says so): AutoPlay back at once, not at the next start
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		autoplayRelease()
		os.Exit(0)
	}()
	go formatWatchRun() // 1.12.2-t7: Windows' "format the disk?", cancelled for as long as the patcher is open
	log.Fatal(http.Serve(ln, routes(p)))
}

func routes(port int) http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	api := func(path string, h func(w http.ResponseWriter, r *http.Request) (any, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			// only this program's page: the token, and our own host (no DNS rebinding)
			if r.Header.Get("X-Token") != token || r.Host != fmt.Sprintf("127.0.0.1:%d", port) {
				http.Error(w, "forbidden", 403)
				return
			}
			mu.Lock()
			lastAct = time.Now()
			mu.Unlock()
			v, err := h(w, r)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			if v != nil {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(v)
			}
		})
	}
	api("/api/state", apiState)
	api("/api/release", func(w http.ResponseWriter, r *http.Request) (any, error) { loadRelease(); return apiState(w, r) })
	api("/api/use", apiUse)
	api("/api/upload", apiUpload)
	api("/api/air/check", apiAirCheck)
	api("/api/air/file", apiAirFile)
	api("/api/disks", func(w http.ResponseWriter, r *http.Request) (any, error) { return listDisks() })
	api("/api/backup", apiBackup)
	api("/api/logs", apiLogs)
	api("/api/settings/save", apiSettingsSave)
	api("/api/settings/restore", apiSettingsRestore)
	api("/api/settings/list", apiSettingsList)
	api("/api/sd/write", apiSDWrite)
	api("/api/preset", apiPreset)
	api("/api/open", apiOpen)
	api("/api/rescue", apiRescue)
	api("/api/caddx/air", apiCaddxAir)
	api("/api/caddx/vrx", avrxOnly(apiCaddxVrx))          // 1.8-avrx1
	api("/api/vrx/caddx-file", avrxOnly(apiVrxCaddxFile)) // 1.8-avrx1
	api("/api/vrx/file", avrxOnly(apiVrxFile))            // 1.8-avrx1
	api("/api/selfupdate", apiSelfUpdate)                 // 1.7
	api("/api/lang", apiLang)                             // 1.11: English, or German when chosen
	api("/api/uncrashed/list", apiUncrashedList)          // 1.12: race tracks from Uncrashed
	api("/api/uncrashed/thumb", apiUncrashedThumb)
	api("/api/uncrashed/copy", apiUncrashedCopy)
	api("/api/uncrashed/open", apiUncrashedOpen) // 1.12-t2: the map's folder in Explorer
	api("/api/tracks/card", apiTracksCard)
	api("/api/helper/task", func(w http.ResponseWriter, r *http.Request) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		if task == nil {
			return nil, errors.New("kein Auftrag")
		}
		t := *task
		task = nil // once
		return t, nil
	})
	api("/api/helper/progress", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var j Job
		if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
			return nil, err
		}
		mu.Lock()
		if job != nil && job.Kind == "sd" && !job.Finished {
			j.Kind, j.Started = "sd", job.Started
			*job = j // 1.12.2-t7: the same job, not another in its place - the watches below took that for its end, some seconds in
		}
		mu.Unlock()
		return map[string]bool{"ok": true}, nil
	})
	return mux
}

func loadRelease() {
	r, err := fetchRelease()
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		relErr = err.Error()
		return
	}
	rel, relErr = r, ""
}

func apiState(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	defer mu.Unlock()
	_, caddxReady := caddxOK[caddxSHA]
	st := map[string]any{"version": version, "sd": sdSrc, "air": airSrc, "avrx": avrxSrc, "job": job.copied(), "releaseError": relErr, "caddxReady": caddxReady,
		"avrxOpen": avrxOpen(), "tester": testerBuild == "1"}
	if rel != nil {
		ri := map[string]any{"tag": rel.Tag, "name": rel.Name}
		if a := rel.find(vrxRe); a != nil {
			ri["vrx"] = a
		}
		if a := rel.find(airRe); a != nil {
			ri["air"] = a
		}
		st["release"] = ri
		if a := patcherUpdate(); a != nil { // 1.7: a newer patcher in the release
			st["patcherUpdate"] = map[string]any{"tag": rel.Tag, "size": a.Size}
		}
	}
	return st, nil
}

// copied: for the page, encoded after the lock is gone (mu held).
func (j *Job) copied() *Job {
	if j == nil {
		return nil
	}
	c := *j
	return &c
}

func busy() bool { return job != nil && !job.Finished }

func startJob(kind, text string) (*Job, error) {
	if busy() {
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	job = &Job{Kind: kind, Text: text, Started: time.Now().Unix()}
	return job, nil
}

func setJob(j *Job, f func(j *Job)) {
	mu.Lock()
	if job == j {
		f(j)
	}
	mu.Unlock()
}

// /api/use?what=sd|air: the release's recipe, downloaded and checked, then
// put together with the Caddx firmware into the image.
func apiUse(w http.ResponseWriter, r *http.Request) (any, error) {
	what := r.URL.Query().Get("what")
	mu.Lock()
	defer mu.Unlock()
	if rel == nil {
		return nil, errors.New("das Release von GitHub ist noch nicht geladen")
	}
	re := vrxRe
	if what == "air" {
		re = airRe
	}
	a := rel.find(re)
	if a == nil {
		return nil, errors.New("diese Datei fehlt im Release")
	}
	j, err := startJob("download", "Lade "+a.Name)
	if err != nil {
		return nil, err
	}
	j.What = what
	rl, asset := rel, *a
	go func() {
		p, err := rl.download(&asset, cacheDir(), func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
		if err != nil {
			finishJob(j, err)
			return
		}
		buildJob(j, what, p, "github", rl.Tag)
	}()
	return j, nil
}

func finishJob(j *Job, err error) {
	mu.Lock()
	defer mu.Unlock()
	j.Finished = true
	if err != nil {
		j.Error = err.Error()
	}
}

// buildJob: recipe -> Caddx zip (cached, downloaded, or asked for) -> image.
func buildJob(j *Job, what, recipePath, from, tag string) {
	rc, err := readRecipe(recipePath)
	if err != nil {
		finishJob(j, err)
		return
	}
	if (what == "air") != (rc.Kind == "air") || (what == "avrx") != (rc.Kind == "avrx") {
		finishJob(j, errors.New("diese Rezeptdatei ist für ein anderes Gerät"))
		return
	}
	zipPath := ""
	if rc.needsCaddx() {
		setJob(j, func(j *Job) {
			j.Phase, j.Text, j.Done, j.Total = "caddx", "Prüfe die Caddx-Firmware im Zwischenspeicher …", 0, 0
		})
		zipPath = haveCaddx(rc.Caddx.SHA256)
		if zipPath == "" && os.Getenv("PATCHER_NO_CADDX_DOWNLOAD") == "" {
			setJob(j, func(j *Job) { j.Text = "Lade die Original-Firmware von Caddx (" + rc.Caddx.Name + ", ca. 350 MB) …" })
			zipPath, err = downloadCaddx(rc.Caddx.SHA256, rc.Caddx.URLs, func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
			if err != nil {
				log.Println("Caddx-Download:", err)
			}
		}
		if zipPath == "" {
			mu.Lock()
			j.Finished, j.Need, j.Page = true, "caddx", rc.Caddx.Page
			j.Error = "Die Original-Firmware von Caddx konnte nicht automatisch geladen werden."
			mu.Unlock()
			return
		}
	}
	out := filepath.Join(cacheDir(), "gebaut", rc.Out.SHA256[:16], rc.Name)
	if sha256File(out) != rc.Out.SHA256 {
		err = rc.assemble(zipPath, cacheDir(), out, func(phase string, d, t int64) {
			setJob(j, func(j *Job) { j.Phase, j.Text, j.Done, j.Total = "build", phase, d, t })
		})
		if err != nil {
			finishJob(j, err)
			return
		}
	}
	mu.Lock()
	defer mu.Unlock()
	j.Warn = rc.Warn
	j.Finished = true
	s := &Source{From: from, Name: rc.Name, Tag: tag, Path: out, Checked: out}
	if rc.Preset != nil && rc.Kind == "vrx" {
		s.Preset = rc.Preset
		s.Catalog = &rc.Preset.Catalog
	}
	switch what {
	case "air":
		airSrc = s
	case "avrx":
		avrxSrc = s
	default:
		sdSrc = s
	}
	j.Result = rc.Name
}

// /api/upload?what=sd|air&name=…: a file of your own.
// avrxOnly: the Ascent VRX's calls, refused while it is in test (not the testers' build).
func avrxOnly(h func(http.ResponseWriter, *http.Request) (any, error)) func(http.ResponseWriter, *http.Request) (any, error) {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if !avrxOpen() {
			return nil, errAvrxLocked
		}
		return h(w, r)
	}
}

func apiUpload(w http.ResponseWriter, r *http.Request) (any, error) {
	what, name := r.URL.Query().Get("what"), filepath.Base(r.URL.Query().Get("name"))
	low := strings.ToLower(name)
	if what == "avrx" && !avrxOpen() {
		return nil, errAvrxLocked
	}
	if what == "caddx" {
		return uploadCaddx(w, r)
	}
	if strings.HasSuffix(low, ".pandora") {
		return uploadRecipe(w, r, what, name)
	}
	if what == "avrx" {
		return nil, errors.New("für den Ascent VRX die PandoraOS-Datei (.pandora) wählen")
	}
	if what == "air" && !strings.HasSuffix(low, ".img") {
		return nil, errors.New("für die Air Unit eine .img-Datei wählen (Ascent_H_Sky_18_21_10.img)")
	}
	if what != "air" && !strings.HasSuffix(low, ".img.xz") && !strings.HasSuffix(low, ".img") {
		return nil, errors.New("für die SD-Karte eine .img.xz- oder .img-Datei wählen")
	}
	dir := filepath.Join(cacheDir(), "eigene", what)
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		return nil, err
	}
	n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, 4<<30))
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	if what != "air" && strings.HasSuffix(low, ".xz") { // a whole pass now, so a broken file shows before the card is touched
		rd, _, _, done, err := openImage(p)
		if err == nil {
			_, err = io.Copy(io.Discard, rd)
			done()
		}
		if err != nil {
			return nil, fmt.Errorf("die .xz-Datei ist beschädigt: %w", err)
		}
	}
	mu.Lock()
	s := &Source{From: "file", Name: name, Path: p}
	if what == "air" {
		airSrc = s
	} else {
		sdSrc = s
	}
	mu.Unlock()
	return map[string]any{"name": name, "size": n}, nil
}

func uploadCaddx(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	if busy() {
		mu.Unlock()
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	mu.Unlock()
	tmp := filepath.Join(cacheDir(), "caddx", "upload.part")
	os.MkdirAll(filepath.Dir(tmp), 0o755)
	f, err := os.Create(tmp)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 2<<30))
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	if _, err := acceptCaddx(tmp, caddxSHA); err != nil {
		os.Remove(tmp)
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func uploadRecipe(w http.ResponseWriter, r *http.Request, what, name string) (any, error) {
	dir := filepath.Join(cacheDir(), "eigene", what)
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 2<<30))
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	mu.Lock()
	defer mu.Unlock()
	j, err := startJob("download", "Baue "+name)
	if err != nil {
		return nil, err
	}
	j.What = what
	go buildJob(j, what, p, "file", "")
	return j, nil
}

func apiAirCheck(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	s := airSrc
	mu.Unlock()
	if s == nil {
		return nil, errors.New("noch keine Air-Firmware gewählt")
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	return checkAirImage(s.Name, b), nil
}

// The air image for the page's flasher - only one that passed the brick check.
func apiAirFile(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	s := airSrc
	mu.Unlock()
	if s == nil {
		return nil, errors.New("noch keine Air-Firmware gewählt")
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	if v := checkAirImage(s.Name, b); !v.OK {
		return nil, errors.New("Brick-Schutz: dieses Image wird nicht geflasht")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-File-Name", s.Name)
	w.Write(b)
	return nil, nil
}

func findDisk(n int, serial string, size int64) (*Disk, error) {
	ds, err := listDisks()
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		if d.Number == n && d.Serial == serial && d.Size == size {
			return &d, nil
		}
	}
	return nil, errors.New("die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen")
}

type diskReq struct {
	Disk   int    `json:"disk"`
	Serial string `json:"serial"`
	Size   int64  `json:"size"`
	Verify bool   `json:"verify"`
	Format bool   `json:"format"`
}

// /api/backup: every file on the card's readable partitions (its recordings
// partition: DVR, logs, flight reports) into Documents\PandoraOS-Sicherung.
func apiBackup(w http.ResponseWriter, r *http.Request) (any, error) {
	return copyFromCard(r, "PandoraOS-Sicherung", "Sichere Dateien", nil)
}

// /api/logs: only the small files worth reading on the PC - logs, flight
// reports, subtitles, GPS tracks, settings - into Documents\PandoraOS-Logs.
// The recordings (.mp4) stay on the card.
func apiLogs(w http.ResponseWriter, r *http.Request) (any, error) {
	keep := func(name string) bool {
		switch strings.ToLower(filepath.Ext(name)) {
		case ".log", ".srt", ".gpx", ".gcsv", ".json", ".txt", ".csv", ".yaml", ".yml", ".1":
			return true
		}
		return false
	}
	return copyFromCard(r, "PandoraOS-Logs", "Hole Logs und Flugberichte", keep)
}

// copyFromCard: the card's readable partitions (its recordings partition:
// DVR, logs, flight reports) into Documents\<folder>\<date>; keep (nil: every
// file) picks the files.
func copyFromCard(r *http.Request, folder, text string, keep func(string) bool) (any, error) {
	var q diskReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	d, err := findDisk(q.Disk, q.Serial, q.Size)
	if err != nil {
		return nil, err
	}
	if len(d.Letters) == 0 {
		return nil, errors.New("auf dieser Karte ist keine Partition lesbar: es gibt nichts zu sichern")
	}
	dest := filepath.Join(documentsDir(), folder, time.Now().Format("2006-01-02_15-04"))
	mu.Lock()
	j, err := startJob("backup", text)
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	go func() {
		var total int64
		for _, l := range d.Letters {
			filepath.WalkDir(volumeRoot(l), func(p string, e fs.DirEntry, err error) error {
				if err == nil && !e.IsDir() && (keep == nil || keep(e.Name())) {
					if i, err := e.Info(); err == nil {
						total += i.Size()
					}
				}
				return skipSys(e, err)
			})
		}
		setJob(j, func(j *Job) { j.Total = total })
		var done int64
		var files int
		var cerr error
		for _, l := range d.Letters {
			root := volumeRoot(l)
			to := filepath.Join(dest, l)
			filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
				if s := skipSys(e, err); s != nil || err != nil {
					return s
				}
				rp, _ := filepath.Rel(root, p)
				t := filepath.Join(to, rp)
				if e.IsDir() {
					return nil
				}
				if keep != nil && !keep(e.Name()) {
					return nil
				}
				if err := copyFile(p, t, func(n int64) {
					done += n
					setJob(j, func(j *Job) { j.Done = done })
				}); err != nil {
					cerr = fmt.Errorf("%s: %w", rp, err)
					return err
				}
				files++
				return nil
			})
			if cerr != nil {
				break
			}
		}
		mu.Lock()
		defer mu.Unlock()
		j.Finished = true
		if cerr != nil {
			j.Error = "Sicherung fehlgeschlagen bei " + cerr.Error()
			return
		}
		if files == 0 {
			j.Result = ""
			j.Text = "Keine Dateien auf der Karte"
			return
		}
		j.Text = fmt.Sprintf("%d Dateien gesichert", files)
		j.Result = dest
	}()
	return j, nil
}

func skipSys(e fs.DirEntry, err error) error {
	if err != nil {
		if e != nil && e.IsDir() {
			return fs.SkipDir
		}
		return nil
	}
	if e.IsDir() {
		switch strings.ToLower(e.Name()) {
		case "system volume information", "$recycle.bin":
			return fs.SkipDir
		}
	}
	return nil
}

func copyFile(src, dst string, add func(int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	os.MkdirAll(filepath.Dir(dst), 0o755)
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	buf := make([]byte, 1<<20)
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				out.Close()
				return err
			}
			add(int64(n))
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	return out.Close()
}

// /api/sd/write: hand the card to a copy of this program with admin rights.
func apiSDWrite(w http.ResponseWriter, r *http.Request) (any, error) {
	var q diskReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if _, err := findDisk(q.Disk, q.Serial, q.Size); err != nil {
		return nil, err
	}
	mu.Lock()
	if sdSrc == nil && !q.Format {
		mu.Unlock()
		return nil, errors.New("noch kein VRX-Image gewählt")
	}
	j, err := startJob("sd", "Warte auf die Admin-Freigabe (Windows fragt)")
	if err != nil {
		mu.Unlock()
		return nil, err
	}
	j.Phase = "uac"
	// 1.12-t7: no AutoPlay window for the card's new partitions (autoplay_windows.go) -
	// as it was again 10 s after the job is done (or 35 min, whatever happens).
	// 1.12-t8: and the Explorer window Windows opens for the new recordings' area all
	// the same, closed as it comes (explorer_windows.go) - until 30 s after the job.
	hold := autoplayHolds.take() // 1.12.2-t8: another card begun within the 10 s keeps it off
	autoplayHold()
	go autoplayNotify()
	ew := explorerWatchStart()
	// 1.12.1-t1: and by the folder a window or tab shows (shellwatch.go), written down
	watchLog("card job on disk %d: AutoPlay held, %d Explorer windows open", q.Disk, ew.open())
	shellDone := shellWatchStart(q.Disk)
	go func() {
		var doneAt time.Time
		var letters []string
		released := false
		for i := 0; i < 35*60*8; i++ {
			time.Sleep(125 * time.Millisecond)
			if doneAt.IsZero() {
				mu.Lock()
				done := j.Finished || job != j
				mu.Unlock()
				if done {
					doneAt = time.Now()
					shellDone()
					if d, err := findDisk(q.Disk, q.Serial, q.Size); err == nil {
						letters = d.Letters
					}
					watchLog("card job done, the card's letters: %v", letters)
				}
			}
			for _, t := range ew.closeNew(letters) {
				log.Printf("patcher: closed the Explorer window Windows opened for the card (%q)", t)
			}
			if !doneAt.IsZero() && !released && time.Since(doneAt) > 10*time.Second {
				if autoplayHolds.last(hold) {
					autoplayRelease()
					go autoplayNotify()
				}
				released = true
			}
			if !doneAt.IsZero() && time.Since(doneAt) > 30*time.Second {
				break
			}
		}
		if !released && autoplayHolds.last(hold) {
			autoplayRelease()
		}
		shellDone()
		watchLog("card job: watch over")
	}()
	if q.Format {
		task = &sdTask{Disk: q.Disk, Serial: q.Serial, Size: q.Size, Format: true}
	} else {
		task = &sdTask{Disk: q.Disk, Serial: q.Serial, Size: q.Size, Image: sdSrc.Path, Verify: q.Verify}
	}
	port := strings.Split(r.Host, ":")[1]
	mu.Unlock()
	if err := runElevated(fmt.Sprintf("--sd-helper --port %s --token %s", port, token)); err != nil {
		mu.Lock()
		j.Finished, j.Error, task = true, err.Error(), nil
		defer mu.Unlock()
		return j.copied(), nil
	}
	go func() { // no helper within 2 minutes: the prompt was declined or never answered
		time.Sleep(2 * time.Minute)
		mu.Lock()
		if job == j && j.Phase == "uac" && !j.Finished {
			j.Finished, j.Error, task = true, "Keine Admin-Freigabe erhalten: die Karte wurde nicht verändert.", nil
		}
		mu.Unlock()
	}()
	mu.Lock()
	defer mu.Unlock()
	return j.copied(), nil
}

// The settings PandoraOS keeps on the recordings partition (PandoraOS 1.4 and
// later mirror /etc/kestrel/kestrel-gnd.yaml there at every change, and read
// it back on the first boot of a freshly written card): save it to the PC, or
// put a saved one on the card.
const cardSettings = "PandoraOS/settings.yaml"

func settingsDir() string { return filepath.Join(documentsDir(), "PandoraOS-Einstellungen") }

func cardSettingsPath(q diskReq) (string, error) {
	d, err := findDisk(q.Disk, q.Serial, q.Size)
	if err != nil {
		return "", err
	}
	for _, l := range d.Letters {
		p := filepath.Join(volumeRoot(l), filepath.FromSlash(cardSettings))
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	if len(d.Letters) == 0 {
		return "", errors.New("auf dieser Karte ist keine Partition lesbar")
	}
	return filepath.Join(volumeRoot(d.Letters[0]), filepath.FromSlash(cardSettings)), os.ErrNotExist
}

// /api/settings/save: the card's settings file -> Documents\PandoraOS-Einstellungen\<date>.yaml
func apiSettingsSave(w http.ResponseWriter, r *http.Request) (any, error) {
	var q diskReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	p, err := cardSettingsPath(q)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("auf der Karte liegt keine Einstellungsdatei (PandoraOS/settings.yaml): sie entsteht ab PandoraOS 1.4, sobald der VRX einmal mit der Karte gelaufen ist")
		}
		return nil, err
	}
	dst := filepath.Join(settingsDir(), time.Now().Format("2006-01-02_15-04")+".yaml")
	if err := copyFile(p, dst, func(int64) {}); err != nil {
		return nil, err
	}
	return map[string]string{"path": dst, "dir": settingsDir()}, nil
}

// /api/settings/restore?name=<file in Documents\PandoraOS-Einstellungen>: onto the card.
func apiSettingsRestore(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		diskReq
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if q.Name == "" || strings.ContainsAny(q.Name, `/\`) {
		return nil, errors.New("keine Einstellungsdatei gewählt")
	}
	src := filepath.Join(settingsDir(), q.Name)
	if _, err := os.Stat(src); err != nil {
		return nil, fmt.Errorf("%s: nicht gefunden", q.Name)
	}
	p, err := cardSettingsPath(q.diskReq)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := copyFile(src, p, func(int64) {}); err != nil {
		return nil, err
	}
	writeCardDate(filepath.Dir(p)) // PandoraOS/date.txt next to settings.yaml (1.12)
	return map[string]string{"path": p}, nil
}

// /api/settings/list: the saved settings files, newest first.
func apiSettingsList(w http.ResponseWriter, r *http.Request) (any, error) {
	es, _ := os.ReadDir(settingsDir())
	var names []string
	for i := len(es) - 1; i >= 0; i-- {
		if !es[i].IsDir() && strings.HasSuffix(es[i].Name(), ".yaml") {
			names = append(names, es[i].Name())
		}
	}
	if names == nil {
		names = []string{}
	}
	return map[string]any{"files": names, "dir": settingsDir()}, nil
}

func apiOpen(w http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("path")
	allowed := false
	for _, root := range []string{filepath.Join(documentsDir(), "PandoraOS-Sicherung"), filepath.Join(documentsDir(), "PandoraOS-Logs"), settingsDir()} {
		if strings.HasPrefix(filepath.Clean(p), root) {
			allowed = true
		}
	}
	if !allowed && filepath.Clean(p) != rescueDir() {
		return nil, errors.New("nicht erlaubt")
	}
	openFolder(p)
	return map[string]bool{"ok": true}, nil
}

// ------------------------------------------------------------- the helper --

func runHelper(port int, tok string) {
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	call := func(path string, body any, out any) error {
		var rd io.Reader
		method := "GET"
		if body != nil {
			b, _ := json.Marshal(body)
			rd, method = bytes.NewReader(b), "POST"
		}
		req, _ := http.NewRequest(method, base+path, rd)
		req.Header.Set("X-Token", tok)
		resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			b, _ := io.ReadAll(resp.Body)
			return errors.New(string(b))
		}
		if out != nil {
			return json.NewDecoder(resp.Body).Decode(out)
		}
		return nil
	}
	var t sdTask
	if err := call("/api/helper/task", nil, &t); err != nil {
		return
	}
	last := time.Time{}
	report := func(j Job, force bool) {
		if force || time.Since(last) > 250*time.Millisecond {
			last = time.Now()
			call("/api/helper/progress", j, nil)
		}
	}
	fail := func(err error) { report(Job{Phase: "failed", Error: err.Error(), Finished: true}, true) }

	report(Job{Phase: "prepare", Text: "Karte wird vorbereitet"}, true)
	if _, err := findDisk(t.Disk, t.Serial, t.Size); err != nil {
		fail(err)
		return
	}
	if err := prepareDisk(t.Disk); err != nil {
		fail(fmt.Errorf("Windows gibt die Karte nicht frei (%v). Explorer-Fenster der Karte schließen und erneut versuchen", err))
		return
	}
	dev, err := openDisk(t.Disk)
	if err != nil {
		fail(err)
		return
	}
	defer dev.Close()
	if dev.Size() != t.Size {
		fail(errors.New("die Karte hat eine andere Größe als ausgewählt: abgebrochen"))
		return
	}
	if t.Format {
		// 1.5.1: a card for recordings. The start (partition tables and the
		// Rockchip loader at sector 64, so the VRX does not boot PandoraOS
		// from it) and the end (a backup GPT) are cleared, then the whole
		// card becomes one exFAT partition "DVR".
		report(Job{Phase: "write", Text: "Lösche die Karte", Done: 0, Total: 1}, true)
		if err := wipeEnds(dev); err != nil {
			fail(err)
			return
		}
		dev.Close()
		report(Job{Phase: "write", Text: "Formatiere die Karte (exFAT)", Done: 0, Total: 1}, true)
		if err := formatDisk(t.Disk); err != nil {
			fail(fmt.Errorf("Formatieren fehlgeschlagen: %v", err))
			return
		}
		report(Job{Phase: "done", Text: "Fertig: die Karte ist leer und für Aufnahmen formatiert (exFAT, volle Größe)", Done: 1, Total: 1, Finished: true, Result: "ok"}, true)
		return
	}
	n, sum, err := writeImage(t.Image, dev, func(ph string, d, tot int64) {
		report(Job{Phase: "write", Text: "Schreibe PandoraOS auf die Karte", Done: d, Total: tot}, false)
	})
	if err != nil {
		fail(err)
		return
	}
	if t.Verify {
		if err := verifyImage(dev, n, sum, func(ph string, d, tot int64) {
			report(Job{Phase: "verify", Text: "Prüfe die Karte", Done: d, Total: tot}, false)
		}); err != nil {
			fail(err)
			return
		}
	}
	msg := "Fertig: PandoraOS ist auf der Karte"
	if t.Verify {
		msg += " und geprüft"
	}
	// 1.12-t3: the recordings partition right away (dvrpart.go), so the card
	// takes race tracks and settings on the PC before its first start in the VRX.
	if p, err := addDvrPartition(dev); err == nil {
		refreshDisk(dev)
		dev.Close()
		report(Job{Phase: "write", Text: "Lege den Aufnahme-Bereich an (exFAT)", Done: n, Total: n}, true)
		if err := formatDvr(t.Disk, p); err != nil {
			log.Printf("dvr partition: %v", err)
			msg += ". Den Aufnahme-Bereich richtet der VRX beim ersten Start ein"
		} else if p.Fresh {
			msg += ", Aufnahme-Bereich (exFAT) angelegt"
		} else {
			msg += ", die Aufnahmen auf der Karte sind geblieben"
		}
	} else if !errors.Is(err, errNotVrxPro) && !errors.Is(err, errHasDvr) {
		log.Printf("dvr partition: %v", err)
	}
	report(Job{Phase: "done", Text: msg, Done: n, Total: n, Finished: true, Result: "ok"}, true)
}
