package main

// The P1 AIO's USB loader: BETAFPV 2.1.2's U-Boot as 1d6b:0100. After fpvOS's
// Flasher Companion (GPL v3): the same frames and the same U-Boot commands in the
// same order; it has run on a real unit. Nothing here writes to the flash but the
// one "sf erase" of backToStock, of the 64 KiB that hold our boot record.

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	aioBase    = 0x2fe6e000
	aioMagicAt = aioBase + 444336
	aioTableAt = aioBase + 444104
	aioCallAt  = aioBase + 444264
	aioCommand = aioBase + 132912
	aioScratch = 0x24bff000
	aioKernel  = 0x24400000
	aioDtb     = 0x22080000
	aioImage   = 0x20200000 // where "bootm loados" unpacks the kernel
	aioTailRAM = 0x24c00000
	aioHeadRAM = aioTailRAM + 0x20000
	aioLogLen  = 0x20000
)

var aioMagic = []byte{255, 85, 255, 170, 65, 82, 84, 79}

// The loader's code, 64 bytes at four places, by SHA-256. A variable for the tests' stand-in.
var aioPrints = []struct {
	at  uint32
	sha string
}{
	{aioBase + 249128, "4424c6e18b88cd4f4ca7f8165df6b8f5ebe0785ace4a8503b35f4f57e6fc70ec"},
	{aioBase + 249584, "3814e960cd09ae28c8068889bd13c5c4a75cac9a5dff409164a9921168d90fdb"},
	{aioBase + 132912, "d5e7caa635ba5af4b785d0e665f8ddeccadd6c2f7e3afaa483725954a328992e"},
	{aioBase + 246000, "fa1863401a64e73cb609ac67db1e64163a8998c6d83c7672557afcec67709910"},
}

// Where fpvOS's kernel keeps its log: length unpacked, offset.
var aioLogs = map[int]uint32{7780452: 0x7768f8}

var aioPause = 200 * time.Millisecond // after each command
var aioErase = 3 * time.Second
var aioUp = 3 * time.Minute

const aioUnplug = " Strom und USB abziehen und wieder anstecken, dann startet die BETAFPV-Firmware."

var (
	errAioLoader = errors.New("Der Lademodus antwortet nicht." + aioUnplug)
	errAioOther  = errors.New("Im Lademodus läuft nicht der bekannte Bootloader von BETAFPV 2.1.2. Es wurde nichts verändert. Bitte im Discord melden.")
)

type aioLoader struct {
	p      aioPort
	report byte // the frames' first byte, 0: aioMagic's (skyloader.go)
	chunk  int  // bytes a read, 0: 15
}

func (l *aioLoader) frame(kind uint16, body []byte) []byte {
	p := aioFrame(kind, body)
	if l.report != 0 {
		p[0] = l.report
	}
	return p
}

func aioFrame(kind uint16, body []byte) []byte {
	le := binary.LittleEndian
	p := make([]byte, 48+len(body))
	copy(p, aioMagic)
	le.PutUint32(p[16:], uint32(len(p)))
	le.PutUint32(p[20:], 1)
	p[28] = 1
	le.PutUint16(p[36:], kind)
	le.PutUint16(p[38:], 12)
	le.PutUint32(p[40:], uint32(len(body)))
	copy(p[48:], body)
	return p
}

func aioSetup(tag string, n int, at uint32) []byte {
	b := binary.LittleEndian.AppendUint32([]byte(tag), uint32(n))
	return binary.LittleEndian.AppendUint64(b, uint64(at))
}

func (l *aioLoader) raw(at uint32, n int) ([]byte, error) {
	out := make([]byte, 0, n)
	for len(out) < n {
		c := min(cmp.Or(l.chunk, 15), n-len(out))
		l.p.drain()
		if err := l.p.out([][]byte{l.frame(5, aioSetup("ufgt", c, at+uint32(len(out))))}); err != nil {
			return nil, err
		}
		p, err := l.p.next(1500 * time.Millisecond)
		if err != nil {
			return nil, err
		}
		if len(p) != 48+c || !bytes.Equal(p[1:8], aioMagic[1:]) || binary.LittleEndian.Uint16(p[36:]) != 2 || binary.LittleEndian.Uint32(p[40:]) != uint32(c) {
			return nil, errors.New("malformed reply")
		}
		out = append(out, p[48:]...)
	}
	return out, nil
}

