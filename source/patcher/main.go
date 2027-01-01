// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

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
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Another one at the build: tools/bauen.sh 1.12.5.
var version = "2.1"

//go:embed web
var webFS embed.FS

type Disk struct {
	Number  int      `json:"number"`
	Name    string   `json:"name"`
	Size    int64    `json:"size"`
	Bus     string   `json:"bus"`
	Serial  string   `json:"serial"`
	Letters []string `json:"letters"`
	Hard    bool     `json:"hard,omitempty"`  // a hard disk or too big: named, not offered (disk.go)
	Doubt   bool     `json:"doubt,omitempty"` // may be no card: a tick before it is written
	Card    bool     `json:"card,omitempty"`  // clearly an SD card: chosen by itself when it is the only drive
	sys     []string // letters Windows gave PandoraOS's own system partitions, unreadable by nature
}

type Source struct {
	From string `json:"from"` // "github" or "file"
	Name string `json:"name"`
	Tag  string `json:"tag,omitempty"`
	File string `json:"file,omitempty"` // the package of the user's own that Name was built from
	Path string `json:"-"`
	// 1.3: the VRX image's settings catalogue (preset.go), the checked image
	// (Path is a copy of it with the chosen settings) and what was chosen.
	Preset  *Preset           `json:"-"`
	Catalog *PresetCatalog    `json:"catalog,omitempty"`
	Checked string            `json:"-"`
	size    int64             // of the checked file; not that long any more = not written
	Chosen  map[string]string `json:"chosen,omitempty"`
}

// the writing helper without its patcher: another one answers, or none for so long
var errStranger = errors.New("another patcher answers")

const helperAlone = 30 * time.Second

type Job struct {
	Kind     string   `json:"kind"` // download, backup, sd
	Phase    string   `json:"phase"`
	Done     int64    `json:"done"`
	Total    int64    `json:"total"`
	Text     string   `json:"text"`
	Error    string   `json:"error,omitempty"`
	Finished bool     `json:"finished"`
	Result   string   `json:"result,omitempty"`
	Started  int64    `json:"started"`
	Need     string   `json:"need,omitempty"` // "caddx": the Caddx zip is needed (download failed)
	Warn     string   `json:"warn,omitempty"` // built, but without an optional part (the NPU runtime)
	Page     string   `json:"page,omitempty"`
	What     string   `json:"what,omitempty"`
	Art      string   `json:"art,omitempty"`         // 1.12.4: laden, bauen, schreiben, pruefen (web/progress.js)
	Missed   int      `json:"missed,omitempty"`      // files and folders the card did not give away
	MissedOf []string `json:"missedNames,omitempty"` // the first of them
	key      string   // startLoad: what it loads, and for which unit
}

