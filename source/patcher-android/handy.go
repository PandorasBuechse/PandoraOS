// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// Android: what is different from the PC. The page is handy.html, the card is behind
// a USB reader the app has taken over (handy_card.go), names are resolved by Android
// (a program without its C library has no DNS there), and nothing needs admin rights.

import (
	"context"
	"crypto/rand"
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
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// keepLoading: a phone is often started without a net, and GitHub has its bad minutes:
// the list of versions is asked for until it is there.
func keepLoading() {
	for wait := 5 * time.Second; ; wait = min(2*wait, time.Minute) {
		loadRelease()
		mu.Lock()
		there, err := rel != nil || len(rels) > 0, relErr
		mu.Unlock()
		if there {
			return
		}
		log.Println("versions:", err)
		time.Sleep(wait)
	}
}

// halfCard: the last run ended in the middle of a card, and no card was finished since.
var halfCard atomic.Bool

// forCard: what is being built is for the card, not for a unit on the cable.
var forCard atomic.Bool

func itoa(n int) string { return strconv.Itoa(n) }

// The app's private folder; not its cache, which Android may empty at any time.
func handyHome() string { return os.Getenv("PATCHER_HOME") }

func cacheDir() string     { return filepath.Join(handyHome(), "patcher") }
func documentsDir() string { return filepath.Join(os.Getenv("PATCHER_DOWNLOADS"), "PandoraOS") }

// The app has its version in the file name: PandoraOS-Patcher-Android-1.12.5-beta2.apk.
func isApp(name string) bool {
	return strings.HasPrefix(name, "PandoraOS-Patcher") && strings.HasSuffix(name, ".apk")
}

// pcOnly: never on a real unit yet, and their first installation needs a Windows driver or USB network.
// The app does not offer them (geraete.js says so) and does nothing for them.
var pcOnly = []string{"vr04", "vr04-pro", "steadydigital", "draco"}

func noPCDevices() {
	for _, b := range pcOnly {
		delete(assetRe, b)
		delete(p1Boards, b)
		delete(skyBoards, b)
		delete(p1Bases, b)
	}
	// Android gives an app no USB network: that address would be somebody's router
	p1UnitAsk = func() (string, error) { return "", errors.New("no USB network on the phone") }
}

func runHandy() bool {
	if flag.NFlag() > 0 || handyHome() == "" {
		return false // -assemble
	}
	errFull = errors.New("Auf dem Handy ist kein Speicherplatz mehr frei. Bitte Platz schaffen und nochmal versuchen.")
	errShort = errors.New("Die Image-Datei auf dem Handy hat sich beim Schreiben verändert. Die Karte ist nicht fertig, bitte nochmal schreiben.")
	if s, err := strconv.Atoi(os.Getenv("PATCHER_UTC_OFFSET")); err == nil {
		time.Local = time.FixedZone("", s)
	}
	debug.SetGCPercent(50) // putting the image together takes a lot of memory for a phone
	debug.SetMemoryLimit(450 << 20)
	errMark = errors.New("Die App kann auf dem Handy nichts speichern. Bitte Platz schaffen und nochmal versuchen. Es wurde nichts verändert.")
	p1USB = usbAsWindows
	aioPlatform = func() aioHost { return usbAio{} }
	loadWriting()
	onPhone, isPatcher = true, isApp
	noPCDevices()
	log.SetOutput(io.MultiWriter(os.Stderr, &diary))
	app = newBridge(os.Stdin, os.Stdout, appGone)
	http.DefaultTransport.(*http.Transport).DialContext = dialByApp
	http.DefaultTransport.(*http.Transport).Proxy = nil

	b := make([]byte, 32)
	rand.Read(b)
	token = hex.EncodeToString(b)
	os.MkdirAll(cacheDir(), 0o700)
	loadBeta()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	if _, err := os.Stat(openMark()); err == nil {
		halfCard.Store(true)
		os.Remove(openMark())
	}
	go keepLoading()
	go tellJob()
	app.tell("ready", fmt.Sprintf("http://127.0.0.1:%d/%s/handy.html?lang=%s#%s", p, token, uiLang(), token))
	log.Fatal(http.Serve(ln, handyRoutes(p)))
	return true
}

// dialByApp: Android resolves the name, we connect.
func dialByApp(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips := []string{host}
	if net.ParseIP(host) == nil {
		if ips, err = app.ask(30*time.Second, "resolve", host); err != nil {
			return nil, &net.DNSError{Err: err.Error(), Name: host, IsTemporary: true}
		}
	}
	err = &net.DNSError{Err: "no address", Name: host, IsNotFound: true}
	for _, ip := range ips {
		var c net.Conn
		d := net.Dialer{Timeout: 8 * time.Second, KeepAlive: 15 * time.Second}
		if c, err = d.DialContext(ctx, "tcp", net.JoinHostPort(ip, port)); err == nil {
			return c, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, err
}

// handyRoutes: the page under the token (another app on the phone could ask for it),
// of the PC's calls only those that make sense here, and the phone's own.
func handyRoutes(port int) http.Handler {
	pc := routes(port)
	sub, _ := fs.Sub(webFS, "web")
	files := http.StripPrefix("/"+token, http.FileServer(http.FS(sub)))
	own := map[string]func(http.ResponseWriter, *http.Request) (any, error){
		"/api/disks":        func(w http.ResponseWriter, r *http.Request) (any, error) { return cardState() },
		"/api/allow":        apiAllow,
		"/api/use":          func(w http.ResponseWriter, r *http.Request) (any, error) { return handyUse(w, r) },
		"/api/preset":       apiHandyPreset,
		"/api/sd/write":     apiHandyWrite,
		"/api/backup":       func(w http.ResponseWriter, r *http.Request) (any, error) { return handyBackup(r, false) },
		"/api/logs":         func(w http.ResponseWriter, r *http.Request) (any, error) { return handyBackup(r, true) },
		"/api/stop":         apiHandyStop,
		"/api/card/format":  apiCardFormat,
		"/api/card/save":    apiCardSave,
		"/api/card/restore": apiCardRestore,
		"/api/card/tracks":  apiCardTracks,
		"/api/tracks/add":   apiTrackAdd,
		"/api/open":         func(w http.ResponseWriter, r *http.Request) (any, error) { return app.ask(5*time.Second, "downloads") },
		"/api/space":        apiSpace,
		"/api/report":       apiReport,
		"/api/share":        apiShare,
		"/api/clean":        apiClean,
		"/api/battery":      apiBattery,
		"/api/p1/detect": func(w http.ResponseWriter, r *http.Request) (any, error) {
			return boardOnly(apiHandyP1Detect)(w, r)
		},
		"/api/state": func(w http.ResponseWriter, r *http.Request) (any, error) {
			v, err := apiState(w, r)
			if m, ok := v.(map[string]any); ok {
				mu.Lock()
				defer mu.Unlock()
				m["built"], m["halfCard"] = sdSrc != nil, halfCard.Load()
				if sdSrc != nil {
					m["changed"] = len(sdSrc.Chosen)
				}
			}
			return v, err
		},
	}
	asPC := map[string]bool{"/api/release": true, "/api/upload": true, "/api/lang": true, "/api/beta": true,
		"/api/highscores": true, "/api/highscores/send": true, "/api/highscores/stop": true, "/api/highscores/skip": true,
		// the units on a cable (geraete.html)
		"/api/air/new": true, "/api/air/check": true, "/api/air/openipc": true, "/api/air/file": true, "/api/caddx/air": true,
		"/api/caddx/vrx": true, "/api/vrx/caddx-file": true, "/api/p1/build": true, "/api/p1/unit": true, "/api/p1/firmware": true,
		"/api/p1/plugged": true, "/api/p1/aio/rescue": true, "/api/nexus/build": true, "/api/nexus/check": true,
		"/api/nexus/firmware": true, "/api/writing": true, "/api/tidy": true, "/api/settings/list": true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != fmt.Sprintf("127.0.0.1:%d", port) {
			http.Error(w, "forbidden", 403)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; form-action 'none'")
		if strings.HasPrefix(r.URL.Path, "/"+token+"/") {
			if strings.HasSuffix(r.URL.Path, "/geraete.html") {
				b, err := unitPage()
				if err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				h.Set("Content-Type", "text/html; charset=utf-8")
				w.Write(b)
				return
			}
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/serial/") {
			apiHandler(port, apiSerial)(w, r)
			return
		}
		switch what := r.URL.Query().Get("what"); r.URL.Path {
		case "/api/use", "/api/upload":
			if what != "caddx" {
				forCard.Store(what == "" || what == "sd")
			}
		case "/api/p1/build", "/api/nexus/build", "/api/caddx/air", "/api/caddx/vrx":
			forCard.Store(false)
		}
		if f := own[r.URL.Path]; f != nil {
			apiHandler(port, f)(w, r)
			return
		}
		if asPC[r.URL.Path] {
			pc.ServeHTTP(w, r)
			return
		}
		http.Error(w, "forbidden", 403)
	})
}

// ------------------------------------------------------------- the space --

// What one version needs while it is made: the finished image, and what is downloaded.
const (
	needImage = int64(1_300_000_000)
	needCaddx = int64(370_000_000)
	needOpen  = int64(180_000_000) // Caddx's image for the VRX Pro, unpacked while the image is put together
	needFpvos = int64(66_000_000)  // fpvOS's public image, for recipes of format 2
	needSpare = int64(150_000_000) // Android gets slow on a phone filled to the brim
)

func freeSpace(dir string) int64 {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dir, &s); err != nil {
		return -1
	}
	return int64(s.Bavail) * int64(s.Bsize)
}

func dirSize(dir string) (n int64) {
	filepath.WalkDir(dir, func(_ string, e fs.DirEntry, err error) error {
		if err == nil && e.Type().IsRegular() {
			if i, err := e.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

func fileSize(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.Size()
	}
	return 0
}

type noRoom struct{ free, need int64 }

func (e noRoom) Error() string {
	return fmt.Sprintf("Auf dem Handy ist zu wenig Platz: %d MB sind frei, etwa %d MB werden gebraucht. Bitte Platz schaffen und nochmal versuchen.", e.free/1e6, e.need/1e6)
}

// roomFor: is there room for this version? Images of other versions make way first.
// mu held, nothing running.
func roomFor(tag string, recipe int64) error {
	zip := caddxPath(caddxSHA)
	need := func() int64 {
		n := needImage + needOpen + needSpare + needCaddx - max(fileSize(zip), fileSize(zip+".part"))
		n += max(0, needFpvos-dirSize(filepath.Join(cacheDir(), "fpvos")))
		if tag != "" {
			d := filepath.Join(cacheDir(), tag)
			n += max(0, recipe-dirSize(d))
		}
		// an image that is there already need not be made again
		return n - dirSize(filepath.Join(cacheDir(), "gebaut"))
	}
	have := freeSpace(cacheDir())
	if have < 0 || have >= need() {
		return nil
	}
	sdSrc = nil
	os.RemoveAll(filepath.Join(cacheDir(), "gebaut"))
	os.RemoveAll(filepath.Join(cacheDir(), "eigene"))
	l, _ := os.ReadDir(cacheDir())
	for _, e := range l {
		if e.IsDir() && strings.HasPrefix(e.Name(), "v") && e.Name() != tag {
			os.RemoveAll(filepath.Join(cacheDir(), e.Name()))
		}
	}
	if have = freeSpace(cacheDir()); have < need() {
		return noRoom{have, need()}
	}
	return nil
}

func handyUse(w http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	if q.Get("what") == "air" { // for the Ascent Lite+
		return apiUse(w, r)
	}
	q.Set("what", "sd")
	r.URL.RawQuery = q.Encode()
	mu.Lock()
	if busy() {
		mu.Unlock()
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	rl, a, err := pickRelease("sd", q.Get("tag"))
	if err == nil {
		err = roomFor(rl.Tag, a.Size)
	}
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	return apiUse(w, r)
}

func apiSpace(w http.ResponseWriter, r *http.Request) (any, error) {
	return map[string]int64{"free": freeSpace(cacheDir()), "used": dirSize(cacheDir())}, nil
}

// apiClean: all that was downloaded and built; it can be had again.
func apiClean(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	defer mu.Unlock()
	if busy() {
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	sdSrc, airSrc, job = nil, nil, nil
	caddxForget(caddxSHA)
	l, err := os.ReadDir(cacheDir())
	for _, e := range l {
		if e := os.RemoveAll(filepath.Join(cacheDir(), e.Name())); err == nil {
			err = e
		}
	}
	return map[string]bool{"ok": true}, err
}

// ------------------------------------------------------------ the settings --

// apiHandyPreset: as on the PC, but without a second copy of the image: what was
// chosen is put in while the card is written.
func apiHandyPreset(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Values map[string]string `json:"values"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	if busy() {
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	s := sdSrc
	if s == nil {
		return nil, errors.New("noch kein VRX-Image gewählt")
	}
	if s.Preset == nil {
		return nil, errors.New("diese Firmware nimmt keine Einstellungen vom Patcher an (ab PandoraOS 1.4)")
	}
	if err := s.Preset.validate(q.Values); err != nil {
		return nil, err
	}
	chosen := map[string]string{}
	for k, v := range q.Values {
		if it := s.Preset.item(k); it != nil && it.Default != v {
			chosen[k] = v
		}
	}
	if len(chosen) == 0 {
		s.over, s.Chosen = nil, nil
		return map[string]any{"changed": 0}, nil
	}
	yaml, err := s.Preset.compose(chosen)
	if err != nil {
		return nil, err
	}
	over, err := s.Preset.pieces(yaml)
	if err != nil {
		return nil, err
	}
	s.over, s.Chosen = over, chosen
	return map[string]any{"changed": len(chosen)}, nil
}

// -------------------------------------------------- the app's notification --

// tellJob: the app keeps the phone awake and shows a notification while something runs.
func tellJob() {
	last, step := "", ""
	var over *Job // finished before flights were sent: not announced once more
	for {
		time.Sleep(300 * time.Millisecond)
		mu.Lock()
		now, j := job, job.copied()
		mu.Unlock()
		state, art, pc := "idle", "", -1
		if j != nil {
			state, art = "run", jobArt(j)
			if j.Total > 0 {
				pc = int(j.Done * 100 / j.Total)
			}
			if j.Finished {
				state, pc = "done", -1
				if j.Error != "" || j.Need != "" {
					state = "fail"
				}
				if j.Kind == "download" && state == "done" {
					if art = "next"; !forCard.Load() { // the image is ready, the user's turn
						state = "idle"
					}
				}
				if j.Kind == "upload" {
					state = "idle"
				}
			}
		}
		if j != nil {
			now := fmt.Sprintf("%s %s %s %s", j.Kind, state, j.Phase, art)
			if now != step {
				step = now
				log.Printf("step: %s, %d of %d MB %s", now, j.Done>>20, j.Total>>20, j.Error)
			}
		}
		if hsSending() && state != "run" {
			state, art, pc, over = "run", "senden", -1, now
		} else if state != "run" && over != nil && now == over {
			state = "idle"
		}
		if unitWorking() && state != "run" {
			state, art, pc = "run", "geraet", -1
		}
		text := ""
		if state != "idle" {
			text = noteText(state, art, uiLang())
		}
		if now := state + text + itoa(pc); now != last {
			last = now
			app.tell("job", state, text, itoa(pc))
		}
	}
}

func jobArt(j *Job) string {
	if j.Art != "" {
		return j.Art
	}
	if j.Kind == "backup" {
		return "sichern"
	}
	if j.Phase == "caddx" {
		return "pruefen"
	}
	return "laden"
}

var notes = map[string]map[string]string{
	"laden":     {"en": "Downloading", "de": "Lädt herunter", "es": "Descargando", "it": "Download in corso", "fr": "Téléchargement", "zh": "正在下载", "ja": "ダウンロード中"},
	"bauen":     {"en": "Building the image", "de": "Baut das Image", "es": "Creando la imagen", "it": "Creazione dell’immagine", "fr": "Création de l’image", "zh": "正在生成镜像", "ja": "イメージを作成中"},
	"schreiben": {"en": "Writing the card. Do not unplug the reader.", "de": "Schreibt die Karte. Kartenleser nicht abziehen.", "es": "Escribiendo la tarjeta. No desconectes el lector.", "it": "Scrittura della scheda. Non staccare il lettore.", "fr": "Écriture de la carte. Ne débranche pas le lecteur.", "zh": "正在写入存储卡，请勿拔出读卡器。", "ja": "カードに書き込み中。リーダーを抜かないでください。"},
	"pruefen":   {"en": "Checking", "de": "Prüft", "es": "Comprobando", "it": "Verifica", "fr": "Vérification", "zh": "正在校验", "ja": "確認中"},
	"sichern":   {"en": "Saving files from the card", "de": "Sichert Dateien von der Karte", "es": "Guardando los archivos de la tarjeta", "it": "Salvataggio dei file della scheda", "fr": "Sauvegarde des fichiers de la carte", "zh": "正在备份卡上的文件", "ja": "カードのファイルを保存中"},
	"geraet":    {"en": "Working on the device. Do not unplug the cable or the power.", "de": "Arbeitet am Gerät. Kabel und Strom nicht abziehen.", "es": "Trabajando en el dispositivo. No desconectes el cable ni la alimentación.", "it": "Lavoro sul dispositivo in corso. Non staccare il cavo né l’alimentazione.", "fr": "Travail en cours sur l’appareil. Ne débranche ni le câble ni l’alimentation.", "zh": "正在处理设备，请勿拔出数据线或断开电源。", "ja": "機器を処理中。ケーブルも電源も抜かないでください。"},
	"senden":    {"en": "Uploading flights", "de": "Lädt Flüge hoch", "es": "Subiendo vuelos", "it": "Caricamento dei voli", "fr": "Envoi des vols", "zh": "正在上传飞行", "ja": "フライトをアップロード中"},
	"next":      {"en": "PandoraOS is ready. Open the app to write the card.", "de": "PandoraOS ist bereit. App öffnen und Karte schreiben.", "es": "PandoraOS está listo. Abre la app para escribir la tarjeta.", "it": "PandoraOS è pronto. Apri l’app per scrivere la scheda.", "fr": "PandoraOS est prêt. Ouvre l’appli pour écrire la carte.", "zh": "PandoraOS 已准备好，请打开应用写入存储卡。", "ja": "PandoraOSの準備ができました。アプリを開いてカードに書き込んでください。"},
	"done":      {"en": "Done", "de": "Fertig", "es": "Listo", "it": "Fatto", "fr": "Terminé", "zh": "完成", "ja": "完了"},
	"fail":      {"en": "It did not work. Open the app to see why.", "de": "Das hat nicht geklappt. Mehr dazu in der App.", "es": "No ha funcionado. Abre la app para ver por qué.", "it": "Non ha funzionato. Apri l’app per i dettagli.", "fr": "Ça n’a pas marché. Ouvre l’appli pour en savoir plus.", "zh": "操作失败，请打开应用查看原因。", "ja": "うまくいきませんでした。アプリで理由を確認してください。"},
}

func noteText(state, art, lang string) string {
	k := art
	if state == "fail" || state == "done" && art != "next" {
		k = state
	}
	return notes[k][lang]
}
