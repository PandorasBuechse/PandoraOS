// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Which maker's firmware is in the flash of a SteadyDigital or a Draco VRX? Both can carry the same partition
// table (a real Draco does, 29.12.2026), so only the original itself says it: /usr/usrdata/sdk_version.json in the
// SquashFS of userapp0/1. READ ONLY, and without attaching UBI: the kernel's UBI may write while it attaches. The
// unit's shell only copies pages from the read-only nodes /dev/mtdNro, everything else is worked out here.

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/klauspost/compress/zlib"
	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

const (
	skyPeb      = 0x20000
	skyLeb      = skyPeb - 2*dracoPage // after the two headers' pages
	skyPebs     = 0x2d00000 / skyPeb
	skyVersFile = "usr/usrdata/sdk_version.json"
	skyMetaMax  = 8 << 20
	skyOurs     = "fpvOS or PandoraOS"
	skyEmpty    = "empty"
	skyNoFs     = "no SquashFS"
	skyDamaged  = "damaged SquashFS"
	skyCut      = "not readable" // the answer is not whole
)

// skyVidSh: the 64 bytes that say which piece of the volume a block holds, for each of userapp's blocks.
const skyVidSh = `vid() {
  echo "vid $1 $2"
  i=0; while [ $i -lt 360 ]; do dd if=/dev/${2}ro bs=64 skip=$((i*2048+32)) count=1 conv=noerror,sync; i=$((i+1)); done 2>/dev/null | base64
  echo end
}
for d in /sys/class/mtd/mtd*; do
  m=${d##*/}
  case $m in *ro) continue ;; esac
  n=$(cat $d/name)
  case $n in userapp[01]) vid $n $m ;; esac
done
`

var skyVidRe = regexp.MustCompile(`^vid userapp([01]) (mtd\d{1,2})$`)

// skyRunner: one script on the unit; the tests put a model behind it.
type skyRunner func(script string) (string, error)

// skyBank: the original in one bank.
type skyBank struct {
	mtd     string
	pebs    []int // where piece 0, 1, ... of the volume lies
	size    uint64
	sum     string
	version map[string]string
	none    string // why there is nothing, or why the version could not be read
	kernel  bool   // the bank's kernel is fpvOS's or PandoraOS's
}

// skyBanks: out is an answer that holds skyVidSh's.
func skyBanks(out string) (b [2]*skyBank) {
	in := -1
	var b64 strings.Builder
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		switch m := skyVidRe.FindStringSubmatch(l); {
		case m != nil:
			in = int(m[1][0] - '0')
			b64.Reset()
			b[in] = &skyBank{mtd: m[2]}
		case in >= 0 && l == "end":
			raw, _ := base64.StdEncoding.DecodeString(b64.String())
			b[in].pebs, b[in].none = skyPieces(raw)
			in = -1
		case in >= 0:
			b64.WriteString(l)
		}
	}
	return b
}

func skyPieces(raw []byte) (pebs []int, why string) {
	if len(raw) != 64*skyPebs {
		return nil, skyCut
	}
	be := binary.BigEndian
	type piece struct {
		peb int
		seq uint64
	}
	at := map[uint32]piece{}
	for i := 0; i < skyPebs; i++ {
		v := raw[64*i:][:64]
		if string(v[:4]) != "UBI!" || be.Uint32(v[8:]) != 0 { // volume 0 is the system
			continue
		}
		n, seq := be.Uint32(v[12:]), be.Uint64(v[40:])
		if o, ok := at[n]; !ok || seq > o.seq { // moved: the newer one counts
			at[n] = piece{i, seq}
		}
	}
	for i := uint32(0); ; i++ {
		p, ok := at[i]
		if !ok {
			break
		}
		pebs = append(pebs, p.peb)
	}
	if len(pebs) == 0 {
		return nil, skyEmpty
	}
	return pebs, ""
}

// dd: the pages that hold n bytes at off of the volume.
func (b *skyBank) dd(w *strings.Builder, off, n uint64) {
	for p, end := off/dracoPage, (off+n+dracoPage-1)/dracoPage; p < end; {
		l := p / (skyLeb / dracoPage)
		in := p % (skyLeb / dracoPage)
		c := min(skyLeb/dracoPage-in, end-p)
		fmt.Fprintf(w, "dd if=/dev/%sro bs=%d skip=%d count=%d conv=noerror,sync 2>/dev/null\n", b.mtd, dracoPage, uint64(b.pebs[l])*(skyPeb/dracoPage)+2+in, c)
		p += c
	}
}