type sdTask struct {
	ID     int64  `json:"id"` // the job it belongs to: the helper stops when that is over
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
	rel     *Release   // the newest stable one
	rels    []*Release // newest first; without the beta switch only rel
	relErr  string
	sdSrc   *Source
	airSrc  *Source
	job     *Job
	task    *sdTask
	taskID  int64        // of the card job, running or last
	beat    atomic.Int32 // seconds without a word from the helper; -1: it is not at work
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

	// The browser remembers a device the user allowed per address, port included.
	// The port therefore stays the same: a P1 chosen once need not be chosen again
	// at the next start. Taken (a second patcher): any other.
	loadBeta()
	loadWriting()
	ln, err := net.Listen("tcp", "127.0.0.1:"+pagePort)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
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

const pagePort = "47811"

func routes(port int) http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // another patcher may have used this port
		files.ServeHTTP(w, r)
	})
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
			done := remember(r)
			v, err := h(w, r)
			err = plainErr(err)
			done(v, err)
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
	api("/api/answer", apiAnswer) // what became of a request whose answer got lost (abruf.go)
	api("/api/release", func(w http.ResponseWriter, r *http.Request) (any, error) { loadRelease(); return apiState(w, r) })
	api("/api/use", apiUse)
	api("/api/upload", apiUpload)
	api("/api/air/check", apiAirCheck)
	api("/api/air/openipc", apiAirOpenIPC)
	api("/api/air/file", apiAirFile)
	api("/api/disks", func(w http.ResponseWriter, r *http.Request) (any, error) { return allDisks() })
	api("/api/backup", apiBackup)
	api("/api/logs", apiLogs)
	api("/api/settings/save", apiSettingsSave)
	api("/api/settings/restore", apiSettingsRestore)
	api("/api/settings/list", apiSettingsList)
	api("/api/wlan", apiWlan)
	api("/api/sd/write", apiSDWrite)
	api("/api/preset", apiPreset)
	api("/api/open", apiOpen)
	api("/api/rescue", apiRescue)
	api("/api/caddx/air", apiCaddxAir)
	api("/api/caddx/vrx", caddxUnitOnly(apiCaddxVrx))          // 1.8-avrx1
	api("/api/vrx/caddx-file", caddxUnitOnly(apiVrxCaddxFile)) // 1.8-avrx1
	api("/api/p1/detect", boardOnly(apiP1Detect))              // what runs on it
	api("/api/p1/unit", boardOnly(apiP1Unit))                  // which ground unit: P1 HD VRX or VR04 goggles
	api("/api/p1/camera", boardOnly(apiP1Camera))              // P1 Air Unit: which camera (p1cam.go)
	api("/api/p1/cameras", apiP1Cameras)                       // ... and which ones a finished .fwu names
	api("/api/p1/build", boardOnly(apiP1Build))                // the package, put together from ours and fpvOS's
	api("/api/p1/firmware", boardOnly(apiP1Firmware))          // ... and handed to the page
	api("/api/usb/who", apiUsbWho)
	api("/api/p1/aio/install", betaOnly(unlocked(aioBoardRe, apiP1AioInstall))) // 1.12.5: P1 AIO
	api("/api/p1/aio/select", betaOnly(unlocked(aioBoardRe, apiP1AioSelect)))
	api("/api/p1/aio/rescue", betaOnly(apiP1AioRescue))
	api("/api/air/new", apiAirNew)                    // beta.go
	api("/api/nexus/build", nexusOnly(apiNexusBuild)) // Caddx Nexus X5 / X5S (nexus.go)
	api("/api/nexus/check", nexusOnly(apiNexusCheck))
	api("/api/nexus/firmware", nexusOnly(apiNexusFirmware))
	api("/api/beta", apiBeta)       // 1.12.4
	api("/api/writing", apiWriting) // is a firmware perhaps half written?
	api("/api/tidy", apiTidy)
	api("/api/stop", apiStop)
	api("/api/p1/prepare", boardOnly(apiP1Prepare))       // 1.12.3: BETAFPV P1
	api("/api/p1/sky", betaOnly(apiP1Sky))                // SteadyDigital, Draco VRX: from the maker's firmware (skyloader.go)
	api("/api/p1/sky-original", betaOnly(apiSkyOriginal)) // before anything is written: whose original is in the flash (skystock.go)
	api("/api/p1/diag-folder", apiDiagFolder)             // only the last diagnosis' folder
	api("/api/p1/diag", boardOnly(apiP1Diag))             // P1 HD VRX, VR04 HD with PandoraOS: read only (p1diag.go)
	api("/api/p1/draco-diag", betaOnly(apiDracoDiag))     // why the unit refuses: read only (dracodiag.go)
	api("/api/p1/openipc", boardOnly(apiP1Openipc))       // P1 HD VRX: from OpenIPC back to stock
	api("/api/selfupdate", apiSelfUpdate)                 // 1.7
	api("/api/lang", apiLang)                             // 1.11: English, or German when chosen
	api("/api/uncrashed/list", apiUncrashedList)          // 1.12: race tracks from Uncrashed
	api("/api/uncrashed/thumb", apiUncrashedThumb)
	api("/api/uncrashed/copy", apiUncrashedCopy)
	api("/api/uncrashed/open", apiUncrashedOpen) // 1.12-t2: the map's folder in Explorer
	api("/api/tracks/card", apiTracksCard)
	api("/api/highscores", apiHighscores) // 1.12.5: the card's flights onto the online highscores
	api("/api/highscores/send", apiHighscoresSend)
	api("/api/highscores/stop", apiHighscoresStop)
	api("/api/highscores/skip", apiHighscoresSkip)
	api("/api/zuschauer", apiZuschauer) // 1.13: the live picture for many in the home network (zuschauer.go)
	api("/api/zuschauer/start", apiZuschauerStart)
	api("/api/zuschauer/quelle", apiZuschauerQuelle)
	api("/api/zuschauer/werte", apiZuschauerWerte)
	api("/api/zuschauer/trennen", apiZuschauerTrennen)
	api("/api/zuschauer/code", apiZuschauerCode)
	api("/api/zuschauer/stop", apiZuschauerStop)
	api("/api/zuschauer/bild", apiZuschauerBild)
	api("/api/zuschauer/menue", apiMenue) // the VRX's menu, for the organiser only (zuschauer/menue.go)
	api("/api/zuschauer/menue/anmelden", apiMenueAnmelden)
	api("/api/zuschauer/menue/setzen", apiMenueSetzen)
	api("/api/zuschauer/menue/abmelden", apiMenueAbmelden)
	api("/api/helper/task", func(w http.ResponseWriter, r *http.Request) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		if task == nil {
			return nil, errors.New("kein Auftrag")
		}
		t := *task
		task = nil // once
		go watchHelper(job)
		return t, nil
	})
	api("/api/helper/progress", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var j Job
		if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
			return nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if id := r.URL.Query().Get("id"); id != "" && (id != fmt.Sprint(taskID) || job == nil || job.Kind != "sd" || job.Finished) {
			return map[string]bool{"stop": true}, nil // given up, or another card's turn
		}
		beat.Store(0)
		if r.URL.Query().Has("alive") {
			return map[string]bool{"ok": true}, nil
		}
		if job != nil && job.Kind == "sd" && !job.Finished {
			j.Kind, j.Started = "sd", job.Started
			*job = j // 1.12.2-t7: the same job, not another in its place - the watches below took that for its end, some seconds in
			if j.Finished && j.Error == "" {
				go tidyAfterWrite()
			}
		}
		return map[string]bool{"ok": true}, nil
	})
	return mux
}

