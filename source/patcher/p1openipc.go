// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// A BETAFPV P1 (HD VRX or air unit) that runs OpenIPC, back to the BETAFPV
// firmware on its other bank, so that the usual P1 steps can follow.
//
// OpenIPC writes one bank only and names the way back itself: "openipc-bsel
// switch, then a power cycle". That alone is not enough here: fpvOS's installer
// writes the bank stock does not run from, and takes it only if its first volume
// is called "userapp", as stock's is. OpenIPC calls it "rootfs". So two writes,
// in this order:
//
//  1. openipc-bsel set <stock's bank>: the new table is written next to the old
//     one and read back before the old one is erased
//  2. ubirename rootfs -> userapp on OpenIPC's own bank
//
// The other way round a power cut in between would leave an active bank whose
// kernel looks for a volume that is gone. After 1 the unit starts stock, with or
// without 2. Nothing is written before everything below has been checked, and
// the unit is not restarted from here: some OpenIPC builds hang on that, a power
// cycle always works.

// openipcUnit: what tells the two units apart. Sources: the VRX's from
// OpenIPC/sbc-groundstations (board/betafpv/p1-vrx, p1-gnd), the air unit's from
// henkwiedig/builder (devices/ar9311_artosyn_artlynk-p1) and Missing-Lynk/ml-kernel
// (devices/betafpv-vr04-air).
type openipcUnit struct {
	name  string
	addr  string // the unit's own address on its USB network
	model string // the device tree's model
	root  string // the file system OpenIPC's "rootfs" volume holds
	ebs   int    // blocks the volume needs: the fpvOS installer's largest package
	stock *regexp.Regexp
	// stock versions the fpvOS installer can be loaded from, as on the page
	versions map[string]string
	need     string
	camera   bool         // there are two kinds, and not every package runs with both (p1cam.go)
	cams     []string     // those the chosen package runs with; none named: the SC231AI
	file     openipcStock // for a unit without it on the other bank
}

var openipcUnits = map[string]*openipcUnit{
	"p1-gnd": {
		name: "P1 HD VRX", addr: "192.168.3.100:22", model: "Artosyn Proxima-9311 (BetaFPV P1 HD VRX)",
		root: "squashfs", ebs: 199, stock: regexp.MustCompile(`^P1_GND(_|$)`),
		versions: map[string]string{"2.0.8.rel": "2.0.8", "2.1.4.rel": "2.1.4"}, need: "2.0.8 oder 2.1.4",
		file: openipcStock{name: "P1_GND_v2.1.4_20260916_79449ea.img", id: "17Di3BBqfnntb9q--ZfH99TskNGxR2m8C", size: 39008434,
			sha: "ccf691481ccea1b7d174b21844cdb4f4d6e38287e92a9cc3514c79ddeca4506e", product: "P1_GND_VRX|IGNORE", kind: "gnd"},
	},
	"p1-air": {
		name: "P1 Air Unit", addr: "192.168.3.104:22", model: "Artosyn Proxima-9311 (BetaFPV VR04 air unit)",
		root: "ubifs", ebs: 133, stock: regexp.MustCompile(`^P1_SKY$`),
		versions: map[string]string{"1.0.44.rel": "1.0.44", "2.1.2.rel": "2.1.2"}, need: "1.0.44 oder 2.1.2",
		camera: true,
		file: openipcStock{name: "P1_SKY_v2.1.2_20260817_1c34cf1.img", id: "13ZIuxdk9z28mb-lvGbnurUiUTMFCLZlp", size: 23646748,
			sha: "739124ded12826c6ff5e0d70ed0266810975e0071d46980a37c4383f35778669", product: "P1_SKY|HM", kind: "air"},
	},
}

// OpenIPC's published default login. The host key cannot be checked (made on the
// unit at its first start), so nothing but the two fixed addresses is dialled.
const openipcUser, openipcPass = "root", "12345"

const openipcLimit = 90 * time.Second