func (b *skyBank) has(off, n uint64) bool {
	max := uint64(len(b.pebs)) * skyLeb
	return off <= max && n <= max-off
}

// read: n bytes at off; with sum the SHA-256 of the volume's first b.size bytes, too.
func (b *skyBank) read(run skyRunner, off, n uint64, sum bool) ([]byte, error) {
	if n == 0 || n > skyMetaMax+1<<20 || !b.has(off, n) || sum && !b.has(0, b.size) {
		return nil, errors.New("outside of the volume")
	}
	var w strings.Builder
	if sum {
		w.WriteString("echo \"sum $({\n")
		b.dd(&w, 0, b.size)
		fmt.Fprintf(&w, "} | head -c %d | sha256sum)\"\n", b.size)
	}
	w.WriteString("echo data\n{\n")
	b.dd(&w, off, n)
	w.WriteString("} | base64\necho end\n")
	out, err := run(w.String())
	if err != nil {
		return nil, err
	}
	out = strings.ReplaceAll(out, "\r", "")
	if m := skySumRe.FindStringSubmatch(out); m != nil && sum {
		b.sum = m[1]
	}
	_, d, _ := strings.Cut(out, "data\n")
	d, _, ok := strings.Cut(d, "\nend\n")
	raw, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(d, "\n", ""))
	if skip := off % dracoPage; ok && err == nil && uint64(len(raw)) >= skip+n {
		return raw[skip:][:n], nil
	}
	return nil, cmp.Or(err, errors.New("answer incomplete"))
}

var skySumRe = regexp.MustCompile(`(?m)^sum ([0-9a-f]{64}) `)

// look: fills in what is in the bank. An error is only the connection's.
func (b *skyBank) look(run skyRunner, sum bool) error {
	if b.none != "" {
		return nil
	}
	s, err := b.read(run, 0, 96, false)
	if err != nil {
		return err
	}
	le := binary.LittleEndian
	if string(s[:4]) != "hsqs" {
		if b.none = skyNoFs; string(s[:8]) == "FPVOSUP1" {
			b.none = skyOurs
		}
		return nil
	}
	b.size = le.Uint64(s[40:])
	inodes := le.Uint64(s[64:])
	if !b.has(0, b.size) || inodes < 96 || inodes >= b.size || b.size-inodes > skyMetaMax {
		b.none = skyDamaged
		b.size = 0
		return nil
	}
	meta, err := b.read(run, inodes, b.size-inodes, sum)
	if err != nil {
		return err
	}
	var gone error
	f, err := squashFile(s, meta, skyVersFile, func(off, n uint64) ([]byte, error) {
		d, err := b.read(run, off, n, false)
		gone = err
		return d, err
	})
	if gone != nil {
		return gone
	}
	if err != nil {
		b.none = "version not readable: " + err.Error()
		return nil
	}
	if b.version = skyVersion(f); len(b.version) == 0 {
		b.none = "version not readable: no values"
	}
	return nil
}

var (
	skyKeyRe   = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)
	skyValueRe = regexp.MustCompile(`^[A-Za-z0-9 ._+-]{0,64}$`)
	skyOwnRe   = regexp.MustCompile(`(?i)serial|mac|uuid|unique|^sn$|_sn$|_id$`) // nothing of the single unit, whatever the maker puts there
)

// skyVersion: the plain texts of sdk_version.json.
func skyVersion(f []byte) map[string]string {
	var all map[string]any
	if json.Unmarshal(bytes.TrimRight(f, "\x00"), &all) != nil {
		return nil
	}
	out := map[string]string{}
	for k, v := range all {
		if s, ok := v.(string); ok && skyKeyRe.MatchString(k) && !skyOwnRe.MatchString(k) && skyValueRe.MatchString(s) {
			out[k] = s
		}
	}
	return out
}

func (b *skyBank) text() string {
	if b == nil {
		return "not readable"
	}
	var l []string
	for k, v := range b.version {
		l = append(l, k+" "+v)
	}
	slices.Sort(l)
	return strings.Join(l, ", ")
}