func loadRelease() {
	with := beta.Load()
	r, l, err := fetchReleases(with)
	if err == nil {
		markSame(l, version)
	}
	mu.Lock()
	defer mu.Unlock()
	if with != beta.Load() {
		return // the switch was turned meanwhile: its own request brings the right list
	}
	if err != nil {
		relErr = err.Error()
		shown() // the switch went off without a net: the pre-releases go all the same
		return
	}
	rel, rels, relErr = r, l, ""
}

func apiState(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	defer mu.Unlock()
	caddxReady := caddxHere()
	st := map[string]any{"version": version, "sd": sdSrc, "air": airSrc, "job": job.copied(), "releaseError": relErr, "caddxReady": caddxReady,
		"beta": beta.Load(), "airNew": airNew.Load(), "writing": writing()}
	opts := map[string][]Option{}
	for w := range assetRe {
		if allowed(w) || w == "nexus" && airNew.Load() {
			opts[w] = options(w)
		}
	}
	st["options"] = opts
	if rel != nil {
		ri := map[string]any{"tag": rel.Tag, "name": rel.Name}
		if a := rel.find(vrxRe); a != nil {
			ri["vrx"] = a
		}
		if a := rel.find(airRe); a != nil {
			ri["air"] = a
		}
		st["release"] = ri
	}
	if r, a := patcherUpdate(); a != nil { // 1.7: a newer patcher in the release
		st["patcherUpdate"] = map[string]any{"tag": r.Tag, "size": a.Size, "beta": r.Prerelease}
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

// jobNow: the job as it is, for an answer that is written without the lock.
func jobNow(j *Job) *Job {
	mu.Lock()
	defer mu.Unlock()
	return j.copied()
}

func busy() bool { return job != nil && !job.Finished }

func startJob(kind, text string) (*Job, error) {
	if busy() {
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	job = &Job{Kind: kind, Text: text, Started: time.Now().Unix()}
	newLoad()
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
	if what != "air" {
		what = "sd"
	}
	rl, a, err := pickRelease(what, r.URL.Query().Get("tag"))
	if err != nil {
		return nil, err
	}
	j, old, err := startLoad("use "+what+" "+rl.Tag+" "+a.Name, "download", "Lade "+a.Name)
	if err != nil || old {
		return j.copied(), err
	}
	j.What = what
	asset := *a
	go func() {
		p, err := rl.download(&asset, cacheDir(), func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
		if err != nil {
			finishJob(j, err)
			return
		}
		buildJob(j, what, p, "github", rl.Tag)
	}()
	return j.copied(), nil
}

func finishJob(j *Job, err error) {
	mu.Lock()
	defer mu.Unlock()
	j.Finished = true
	if err = plainErr(err); err != nil {
		j.Error = err.Error()
	}
}

// plainErr: a full disk is said in one plain sentence, wherever it happens.
func plainErr(err error) error {
	if err != nil && isFull(err) {
		return errFull
	}
	return err
}

var errCardFull = errors.New("Auf der Karte ist kein Speicherplatz mehr frei.")

var errFull = errors.New("Auf dem PC ist kein Speicherplatz mehr frei. Bitte Platz schaffen und nochmal versuchen.")

// buildJob: recipe -> Caddx zip (cached, downloaded, or asked for) -> image.
func buildJob(j *Job, what, recipePath, from, tag string) {
	rc, err := readRecipe(recipePath)
	if err != nil {
		finishJob(j, err)
		return
	}
	if want := map[string]string{"air": "air", "sd": "vrx"}[what]; rc.Kind != want {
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
			setJob(j, func(j *Job) {
				j.Art, j.Text = "laden", "Lade die Original-Firmware von Caddx ("+rc.Caddx.Name+", ca. 350 MB) …"
			})
			zipPath, err = downloadCaddx(rc.Caddx.SHA256, rc.Caddx.URLs, func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
			if loadCtx().Err() != nil {
				finishJob(j, errStopped)
				return
			}
			if err != nil {
				log.Println("Caddx-Download:", err)
				if isFull(err) { // choosing the zip by hand would not help
					finishJob(j, err)
					return
				}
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
			setJob(j, func(j *Job) { j.Phase, j.Art, j.Text, j.Done, j.Total = "build", artOf(phase), phase, d, t })
		})
		if err != nil {
			caddxForget(rc.Caddx.SHA256)     // looked at again next time
			if errors.Is(err, errNexusZip) { // Air from 1.14 on is made from the file the Nexus takes
				mu.Lock()
				j.Need, j.Page = "nexus", caddxPage
				mu.Unlock()
			}
			finishJob(j, err)
			return
		}
	}
	mu.Lock()
	defer mu.Unlock()
	j.Warn = rc.Warn
	j.Finished = true
	s := &Source{From: from, Name: rc.Name, Tag: tag, Path: out, Checked: out, size: rc.Out.Size}
	if from == "file" {
		s.File = filepath.Base(recipePath)
	}
	if rc.Preset != nil && rc.Kind == "vrx" {
		s.Preset = rc.Preset
		s.Catalog = &rc.Preset.Catalog
	}
	switch what {
	case "air":
		airSrc = s
	default:
		sdSrc = s
	}
	j.Result = rc.Name
}

// artOf: what a phase of the building is, for the bar.
func artOf(phase string) string {
	switch {
	case strings.HasPrefix(phase, "Lade "):
		return "laden"
	case strings.HasPrefix(phase, "Prüfe "):
		return "pruefen"
	}
	return "bauen"
}

// /api/upload?what=sd|air&name=…: a file of your own. Nothing else runs meanwhile:
// the file it replaces may be the one a card is being written from.
func apiUpload(w http.ResponseWriter, r *http.Request) (any, error) {
	what, name := r.URL.Query().Get("what"), filepath.Base(r.URL.Query().Get("name"))
	switch what {
	case "sd", "air", "caddx", "p1", "betafpv", "nexus", "caddx17":
	default: // it names a folder that is emptied first
		return nil, errors.New("unbekanntes Gerät")
	}
	mu.Lock()
	j, err := startJob("upload", "")
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	v, next, err := takeUpload(w, r, what, name)
	mu.Lock()
	defer mu.Unlock()
	j.Finished = true
	if err != nil || next == nil {
		return v, err
	}
	return next()
}

// takeUpload: next starts the job that goes on with the file (mu held).
func takeUpload(w http.ResponseWriter, r *http.Request, what, name string) (v any, next func() (any, error), err error) {
	low := strings.ToLower(name)
	if (what == "p1" || what == "betafpv") && !allowed(r.URL.Query().Get("board")) || what == "nexus" && !airNew.Load() && !beta.Load() {
		return nil, nil, errBetaOff
	}
	if what == "p1" {
		next, err = uploadP1(w, r, name)
		return nil, next, err
	}
	if strings.HasSuffix(low, ".pandora-p1") {
		return nil, nil, errors.New("Diese Datei ist für ein BETAFPV P1 oder einen Ascent VRX ohne Pro. Dafür oben das richtige Gerät auswählen.")
	}
	if what == "nexus" || what == "caddx17" { // the same file; caddx17: for the Lite and Lite+, without the beta switch
		v, err = uploadNexus(w, r)
		return v, nil, err
	}
	if what == "caddx" {
		v, err = uploadCaddx(w, r)
		return v, nil, err
	}
	if what == "betafpv" {
		v, err = uploadBetafpv(w, r)
		return v, nil, err
	}
	if strings.HasSuffix(low, ".pandora") {
		next, err = uploadRecipe(w, r, what, name)
		return nil, next, err
	}
	if what == "air" && !strings.HasSuffix(low, ".img") {
		return nil, nil, errors.New("für die Air Unit eine .img-Datei wählen (Ascent_H_Sky_18_21_10.img)")
	}
	if what != "air" && !strings.HasSuffix(low, ".img.xz") && !strings.HasSuffix(low, ".img") {
		return nil, nil, errors.New("für die SD-Karte eine .img.xz- oder .img-Datei wählen")
	}
	dir := filepath.Join(cacheDir(), "eigene", what)
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		return nil, nil, err
	}
	n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, 4<<30))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return nil, nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	if what != "air" && strings.HasSuffix(low, ".xz") { // a whole pass now, so a broken file shows before the card is touched
		rd, _, _, done, err := openImage(p)
		if err == nil {
			_, err = io.Copy(io.Discard, rd)
			done()
		}
		if err != nil {
			return nil, nil, fmt.Errorf("die .xz-Datei ist beschädigt: %w", err)
		}
	}
	mu.Lock()
	s := &Source{From: "file", Name: name, Path: p, size: n}
	if what == "air" {
		airSrc = s
	} else {
		sdSrc = s
	}
	mu.Unlock()
	return map[string]any{"name": name, "size": n}, nil, nil
}

func uploadCaddx(w http.ResponseWriter, r *http.Request) (any, error) {
	tmp := filepath.Join(cacheDir(), "caddx", "upload.part")
	os.MkdirAll(filepath.Dir(tmp), 0o755)
	f, err := os.Create(tmp)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 2<<30))
	if e := f.Close(); err == nil {
		err = e
	}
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