// write: 15 bytes a frame, never 16 (that would be read as the head of a transfer).
func (l *aioLoader) write(at uint32, b []byte, prog func(int)) error {
	fr := [][]byte{l.frame(4, aioSetup("uftr", len(b), at))}
	for off := 0; off < len(b); {
		n := min(15, len(b)-off)
		fr = append(fr, l.frame(4, b[off:off+n]))
		if off += n; len(fr) >= 512 || off == len(b) {
			if err := l.p.out(fr); err != nil {
				return err
			}
			fr = fr[:0]
			if prog != nil {
				prog(off)
			}
		}
	}
	return nil
}

// aioOpen: the loader, once it is sure to be BETAFPV 2.1.2's. Nothing is written
// to the unit's memory before that.
func aioOpen(h aioHost, say sayFunc, wait time.Duration) (*aioLoader, error) {
	p, err := h.loader(say, wait)
	if err != nil {
		return nil, err
	}
	say("Prüfe den Bootloader", 0, 0)
	l := &aioLoader{p: p}
	bad := func(err, says error) (*aioLoader, error) {
		p1Log("aio loader: " + err.Error())
		p.Close()
		return nil, says
	}
	m, err := l.raw(aioMagicAt, 8)
	if err != nil {
		return bad(err, errAioLoader)
	}
	if !bytes.Equal(m, aioMagic) {
		return bad(fmt.Errorf("magic %x", m), errAioOther)
	}
	for _, f := range aioPrints {
		b, err := l.raw(f.at, 64)
		if err != nil {
			return bad(err, errAioLoader)
		}
		if !sha256Is(b, f.sha) {
			return bad(fmt.Errorf("code at %x", f.at), errAioOther)
		}
	}
	t, err := l.raw(aioTableAt, 168)
	if err != nil {
		return bad(err, errAioLoader)
	}
	for i, want := range []uint64{aioBase + 248296, 0, 0, 0, aioBase + 249128, aioBase + 249584, 0} {
		kind := uint64(0)
		if i >= 4 {
			kind = uint64(i)
		}
		le := binary.LittleEndian
		k, z, c := le.Uint64(t[24*i:]), le.Uint64(t[24*i+8:]), le.Uint64(t[24*i+16:])
		if k != kind || z != 0 || c != want && !(i == 6 && c == aioCommand) {
			return bad(fmt.Errorf("table %d", i), errAioOther)
		}
	}
	cb := binary.LittleEndian.AppendUint64(nil, aioCommand)
	if err := l.write(aioCallAt, cb, nil); err != nil {
		return bad(err, errAioLoader)
	}
	if b, err := l.raw(aioCallAt, 8); err != nil || !bytes.Equal(b, cb) {
		return bad(fmt.Errorf("callback %x %v", b, err), errAioLoader)
	}
	return l, nil
}

// do: commands of at most 15 characters.
func (l *aioLoader) do(cmds ...string) error {
	for _, c := range cmds {
		if len(c) > 15 {
			panic("command too long: " + c)
		}
		if err := l.p.out([][]byte{l.frame(6, []byte(c))}); err != nil {
			return err
		}
		time.Sleep(aioPause)
	}
	return nil
}

func (l *aioLoader) poke(b byte) error { return l.write(aioScratch, []byte{b, b, b, b}, nil) }

// word: what a command leaves in the scratch word.
func (l *aioLoader) word(be bool, mark byte, cmds ...string) (uint32, error) {
	if err := l.poke(mark); err != nil {
		return 0, err
	}
	if err := l.do(cmds...); err != nil {
		return 0, err
	}
	b, err := l.raw(aioScratch, 4)
	if err != nil {
		return 0, err
	}
	if be {
		return binary.BigEndian.Uint32(b), nil
	}
	return binary.LittleEndian.Uint32(b), nil
}

