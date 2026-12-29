package main

// 1.12.5: the BETAFPV P1 AIO (Matrix 1S AIO), a beta. Its flash is one 32 MiB NOR
// with two banks. BETAFPV's system stays on its bank and is never written;
// PandoraOS goes onto the other one, and a boot record of 20 KiB selects it.
//
//	apiP1AioInstall  on BETAFPV's firmware, over its own USB network and SSH: the
//	                 whole flash is saved on the PC and judged there, install.sh
//	                 (fpvOS's, with our checks) writes the free bank, then PandoraOS
//	                 is started once from memory through BETAFPV's USB loader
//	apiP1AioSelect   after a power cycle, on BETAFPV's firmware again: the boot record
//	apiP1AioRescue   in the USB loader: that record is erased, BETAFPV starts
//
// Until apiP1AioSelect every power cycle starts BETAFPV. Updates and the usual way
// back run over fpvOS's updater like on the other P1 (web/p1.js).
// The order of things is that of fpvOS's own Flasher Companion (GPL v3).

import (
	"archive/tar"
	"bytes"
	"crypto/md5"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

//go:embed tools/p1-aio/install.sh
var aioInstallSh []byte

//go:embed tools/p1-aio/proc-mtd.expected
var aioMtd []byte

// BETAFPV 2.1.2's partitions by checksum. A variable for the tests' stand-ins.
//
//go:embed tools/p1-aio/stock-2.1.2.md5
var aioStock []byte

const (
	aioFlash   = 32 << 20
	aioHead    = 0x90000           // the gpt partition: boot record 0
	aioTail    = aioFlash - 0x5000 // the end of the flash: boot record 1
	aioPC      = "192.168.3.50"    // what BETAFPV's firmware expects of the PC
	aioDir     = "fpvos-p1-aio-install"
	aioNoFlash = " Es wurde nichts verändert."
	aioStill   = " Auf dem Gerät startet weiter die BETAFPV-Firmware."
)

var aioAddrs = []string{"192.168.3.99:22", "192.168.3.100:22"}

// aioHost: the PC's side. The tests put the board's model (hardware test bench) behind it.
type aioHost interface {
	network(say sayFunc) error                                    // Windows' network card for the unit has its address
	shell(password string, limit time.Duration) (aioShell, error) // BETAFPV's firmware over SSH
	loader(say sayFunc, wait time.Duration) (aioPort, error)      // the USB loader
}

type aioShell interface {
	run(cmd string, in io.Reader, out io.Writer) (int, error)
	Close() error
}

type aioPort interface {
	out(frames [][]byte) error
	next(limit time.Duration) ([]byte, error)
	drain()
	Close() error
}

var aioPlatform = func() aioHost { return aioReal{} }

type aioReal struct{}

// aioFactory: root's password on BETAFPV's firmware for the P1 AIO, as the units leave the
// factory. Only this connection uses it, and only while the user has given none.
const aioFactory = "welcome2fpv"

var errAioPassword = errors.New("Das Gerät nimmt dieses Kennwort nicht an." + aioNoFlash)

func (aioReal) shell(password string, limit time.Duration) (aioShell, error) {
	var last error
	for end := time.Now().Add(openipcWait); ; time.Sleep(2 * time.Second) {
		for _, a := range aioAddrs {
			d := net.Dialer{Timeout: 5 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(aioPC)}}
			c, err := d.Dial("tcp4", a)
			if err != nil {
				last = err
				continue
			}
			c.SetDeadline(time.Now().Add(limit))
			algos := ssh.InsecureAlgorithms() // its SSH server is old: ssh-rsa
			conn, ch, rq, err := ssh.NewClientConn(c, a, &ssh.ClientConfig{
				User: "root", Auth: []ssh.AuthMethod{ssh.Password(password)},
				HostKeyCallback:   ssh.InsecureIgnoreHostKey(), // a key made on the unit; the PC's address on this cable is the only way there
				HostKeyAlgorithms: append(ssh.SupportedAlgorithms().HostKeys, algos.HostKeys...),
				Config: ssh.Config{KeyExchanges: append(ssh.SupportedAlgorithms().KeyExchanges, algos.KeyExchanges...),
					Ciphers: append(ssh.SupportedAlgorithms().Ciphers, algos.Ciphers...), MACs: append(ssh.SupportedAlgorithms().MACs, algos.MACs...)},
			})
			if err == nil {
				return aioSSH{ssh.NewClient(conn, ch, rq)}, nil
			}
			c.Close()
			if last = err; strings.Contains(err.Error(), "unable to authenticate") {
				return nil, errAioPassword
			}
		}
		if time.Now().After(end) {
			p1Log("aio: " + last.Error())
			return nil, errors.New("Die BETAFPV-Firmware antwortet nicht über das USB-Kabel. USB-Datenkabel und Strom prüfen, etwa eine Minute warten, dann nochmal." + aioNoFlash)
		}
	}
}