func uploadRecipe(w http.ResponseWriter, r *http.Request, what, name string) (func() (any, error), error) {
	dir := filepath.Join(cacheDir(), "eigene", what)
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 2<<30))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	return func() (any, error) {
		j, err := startJob("download", "Baue "+name)
		if err != nil {
			return nil, err
		}
		j.What = what
		go buildJob(j, what, p, "file", "")
		return j.copied(), nil
	}, nil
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
	v := checkAirImage(s.Name, b)
	v.App = airApp(b)
	return v, nil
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

type diskReq struct {
	Disk   int    `json:"disk"`
	Serial string `json:"serial"`
	Size   int64  `json:"size"`
	Verify bool   `json:"verify"`
	Format bool   `json:"format"`
	Sure   bool   `json:"sure"` // the tick: it is the right drive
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
	mu.Lock()
	j, err := startJob("backup", text)
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	dest, err := newFolder(filepath.Join(documentsDir(), folder), time.Now())
	if err != nil {
		finishJob(j, err)
		return nil, err
	}
	now := jobNow(j)
	go func() {
		files, missed, err := copyCard(d, dest, keep, func(done, total int64) {
			setJob(j, func(j *Job) { j.Done, j.Total = done, total })
		})
		if files == 0 {
			os.Remove(dest) // only when empty
		}
		mu.Lock()
		defer mu.Unlock()
		j.Finished = true
		if err != nil {
			if isFull(err) {
				err = errFull
			}
			j.Error = "Sicherung fehlgeschlagen: " + err.Error()
			return
		}
		j.Missed, j.MissedOf = len(missed), missed[:min(len(missed), 8)]
		if files == 0 {
			j.Text = "Keine Dateien auf der Karte"
			return
		}
		j.Text = fmt.Sprintf("%d Dateien gesichert", files)
		j.Result = dest
	}()
	return now, nil
}