// openipcWait: how long a unit that is still starting may take to answer.
var openipcWait = 45 * time.Second

// sayFunc: what is being done right now, for the progress bar (total 0: no percentage).
type sayFunc func(text string, done, total int64)

//go:embed tools/openipc-check.sh
var openipcCheckSh string

//go:embed tools/openipc-switch.sh
var openipcSwitchSh string

type openipcState struct {
	Stock    string `json:"stock"`    // BETAFPV's version on the other bank, "" if there is none
	Why      string `json:"why"`      // then: what is there instead
	File     string `json:"file"`     // and what gets fetched and installed first
	Switched bool   `json:"switched"` // done, only the power cycle is missing
	Camera   string `json:"camera"`   // air unit: "sc231ai", "nt99235", or "" when OpenIPC does not say
	run      string // OpenIPC's bank, "0" or "1"
	active   string // the one the next start takes
	other    string // stock's
	ubi      string // the UBI device OpenIPC runs from
	kernel   string // stock's kernel and device tree partitions
	dtb      string
}

func (u *openipcUnit) dial(limit time.Duration) (*ssh.Client, error) {
	c, err := net.DialTimeout("tcp", u.addr, 6*time.Second)
	for end := time.Now().Add(openipcWait); err != nil && time.Now().Before(end); { // its network comes up last
		time.Sleep(2 * time.Second)
		c, err = net.DialTimeout("tcp", u.addr, 6*time.Second)
	}
	if err != nil {
		p1Log("openipc: " + err.Error())
		return nil, errors.New("Auf dem Gerät läuft weder BETAFPV noch fpvOS oder PandoraOS, und als OpenIPC antwortet es nicht. USB-Datenkabel und Strom prüfen, etwa eine Minute warten, dann nochmal. Bleibt es dabei, bitte im Discord melden. Es wurde nichts verändert.")
	}
	c.SetDeadline(time.Now().Add(limit))
	conn, ch, rq, err := ssh.NewClientConn(c, u.addr, &ssh.ClientConfig{
		User: openipcUser, Auth: []ssh.AuthMethod{ssh.Password(openipcPass)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		c.Close()
		p1Log("openipc: " + err.Error())
		if strings.Contains(err.Error(), "unable to authenticate") {
			return nil, errors.New("Das Gerät nimmt die Standard-Anmeldung von OpenIPC nicht an. Entweder läuft kein OpenIPC darauf, oder das Passwort wurde geändert. Es wurde nichts verändert.")
		}
		return nil, errors.New("Die Verbindung zum Gerät ist nicht zustande gekommen. Eine Minute warten und nochmal versuchen. Es wurde nichts verändert.")
	}
	return ssh.NewClient(conn, ch, rq), nil
}

// openipcRun: a script through the unit's shell, its output.
func openipcRun(c *ssh.Client, script string, args ...string) ([]byte, error) {
	s, err := c.NewSession()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	s.Stdin = strings.NewReader(script)
	return s.Output("sh -s -- " + strings.Join(args, " "))
}

func openipcFields(what string, out []byte) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		l = strings.TrimRight(l, "\r")
		p1Log("openipc " + what + ": " + l)
		if k, v, ok := strings.Cut(l, "="); ok {
			m[k] = v
		}
	}
	return m
}

var errOpenipcLost = errors.New("Die Verbindung ist beim Prüfen abgerissen. Es wurde nichts verändert. Kabel prüfen und nochmal versuchen.")

// A partition without its bad blocks, as the unit's boot loader reads it.
const openipcRead = `export PATH=${PANDORA_TEST_BIN:+$PANDORA_TEST_BIN:}/usr/sbin:/usr/bin:/sbin:/bin
nanddump --bb=skipbad --omitoob -q -l "$2" "$1" 2>/dev/null
exit 0
`