// board: whose original it is, "" when it is none of the two known names (A1_GND is both's).
func (b *skyBank) board() string {
	t := b.text()
	d, s := strings.Contains(t, "HGLRC_"), strings.Contains(t, "SD10P")
	switch {
	case d && !s:
		return "draco"
	case s && !d:
		return "steadydigital"
	}
	return ""
}

// squashFile: one file out of a SquashFS 4.0. super: its first 96 bytes, meta: from the inode table to the end,
// data: reads the rest. No links are followed.
func squashFile(super, meta []byte, name string, data func(off, n uint64) ([]byte, error)) (out []byte, err error) {
	defer func() { // every place in it comes from the unit
		if recover() != nil {
			out, err = nil, errors.New("damaged")
		}
	}()
	le := binary.LittleEndian
	block, comp, base := uint64(le.Uint32(super[12:])), le.Uint16(super[20:]), le.Uint64(super[64:])
	if block < 4096 || block > 1<<20 {
		return nil, errors.New("damaged")
	}
	// n bytes of the unpacked tables: the block at "at" (in the image), "off" into it
	table := func(at, off uint64, n int) []byte {
		var b []byte
		for uint64(len(b)) < off+uint64(n) {
			h := le.Uint16(meta[at-base:])
			c := meta[at-base+2:][:h&0x7fff]
			if at += 2 + uint64(len(c)); h&0x8000 == 0 {
				if c, err = unsquash(comp, c, 8192); err != nil {
					panic(err)
				}
			}
			if len(c) == 0 {
				panic("empty")
			}
			b = append(b, c...)
		}
		return b[off:][:n]
	}
	dirs := le.Uint64(super[72:])
	ref := le.Uint64(super[32:])
	for _, part := range strings.Split(name, "/") {
		at, off := base+ref>>16, ref&0xffff
		var start, doff uint64
		var size int
		switch t := le.Uint16(table(at, off, 2)); t {
		case 1:
			i := table(at, off, 32)
			start, size, doff = uint64(le.Uint32(i[16:])), int(le.Uint16(i[24:])), uint64(le.Uint16(i[26:]))
		case 8:
			i := table(at, off, 40)
			size, start, doff = int(le.Uint32(i[20:])), uint64(le.Uint32(i[24:])), uint64(le.Uint16(i[34:]))
		default:
			return nil, errors.New("no such file")
		}
		if size < 3 || size > 1<<20 {
			return nil, errors.New("no such file")
		}
		found := false
		var d []byte
		if size > 3 {
			d = table(dirs+start, doff, size-3)
		}
		for len(d) > 0 && !found {
			n, in := int(le.Uint32(d))+1, uint64(le.Uint32(d[4:]))
			for d = d[12:]; n > 0; n-- {
				l := int(le.Uint16(d[6:])) + 1
				if string(d[8:][:l]) == part {
					ref, found = in<<16|uint64(le.Uint16(d)), true
					break
				}
				d = d[8+l:]
			}
		}
		if !found {
			return nil, errors.New("no such file")
		}
	}
	at, off := base+ref>>16, ref&0xffff
	var start, size, sizes uint64
	var frag, foff uint32
	switch le.Uint16(table(at, off, 2)) {
	case 2:
		i := table(at, off, 32)
		start, frag, foff, size, sizes = uint64(le.Uint32(i[16:])), le.Uint32(i[20:]), le.Uint32(i[24:]), uint64(le.Uint32(i[28:])), 32
	case 9:
		i := table(at, off, 56)
		start, size, frag, foff, sizes = le.Uint64(i[16:]), le.Uint64(i[24:]), le.Uint32(i[44:]), le.Uint32(i[48:]), 56
	default:
		return nil, errors.New("no such file")
	}
	if size > 65536 { // a few lines
		return nil, errors.New("too large")
	}
	get := func(pos uint64, s uint32) []byte {
		if s&0xffffff == 0 {
			return make([]byte, block)
		}
		c, e := data(pos, uint64(s&0xffffff))
		if e == nil && s&(1<<24) == 0 {
			c, e = unsquash(comp, c, int(block))
		}
		if err = e; e != nil {
			panic(e)
		}
		return c
	}
	n := size / block
	if frag == 0xffffffff && size%block != 0 {
		n++
	}
	if n > 0 {
		for _, s := range slices.Collect(slices.Chunk(table(at, off+sizes, int(n)*4), 4)) {
			s := le.Uint32(s)
			out = append(out, get(start, s)...)
			start += uint64(s & 0xffffff)
		}
	}
	if frag != 0xffffffff {
		p := le.Uint64(meta[le.Uint64(super[80:])-base+8*uint64(frag/512):])
		e := table(p, 16*uint64(frag%512), 16)
		out = append(out, get(le.Uint64(e), le.Uint32(e[8:]))[foff:][:size%block]...)
	}
	return out[:size], nil
}

