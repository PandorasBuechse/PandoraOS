package main

// 1.12.4: one patcher for everyone. Devices still in test (all that are not in
// released below) and GitHub's pre-releases show up only once the user
// has switched "Beta-Versionen anzeigen" on. Off is the default; the choice is
// kept next to the language.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

func betaFile() string {
	if f := langFile(); f != "" {
		return filepath.Join(filepath.Dir(f), "beta")
	}
	return ""
}

var beta atomic.Bool

func loadBeta() {
	b, err := os.ReadFile(betaFile())
	beta.Store(err == nil && strings.TrimSpace(string(b)) == "1")
}

var errBetaOff = errors.New("Dieses Gerät ist noch Beta. Dafür unter „Weitere Optionen“ die „Beta-Versionen“ einschalten.")

// released: the devices that need no beta switch, by their names in assetRe: the lines of
// web/freigabe.js, the one place where that is decided. A finished release holds a package for
// each of them (tools/release_pruefen.py).
var released = releasedList()

func releasedList() map[string]bool {
	b, err := webFS.ReadFile("web/freigabe.js")
	if err != nil {
		panic(err)
	}
	m := map[string]bool{}
	for _, l := range regexp.MustCompile(`(?m)^  '([\w-]+)',`).FindAllStringSubmatch(string(b), -1) {
		m[l[1]] = true
	}
	return m
}

// checkOnly: devices this version only checks (CHECK_ONLY in web/freigabe.js): no package for them is
// offered, taken, put together or handed to the page, and the page installs none (web/fpvos/flasher.js).
var checkOnly = checkOnlyList()

var errCheckOnly = errors.New("Für die Ascent Goggles gibt es in dieser Version nur die Prüfung. Das Installieren kommt, wenn es auf einer echten Brille getestet ist.")

// 1.12.8: the P1 AIO, closed until the package that falls back by itself has been tested on a real unit.
var errAioLocked = errors.New("Das P1 AIO lässt sich mit dieser Version nicht installieren. Das kommt wieder, wenn der sichere Rückweg auf einem echten Gerät getestet ist. Zurück auf die BETAFPV-Firmware geht weiter.")

// lockedErr: what a locked device says, nil for the others.
func lockedErr(board string) error {
	switch {
	case !checkOnly[board]:
		return nil
	case board == aioBoardRe:
		return errAioLocked
	}
	return errCheckOnly
}

// unlocked: a call that installs on this device, refused while it is locked.
func unlocked(board string, h func(http.ResponseWriter, *http.Request) (any, error)) func(http.ResponseWriter, *http.Request) (any, error) {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := lockedErr(board); err != nil {
			return nil, err
		}
		return h(w, r)
	}
}

func checkOnlyList() map[string]bool {
	b, err := webFS.ReadFile("web/freigabe.js")
	if err != nil {
		panic(err)
	}
	l := regexp.MustCompile(`(?m)^export const CHECK_ONLY = \[(.*?)\];`).FindSubmatch(b)
	if l == nil {
		panic("web/freigabe.js: CHECK_ONLY")
	}
	m := map[string]bool{}
	for _, n := range regexp.MustCompile(`'([\w-]+)'`).FindAllSubmatch(l[1], -1) {
		m[string(n[1])] = true
	}
	return m
}

func allowed(board string) bool { return released[board] || beta.Load() }

// boardOnly: calls that say which device they are for, in the address or in the body: refused
// while the switch is off, unless every device named is a released one.
func boardOnly(h func(http.ResponseWriter, *http.Request) (any, error)) func(http.ResponseWriter, *http.Request) (any, error) {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if beta.Load() {
			return h(w, r)
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			return nil, err
		}
		r.Body = io.NopCloser(bytes.NewReader(b))
		named := r.URL.Query()["board"]
		if len(b) > 0 {
			var q struct{ Board string }
			if json.Unmarshal(b, &q) != nil {
				return nil, errBetaOff
			}
			named = append(named, q.Board)
		}
		if len(named) == 0 {
			return nil, errBetaOff
		}
		for _, n := range named {
			if !released[n] {
				return nil, errBetaOff
			}
		}
		return h(w, r)
	}
}