// check reads only. An error means nothing was written and nothing will be. With
// errNoStock the state is there all the same: BETAFPV's file can be installed.
func (u *openipcUnit) check(c *ssh.Client, say sayFunc) (*openipcState, error) {
	say("Prüfe das Gerät, ohne etwas zu verändern", 0, 0)
	out, err := openipcRun(c, openipcCheckSh, u.root)
	if err != nil {
		p1Log("openipc check: " + err.Error())
		return nil, errOpenipcLost
	}
	st, err := u.judge(openipcFields("check", out))
	if err != nil || st.Switched {
		return st, err
	}
	say("Prüfe die BETAFPV-Firmware auf dem anderen Speicher", 0, 0)
	k, err := openipcRun(c, openipcRead, st.kernel, "6291456")
	if err != nil {
		return nil, errOpenipcLost
	}
	d, err := openipcRun(c, openipcRead, st.dtb, "393216")
	if err != nil {
		return nil, errOpenipcLost
	}
	if err := openipcBoots(k, d); err != nil {
		p1Log("openipc check: stock's bank: " + err.Error())
		return st, errNoStock{"Die BETAFPV-Firmware auf dem anderen Speicher ist beschädigt (Kernel oder Gerätebaum)."}
	}
	return st, nil
}

func (u *openipcUnit) judge(m map[string]string) (*openipcState, error) {
	no := func(s string) (*openipcState, error) {
		return nil, errors.New(s + " Es wurde nichts verändert.")
	}
	if m["stop"] == "aio" {
		return no("Das ist ein P1 AIO (auch Matrix AIO), nicht das oben ausgewählte Gerät. Für das P1 AIO muss die BETAFPV-Firmware laufen.")
	}
	if m["model"] != u.model {
		return no("Das Gerät meldet sich nicht als " + u.name + " mit OpenIPC.")
	}
	switch m["stop"] {
	case "":
	case "busy":
		return no("Auf dem Gerät läuft gerade ein Update oder eine andere Prüfung. Den Strom anlassen, drei Minuten warten, dann nochmal. Hilft auch das nicht, im Discord melden.")
	default:
		return no("Diese OpenIPC-Version kennt der Patcher nicht (" + strings.TrimSpace(m["stop"]+" "+m["what"]) + ").")
	}
	run, other, flash := m["running"], m["other"], m["flash"]
	if !(run == "0" && other == "1" || run == "1" && other == "0") || m["end"] != "1" {
		return no("Es ist nicht zu erkennen, von welchem Speicher OpenIPC läuft.")
	}
	if flash != run && flash != other {
		return no("Die Speicher-Auswahl des Geräts ist nicht eindeutig.")
	}
	st := &openipcState{active: flash, run: run, other: other, ubi: m["ubi"], kernel: m["kernel"], dtb: m["dtb"]}
	if u.camera {
		st.Camera = m["camera"]
	}
	if flash == other && m["vol"] == "userapp" {
		st.Switched = true
		return st, nil
	}
	var ebs int
	fmt.Sscan(m["ebs"], &ebs)
	if m["vol"] != "rootfs" || m["type"] != "dynamic" || m["leb"] != "126976" || ebs < u.ebs {
		return no("Diese OpenIPC-Version kennt der Patcher nicht (" + m["vol"] + " " + m["ebs"] + ").")
	}
	if st.Camera != "" && !p1CamFits(st.Camera, u.cams) {
		return no("Diese Air Unit hat die Kamera NT99235 (Platine M25007). Dieses PandoraOS-Paket kann nur die SC231AI, es gäbe kein Bild und keine Verbindung.")
	}
	if m["othervol"] == "rootfs" {
		return st, errNoStock{"Auf beiden Speichern liegt OpenIPC, die BETAFPV-Firmware ist nicht mehr da."}
	}
	var sdk map[string]any
	json.Unmarshal([]byte(m["sdk"]), &sdk)
	v, _ := sdk["software_version"].(string)
	p, _ := sdk["product_version"].(string)
	if m["othervol"] != "userapp" || !u.stock.MatchString(p) || m["rootread"] != "1" {
		return st, errNoStock{"Auf dem anderen Speicher liegt keine lesbare BETAFPV-Firmware für dieses Gerät."}
	}
	if st.Stock = u.versions[v]; st.Stock == "" {
		return st, errNoStock{fmt.Sprintf("Die BETAFPV-Firmware auf dem anderen Speicher hat Version %s, der Patcher braucht %s.", strings.TrimSuffix(v, ".rel"), u.need)}
	}
	return st, nil
}