type aioSSH struct{ c *ssh.Client }

func (s aioSSH) Close() error { return s.c.Close() }
func (s aioSSH) run(cmd string, in io.Reader, out io.Writer) (int, error) {
	n, err := s.c.NewSession()
	if err != nil {
		return -1, err
	}
	defer n.Close()
	n.Stdin, n.Stdout = in, out
	err = n.Run(cmd)
	var x *ssh.ExitError
	if errors.As(err, &x) {
		return x.ExitStatus(), nil
	}
	if err != nil {
		return -1, err
	}
	return 0, nil
}

// ------------------------------------------------------- the boot records --

var aioSwitch = []int{7, 9, 11} // kernel0, dtb0, userapp0; each one's other bank follows it

type aioForm struct {
	md5     string
	updater bool // written by BETAFPV's updater: 0xff after the header, 4 bytes left over in each entry
}

// The records BETAFPV 2.1.2 is known to have, without what differs from unit to
// unit (GUIDs and checksums); fpvOS's mkgptbank.py explains them.
var aioForms = [2][]aioForm{
	{{"ec767e5d60d77830f550454d403fc3df", false}, {"3d0e2beb6633a0cf457f5381f7976df5", true}},
	{{"d347c0e5b150600064ff29034204005a", false}, {"c65d384d5bd75edce5abb7ce8c2a559b", true}},
}

// aioRecord: a record in its place, at b[at:]: where header and entries are.
type aioRecord struct{ hdr, ent int }

var aioPlace = [2]aioRecord{{512, 1024}, {0x4e00, 0xe00}} // in the gpt partition; in the last 20 KiB

// aioValid: what the boot loader asks of a record, and its generation.
func aioValid(b []byte, n int) (uint32, bool) {
	le, p := binary.LittleEndian, aioPlace[n]
	h := bytes.Clone(b[p.hdr : p.hdr+92])
	sum := le.Uint32(h[16:])
	clear(h[16:20])
	my, last := le.Uint64(h[24:]), le.Uint64(h[48:])
	return le.Uint32(h[20:]), string(h[:8]) == "EFI PART" && crc32.ChecksumIEEE(h) == sum && (n == 0 && my == 1 || n == 1 && my == last+0x21) &&
		le.Uint32(h[80:]) == 128 && le.Uint32(h[84:]) == 128 && crc32.ChecksumIEEE(b[p.ent:p.ent+0x4000]) == le.Uint32(h[88:])
}

// aioChosen: the record the boot loader takes (-1: none) and the bank it starts
// (-1: not one bank for all three parts), as the kernel is told it (part_info).
func aioChosen(flash []byte) (rec, bank, info int) {
	area := [2][]byte{flash[aioHead : aioHead+0x5000], flash[aioTail:]}
	g0, ok0 := aioValid(area[0], 0)
	g1, ok1 := aioValid(area[1], 1)
	switch {
	case ok0 && (!ok1 || g0 >= g1):
		rec = 0
	case ok1:
		rec = 1
	default:
		return -1, -1, 0
	}
	e := area[rec][aioPlace[rec].ent:]
	for i := 0; i < 13; i++ {
		if e[i*128+53]&0x80 != 0 {
			info |= 1 << i
		}
	}
	bank = -1
	for b := 0; b < 2; b++ {
		all := true
		for _, i := range aioSwitch {
			all = all && e[(i+b)*128+53]&0x80 != 0 && e[(i+1-b)*128+53]&0x80 == 0
		}
		if all {
			bank = b
		}
	}
	return
}