// betaHint: err, which tells the user to choose the right device at the top. With the switch off
// that one is not on the list: then where to find it.
func betaHint(err error, unit string) error {
	if err == nil || allowed(unit) {
		return err
	}
	s, _, top := strings.Cut(err.Error(), " Oben ")
	if !top {
		return err
	}
	return errors.New(s + " PandoraOS für dieses Gerät ist noch Beta: unter „Weitere Optionen“ die „Beta-Versionen“ einschalten.")
}

// betaOnly: calls for devices in test, refused while the switch is off.
func betaOnly(h func(http.ResponseWriter, *http.Request) (any, error)) func(http.ResponseWriter, *http.Request) (any, error) {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if !beta.Load() {
			return nil, errBetaOff
		}
		return h(w, r)
	}
}

// Caddx's 18.21.17 takes no image made for an older one, so the stable Air 1.12 does not go on it.
// With such a unit at the PC the page asks for the versions that do (POST /api/air/new {"on":true}),
// for the Ascent air units and the Nexus alone: the switch stays off, the VRX's list too, and
// it is over with the program. airRels under mu.
var (
	airNew  atomic.Bool
	airRels []*Release
)

func apiAirNew(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		On bool `json:"on"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if q.On && !beta.Load() {
		_, l, err := fetchReleases(true)
		if err != nil {
			return nil, err
		}
		mu.Lock()
		airRels = l
		mu.Unlock()
	}
	airNew.Store(q.On)
	return apiState(w, r)
}

// relsFor: the releases on offer for a device. mu held.
func relsFor(what string) []*Release {
	if airNew.Load() && !beta.Load() && (what == "air" || what == "nexus") {
		return airRels
	}
	return rels
}

// nexusOnly: as betaOnly, and open for a Nexus found by its connection.
func nexusOnly(h func(http.ResponseWriter, *http.Request) (any, error)) func(http.ResponseWriter, *http.Request) (any, error) {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if airNew.Load() {
			return h(w, r)
		}
		return betaOnly(h)(w, r)
	}
}

// /api/beta {"on":bool}: kept for the next start; the release list is read anew.
func apiBeta(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		On bool `json:"on"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	mu.Lock()
	b := busy()
	mu.Unlock()
	if b {
		return nil, errors.New("es läuft schon ein Vorgang")
	}
	if f := betaFile(); f != "" {
		os.MkdirAll(filepath.Dir(f), 0o755)
		if q.On {
			if err := os.WriteFile(f, []byte("1\n"), 0o644); err != nil {
				return nil, err
			}
		} else if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return nil, err // still on at the next start: say so
		}
	}
	beta.Store(q.On)
	airNew.Store(false)
	mu.Lock()
	shown()
	clear(p1Built) // what was built from a pre-release
	mu.Unlock()
	loadRelease()
	return apiState(w, r)
}

// The page fetches the Ascent Lite+'s firmware by itself at the start, up to 366 MB.
// Whoever wants to go to the beta versions instead does not have to wait for it.
var errStopped = errors.New("Download angehalten.")

type jobLoad struct {
	ctx  context.Context
	stop context.CancelFunc
}

var loading atomic.Pointer[jobLoad]

// newLoad: each job's downloads can be stopped (mu held).
func newLoad() {
	if l := loading.Load(); l != nil {
		l.stop()
	}
	ctx, stop := context.WithCancel(context.Background())
	loading.Store(&jobLoad{ctx, stop})
}

func loadCtx() context.Context {
	if l := loading.Load(); l != nil {
		return l.ctx
	}
	return context.Background()
}

// /api/stop: ends that download, and nothing else: no writing, no building.
func apiStop(w http.ResponseWriter, r *http.Request) (any, error) {
	for i := 0; i < 100; i++ {
		mu.Lock()
		if !busy() || job.Kind != "download" || job.What != "air" {
			mu.Unlock()
			break
		}
		if job.Phase == "" || job.Phase == "caddx" {
			loading.Load().stop()
		}
		mu.Unlock() // while it builds: a few seconds, then it is over by itself
		time.Sleep(100 * time.Millisecond)
	}
	return map[string]bool{"ok": true}, nil
}