func (l *aioLoader) status() (uint32, error) {
	return l.word(false, 0xee, fmt.Sprintf("mw %x $?", aioScratch))
}
func (l *aioLoader) value(v string) (uint32, error) {
	return l.word(false, 0xee, fmt.Sprintf("mw %x $%s", aioScratch, v))
}
func (l *aioLoader) crcAt(v string, n int) (uint32, error) {
	return l.word(true, 0, fmt.Sprintf("set s %x", n), fmt.Sprintf("set c %x", aioScratch), "crc32 $"+v+" $s $c")
}
func (l *aioLoader) crcOf(at uint32, n int) (uint32, error) {
	if err := l.do(fmt.Sprintf("set e %x", at)); err != nil {
		return 0, err
	}
	return l.crcAt("e", n)
}

// ok: a command, and that U-Boot says it worked.
func (l *aioLoader) ok(cmd string) error {
	if err := l.do(cmd); err != nil {
		return err
	}
	if rc, err := l.status(); err != nil || rc != 0 {
		return fmt.Errorf("%q: %x %v", cmd, rc, err)
	}
	return nil
}

func (l *aioLoader) load(at uint32, b []byte, prog func(int)) error {
	if err := l.write(at, b, prog); err != nil {
		return err
	}
	got, err := l.word(true, 0, fmt.Sprintf("set a %x", at), fmt.Sprintf("set n %x", len(b)), fmt.Sprintf("set s %x", aioScratch), "crc32 $a $n $s")
	if err == nil && got != crc32.ChecksumIEEE(b) {
		err = fmt.Errorf("%x: checksum %08x", at, got)
	}
	return err
}

// aioUnpack: the kernel as "bootm loados" must leave it (an LZ4 frame of independent blocks in a uImage).
func aioUnpack(k []byte) ([]byte, error) {
	bad := errors.New("the kernel cannot be unpacked")
	if len(k) < 135 || string(k[:4]) != "OTRA" || !bytes.Equal(k[64:68], []byte{0x27, 5, 0x19, 0x56}) {
		return nil, bad
	}
	n := int(binary.BigEndian.Uint32(k[76:]))
	if n > len(k)-128 {
		return nil, bad
	}
	q := k[128 : 128+n]
	if !bytes.Equal(q[:4], []byte{4, 0x22, 0x4d, 0x18}) || q[4]&0x20 == 0 || q[4]&0x09 != 0 {
		return nil, bad
	}
	o := 7
	if q[4]&8 != 0 {
		o += 8
	}
	var out []byte
	for {
		if o+4 > len(q) {
			return nil, bad
		}
		c := binary.LittleEndian.Uint32(q[o:])
		o += 4
		if c == 0 {
			break
		}
		m := int(c & 0x7fffffff)
		if m > len(q)-o || len(out) > 64<<20 {
			return nil, bad
		}
		if c>>31 != 0 {
			out = append(out, q[o:o+m]...)
		} else {
			var ok bool
			if out, ok = aioLz4(q[o:o+m], out); !ok {
				return nil, bad
			}
		}
		if o += m; q[4]&0x10 != 0 {
			o += 4
		}
	}
	if len(out) < 64 || string(out[56:60]) != "ARMd" {
		return nil, bad
	}
	return out, nil
}

// aioLz4: one block, appended to out; false if it is damaged.
func aioLz4(q, out []byte) ([]byte, bool) {
	start, o := len(out), 0
	long := func(n int) (int, bool) { // a length of 15 goes on in the bytes that follow
		if n < 15 {
			return n, true
		}
		for o < len(q) {
			x := int(q[o])
			o++
			if n += x; x != 255 {
				return n, true
			}
		}
		return 0, false
	}
	for o < len(q) {
		t := int(q[o])
		o++
		n, ok := long(t >> 4)
		if !ok || n > len(q)-o {
			return nil, false
		}
		out = append(out, q[o:o+n]...)
		if o += n; o == len(q) {
			return out, true
		}
		if o+2 > len(q) {
			return nil, false
		}
		back := int(q[o]) | int(q[o+1])<<8
		o += 2
		n, ok = long(t & 15)
		if n += 4; !ok || back == 0 || back > len(out)-start || len(out)-start+n > 4<<20 {
			return nil, false
		}
		for ; n > 0; n-- {
			out = append(out, out[len(out)-back])
		}
	}
	return nil, false // a block ends with literals
}

// ------------------------------------------------------ a start from memory --