// aioRecordFor: the 20 KiB that select the bank BETAFPV is not on, made from the
// unit's own record (old: the 20 KiB it is in; bank: BETAFPV's).
func aioRecordFor(old []byte, bank int) ([]byte, error) {
	form := -1
	for i, f := range aioForms[bank] {
		m := bytes.Clone(old)
		p := aioPlace[bank]
		for _, r := range [][2]int{{16, 20}, {56, 72}, {88, 92}} {
			clear(m[p.hdr+r[0] : p.hdr+r[1]])
		}
		for e := 0; e < 13; e++ {
			clear(m[p.ent+e*128+16 : p.ent+e*128+32])
			if f.updater {
				clear(m[p.ent+e*128+124 : p.ent+e*128+128])
			}
		}
		if bank == 0 {
			m = m[:0x4400]
		}
		if s := md5.Sum(m); hex.EncodeToString(s[:]) == f.md5 {
			form = i
		}
	}
	if _, ok := aioValid(old, bank); form < 0 || !ok {
		return nil, errors.New("unknown boot record")
	}
	le, from, to := binary.LittleEndian, aioPlace[bank], aioPlace[1-bank]
	ent := bytes.Clone(old[from.ent : from.ent+0x4000])
	for _, i := range aioSwitch {
		ent[(i+bank)*128+53] &^= 0x80
		ent[(i+1-bank)*128+53] |= 0x80
	}
	h := bytes.Clone(old[from.hdr : from.hdr+92])
	my, alt := le.Uint64(h[24:]), le.Uint64(h[32:])
	le.PutUint32(h[20:], le.Uint32(h[20:])+1)
	le.PutUint64(h[24:], alt)
	le.PutUint64(h[32:], my)
	if bank == 0 {
		le.PutUint64(h[72:], alt-32)
	} else {
		le.PutUint64(h[72:], 2)
	}
	le.PutUint32(h[88:], crc32.ChecksumIEEE(ent))
	clear(h[16:20])
	le.PutUint32(h[16:], crc32.ChecksumIEEE(h))
	out := bytes.Repeat([]byte{0xff}, 0x5000)
	copy(out[to.ent:], ent)
	if bank == 1 || !aioForms[bank][form].updater {
		clear(out[to.hdr : to.hdr+512])
	}
	copy(out[to.hdr:], h)
	if bank == 1 { // a record 0 comes with its protective MBR
		clear(out[:512])
		out[450] = 0xee
		le.PutUint32(out[454:], 1)
		le.PutUint32(out[458:], uint32(my))
		out[510], out[511] = 0x55, 0xaa
	}
	if _, ok := aioValid(out, 1-bank); !ok {
		return nil, errors.New("the new boot record does not check")
	}
	return out, nil
}

// aioStamp: the package's SHA-256 in the space the record leaves free, so that the
// unit says which version it runs from the first start on.
func aioStamp(rec []byte, bank int, sha string) {
	s := append([]byte("FPVOSHA1"), sha...)
	s = binary.LittleEndian.AppendUint32(s, crc32.ChecksumIEEE(s))
	copy(rec[map[int]int{0: 0, 1: 0x4400}[bank]:], s)
}

// ------------------------------------------------------- judging the unit --

type aioPart struct {
	name     string
	off, len int
}

var aioParts = func() (out []aioPart) {
	at := 0
	for _, l := range strings.Split(string(aioMtd), "\n") {
		var i, n, e int
		var name string
		if k, _ := fmt.Sscanf(l, "mtd%d: %x %x %q", &i, &n, &e, &name); k == 4 && i > 0 {
			out = append(out, aioPart{name, at, n})
			at += n
		}
	}
	return
}()

func aioAt(flash []byte, name string) []byte {
	for _, p := range aioParts {
		if p.name == name {
			return flash[p.off : p.off+p.len]
		}
	}
	return nil
}

