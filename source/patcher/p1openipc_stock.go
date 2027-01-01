// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// A P1 with OpenIPC and no usable BETAFPV firmware on the other bank: the
// patcher fetches BETAFPV's own file from BETAFPV's Google Drive (linked on
// support.betafpv.com; PandoraOS does not host it) and OpenIPC's sysupgrade
// writes it to the bank OpenIPC does not run from. Then everything is as if it
// had always been there: the same check, the same switch (p1openipc.go).

type openipcStock struct {
	name    string
	id      string // Google Drive's
	size    int64
	sha     string
	product string // what the file's header may say, as OpenIPC's sysupgrade has it
	kind    string // openipc-install.sh's $4
}

const betafpvPage = "https://support.betafpv.com/"

// openipcStockURL: replaced by the tests.
var openipcStockURL = "https://drive.usercontent.google.com/download?id=%s&export=download&confirm=t"

//go:embed tools/openipc-install.sh
var openipcInstallSh string

// errNoStock: OpenIPC runs, all is well, only the other bank has nothing to
// go back to. The text says what is wrong with it.
type errNoStock struct{ why string }

func (e errNoStock) Error() string { return e.why + " Es wurde nichts verändert." }

var errStockDownload = errors.New("Die Original-Firmware von BETAFPV konnte nicht automatisch geladen werden.")

func (s *openipcStock) path() string { return filepath.Join(cacheDir(), "betafpv", s.name) }

func (s *openipcStock) have() ([]byte, bool) {
	b, err := os.ReadFile(s.path())
	return b, err == nil && sha256hex(b) == s.sha
}

// file: from the cache, else from BETAFPV. The checksum decides.
func (s *openipcStock) file(say sayFunc) ([]byte, error) {
	b, ok := s.have()
	if !ok {
		what := "Lade die Original-Firmware von BETAFPV"
		say(what, 0, s.size)
		p := s.path()
		os.MkdirAll(filepath.Dir(p), 0o755)
		url := openipcStockURL
		if strings.Contains(url, "%s") {
			url = fmt.Sprintf(url, s.id)
		}
		if v := os.Getenv("PATCHER_BETAFPV_URL"); v != "" { // tests: a local copy
			url = v
		}
		err := fetchAs(url, p, s.sha, s.size, s.size, "OTRA", func(d, _ int64) { say(what, d, s.size) })
		if err == nil {
			if b, ok = s.have(); !ok {
				err = errors.New("the file in the cache is not the one downloaded")
			}
		}
		if err != nil {
			log.Println("BETAFPV-Download:", err)
			p1Log("openipc: download: " + err.Error())
			if isFull(err) {
				return nil, errFull
			}
			return nil, errStockDownload
		}
	}
	say("Prüfe die Original-Firmware von BETAFPV", 0, 0)
	if err := s.arto(b); err != nil {
		p1Log("openipc: " + s.name + ": " + err.Error())
		return nil, errors.New("Die geladene BETAFPV-Datei passt nicht zu diesem Gerät. Es wurde nichts verändert. Bitte im Discord melden.")
	}
	return b, nil
}

// arto: a whole BETAFPV image for this unit's NAND? (OpenIPC's
// package/arto-image/src/arto.c describes the format.) The fixed checksum says
// so already; this keeps a wrong one from ever being put in.
func (s *openipcStock) arto(b []byte) error {
	le := binary.LittleEndian
	if len(b) < 0x100 || string(b[:4]) != "OTRA" || b[6] != 2 {
		return errors.New("not an ARTO image for NAND")
	}
	text := func(at, n int) string { t, _, _ := strings.Cut(string(b[at:at+n]), "\x00"); return t }
	if c, p := text(0x2c, 20), text(0x80, 64); p == "" || c == "OpenIPC" || !strings.Contains("|"+s.product+"|", "|"+p+"|") {
		return errors.New("product " + p + ", customer version " + c)
	}
	hash := 0x100 + int(le.Uint16(b[8:]))
	body := uint64(hash) + uint64(le.Uint16(b[10:])) + uint64(le.Uint16(b[12:]))
	n := le.Uint64(b[16:])
	if le.Uint16(b[10:]) != 32 || body > uint64(len(b)) || n == 0 || n > uint64(len(b))-body {
		return errors.New("cut short")
	}
	if got := sha256.Sum256(b[body : body+n]); !bytes.Equal(got[:], b[hash:hash+32]) {
		return errors.New("its own checksum does not match")
	}
	return nil
}

type progReader struct {
	r    io.Reader
	n    int64
	each func(int64)
}