func (l *aioLoader) words(v, text string) error {
	first := true
	for _, w := range strings.Fields(text) {
		for i := 0; i < len(w); {
			n := 5
			if i == 0 {
				n = 6
			}
			piece := w[i:min(len(w), i+n)]
			c := "set " + v + " ${" + v + "}" + piece
			if first {
				c = "set " + v + " " + piece
			} else if i == 0 {
				c = "set " + v + " $" + v + " " + piece
			}
			if err := l.do(c); err != nil {
				return err
			}
			first = false
			i += len(piece)
		}
	}
	return nil
}

// start: kernel and device tree into memory, "bootm" a stage at a time, each one
// checked; a crash or hang comes back to this loader. No command of it touches the flash.
func (l *aioLoader) start(kernel, dtb []byte, bank int, say sayFunc) error {
	img, err := aioUnpack(kernel)
	if err != nil {
		return err
	}
	what := "Lade PandoraOS für den Testlauf in den Arbeitsspeicher"
	total := int64(len(kernel) + len(dtb))
	if err := l.load(aioKernel, kernel, func(n int) { say(what, int64(n), total) }); err != nil {
		return err
	}
	if err := l.load(aioDtb, dtb, func(n int) { say(what, int64(len(kernel)+n), total) }); err != nil {
		return err
	}
	say("Starte PandoraOS zum Test aus dem Arbeitsspeicher", 0, 0)
	if err := l.words("x", fmt.Sprintf("console=ttyS0,1152000 earlycon loglevel=4 mem=128M clk_ignore_unused root=/dev/mtdblock%d rootfstype=squashfs rootwait ro", 16+bank)); err != nil {
		return err
	}
	if err := l.do("set bootargs $x", "set H ffffffff", "set H $H$H", "set fdt_high $H",
		"set A setenv", "set i initrd_hi", "set c $A $i", "set c ${c}gh $H", "run c",
		"set B bootm_", "set C boot_", "set D mode", "set E nosec", "set c $A $B$C", "set c $c$D $E", "run c",
		"set a 24400000", "set r -", "set f 22080000",
		"set k bootm", "set k $k start", "set k $k $a $r", "set k $k $f", "set i ramdisk", "set j bootm $i", "set j $j $a"); err != nil {
		return err
	}
	for _, c := range []string{"run k", "bootm loados $a"} {
		if err := l.ok(c); err != nil {
			return err
		}
	}
	if err := l.do(fmt.Sprintf("set d %x", aioImage)); err != nil {
		return err
	}
	if c, err := l.crcAt("d", len(img)); err != nil || c != crc32.ChecksumIEEE(img) {
		return fmt.Errorf("kernel unpacked wrong: %08x %v", c, err)
	}
	for _, c := range []string{"run j", "bootm fdt $a", "bootm prep $a"} {
		if err := l.ok(c); err != nil {
			return err
		}
	}
	if b, err := l.raw(aioDtb, 4); err != nil || !bytes.Equal(b, []byte{0xd0, 0x0d, 0xfe, 0xed}) {
		return fmt.Errorf("no device tree: %x %v", b, err)
	}
	return l.do("mw a106138 202", "bootm go $a")
}

// aioTry: the package on the free bank, started once from memory. Success: PandoraOS on USB.
func aioTry(h aioHost, p *aioPack, say sayFunc) error {
	l, err := aioOpen(h, say, time.Minute)
	if err != nil {
		return err
	}
	k := p.kernel
	d := p.dtb[:min(len(p.dtb), int(binary.BigEndian.Uint32(p.dtb[4:])))]
	err = l.start(k, d, p.bank, say)
	l.p.Close()
	if err != nil {
		p1Log("aio start: " + err.Error())
		return errors.New("Der Testlauf ließ sich nicht starten." + aioStill + aioUnplug)
	}
	say("Warte, bis PandoraOS gestartet ist", 0, 0)
	gone := false
	for t0 := time.Now(); time.Since(t0) < aioUp; time.Sleep(500 * time.Millisecond) {
		devs, err := p1USB()
		if err != nil {
			continue
		}
		s := p1Detect(devs, aioBoardRe)
		settled := gone || time.Since(t0) > 10*time.Second // the loader stays listed for a moment
		switch {
		case s.State == "fpvos" && s.Sure:
			return nil
		case s.State == "none":
			gone = true
		case s.State == "loader" && settled:
			say("PandoraOS ist abgestürzt. Hole die Meldungen vom Gerät", 0, 0)
			name := l.crash(h, k, say)
			if name != "" {
				name = " Die Meldungen liegen hier: " + name
			}
			return errors.New("PandoraOS ist beim Testlauf abgestürzt und wird nicht aktiviert." + aioUnplug + " Bitte im Discord melden." + name)
		case s.State == "stock" && settled:
			return errors.New("PandoraOS ist beim Testlauf nicht gestartet, das Gerät ist zurück auf der BETAFPV-Firmware. PandoraOS wird nicht aktiviert. Bitte im Discord melden.")
		}
	}
	return errors.New("PandoraOS hat sich beim Testlauf nicht am USB gemeldet und wird nicht aktiviert." + aioUnplug + " Bitte im Discord melden.")
}