// aioKnown: is this partition BETAFPV 2.1.2's? Whole, or, on a bank its updater wrote
// over an older version, up to the image's end and erased flash for the rest.
func aioKnown(kind string, b []byte) bool {
	want := ""
	for _, l := range strings.Split(string(aioStock), "\n") {
		if f := strings.Fields(l); len(f) == 3 && f[0] == kind {
			want = f[2]
		}
	}
	sum := func(b []byte) string { s := md5.Sum(b); return hex.EncodeToString(s[:]) }
	if want == "" || sum(b) == want {
		return want != ""
	}
	n := 0
	switch kind {
	case "kernel":
		n = 128 + int(binary.BigEndian.Uint32(b[76:]))
	case "dtb":
		n = int(binary.BigEndian.Uint32(b[4:]))
	case "userapp":
		n = int(binary.LittleEndian.Uint32(b[40:]))
	}
	for _, r := range []int{512, 4096, 65536, 131072} {
		if e := (n + r - 1) / r * r; n > 0 && e < len(b) && sum(append(bytes.Clone(b[:e]), bytes.Repeat([]byte{0xff}, len(b)-e)...)) == want {
			return true
		}
	}
	return false
}

var aioInfo = regexp.MustCompile(`part_info=(\d+)`)

// aioJudge: from the saved flash and what the unit says: BETAFPV's bank. An error
// means that PandoraOS does not go onto this unit; nothing has been written.
func aioJudge(flash []byte, state string) (int, error) {
	no := func(s string) (int, error) { return -1, errors.New(s + aioNoFlash) }
	if len(flash) != aioFlash || !strings.Contains(state, string(aioMtd)) {
		return no("Das ist kein P1 AIO mit dem bekannten Speicheraufbau.")
	}
	_, bank, info := aioChosen(flash)
	m := aioInfo.FindStringSubmatch(state)
	if aioDone(flash) && m != nil && m[1] != strconv.Itoa(info) {
		return no("PandoraOS ist schon aktiviert. Strom und USB abziehen und wieder anstecken, dann startet es.")
	}
	if bank < 0 || m == nil || m[1] != strconv.Itoa(info) || !strings.Contains(state, fmt.Sprintf("root=/dev/mtdblock%d ", 16+bank)) {
		return no("Es ist nicht eindeutig, von welchem Speicher das Gerät startet.")
	}
	for _, k := range []string{"kernel", "dtb", "userapp"} {
		if !aioKnown(k, aioAt(flash, k+strconv.Itoa(bank))) {
			if strings.Contains(state, `"2.1.2`) {
				return no("Auf dem aktiven Speicher liegt nicht die unveränderte BETAFPV-Firmware 2.1.2 (" + k + "). Läuft OpenIPC darauf, zuerst mit dem Werkzeug von OpenIPC zurück auf BETAFPV wechseln.")
			}
			return no("Der Patcher braucht die BETAFPV-Firmware 2.1.2 für das P1 AIO. Auf dem Gerät läuft eine andere.")
		}
	}
	for _, k := range []string{"spl0", "spl1", "uboot" + strconv.Itoa(bank)} {
		if !aioKnown(strings.TrimRight(k, "01"), aioAt(flash, k)) {
			return no("Der Bootloader ist nicht der von BETAFPV 2.1.2 (" + k + ").")
		}
	}
	return bank, nil
}

// aioDone: does the flash hold our boot record, so that the next start is PandoraOS?
func aioDone(flash []byte) bool {
	var r [2][]byte
	for n, at := range []int{aioHead, aioTail} {
		if b := flash[at : at+0x5000]; !bytes.Equal(b, bytes.Repeat([]byte{0xff}, 0x5000)) {
			r[n] = b
		}
	}
	n, err := aioOurs(r, [2]bool{true, true})
	return err == nil && n >= 0
}

// aioBackupDir: next to the settings, where nothing gets tidied away.
func aioBackupDir() string {
	if v := os.Getenv("PATCHER_AIO_BACKUP"); v != "" { // tests
		return v
	}
	return filepath.Join(filepath.Dir(langFile()), "P1-AIO-Sicherung")
}