// openipcBoots: stock's kernel (Artosyn's 64-byte header, then a uImage with its
// two checksums) and device tree, as they lie on the bank.
func openipcBoots(k, d []byte) error {
	be := binary.BigEndian
	if len(k) < 128 || string(k[:4]) != "OTRA" || be.Uint32(k[64:]) != 0x27051956 {
		return errors.New("no kernel")
	}
	h := bytes.Clone(k[64:128])
	copy(h[4:8], []byte{0, 0, 0, 0})
	if crc32.ChecksumIEEE(h) != be.Uint32(k[68:]) {
		return errors.New("kernel header checksum")
	}
	n := uint64(be.Uint32(k[76:]))
	if n == 0 || 128+n > uint64(len(k)) {
		return errors.New("kernel length")
	}
	if crc32.ChecksumIEEE(k[128:128+n]) != be.Uint32(k[88:]) {
		return errors.New("kernel checksum")
	}
	if len(d) < 40 || be.Uint32(d) != 0xd00dfeed || uint64(be.Uint32(d[4:])) > uint64(len(d)) {
		return errors.New("no device tree")
	}
	if !bytes.Contains(d[:be.Uint32(d[4:])], []byte("Artosyn")) {
		return errors.New("foreign device tree")
	}
	return nil
}

// openipcSwitch: the two writes. Everything was checked on this very connection.
func openipcSwitch(c *ssh.Client, st *openipcState) error {
	out, err := openipcRun(c, openipcSwitchSh, st.run, st.other, st.ubi)
	m := openipcFields("switch", out)
	switch {
	case m["done"] == "1":
		return nil
	case m["fail"] == "before", m["fail"] != "" && m["flash"] == st.run:
		return errors.New("Das Umstellen ist fehlgeschlagen, OpenIPC bleibt aktiv. Bitte im Discord melden.")
	case m["fail"] == "bank":
		return errors.New("Das Umstellen ist nur halb durchgelaufen, beide Firmwares sind noch da. Den Strom anlassen und im Discord melden, bevor du weitermachst.")
	case m["fail"] == "rename":
		return errors.New("Das Umstellen ist nur halb durchgelaufen: Beim nächsten Start kommt BETAFPV, PandoraOS lässt sich so aber nicht installieren. Den Strom anlassen und im Discord melden, bevor du weitermachst.")
	}
	if err != nil {
		p1Log("openipc switch: " + err.Error())
	}
	return errors.New("Die Verbindung ist beim Umstellen abgerissen. Den Strom anlassen, USB-Kabel prüfen und nochmal auf „PandoraOS installieren“ klicken: Der Patcher sieht nach und macht dort weiter.")
}