func (c *progReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	c.each(c.n)
	return n, err
}

// install: the image onto the bank st.other. After an error here OpenIPC is
// still what the unit starts.
func (u *openipcUnit) install(c *ssh.Client, st *openipcState, img []byte, say sayFunc) error {
	say("Prüfe den Platz auf dem Gerät", 0, 0)
	out, err := openipcRun(c, openipcInstallSh, "room", strconv.Itoa(len(img)))
	if err != nil {
		return errOpenipcLost
	}
	switch m := openipcFields("room", out); {
	case m["fail"] == "busy":
		return errors.New("Auf dem Gerät läuft gerade ein Update oder eine andere Prüfung. Den Strom anlassen, drei Minuten warten, dann nochmal. Hilft auch das nicht, im Discord melden. Es wurde nichts verändert.")
	case m["fail"] != "":
		return errors.New("Diese OpenIPC-Version kennt der Patcher nicht (sysupgrade). Es wurde nichts verändert.")
	case m["room"] != "1":
		return errors.New("Auf dem Gerät ist zu wenig Arbeitsspeicher frei. Strom ab und wieder an, ganz starten lassen, dann nochmal. Es wurde nichts verändert.")
	}
	s, err := c.NewSession()
	if err != nil {
		return errOpenipcLost
	}
	s.Stdin = &progReader{r: bytes.NewReader(img), each: func(n int64) {
		say("Übertrage die Original-Firmware auf das Gerät", n, int64(len(img)))
	}}
	err = s.Run("cat > $PANDORA_TEST_ROOT/tmp/pandora-stock.img")
	s.Close()
	if err != nil {
		p1Log("openipc transfer: " + err.Error())
		return errors.New("Die Verbindung ist beim Übertragen abgerissen. Es wurde nichts verändert. Kabel prüfen und nochmal versuchen.")
	}
	say("Schreibe die Original-Firmware auf den anderen Speicher, Strom nicht abziehen", 0, 0)
	out, err = openipcRun(c, openipcInstallSh, "write", u.file.sha, st.other, u.file.kind)
	m := openipcFields("install", out)
	switch {
	case m["done"] == "1" && m["flash"] == st.run:
		return nil
	case m["fail"] == "transfer":
		return errors.New("Die Datei kam beschädigt auf dem Gerät an. Es wurde nichts verändert. Kabel prüfen und nochmal versuchen.")
	case m["fail"] == "bank" || m["fail"] == "unit":
		return errors.New("Die Speicher-Auswahl des Geräts ist nicht eindeutig. Es wurde nichts verändert.")
	case m["fail"] == "sysupgrade" && m["flash"] == st.run:
		return errors.New("OpenIPC hat die Original-Firmware nicht angenommen: " + sysupgradeSays(out) + " OpenIPC bleibt aktiv. Bitte im Discord melden.")
	case m["done"] == "1" || m["fail"] != "":
		return errors.New("Die Speicher-Auswahl des Geräts hat sich unerwartet geändert. Den Strom anlassen und im Discord melden, bevor du weitermachst.")
	}
	if err != nil {
		p1Log("openipc install: " + err.Error())
	}
	return errors.New("Die Verbindung ist beim Schreiben abgerissen, OpenIPC bleibt aktiv. Den Strom anlassen, USB-Kabel prüfen, drei Minuten warten und nochmal auf „PandoraOS installieren“ klicken.")
}

// sysupgradeSays: its last line.
func sysupgradeSays(out []byte) string {
	last := "?"
	for _, l := range strings.Split(string(out), "\n") {
		if t, ok := strings.CutPrefix(strings.TrimSpace(l), "sysupgrade: "); ok {
			last = t
		}
	}
	return "„" + last + "“"
}

// stockLimit: transfer over the USB network and writing.
const stockLimit = 12 * time.Minute

// uploadBetafpv: the emergency way, when the download failed: the same file,
// fetched by hand.
func uploadBetafpv(w http.ResponseWriter, r *http.Request) (any, error) {
	u := openipcUnits[r.URL.Query().Get("board")]
	if u == nil || !allowed(r.URL.Query().Get("board")) {
		return nil, errors.New("unbekanntes Gerät")
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, u.file.size+1))
	if err != nil || sha256hex(b) != u.file.sha {
		return nil, fmt.Errorf("Das ist nicht die erwartete Datei. Gebraucht wird genau %s.", u.file.name)
	}
	p := u.file.path()
	os.MkdirAll(filepath.Dir(p), 0o755)
	return map[string]bool{"ok": true}, os.WriteFile(p, b, 0o644)
}