const aioState = "cat /proc/mtd; cat /proc/cmdline; cat /usr/usrdata/sdk_version.json"

// aioSave: the whole flash onto the PC, read back against the unit's own checksums.
func aioSave(sh aioShell, say sayFunc) (flash []byte, state, file string, err error) {
	lost := errors.New("Die Verbindung ist beim Sichern abgerissen. Kabel prüfen und nochmal versuchen." + aioNoFlash)
	var st bytes.Buffer
	if _, err := sh.run(aioState, nil, &st); err != nil {
		p1Log("aio state: " + err.Error())
		return nil, "", "", lost
	}
	for _, l := range strings.Split(strings.TrimSpace(st.String()), "\n") {
		p1Log("aio: " + l)
	}
	if !strings.Contains(st.String(), string(aioMtd)) { // not even the flash of an AIO: nothing to save
		_, err := aioJudge(nil, st.String())
		return nil, "", "", err
	}
	what := "Sichere den ganzen Speicher des Geräts auf dem PC"
	say(what, 0, aioFlash)
	b := &aioSink{each: func(n int64) { say(what, n, aioFlash) }}
	if rc, err := sh.run("dd if=/dev/mtd0 bs=65536 2>/dev/null", nil, b); err != nil || rc != 0 || b.Len() != aioFlash {
		p1Log(fmt.Sprintf("aio backup: %d bytes, status %d, %v", b.Len(), rc, err))
		return nil, "", "", lost
	}
	say("Prüfe die Sicherung", 0, 0)
	var sums bytes.Buffer
	if rc, err := sh.run("md5sum /dev/mtd1 /dev/mtd2 /dev/mtd3 /dev/mtd4 /dev/mtd5 /dev/mtd6 /dev/mtd10 /dev/mtd11 /dev/mtd12 /dev/mtd13 /dev/mtd14 /dev/mtd15 /dev/mtd16 /dev/mtd17", nil, &sums); err != nil || rc != 0 {
		return nil, "", "", lost
	}
	n := 0
	for _, l := range strings.Split(sums.String(), "\n") { // not the partitions the running system writes to
		if f := strings.Fields(l); len(f) == 2 {
			i, _ := strconv.Atoi(strings.TrimPrefix(f[1], "/dev/mtd"))
			if i < 1 || i > len(aioParts) {
				break
			}
			if s := md5.Sum(aioAt(b.Bytes(), aioParts[i-1].name)); hex.EncodeToString(s[:]) != f[0] {
				break
			}
			n++
		}
	}
	if n != 14 {
		return nil, "", "", errors.New("Die Sicherung stimmt nicht mit dem Gerät überein. Kabel prüfen und nochmal versuchen." + aioNoFlash)
	}
	sum := sha256hex(b.Bytes())
	dir := aioBackupDir()
	file = filepath.Join(dir, "P1-AIO-"+sum[:16]+".bin")
	if sha256File(file) != sum {
		if err = os.MkdirAll(dir, 0o755); err == nil {
			err = os.WriteFile(file, b.Bytes(), 0o644)
		}
		if err == nil && sha256File(file) != sum {
			err = errors.New("Die Sicherung ließ sich nicht fehlerfrei auf dem PC speichern." + aioNoFlash)
		}
		if err != nil {
			return nil, "", "", err
		}
	}
	p1Log("aio backup: " + file + " sha256 " + sum)
	return b.Bytes(), st.String(), file, nil
}

type aioSink struct {
	bytes.Buffer
	each func(int64)
}

func (s *aioSink) Write(p []byte) (int, error) {
	n, err := s.Buffer.Write(p)
	s.each(int64(s.Len()))
	return n, err
}

// ---------------------------------------------------------- the installer --

const aioBoard = 0x50314149

type aioPack struct {
	kernel, dtb []byte
	imgs        [3][]byte // padded to 4 KiB, as they go onto the bank
	sha         string
	bank        int // PandoraOS's
	tar         []byte
}

var aioNames = [3]string{"kernel.img", "betafpv-p1-aio.dtb", "rootfs.squashfs"}