// /api/p1/openipc {board, go}: without go only the check. The job's result is an
// openipcState as JSON.
func apiP1Openipc(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board string `json:"board"`
		Go    bool   `json:"go"`
		// air unit: the cameras the chosen package runs with
		Cameras []string `json:"cameras"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	u := openipcUnits[q.Board]
	if u == nil {
		return nil, errors.New("unbekanntes Gerät")
	}
	own := *u
	own.cams = q.Cameras
	u = &own
	if a := os.Getenv("PATCHER_OPENIPC_ADDR"); a != "" && os.Getenv("PATCHER_P1_ANYOS") != "" {
		u.addr = a // the tests' stand-in
	}
	if devs, err := p1USB(); err != nil {
		p1Log("USB devices: " + err.Error())
	} else if err := openipcUSB(devs); err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	j, err := startJob("p1", "Prüfe das Gerät, ohne etwas zu verändern")
	if err != nil {
		return nil, err
	}
	go func() {
		st, err := u.do(q.Go, func(text string, done, total int64) {
			setJob(j, func(j *Job) { j.Text, j.Done, j.Total = text, done, total })
		})
		if err == nil {
			b, _ := json.Marshal(st)
			setJob(j, func(j *Job) { j.Result = string(b) })
		} else if errors.Is(err, errStockDownload) {
			setJob(j, func(j *Job) { j.Need, j.Page, j.Result = "betafpv", betafpvPage, u.file.name })
		}
		finishJob(j, err)
	}()
	return j.copied(), nil
}

func (u *openipcUnit) do(write bool, say sayFunc) (*openipcState, error) {
	say("Verbinde mit dem Gerät", 0, 0)
	c, err := u.dial(openipcLimit)
	if err != nil {
		return nil, err
	}
	defer func() { c.Close() }()
	st, err := u.check(c, say)
	var none errNoStock
	if errors.As(err, &none) {
		if st.active != st.run {
			return nil, errActive(none)
		}
		if st.Why, st.File = none.why, u.file.name; !write {
			return st, nil
		}
		c.Close() // the download may take a while
		img, err := u.file.file(say)
		if err != nil {
			return nil, err
		}
		say("Verbinde mit dem Gerät", 0, 0)
		again, err := u.dial(stockLimit)
		if err != nil {
			return nil, err
		}
		c = again
		if st, err = u.check(c, say); errors.As(err, &none) { // the same unit, still nothing there
			if st.active != st.run {
				return nil, errActive(none)
			}
			if err := u.install(c, st, img, say); err != nil {
				return nil, err
			}
			if st, err = u.check(c, say); err != nil {
				p1Log("openipc: after installing: " + err.Error())
				return nil, errors.New("Die frisch geschriebene BETAFPV-Firmware hat die Prüfung nicht bestanden. OpenIPC bleibt aktiv. Bitte im Discord melden.")
			}
		}
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if !write || st.Switched {
		return st, nil
	}
	say("Stelle auf die BETAFPV-Firmware um, Strom nicht abziehen", 0, 0)
	if err := openipcSwitch(c, st); err != nil {
		return nil, err
	}
	st.Switched = true
	return st, nil
}

// errActive: the next start would take the bank without a usable firmware. Not
// one to write over.
func errActive(none errNoStock) error {
	return errors.New(none.why + " Das Gerät würde beim nächsten Start aber von dort starten. Es wurde nichts verändert. Den Strom anlassen und im Discord melden, bevor du weitermachst.")
}

// openipcUSB: only this one unit at the PC, and not on stock or in the loader.
func openipcUSB(devs []usbDev) error {
	n := map[string]int{}
	for _, d := range devs {
		for _, id := range []string{usbP1Stock, usbSDStock, usbLoader, usbFpvos} {
			if strings.HasPrefix(d.ID, id+`\`) {
				n[id]++
			}
		}
	}
	switch {
	case airOpenIPC(devs): // takes the same login, but is no P1
		return errAirOpenIPC
	case n[usbSDStock]+n[usbLoader] > 0 || n[usbP1Stock]+n[usbFpvos] > 1:
		return errors.New("Es stecken mehrere Geräte am PC, oder das Gerät ist im Lademodus. Nur das eine P1 anstecken, ganz starten lassen und nochmal versuchen.")
	case n[usbP1Stock] == 1:
		return errors.New("Auf dem Gerät läuft die Original-Firmware, kein OpenIPC. Nochmal auf „PandoraOS installieren“ klicken.")
	case n[usbFpvos] == 0:
		return errors.New("Kein Gerät mit OpenIPC am USB gefunden. USB-Datenkabel und Strom prüfen, das Gerät ganz starten lassen, dann nochmal.")
	}
	return nil
}
