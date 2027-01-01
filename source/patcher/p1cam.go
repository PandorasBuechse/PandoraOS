// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The camera of a BETAFPV P1 Air Unit: SC231AI (board SMX-231) or NT99235 (board M25007). A package
// without the right driver leaves the unit without picture and link, and USB does not tell the two apart.

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// p1Cams: board -> the cameras its finished package names, nil if it names none; under mu
var p1Cams = map[string][]string{}

var p1CamNames = []string{"sc231ai", "nt99235"}

// camerasOK: what the package says about cameras. The SC231AI is always among them.
func (m *p1Manifest) camerasOK() error {
	if m.Cameras == nil {
		return nil
	}
	if m.Device != "p1-air" || !slices.Contains(m.Cameras, "sc231ai") {
		return errP1Damaged
	}
	for i, c := range m.Cameras {
		if !slices.Contains(p1CamNames, c) {
			return errors.New("Diese PandoraOS-Datei braucht einen neueren Patcher.")
		}
		if slices.Contains(m.Cameras[:i], c) {
			return errP1Damaged
		}
	}
	return nil
}

// p1CamsFile: where a finished .fwu names its cameras, in its root file system: the names, separated by spaces,
// commas or new lines, "cameras=" before them or not, and lines of remarks after a #.
const p1CamsFile = "etc/pandora-cameras"

// p1FwuCams: the cameras a finished .fwu for the air unit names, nil if it names none.
func p1FwuCams(b []byte) ([]string, error) {
	parts, err := fwuParse(b, p1Bases["p1-air"].board)
	if err != nil {
		return nil, errP1Damaged
	}
	zr, err := gzip.NewReader(bytes.NewReader(parts[2].bytes))
	if err != nil { // not the cpio all of them had so far: it says nothing
		return nil, nil
	}
	raw, err := io.ReadAll(io.LimitReader(zr, 256<<20))
	if err != nil {
		return nil, errP1Damaged
	}
	files, err := cpioRead(raw)
	if err != nil {
		return nil, errP1Damaged
	}
	for _, f := range files {
		if strings.TrimPrefix(f.name, "./") != p1CamsFile {
			continue
		}
		if f.h[1]>>12 != 8 || len(f.data) > 1024 {
			return nil, errP1Damaged
		}
		m := p1Manifest{Device: "p1-air", Cameras: []string{}} // there but empty is no answer
		for _, l := range strings.Split(string(f.data), "\n") {
			l, _, _ = strings.Cut(l, "#")
			l = strings.TrimPrefix(strings.TrimSpace(l), "cameras=")
			m.Cameras = append(m.Cameras, strings.FieldsFunc(l, func(r rune) bool { return r == ',' || r <= ' ' })...)
		}
		return m.Cameras, m.camerasOK()
	}
	return nil, nil
}

// p1FileCams: the same for a file on this PC; no other unit has two kinds of camera.
func p1FileCams(board, p string) ([]string, error) {
	if board != "p1-air" {
		return nil, nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return p1FwuCams(b)
}

// /api/p1/cameras?board=p1-air, the .fwu as the body: for one the user picked in the page. Keeps nothing.
func apiP1Cameras(w http.ResponseWriter, r *http.Request) (any, error) {
	board := r.URL.Query().Get("board")
	if board != "p1-air" {
		return nil, errors.New("unbekanntes Gerät")
	}
	if !allowed(board) {
		return nil, errBetaOff
	}
	if err := lockedErr(board); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, p1PartMax))
	if err != nil {
		return nil, err
	}
	c, err := p1FwuCams(b)
	return map[string][]string{"cameras": c}, err
}

// p1CamFits: does a package naming these cameras run with cam?
func p1CamFits(cam string, cams []string) bool {
	return cam == "sc231ai" || slices.Contains(cams, cam)
}

//go:embed tools/p1-camera.sh
var p1CameraSh string

// p1CamLocal: the air unit's DHCP server hands out .200 to .209 (fpvOS, S40ar9311-usb). Many a router
// is 192.168.2.1 as well: only from such an address, and over its own cable, is the login sent.
func p1CamLocal(ip net.IP) bool {
	ip = ip.To4()
	return ip != nil && ip[0] == 192 && ip[1] == 168 && ip[2] == 2 && ip[3] >= 200 && ip[3] <= 209
}

const p1AirAddr = "192.168.2.1:22"

// p1AirConns: a connection from each such address of this PC that gets one. An error if there is none.
func p1AirConns() ([]net.Conn, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	err = errors.New("no address in the unit's network")
	var l []net.Conn
	for _, a := range addrs {
		n, ok := a.(*net.IPNet)
		if !ok || !p1CamLocal(n.IP) {
			continue
		}
		d := net.Dialer{Timeout: 3 * time.Second, LocalAddr: &net.TCPAddr{IP: n.IP}}
		if c, e := d.Dial("tcp4", p1AirAddr); e == nil {
			l = append(l, c)
		} else {
			err = e
		}
	}
	if len(l) > 0 {
		err = nil
	}
	return l, err
}