func aioRead(fwu string) (*aioPack, error) {
	b, err := os.ReadFile(fwu)
	if err != nil {
		return nil, err
	}
	parts, err := fwuParse(b, aioBoard)
	if err != nil {
		return nil, errors.New("Das ist kein PandoraOS-Paket für das P1 AIO." + aioNoFlash)
	}
	p := &aioPack{kernel: parts[0].bytes, dtb: parts[1].bytes, sha: sha256hex(b)}
	for i, x := range parts {
		p.imgs[i] = append(bytes.Clone(x.bytes), bytes.Repeat([]byte{0xff}, -len(x.bytes)&4095)...)
	}
	return p, nil
}

// bundle: what install.sh gets, made for this very unit.
func (p *aioPack) bundle(flash []byte, bank int) error {
	old, rec, sum := flash[aioHead:aioHead+0x5000], "gpt-tail.bin", "gpt0.sha256"
	if bank == 1 {
		old, rec, sum = flash[aioTail:], "gpt-head.bin", "gpt1.sha256"
	}
	n, err := aioRecordFor(old, bank)
	if err != nil {
		p1Log("aio: " + err.Error())
		return errors.New("Den Startdatensatz dieses Geräts kennt der Patcher nicht. Bitte im Discord melden." + aioNoFlash)
	}
	aioStamp(n, bank, p.sha)
	if bank == 0 {
		old = old[:0x4400]
	}
	p.bank = 1 - bank
	files := []struct {
		name string
		b    []byte
	}{{"install.sh", aioInstallSh}, {"proc-mtd.expected", aioMtd}, {"stock-2.1.2.md5", aioStock}, {rec, n}, {sum, []byte(sha256hex(old) + "\n")},
		{aioNames[0], p.imgs[0]}, {aioNames[1], p.imgs[1]}, {aioNames[2], p.imgs[2]}, {"SHA256SUMS", nil}}
	var w bytes.Buffer
	t := tar.NewWriter(&w)
	var sums strings.Builder
	for _, f := range files {
		if f.b == nil {
			f.b = []byte(sums.String())
		}
		fmt.Fprintf(&sums, "%s  %s\n", sha256hex(f.b), f.name)
		t.WriteHeader(&tar.Header{Name: aioDir + "/" + f.name, Mode: 0o644, Size: int64(len(f.b)), Format: tar.FormatUSTAR})
		t.Write(f.b)
	}
	if err := t.Close(); err != nil {
		return err
	}
	p.tar = w.Bytes()
	return nil
}

// aioLines: install.sh's own words into the progress bar.
type aioLines struct {
	buf  []byte
	all  []string
	each func(string)
}