// newFolder: one of its own for every run, also for two cards in the same minute.
func newFolder(in string, at time.Time) (string, error) {
	if err := os.MkdirAll(in, 0o755); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		p := filepath.Join(in, stamp(at, i))
		if err := os.Mkdir(p, 0o755); err == nil || !os.IsExist(err) {
			return p, err
		}
	}
}

func stamp(at time.Time, i int) string {
	s := at.Format("2006-01-02_15-04")
	if i > 1 {
		s += fmt.Sprintf("-%d", i)
	}
	return s
}

// copyCard copies what the card gives away. What it does not is in missed, every
// file and folder of it: the user decides whether that matters. err: the PC's side
// failed (no space), or the card is gone; then nothing is complete.
func copyCard(d *Disk, dest string, keep func(string) bool, prog func(done, total int64)) (files int, missed []string, err error) {
	// each walks a partition; bad is told what cannot be read
	walk := func(l string, bad func(p string), each func(p, rel string, e fs.DirEntry) error) error {
		root := volumeRoot(l)
		return filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				bad(p)
				return nil // a folder that broke off: what it did list is still taken
			}
			if e.IsDir() {
				switch strings.ToLower(e.Name()) {
				case "system volume information", "$recycle.bin":
					return fs.SkipDir
				}
				return nil
			}
			if isCardWlan(p) { // the key of the WiFi at home: in no copy
				return nil
			}
			if keep != nil && !keep(e.Name()) {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			return each(p, rel, e)
		})
	}
	var done, total int64
	for _, l := range d.Letters {
		walk(l, func(string) {}, func(_, _ string, e fs.DirEntry) error {
			if i, err := e.Info(); err == nil {
				total += i.Size()
			}
			return nil
		})
	}
	prog(0, total)
	for _, l := range d.Letters {
		bad := func(p string) {
			rel, _ := filepath.Rel(volumeRoot(l), p)
			if rel == "." {
				if slices.Contains(d.sys, l) {
					return // PandoraOS's own system: nobody's files
				}
				rel = ""
			}
			missed = append(missed, l+":/"+filepath.ToSlash(rel))
		}
		err := walk(l, bad, func(p, rel string, _ fs.DirEntry) error {
			t := filepath.Join(dest, l, rel)
			err := copyFile(p, t, func(n int64) { done += n; prog(done, total) })
			var from errSource
			if errors.As(err, &from) {
				os.Remove(t)
				bad(p)
				return nil
			}
			if err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			files++
			return nil
		})
		if err != nil {
			return files, missed, err
		}
	}
	return files, missed, nil
}