func unsquash(comp uint16, c []byte, max int) ([]byte, error) {
	var r io.Reader
	var err error
	switch comp {
	case 1:
		r, err = zlib.NewReader(bytes.NewReader(c))
	case 4:
		r, err = xz.NewReader(bytes.NewReader(c))
	case 5:
		return unLz4(c, max)
	case 6:
		var z *zstd.Decoder
		if z, err = zstd.NewReader(bytes.NewReader(c)); err == nil {
			defer z.Close()
			r = z
		}
	default:
		return nil, fmt.Errorf("compression %d", comp)
	}
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err == nil && len(b) > max {
		err = errors.New("too large")
	}
	return b, err
}

// unLz4: one LZ4 block.
func unLz4(c []byte, max int) (out []byte, err error) {
	bad := errors.New("lz4")
	defer func() {
		if recover() != nil {
			out, err = nil, bad
		}
	}()
	more := func(n int) int {
		if n == 15 {
			for {
				b := c[0]
				c = c[1:]
				if n += int(b); b != 255 {
					break
				}
			}
		}
		return n
	}
	for len(c) > 0 {
		t := c[0]
		c = c[1:]
		n := more(int(t >> 4))
		out = append(out, c[:n]...)
		if c = c[n:]; len(c) == 0 {
			break
		}
		back := int(binary.LittleEndian.Uint16(c))
		c = c[2:]
		n = more(int(t&15)) + 4
		if back == 0 || len(out)+n > max {
			return nil, bad
		}
		for ; n > 0; n-- {
			out = append(out, out[len(out)-back])
		}
	}
	if len(out) > max {
		return nil, bad
	}
	return out, nil
}

// half: read, and only part of a system of ours in it. Without our kernel it is an original that did not read well,
// and that one may be the other unit's: whatever answers here was then loaded into the memory of a running original.
func (b *skyBank) half() bool {
	return b != nil && b.kernel && slices.Contains([]string{skyEmpty, skyNoFs, skyDamaged}, b.none)
}

// whole: the answer about the bank is all there, whatever it says.
func (b *skyBank) whole() bool {
	return b != nil && !strings.HasPrefix(b.none, skyCut)
}

// skyWhose: the maker of the originals in these banks; "" when none says it or they contradict each other.
func skyWhose(banks [2]*skyBank) string {
	who := ""
	for _, b := range banks {
		if b == nil || b.board() == "" {
			continue
		}
		if who != "" && who != b.board() {
			return ""
		}
		who = b.board()
	}
	return who
}

// skyLook: what is in both banks; out is an answer that holds skyVidSh's.
func skyLook(run skyRunner, out string, sum bool) [2]*skyBank {
	banks := skyBanks(out)
	for i, b := range banks {
		if b == nil {
			continue
		}
		if err := b.look(run, sum); err != nil {
			b.none = skyCut + ", the connection broke"
			p1Log(fmt.Sprintf("original in bank %d: %v", i, err))
		}
		p1Log(fmt.Sprintf("original in bank %d: %s %s", i, b.text(), b.none))
	}
	return banks
}

// skyAsk: replaced by the tests.
var skyAsk = func(wait time.Duration) skyRunner {
	return func(s string) (string, error) { return unitShFor(s, wait, 180*time.Second) }
}