// crash: the dead kernel's messages, still in memory, into a file next to the backup.
func (*aioLoader) crash(h aioHost, kernel []byte, say sayFunc) string {
	img, err := aioUnpack(kernel)
	at, ok := aioLogs[len(img)]
	if err != nil || !ok {
		return ""
	}
	l, err := aioOpen(h, say, 10*time.Second)
	if err != nil {
		return ""
	}
	defer l.p.Close()
	var raw []byte
	for len(raw) < aioLogLen {
		b, err := l.raw(aioImage+at+uint32(len(raw)), min(3840, aioLogLen-len(raw)))
		if err != nil {
			break
		}
		raw = append(raw, b...)
		say("Hole die Meldungen vom Gerät", int64(len(raw)), aioLogLen)
	}
	var out, cur []byte
	for _, c := range append(raw, 0) {
		if c >= 32 && c < 127 || c == 9 {
			cur = append(cur, c)
			continue
		}
		if len(cur) >= 4 {
			out = append(append(out, cur...), '\n')
		}
		cur = cur[:0]
	}
	name := filepath.Join(aioBackupDir(), "P1-AIO-Absturz-"+strconv.FormatInt(time.Now().Unix(), 10)+".txt")
	if len(out) == 0 || os.WriteFile(name, out, 0o644) != nil {
		return ""
	}
	return name
}

// ------------------------------------------------------------ back to stock --

func aioOnes(n int) uint32 { return crc32.ChecksumIEEE(bytes.Repeat([]byte{0xff}, n)) }

// area: the 64 KiB around one of the two records, as far as it matters: nil if
// erased, else its 20 KiB (record 0 first in them, record 1 last). alone: nothing else in the 64 KiB.
func (l *aioLoader) area(n int) (b []byte, alone bool, err error) {
	off, ram, at := uint32(aioHead), uint32(aioHeadRAM), uint32(0)
	if n == 1 {
		off, ram, at = aioFlash-0x10000, aioTailRAM, 0xb000
	}
	if err = l.do(fmt.Sprintf("set d %x", ram), "mw.l $d 0 4000", fmt.Sprintf("set o %x", off), "set l 10000", "set k sf read", "set k $k $d $o", "set k $k $l"); err != nil {
		return
	}
	if err = l.ok("run k"); err != nil {
		return
	}
	c, err := l.crcOf(ram, 0x10000)
	if err != nil || c == aioOnes(0x10000) {
		return nil, true, err
	}
	// The record's 0x5000 bytes, read in full only where something can be in them;
	// their checksum on the unit then says whether that was all.
	b = bytes.Repeat([]byte{0xff}, 0x5000)
	p := aioPlace[n]
	clear(b[p.ent+13*128 : p.ent+0x4000]) // the entries not in use
	free, sectors := 0x4400, [][2]int{{0, 1024}}
	if n == 1 {
		free, sectors = 0, [][2]int{{0x4e00, 512}}
	}
	for _, r := range append(sectors, [2]int{p.ent, 13 * 128}, [2]int{free, 76}) {
		var x []byte
		if x, err = l.raw(ram+at+uint32(r[0]), r[1]); err != nil {
			return
		}
		copy(b[r[0]:], x)
	}
	if c, err = l.crcOf(ram+at, 0x5000); err != nil {
		return
	}
	if c != crc32.ChecksumIEEE(b) {
		return nil, false, errAioRecord
	}
	rest, m := ram+0x5000, 0xb000
	if n == 1 {
		rest = ram
	}
	c, err = l.crcOf(rest, m)
	return b, c == aioOnes(m), err
}