// What a release may hold for each device.
var assetRe = map[string]*regexp.Regexp{
	"sd":       vrxRe,
	"air":      airRe,
	"p1-gnd":   regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-P1-HD-VRX\.pandora-p1$`),
	"vr04":     regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-VR04-HD\.pandora-p1$`),
	"vr04-pro": regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-VR04-HD-Pro\.pandora-p1$`),
	"avrx":     regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-AscentVRX\.pandora-p1$`),
	"cx10":     regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-AscentGoggles\.pandora-p1$`),
	"p1-aio":   regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-P1-AIO\.pandora-p1$`),
	"nexus":    nexusRe,
	"p1-air":   regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-P1-Air\.pandora-p1$`),
}

// Option: a version on offer for a device. Tag "" with Local: a file next to the patcher.
type Option struct {
	Tag   string `json:"tag"`
	File  string `json:"file"`
	Size  int64  `json:"size"`
	Beta  bool   `json:"beta"`
	Local bool   `json:"local,omitempty"`
}

// shown: with the switch off no pre-release stays on the list, whatever GitHub is still sending. mu held.
func shown() {
	if beta.Load() {
		return
	}
	rels = nil
	if rel != nil {
		rels = []*Release{rel}
	}
}

// The first goggles package: without the correction for keys that come up late, and there is no other way out than the keys.
const deadGoggles = "v1.12.6-beta1"

// options: newest first, down to the newest stable release that has the file -
// so there is always a way back to it. With the switch on down to the stable one
// before it, for the way back from 1.12.5 to 1.12.3 and to the betas between. mu held.
func options(what string) []Option {
	out, stable, first := []Option{}, 1, 0
	if beta.Load() {
		stable = 2
	}
	if checkOnly[what] {
		return out
	}
	if p1Bases[what] != nil && beta.Load() { // a test build next to the patcher
		out = append(out, p1Local(what)...)
	}
	if what == "nexus" {
		out = append(out, nexusLocal()...)
	}
	for _, r := range relsFor(what) {
		a := r.find(assetRe[what])
		if a == nil || what == "cx10" && r.Tag == deadGoggles || what != "air" && what != "nexus" && slices.ContainsFunc(out, func(o Option) bool { return !o.Local && o.File == a.Name }) {
			continue // not there, or the package the release above it carries on: not twice, and it is not the way back
		}
		out = append(out, Option{Tag: r.Tag, File: a.Name, Size: a.Size, Beta: r.Prerelease})
		if !r.Prerelease {
			if stable--; stable == 0 {
				return out
			}
			first = len(out)
		}
	}
	if first > 0 { // nothing stable below it: no old betas either
		out = out[:first]
	}
	return out
}

// pickRelease: the release behind an option; no tag = the newest stable one, as ever. mu held.
func pickRelease(what, tag string) (*Release, *Asset, error) {
	if rel == nil && len(relsFor(what)) == 0 {
		return nil, nil, errors.New("das Release von GitHub ist noch nicht geladen")
	}
	if tag == "" && rel != nil {
		tag = rel.Tag
	}
	for _, o := range options(what) {
		if o.Local || o.Tag != tag {
			continue
		}
		for _, r := range relsFor(what) {
			if r.Tag == tag {
				return r, r.find(assetRe[what]), nil
			}
		}
	}
	return nil, nil, errors.New("diese Datei fehlt im Release")
}

// sortReleases: no drafts, newest first: by the version, since a beta may go online after the
// finished one of its number, then by the date.
func sortReleases(l []*Release) []*Release {
	var out []*Release
	for _, r := range l {
		if !r.Draft {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if x, y := len(verParts(a.Tag)) > 0, len(verParts(b.Tag)) > 0; x != y {
			return x
		}
		if newer(a.Tag, b.Tag) || newer(b.Tag, a.Tag) {
			return newer(a.Tag, b.Tag)
		}
		return a.Published > b.Published
	})
	return out
}

// /api/p1/plugged: is there a P1 at the PC? Asked for by the page while the
// switch is off, to point at it. Reads only the list of USB devices.
func apiP1Plugged(w http.ResponseWriter, r *http.Request) (any, error) {
	devs, err := p1USB()
	is := false
	for _, d := range devs {
		is = is || strings.HasPrefix(d.ID, usbP1Stock+`\`) || strings.HasPrefix(d.ID, usbFpvos+`\FPVOS-P1-`)
	}
	board := p1Kind(devs)
	for b := range p1Boards {
		for _, d := range devs {
			if p1Usb(b) == b && d.ID == usbFpvos+`\FPVOS-`+strings.ToUpper(b) {
				board = b
			}
		}
	}
	return map[string]any{"p1": err == nil && is, "board": board}, nil
}