// errSource: the file to copy could not be read (and the copy is not to blame).
type errSource struct{ error }

func (e errSource) Unwrap() error { return e.error }

func copyFile(src, dst string, add func(int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return errSource{err}
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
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
			return errSource{rerr}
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
	d, err := findDisk(q.Disk, q.Serial, q.Size)
	if err != nil {
		return nil, err
	}
	if d.Doubt && !q.Sure {
		return nil, errors.New("Dieses Laufwerk ist vielleicht keine SD-Karte. Ohne das Häkchen wird es nicht beschrieben.")
	}
	mu.Lock()
	if sdSrc == nil && !q.Format {
		mu.Unlock()
		return nil, errors.New("noch kein VRX-Image gewählt")
	}
	if !q.Format {
		if st, err := os.Stat(sdSrc.Path); err != nil || st.Size() != sdSrc.size {
			sdSrc = nil // built or taken again
			mu.Unlock()
			return nil, errors.New("Die Image-Datei auf dem PC ist nicht mehr vollständig. Bitte nochmal versuchen.")
		}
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
	taskID = time.Now().UnixNano()
	beat.Store(-1)
	if q.Format {
		task = &sdTask{ID: taskID, Disk: q.Disk, Serial: q.Serial, Size: q.Size, Format: true}
	} else {
		task = &sdTask{ID: taskID, Disk: q.Disk, Serial: q.Serial, Size: q.Size, Image: sdSrc.Path, Verify: q.Verify}
	}
	port := strings.Split(r.Host, ":")[1]
	mu.Unlock()
	hsQuiet() // the search for highscores has let go of the card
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

// How long the helper may stay silent, in ticks; variables for the tests.
var (
	helperTick  = time.Second
	helperQuiet = int32(30)
)

// watchHelper: the second window can be closed, or its process ended. It counts
// ticks, not the clock: a PC that slept is not taken for that.
func watchHelper(j *Job) {
	beat.Store(0)
	for {
		time.Sleep(helperTick)
		mu.Lock()
		if job != j || j.Finished {
			mu.Unlock()
			return
		}
		if beat.Add(1) > helperQuiet {
			j.Finished = true
			j.Error = "Das zweite Fenster des Patchers wurde geschlossen oder antwortet nicht mehr. Die Karte ist nicht fertig geschrieben und so nicht brauchbar. Bitte nochmal starten und das Fenster offen lassen."
			mu.Unlock()
			return
		}
		mu.Unlock()
	}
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
	dst, now := "", time.Now()
	for i := 1; dst == "" || exists(dst); i++ {
		dst = filepath.Join(settingsDir(), stamp(now, i)+".yaml")
	}
	if err := copyFile(p, dst, func(int64) {}); err != nil {
		os.Remove(dst)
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
		if isFull(err) {
			return nil, errCardFull
		}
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

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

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
		if resp.StatusCode == 403 {
			return errStranger
		}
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
	// A word every two seconds, also while Windows formats: the patcher tells the
	// user when it stays away. "stop": it has given this card up, so must we.
	// Closed, or started again (then with another token): nobody watches this card
	// any more and the next one may already be written, so we stop as well.
	var heard atomic.Int64
	heard.Store(time.Now().UnixNano())
	tell := func(path string, j Job) {
		for i := 0; i < 3; i++ {
			var a struct{ Stop bool }
			err := call("/api/helper/progress?id="+fmt.Sprint(t.ID)+path, j, &a)
			if err == nil {
				heard.Store(time.Now().UnixNano())
			}
			if a.Stop || errors.Is(err, errStranger) || time.Duration(time.Now().UnixNano()-heard.Load()) > helperAlone {
				os.Exit(1)
			}
			if err == nil || !j.Finished {
				return // the end is the one word that must arrive
			}
		}
	}
	go func() {
		for {
			time.Sleep(2 * time.Second)
			tell("&alive", Job{})
		}
	}()
	last := time.Time{}
	report := func(j Job, force bool) {
		if force || time.Since(last) > 250*time.Millisecond {
			last = time.Now()
			tell("", j)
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
	if otherDisk(t.Disk, t.Serial) { // changed between looking and opening
		fail(errors.New("die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen"))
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