var errAioRecord = errors.New("Der Startdatensatz auf dem Gerät ist weder der von BETAFPV noch der von PandoraOS. Es wurde nichts gelöscht. Bitte im Discord melden.")

// ours: the record that selects PandoraOS, -1 if there is none and BETAFPV starts
// already. Anything that is not exactly BETAFPV's record and the one made from it is an error.
func aioOurs(r [2][]byte, alone [2]bool) (int, error) {
	if r[0] == nil && r[1] == nil {
		return 0, errAioRecord
	}
	for n := 0; n < 2; n++ {
		if r[1-n] == nil {
			if _, ok := aioValid(r[n], n); ok {
				return -1, nil
			}
			return 0, errAioRecord
		}
	}
	for n := 0; n < 2; n++ { // n: ours
		made, err := aioRecordFor(r[1-n], 1-n)
		if err != nil || !alone[n] {
			continue
		}
		free := map[int]int{0: 0x4400, 1: 0}[n]
		have := bytes.Clone(r[n])
		copy(have[free:free+76], bytes.Repeat([]byte{0xff}, 76))
		if bytes.Equal(made, have) {
			return n, nil
		}
	}
	return 0, errAioRecord
}

func (l *aioLoader) records() (r [2][]byte, alone [2]bool, err error) {
	for n := 0; n < 2 && err == nil; n++ {
		r[n], alone[n], err = l.area(n)
	}
	return
}

// backToStock: false if there was nothing to do.
func (l *aioLoader) backToStock(say sayFunc) (bool, error) {
	say("Lese den Startdatensatz", 0, 0)
	fail := func(err error) error {
		if errors.Is(err, errAioRecord) {
			return err
		}
		p1Log("aio rescue: " + err.Error())
		return errors.New("Der Speicher des Geräts ließ sich nicht lesen. Es wurde nichts gelöscht. Strom und USB abziehen, wieder anstecken und nochmal versuchen.")
	}
	if err := l.ok("sf probe"); err != nil {
		return false, fail(err)
	}
	r, alone, err := l.records()
	if err != nil {
		return false, fail(err)
	}
	n, err := aioOurs(r, alone)
	if err != nil || n < 0 {
		return false, err
	}
	off := uint32(aioHead)
	if n == 1 {
		off = aioFlash - 0x10000
	}
	if err := l.do(fmt.Sprintf("set o %x", off), "set l 10000"); err != nil {
		return false, fail(err)
	}
	// $o would still hold the area read last if its "set" got lost, and that may be BETAFPV's record
	o, err := l.value("o")
	if err != nil {
		return false, fail(err)
	}
	if n, err := l.value("l"); err != nil || o != off || n != 0x10000 {
		return false, fail(fmt.Errorf("the erase's address: %x %x %v", o, n, err))
	}
	say("Lösche den Startdatensatz von PandoraOS, Strom nicht abziehen", 0, 0)
	again := errors.New("Das Löschen ließ sich nicht bestätigen. Den Strom anlassen und nochmal auf „Zurück auf BETAFPV-Firmware“ klicken.")
	if err := l.do("sf erase $o $l"); err != nil {
		p1Log("aio rescue: " + err.Error())
		return true, again
	}
	time.Sleep(aioErase)
	if rc, err := l.status(); err != nil || rc != 0 {
		p1Log(fmt.Sprintf("aio rescue: erase %x %v", rc, err))
		return true, again
	}
	say("Prüfe, ob BETAFPV wieder startet", 0, 0)
	now, aloneNow, err := l.records()
	if err != nil {
		p1Log("aio rescue: " + err.Error())
		return true, again
	}
	if m, err := aioOurs(now, aloneNow); err != nil || m != -1 || now[n] != nil || !bytes.Equal(now[1-n], r[1-n]) {
		return true, errors.New("Der Startdatensatz von BETAFPV sieht nach dem Löschen anders aus als vorher. Den Strom anlassen und im Discord melden, bevor du weitermachst.")
	}
	return true, nil
}