var errSkyIsDraco = errors.New("Das angesteckte Gerät ist ein HGLRC Draco VRX, ausgewählt ist der Skyzone SteadyDigital. Es wurde nichts verändert. Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware. Danach oben den HGLRC Draco VRX auswählen.")
var errSkyIsSteady = errors.New("Das angesteckte Gerät ist ein Skyzone SteadyDigital, ausgewählt ist der HGLRC Draco VRX. Es wurde nichts verändert. Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware. Danach oben den Skyzone SteadyDigital auswählen.")

var errSkyUnread = errors.New(skyUnread + skyDiagHint + skyPlugHint)
var errSkyUnknown = errors.New(skyUnknown + skyDiagHint + skyPlugHint)

// With fpvOS or PandoraOS installed, unplugging does not bring the original back.
var errSkyUnreadOn = errors.New(skyUnread + skyDiagHint)
var errSkyUnknownOn = errors.New(skyUnknown + skyDiagHint)
var errSkyMixed = errors.New("Auf dem Gerät läuft das System für das andere von beiden (SteadyDigital oder Draco VRX). Es wurde nichts verändert. Nichts weiter versuchen und im Discord melden.")

// An update broke off: unplugging does not help, the right choice does.
var errSkyHalfDraco = errors.New("Das System auf dem Gerät ist unvollständig, wahrscheinlich ist ein Update abgebrochen. Das Gerät ist ein HGLRC Draco VRX, ausgewählt ist der Skyzone SteadyDigital. Es wurde nichts verändert. Das Gerät angesteckt lassen, oben den HGLRC Draco VRX auswählen und nochmal versuchen.")
var errSkyHalfSteady = errors.New("Das System auf dem Gerät ist unvollständig, wahrscheinlich ist ein Update abgebrochen. Das Gerät ist ein Skyzone SteadyDigital, ausgewählt ist der HGLRC Draco VRX. Es wurde nichts verändert. Das Gerät angesteckt lassen, oben den Skyzone SteadyDigital auswählen und nochmal versuchen.")
var errSkySilent = errors.New("Das Gerät antwortet nicht über das USB-Netz. Ohne Antwort ist nicht sicher, ob es ein SteadyDigital oder ein Draco VRX ist. Es wurde nichts verändert. Das Gerät angesteckt lassen, eine Minute warten und nochmal versuchen. Klappt es wieder nicht: Strom und USB abziehen, wieder anstecken und nochmal versuchen.")

const (
	skyUnread   = "Die Original-Firmware auf dem Gerät ließ sich nicht lesen. Ohne sie ist nicht sicher, ob es ein SteadyDigital oder ein Draco VRX ist, darum installiert der Patcher nichts. Es wurde nichts verändert."
	skyUnknown  = "Der Patcher kennt die Original-Firmware auf dem Gerät nicht. Ohne sie ist nicht sicher, ob es ein SteadyDigital oder ein Draco VRX ist, darum installiert er nichts. Es wurde nichts verändert."
	skyDiagHint = " Das Gerät angesteckt lassen, unter „Weitere Möglichkeiten“ auf „Diagnose speichern“ klicken und die Datei im Discord schicken."
	skyPlugHint = " Danach Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware."
)

// skyGptSh: the table, for the bank that starts.
const skyGptSh = `for d in /sys/class/mtd/mtd*; do
  m=${d##*/}
  case $m in *ro) continue ;; esac
  case $(cat $d/name) in boot-state | gpt0) echo gpt0; dd if=/dev/${m}ro bs=2048 count=10 2>/dev/null | base64; echo end; break ;; esac
done
`

// skyKernSh: the start of each bank's kernel; its name (uImage, after the maker's 64 bytes) says whose it is.
const skyKernSh = `for d in /sys/class/mtd/mtd*; do
  m=${d##*/}
  case $m in *ro) continue ;; esac
  n=$(cat $d/name)
  case $n in kernel[01]) echo "kern $n"; dd if=/dev/${m}ro bs=2048 count=1 2>/dev/null | base64; echo end ;; esac
done
`

// skyKernel: is the bank's kernel fpvOS's or PandoraOS's?
func skyKernel(out string, bank int) bool {
	_, d, _ := strings.Cut("\n"+strings.ReplaceAll(out, "\r", ""), fmt.Sprintf("\nkern kernel%d\n", bank))
	d, _, _ = strings.Cut(d, "\nend\n")
	k, _ := base64.StdEncoding.DecodeString(strings.ReplaceAll(d, "\n", ""))
	return len(k) == dracoPage && string(k[:4]) == "OTRA" && string(k[64:68]) == "\x27\x05\x19\x56" && string(k[96:102]) == "fpvOS "
}