// p1CamAsk: what the script prints on the air unit; an error when none answers right now. Replaced by the tests.
var p1CamAsk = func() (string, error) {
	l, err := p1AirConns()
	defer func() {
		for _, c := range l {
			c.Close()
		}
	}()
	for _, c := range l {
		out, e := unitRun(c, p1CameraSh, 10*time.Second)
		if e == nil && strings.Contains(out, "unit=p1") {
			return out, nil
		}
		if err = e; e == nil {
			err = errors.New("not the unit")
		}
	}
	return "", err
}

type p1Camera struct {
	There  bool    `json:"there"`  // the unit answered
	Camera string  `json:"camera"` // sc231ai, nt99235, none: looked and found none, "": it does not say
	Up     float64 `json:"up"`     // seconds since its start: after installing, the old system may still answer
}

// p1CamRead: the script's answer. PandoraOS's word counts before fpvOS's, whose file can only name a camera.
func p1CamRead(out string) p1Camera {
	r := p1Camera{There: true}
	for _, l := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch k {
		case "pandora":
			if c, ok := strings.CutPrefix(v, "camera="); ok && (c == "none" || slices.Contains(p1CamNames, c)) {
				r.Camera = c
			}
		case "fpvos":
			if r.Camera == "" && slices.Contains(p1CamNames, v) {
				r.Camera = v
			}
		case "up":
			r.Up, _ = strconv.ParseFloat(v, 64)
		}
	}
	return r
}

// ------------------------------------------- while BETAFPV's firmware still runs --

//go:embed tools/p1-camera-stock.sh
var p1CameraStockSh string

// p1StockRead: the camera whose library the maker's program keeps loaded, "" unless every look shows the same single one.
func p1StockRead(out string) string {
	cam, unit, seen := "", false, map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		if k == "unit" {
			unit = v == "betafpv"
		}
		if !strings.HasPrefix(k, "look") {
			continue
		}
		c, ok := strings.CutPrefix(strings.TrimSpace(v), "libsns_")
		if !ok || !slices.Contains(p1CamNames, c) || (cam != "" && c != cam) {
			return ""
		}
		cam, seen[k] = c, true
	}
	if !unit || !seen["look1"] || !seen["look2"] || !seen["look3"] {
		return ""
	}
	return cam
}

// How long the page waits at most (Windows' own question ends after two minutes), and how long the answers
// may take once there is a connection: a unit that has just started has not tried its camera yet.
var p1StockWait, p1StockLook, p1StockPause = 170 * time.Second, 30 * time.Second, 3 * time.Second

var p1StockBusy sync.Mutex // one question by Windows at a time

// p1StockCamera: the same way in as for the P1 AIO (p1aio.go): same firmware family, address and factory password.
// "" whenever it does not work out: no connection, Windows' question declined, a password of the user's own, too late.
func p1StockCamera(ctx context.Context, h aioHost) string {
	if !p1StockBusy.TryLock() {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, p1StockWait)
	got := make(chan string, 1)
	go func() {
		defer p1StockBusy.Unlock()
		defer cancel()
		got <- p1StockAsk(ctx, h)
	}()
	select {
	case c := <-got:
		return c
	case <-ctx.Done():
		select { // both at once: the answer counts
		case c := <-got:
			return c
		default:
		}
		p1Log("camera: BETAFPV: gave up waiting")
		return ""
	}
}

func p1StockAsk(ctx context.Context, h aioHost) string {
	fail := func(err error) string {
		p1Log("camera: BETAFPV: " + err.Error())
		return ""
	}
	if err := h.network(func(string, int64, int64) {}); err != nil {
		return fail(err)
	}
	if ctx.Err() != nil { // given up meanwhile: no login any more
		return ""
	}
	sh, err := h.shell(aioFactory, p1StockLook+15*time.Second)
	if err != nil {
		return fail(err)
	}
	defer sh.Close()
	for end := time.Now().Add(p1StockLook); ; {
		var out bytes.Buffer
		if _, err := sh.run(p1CameraStockSh, nil, &out); err != nil {
			return fail(err)
		}
		cam := p1StockRead(out.String())
		if cam != "" || ctx.Err() != nil || time.Now().After(end) {
			p1Log("camera: BETAFPV: " + strings.Join(strings.Fields(out.String()[:min(out.Len(), 400)]), " "))
			return cam
		}
		select {
		case <-ctx.Done():
		case <-time.After(p1StockPause):
		}
	}
}

// /api/p1/camera {board, stock}: asks the running fpvOS or PandoraOS once; with stock BETAFPV's firmware. Changes nothing on the unit.
func apiP1Camera(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board string
		Stock bool
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if q.Board != "p1-air" {
		return nil, errors.New("unbekanntes Gerät")
	}
	if q.Stock {
		cam := p1StockCamera(r.Context(), aioPlatform())
		return p1Camera{There: cam != "", Camera: cam}, nil
	}
	out, err := p1CamAsk()
	if err != nil {
		p1Log("camera: " + err.Error())
		return p1Camera{}, nil
	}
	p1Log("camera: " + strings.Join(strings.Fields(out), " "))
	return p1CamRead(out), nil
}
