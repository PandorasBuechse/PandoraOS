package main

// From the maker's firmware to fpvOS's installer on the SteadyDigital and the Draco VRX, without
// another program: the same steps, frames and U-Boot commands as fpvOS's Flasher Companion (GPL v3,
// engine.rs and loader.rs, its SteadyDigital way). NEVER TRIED ON A REAL UNIT by us.
// Everything goes into the unit's memory. Nothing here writes to its flash, and a unit that is
// unplugged starts its maker's firmware again. The installer (fpvOS's own, fetched from fpvOS's
// public repositories, checksums fixed here) then looks at the flash itself and refuses a unit
// that is not the one it is for. USB cannot tell the two apart before that, so the page asks.

import (
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type skyFile struct {
	at   uint32
	size int64
	sha  string
	url  string
}

const (
	skySteadyURL = "https://raw.githubusercontent.com/gehee/fpvOS_flasher_companion/32522c9d5b0f6a03efcaaa87884cc00ed0450c79/assets/steadydigital-updater/browser-v1/"
	skyDracoURL  = "https://raw.githubusercontent.com/gehee/fpvOS_companion/c0964d17c318a45eabb4e92a3557c495da523730/assets/fpvos-draco-updater/browser-v1/"
	skyInitrd    = 0x26000000
)

// skyRescue: fpvOS's installer for each: device tree, start file, kernel; in the order they are loaded.
var skyRescue = map[string][3]skyFile{
	"steadydigital": {
		{aioDtb, 12231, "3f7fff2882a1454368cb4231a600fce023447300d21fca421e05ee4751e346e3", skySteadyURL + "skyzone-steadydigital.dtb"},
		{skyInitrd, 1332, "70d994a5c110d6be877007f4a371f8c01a6c5bd0a252767c3cfbc37c3d2f1858", skySteadyURL + "recovery-initrd.img"},
		{aioKernel, 4337152, "ef7cd529f3d8a7b58faceaa11417e3b9901b3015c051406eaf949424cd44bac7", skySteadyURL + "kernel.img"},
	},
	"draco": {
		{aioDtb, 12970, "d23aa6a35e26ee5f8e66f05eabc5ade8fa7496b27e5d7738c86d94e5985d5dae", skyDracoURL + "hglrc-draco.dtb"},
		{skyInitrd, 1332, "f1be60828684c9b9cd99e5bfd0357242fc151bad9a5ea873deea975abf534154", skyDracoURL + "recovery-initrd.img"},
		{aioKernel, 4361728, "3289f878bbc9b63a7f311093fc66d94d16b294de5484a86400ccaa59b871bf5d", skyDracoURL + "kernel.img"},
	},
}

// The bootloader of both (Companion: V2; both of fpvOS's recovery manifests name the same four prints).
const (
	skyMagicAt = 0x2febebd0
	skyTableAt = 0x2febeae8
	skyCallAt  = 0x2febeb88
	skyCommand = 0x2fe651d8
)

var skyCallbacks = [7]uint64{0x2fe85898, 0, 0, 0, 0x2fe85bd8, 0x2fe85da0, 0}

// A variable for the tests' stand-in, as aioPrints.
var skyPrints = []struct {
	at  uint32
	sha string
}{
	{0x2fe85bd8, "3f059998c3d1b2f6088ef74287b05398519601401bacc14515d73c91c856eaee"},
	{0x2fe85da0, "fb5c0b1747f7e78003f92bba2591dd13b1437cf81a4d2c0b68f52d7fbd394065"},
	{0x2fe651d8, "d5e7caa635ba5af4b785d0e665f8ddeccadd6c2f7e3afaa483725954a328992e"},
	{0x2fe84fa0, "fa1863401a64e73cb609ac67db1e64163a8998c6d83c7672557afcec67709910"},
}

// skyReboot: what the maker's firmware takes on its serial port to restart into the loader.
var skyReboot = []byte{0xaa, 0x05, 0x00, 0x1d, 0x00, 0x00, 0xcc, 0xeb, 0xaa}

const skyBack = " Es wurde nichts installiert. Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware."

var (
	errSkyLoader = errors.New("Der Lademodus antwortet nicht." + skyBack)
	errSkyBoot   = errors.New("Im Lademodus läuft nicht der erwartete Bootloader." + skyBack + " Bitte im Discord melden.")
	errSkyPort   = errors.New("Der USB-Anschluss des Geräts lässt sich nicht öffnen. Andere Programme und Browser-Tabs schließen, die ihn benutzen, und nochmal versuchen. Es wurde nichts verändert.")
	errSkyDeaf   = errors.New("Das Gerät hat auf den Neustart-Befehl nicht reagiert. USB und Strom abziehen, wieder anstecken, ganz starten lassen und nochmal versuchen. Es wurde nichts verändert.")
	errSkyUp     = errors.New("Das Installationsprogramm hat sich nicht gemeldet. Vielleicht ist es das andere Gerät von beiden (SteadyDigital oder Draco VRX)." + skyBack)
)

// skyHost: the PC's side; the tests put a model behind it.
type skyHost interface {
	restart(packet []byte) error // to the maker's serial port
	loader(say sayFunc, wait time.Duration) (aioPort, error)
}

var skyPlatform = func() skyHost { return aioReal{} }

var skyUp, skyGone = 2 * time.Minute, 15 * time.Second

// skyFiles: fpvOS's installer, from beside the patcher, the cache or the net.
func skyFiles(board string, say sayFunc) (out [3][]byte, err error) {
	what := "Lade das Installationsprogramm von fpvOS"
	var total, had int64
	for _, f := range skyRescue[board] {
		total += f.size
	}
	for i, f := range skyRescue[board] {
		p := filepath.Join(besideUs(), board+"-"+path.Base(f.url))
		if sha256File(p) != f.sha {
			p = filepath.Join(cacheDir(), "fpvos", board+"-"+path.Base(f.url))
		}
		if err := fetchFile(f.url, p, f.sha, f.size, func(d, _ int64) { say(what, had+d, total) }); err != nil {
			var no errHTTP
			if errors.As(err, &no) {
				log.Println("fpvOS:", f.url, err)
				err = errors.New("Das Installationsprogramm von fpvOS ist gerade nicht ladbar. Später nochmal versuchen. Es wurde nichts verändert.")
			}
			return out, err
		}
		if out[i], err = os.ReadFile(p); err != nil || !sha256Is(out[i], f.sha) {
			return out, fmt.Errorf("%s: %w", p, cmp.Or(err, errors.New("checksum")))
		}
		had += f.size
	}
	return out, nil
}

// skyOpen: the loader, once it is sure to be the known one. Before that a single byte is
// written, the report number it is to answer with (Windows needs it).
func skyOpen(p aioPort) (*aioLoader, error) {
	l := &aioLoader{p: p, report: 4, chunk: 8}
	bad := func(err, says error) (*aioLoader, error) {
		p1Log("sky loader: " + err.Error())
		return nil, says
	}
	answers := func() bool {
		m, err := l.raw(skyMagicAt, 8)
		return err == nil && m[0] == 4 && string(m[1:]) == string(aioMagic[1:])
	}
	ok := answers()
	for i := 0; i < 4 && !ok; i++ {
		l.report = 255
		err := l.write(skyMagicAt, []byte{4}, nil)
		if l.report = 4; err != nil {
			return bad(err, errSkyLoader)
		}
		time.Sleep(aioPause)
		ok = answers()
	}
	if !ok {
		return bad(errors.New("no answer"), errSkyLoader)
	}
	for _, f := range skyPrints {
		b, err := l.raw(f.at, 64)
		if err != nil {
			return bad(err, errSkyLoader)
		}
		if !sha256Is(b, f.sha) {
			return bad(fmt.Errorf("code at %x", f.at), errSkyBoot)
		}
	}
	t, err := l.raw(skyTableAt, 168)
	if err != nil {
		return bad(err, errSkyLoader)
	}
	le := binary.LittleEndian
	for i, want := range skyCallbacks {
		kind := uint64(0)
		if i >= 4 {
			kind = uint64(i)
		}
		k, z, c := le.Uint64(t[24*i:]), le.Uint64(t[24*i+8:]), le.Uint64(t[24*i+16:])
		if k != kind || z != 0 || c != want && !(i == 6 && c == skyCommand) {
			return bad(fmt.Errorf("table %d", i), errSkyBoot)
		}
	}
	cb := le.AppendUint64(nil, skyCommand)
	if err := l.write(skyCallAt, cb, nil); err != nil {
		return bad(err, errSkyLoader)
	}
	if b, err := l.raw(skyCallAt, 8); err != nil || string(b) != string(cb) {
		return bad(fmt.Errorf("callback %x %v", b, err), errSkyLoader)
	}
	return l, nil
}

// skyInstaller: maker's firmware -> fpvOS's installer, running from memory.
func skyInstaller(h skyHost, board string, say sayFunc) error {
	files, err := skyFiles(board, say)
	if err != nil {
		return err
	}
	say("Das Gerät startet in den Lademodus", 0, 0)
	if err := h.restart(skyReboot); err != nil {
		return err
	}
	for t0 := time.Now(); ; time.Sleep(300 * time.Millisecond) { // taken: the maker's firmware leaves USB
		if s, err := skyState(board); err == nil && s != "stock" {
			break
		}
		if time.Since(t0) > skyGone {
			return errSkyDeaf
		}
	}
	p, err := h.loader(say, time.Minute)
	if err != nil {
		p1Log("sky loader: " + err.Error())
		if strings.Contains(err.Error(), aioUnplug) { // speaks of BETAFPV
			return errSkyLoader
		}
		return err
	}
	err = skyStart(p, board, files, say)
	p.Close()
	if err != nil {
		return err
	}
	say("Starte das Installationsprogramm", 0, 0)
	for t0 := time.Now(); time.Since(t0) < skyUp; time.Sleep(500 * time.Millisecond) {
		if s, err := skyState(board); err == nil && s == "fpvos" {
			return nil
		}
	}
	return errSkyUp
}

func skyStart(p aioPort, board string, files [3][]byte, say sayFunc) error {
	say("Prüfe den Bootloader", 0, 0)
	l, err := skyOpen(p)
	if err != nil {
		return err
	}
	var total, had int64
	for _, b := range files {
		total += int64(len(b))
	}
	for i, b := range files {
		if err := l.load(skyRescue[board][i].at, b, func(n int) { say("Lade das Installationsprogramm in den Arbeitsspeicher", had+int64(n), total) }); err != nil {
			p1Log("sky load: " + err.Error())
			return errors.New("Das Installationsprogramm ist nicht heil im Gerät angekommen." + skyBack + " Dann nochmal versuchen.")
		}
		had += int64(len(b))
	}
	if err := l.do(fmt.Sprintf("set a %x", aioKernel), fmt.Sprintf("set r %x", skyInitrd), fmt.Sprintf("set f %x", aioDtb), "bootm $a $r $f"); err != nil {
		p1Log("sky start: " + err.Error())
		return errSkyLoader
	}
	return nil
}

func skyState(board string) (string, error) {
	devs, err := p1USB()
	if err != nil {
		return "", err
	}
	return p1Detect(devs, board).State, nil
}

// /api/p1/sky {board}: maker's firmware -> fpvOS's installer. The page has asked which of the two it is.
func apiP1Sky(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board string `json:"board"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !skyBoards[q.Board] {
		return nil, errors.New("unbekanntes Gerät")
	}
	if s, err := skyState(q.Board); err != nil {
		p1Log("USB devices: " + err.Error())
		return nil, errors.New("Windows verrät dem Patcher nicht, welche USB-Geräte angesteckt sind. Den PC neu starten und nochmal versuchen. Es wurde nichts verändert.")
	} else if s != "stock" {
		return nil, errors.New("Auf dem Gerät läuft gerade nicht die Original-Firmware. Es wurde nichts verändert.")
	}
	return aioJob("Lade das Installationsprogramm von fpvOS", func(_ *Job, say sayFunc) (string, error) {
		return "", skyInstaller(skyPlatform(), q.Board, say)
	})
}