func (l *aioLines) Write(p []byte) (int, error) {
	l.buf = append(l.buf, p...)
	for {
		i := bytes.IndexByte(l.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		s := strings.TrimRight(string(l.buf[:i]), "\r")
		l.buf = l.buf[i+1:]
		l.all = append(l.all, s)
		p1Log("aio: " + s)
		l.each(s)
	}
}

func (l *aioLines) has(s string) bool { return strings.Contains(strings.Join(l.all, "\n"), s) }

// step: install.sh check, bank1 or select on the unit.
func (p *aioPack) step(sh aioShell, step string, say sayFunc) error {
	say("Übertrage PandoraOS auf das Gerät", 0, int64(len(p.tar)))
	l := &aioLines{each: func(s string) {
		switch {
		case strings.HasPrefix(s, "fpvOS: checking"):
			say("Prüfe das Gerät, ohne etwas zu verändern", 0, 0)
		case strings.HasPrefix(s, "fpvOS: writing kernel"), strings.HasPrefix(s, "fpvOS: writing betafpv"), strings.HasPrefix(s, "fpvOS: erasing"):
			say("Schreibe PandoraOS auf den freien Speicher, Strom nicht abziehen", 0, 0)
		case strings.HasPrefix(s, "fpvOS: writing rootfs"):
			say("Schreibe das System, das dauert ein paar Minuten, Strom nicht abziehen", 0, 0)
		case strings.Contains(s, "; selecting it"):
			say("Schalte auf PandoraOS um, Strom nicht abziehen", 0, 0)
		}
	}}
	in := &progReader{r: bytes.NewReader(p.tar), each: func(n int64) {
		if n < int64(len(p.tar)) {
			say("Übertrage PandoraOS auf das Gerät", n, int64(len(p.tar)))
		}
	}}
	rc, err := sh.run("cd /tmp && rm -rf "+aioDir+" && tar -xf - && sh "+aioDir+"/install.sh "+step+" 2>&1", in, l)
	done := map[string]string{"check": "all checks pass", "bank1": "written and verified", "select": "fpvOS: selected."}[step]
	if err == nil && rc == 0 && l.has(done) {
		return nil
	}
	wrote := l.has("fpvOS: writing") || l.has("fpvOS: erasing") || l.has("; selecting it")
	p1Log(fmt.Sprintf("aio %s: status %d, %v", step, rc, err))
	why := ""
	for _, s := range l.all {
		if t, ok := strings.CutPrefix(s, "fpvOS: STOP: "); ok {
			why = " Meldung: " + t
		}
	}
	switch {
	case step == "select" && wrote:
		return errors.New("Das Umschalten ist nicht fertig geworden. Den Strom anlassen und nochmal auf „PandoraOS installieren“ klicken." + why)
	case wrote:
		return errors.New("Das Schreiben ist abgebrochen." + aioStill + " Kabel prüfen und nochmal versuchen." + why)
	case err != nil:
		return errors.New("Die Verbindung zum Gerät ist abgerissen. Kabel prüfen und nochmal versuchen." + aioNoFlash)
	case why != "":
		return errors.New("Das Gerät hat die Prüfung nicht bestanden." + aioNoFlash + " Bitte im Discord melden." + why)
	}
	return errors.New("Die Prüfung auf dem Gerät ist nicht durchgelaufen." + aioNoFlash + " Gerät stromlos machen, wieder anstecken und nochmal versuchen.")
}

// aioPrepare: connect, save, judge, and the bundle for this unit. Without a password
// it is the factory's; errAioPassword then has the page ask for the user's own.
func aioPrepare(h aioHost, p *aioPack, password string, say sayFunc) (aioShell, string, error) {
	say("Verbinde mit dem Gerät", 0, 0)
	if err := h.network(say); err != nil {
		return nil, "", err
	}
	say("Verbinde mit dem Gerät", 0, 0)
	if password == "" {
		password = aioFactory
	}
	sh, err := h.shell(password, 30*time.Minute)
	if err != nil {
		return nil, "", err
	}
	flash, state, file, err := aioSave(sh, say)
	if err == nil {
		say("Vergleiche mit der BETAFPV-Firmware", 0, 0)
		var bank int
		if bank, err = aioJudge(flash, state); err == nil {
			err = p.bundle(flash, bank)
		}
	}
	if err == nil {
		err = p.step(sh, "check", say)
	}
	if err != nil {
		sh.Close()
		return nil, "", err
	}
	return sh, file, nil
}

// aioInstall: the free bank, and one start of it from memory. BETAFPV stays selected.
func aioInstall(h aioHost, p *aioPack, password string, say sayFunc) (string, error) {
	sh, file, err := aioPrepare(h, p, password, say)
	if err != nil {
		return "", err
	}
	defer sh.Close()
	if err := p.step(sh, "bank1", say); err != nil {
		return "", err
	}
	say("Das Gerät startet in den Lademodus", 0, 0)
	sh.run("sync && PATH=/sbin:/usr/sbin:/bin:/usr/bin /etc/fb_reboot 9311", nil, io.Discard) // the restart takes the connection along
	return file, aioTry(h, p, say)
}

// aioSelect: the boot record, last.
func aioSelect(h aioHost, p *aioPack, password string, say sayFunc) (string, error) {
	sh, file, err := aioPrepare(h, p, password, say)
	if err != nil {
		return "", err
	}
	defer sh.Close()
	return file, p.step(sh, "select", say)
}

// ------------------------------------------------------------ the calls --

var aioBoardRe = "p1-aio"

func aioJob(text string, f func(j *Job, say sayFunc) (string, error)) (any, error) {
	mu.Lock()
	defer mu.Unlock()
	j, err := startJob("p1", text)
	if err != nil {
		return nil, err
	}
	go func() {
		res, err := f(j, func(text string, done, total int64) {
			setJob(j, func(j *Job) { j.Text, j.Done, j.Total, j.Art = text, done, total, aioArt(text, total) })
		})
		setJob(j, func(j *Job) {
			j.Result = res
			if errors.Is(err, errAioPassword) {
				j.Need = "password"
			}
		})
		finishJob(j, err)
	}()
	return j.copied(), nil
}

// aioArt: which of the bar's pictures goes with a step: every text of a writing one ends in this warning.
func aioArt(text string, total int64) string {
	switch {
	case strings.HasSuffix(text, " abziehen"):
		return "schreiben"
	case total > 0:
		return "laden"
	}
	return "pruefen"
}

// aioOnly: this one unit at the PC, in the state wanted.
func aioOnly(want string) error {
	devs, err := p1USB()
	if err != nil {
		p1Log("USB devices: " + err.Error())
		return errors.New("Windows verrät dem Patcher nicht, welche USB-Geräte angesteckt sind. Den PC neu starten und nochmal versuchen." + aioNoFlash)
	}
	switch d := p1Detect(devs, aioBoardRe); d.State {
	case want:
		return nil
	case "stop":
		return errors.New(d.Text)
	}
	if want == "loader" {
		return errors.New("Das Gerät ist nicht im Lademodus." + aioNoFlash)
	}
	return errors.New("Auf dem Gerät läuft gerade nicht die BETAFPV-Firmware." + aioNoFlash)
}

func aioWrite(f func(aioHost, *aioPack, string, sayFunc) (string, error)) func(http.ResponseWriter, *http.Request) (any, error) {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		var q struct{ Password string }
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			return nil, err
		}
		mu.Lock()
		fwu := p1Built[aioBoardRe]
		mu.Unlock()
		if fwu == "" {
			return nil, errors.New("Die Firmware ist noch nicht gebaut.")
		}
		p, err := aioRead(fwu)
		if err != nil {
			return nil, err
		}
		if err := aioOnly("stock"); err != nil {
			return nil, err
		}
		return aioJob("Verbinde mit dem Gerät", func(_ *Job, say sayFunc) (string, error) { return f(aioPlatform(), p, q.Password, say) })
	}
}