// skyActive: the bank that starts, -1 when the table does not say it.
func skyActive(out string) int {
	_, d, _ := strings.Cut("\n"+strings.ReplaceAll(out, "\r", ""), "\ngpt0\n")
	d, _, _ = strings.Cut(d, "\nend\n")
	g, _ := base64.StdEncoding.DecodeString(strings.ReplaceAll(d, "\n", ""))
	if len(g) != 10*dracoPage || string(g[512:520]) != "EFI PART" {
		return -1
	}
	on := ""
	for e := range slices.Chunk(g[1024:][:128*128], 128) {
		name := strings.ReplaceAll(string(e[56:]), "\x00", "")
		if n, bank := name[:max(len(name)-1, 0)], strings.TrimPrefix(name, name[:max(len(name)-1, 0)]); slices.Contains([]string{"env", "uboot", "kernel", "dtb", "userapp"}, n) && binary.LittleEndian.Uint64(e[48:]) != 0 {
			on += bank
		}
	}
	return slices.Index([]string{"00000", "11111"}, on)
}

// skyCheck: may anything be written with the chosen unit's system? Only when the original that starts says that it
// is this unit and the other bank, read as well, does not say otherwise. With fpvOS or PandoraOS in the bank that starts, the
// original in the other bank has to say it: an update leaves that one alone. After an update that broke off, the bank
// that starts holds half a system: the other bank's original says it then, too, so that the update can be repeated.
func skyCheck(board string, active int, banks [2]*skyBank) error {
	if active >= 0 && banks[active].half() {
		switch o := banks[1-active]; {
		case o == nil || o.version == nil:
			return errSkyUnreadOn
		case o.board() == "":
			return errSkyUnknownOn
		case o.board() == board:
			return nil
		case board == "steadydigital":
			return errSkyHalfDraco
		}
		return errSkyHalfSteady
	}
	if active >= 0 && banks[active] != nil && banks[active].none == skyOurs {
		switch o := banks[1-active]; {
		case o == nil || o.version == nil:
			return errSkyUnreadOn
		case o.board() == "":
			return errSkyUnknownOn
		case o.board() != board:
			return errSkyMixed
		}
		return nil
	}
	for _, b := range banks {
		if b != nil && b.board() != "" && b.board() != board {
			if skyWhose(banks) == "" { // the two banks contradict each other
				return errSkyUnknown
			}
			if board == "steadydigital" {
				return errSkyIsDraco
			}
			return errSkyIsSteady
		}
	}
	if !banks[0].whole() || !banks[1].whole() { // what was not read may contradict
		return errSkyUnread
	}
	if active >= 0 && banks[active] != nil && banks[active].board() == board || active < 0 && skyWhose(banks) == board {
		return nil // no bank selected: the installer refuses that table itself, with the diagnosis
	}
	for i, b := range banks {
		if (active < 0 || i == active) && b != nil && b.version != nil {
			return errSkyUnknown
		}
	}
	return errSkyUnread
}

// /api/p1/sky-original {board}: before anything is written, is the original in the flash the chosen unit's? What USB
// says does not count: fpvOS's installer in the unit's memory names the unit it was made for, not the one it runs on.
func apiSkyOriginal(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board string `json:"board"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !skyBoards[q.Board] {
		return nil, errors.New("unbekanntes Gerät")
	}
	run := skyAsk(time.Minute)
	out, err := run(skyGptSh + skyKernSh + skyVidSh)
	if err != nil {
		p1Log("original: " + err.Error())
		if out == "" {
			return nil, errSkySilent
		}
		return nil, errSkyUnread
	}
	active := skyActive(out)
	p1Log(fmt.Sprintf("original: bank %d starts", active))
	banks := skyLook(run, out, false)
	for i, b := range banks {
		if b != nil {
			b.kernel = skyKernel(out, i)
		}
	}
	if err := skyCheck(q.Board, active, banks); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true, "sure": skyWhose(banks) == q.Board}, nil // the page writes only when sure
}