// /api/p1/aio/install {password}, /api/p1/aio/select {password}, "" for the factory's; the result is the backup's file name
var (
	apiP1AioInstall = aioWrite(aioInstall)
	apiP1AioSelect  = aioWrite(aioSelect)
)

// /api/p1/aio/rescue: from the USB loader back to BETAFPV.
func apiP1AioRescue(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := aioOnly("loader"); err != nil {
		return nil, err
	}
	return aioJob("Verbinde mit dem Lademodus", func(_ *Job, say sayFunc) (string, error) {
		l, err := aioOpen(aioPlatform(), say, 10*time.Second)
		if err != nil {
			return "", err
		}
		defer l.p.Close()
		had, err := l.backToStock(say)
		if err == nil && !had {
			return "none", nil
		}
		return "", err
	})
}

func sha256Is(b []byte, want string) bool { return sha256hex(b) == want }

// Where fpvOS's WinUSB installer lies in the Flasher Companion 0.1.3 (p1HelperSHA).
const (
	aioDriverAt   = 0x2f7ab9
	aioDriverSize = 580608
	aioDriverSHA  = "16c56c40ead8db7898e78a5f344da190b88174821314518991ad14fb9e38c753"
)

func aioDriverFrom(exe string) ([]byte, error) {
	b, err := os.ReadFile(exe)
	if err != nil {
		return nil, err
	}
	if len(b) >= aioDriverAt+aioDriverSize {
		if b = b[aioDriverAt : aioDriverAt+aioDriverSize]; sha256hex(b) == aioDriverSHA {
			return b, nil
		}
	}
	return nil, errors.New("Im Hilfsprogramm von fpvOS fehlt der USB-Treiber." + aioNoFlash)
}
