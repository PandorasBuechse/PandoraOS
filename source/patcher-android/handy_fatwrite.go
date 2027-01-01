// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// Small files onto a card (settings, tracks), and a card made new with exFAT, without
// Android's help. The order is always the same, so a pulled cable costs at most a few
// clusters, never a file that was there: first the new content into free clusters, then
// those marked as used, then the folder's entry, then the old content's clusters free.

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"errors"
	"math/bits"
	"path"
	"strings"
	"time"
	"unicode/utf16"
)

var errFullFolder = errors.New("Der Ordner auf der Karte ist voll.")

type syncer interface{ Sync() error }

func flush(d Device) error {
	if s, ok := d.(syncer); ok {
		return s.Sync()
	}
	return nil
}

// fatWriter changes one volume. Not usable after an error.
type fatWriter struct {
	*fatVol
	d       Device
	used    []byte   // exFAT: the bitmap
	usedAt  []fatRun // and where it lies
	entry   []uint32 // FAT32: the whole FAT
	touched [2]int64 // what of the two above is to be written: from, to (bytes)
}

func newFatWriter(v *fatVol, d Device) (*fatWriter, error) {
	w := &fatWriter{fatVol: v, d: d, touched: [2]int64{1 << 62, 0}}
	if v.ex {
		root, _, err := v.folder(fatFile{dir: true, first: v.root, size: -1})
		if err != nil {
			return nil, err
		}
		for i := 0; i+32 <= len(root) && root[i] != 0; i += 32 {
			if e := root[i:]; e[0] == 0x81 && e[1]&1 == 0 {
				f := fatFile{first: binary.LittleEndian.Uint32(e[20:]), size: int64(binary.LittleEndian.Uint64(e[24:]))}
				if f.size < int64(v.clusters+7)/8 || f.size > 1<<29 {
					return nil, errFat
				}
				if w.used, w.usedAt, err = v.folder(f); err != nil {
					return nil, err
				}
			}
		}
		if w.used == nil {
			return nil, errFat
		}
		return w, nil
	}
	if v.oneFat || v.fatLen < int64(v.clusters+2)*4 {
		return nil, errFat
	}
	b, err := readN(v.r, v.fat, int(v.clusters+2)*4)
	if err != nil {
		return nil, err
	}
	w.entry = make([]uint32, v.clusters+2)
	for i := range w.entry {
		w.entry[i] = binary.LittleEndian.Uint32(b[4*i:])
	}
	return w, nil
}

func (w *fatWriter) free(c uint32) bool {
	if w.ex {
		return w.used[(c-2)/8]>>((c-2)%8)&1 == 0
	}
	return w.entry[c]&0x0FFFFFFF == 0
}

func (w *fatWriter) touch(a, z int64) {
	w.touched[0], w.touched[1] = min(w.touched[0], a), max(w.touched[1], z)
}

// set: cluster c is used and next follows it (0: it is free). exFAT files are in one piece here.
func (w *fatWriter) set(c, next uint32) {
	if w.ex {
		i, bit := (c-2)/8, byte(1)<<((c-2)%8)
		if w.used[i] &^= bit; next != 0 {
			w.used[i] |= bit
		}
		w.touch(int64(i), int64(i)+1)
		return
	}
	w.entry[c] = w.entry[c]&0xF0000000 | next
	w.touch(int64(c)*4, int64(c)*4+4)
}

const lastCluster = 0x0FFFFFFF

// take: n free clusters in one piece, marked as used in memory only.
func (w *fatWriter) take(n uint32) (uint32, error) {
	run := uint32(0)
	for c := uint32(2); c-2 < w.clusters; c++ {
		if !w.free(c) {
			run = 0
			continue
		}
		if run++; run == n {
			first := c - n + 1
			for k := first; k < c; k++ {
				w.set(k, k+1)
			}
			w.set(c, lastCluster)
			return first, nil
		}
	}
	return 0, errCardFull
}

// save writes what changed of the bitmap or the FATs, whole sectors.
func (w *fatWriter) save() error {
	a, z := w.touched[0]&^4095, (w.touched[1]+4095)&^4095
	if w.touched[1] == 0 {
		return nil
	}
	w.touched = [2]int64{1 << 62, 0}
	if w.ex {
		return writeRuns(w.d, w.usedAt, w.used, a, min(z, int64(len(w.used))))
	}
	z = min(z, int64(len(w.entry))*4)
	b := make([]byte, z-a)
	for i := range b[:len(b)/4] {
		binary.LittleEndian.PutUint32(b[4*i:], w.entry[a/4+int64(i)])
	}
	for k := range w.fats {
		if _, err := w.d.WriteAt(b, w.fat+k*w.fatLen+a); err != nil {
			return err
		}
	}
	w.page = nil
	// "unknown" is allowed for the count of free clusters, a wrong one is not
	if s, err := readN(w.d, w.off+w.info, sector); err == nil && w.info > 0 && bytes.Equal(s[:4], []byte("RRaA")) && bytes.Equal(s[484:488], []byte("rrAa")) {
		copy(s[488:], "\xff\xff\xff\xff\xff\xff\xff\xff")
		if _, err := w.d.WriteAt(s, w.off+w.info); err != nil {
			return err
		}
	}
	return nil
}

// writeRuns: b[a:z] of something lying in runs.
func writeRuns(d Device, rs []fatRun, b []byte, a, z int64) error {
	at := int64(0)
	for _, r := range rs {
		if x, y := max(a, at), min(z, at+r.n); x < y {
			if _, err := d.WriteAt(b[x:y], r.off+x-at); err != nil {
				return err
			}
		}
		at += r.n
	}
	return nil
}

func (w *fatWriter) place(c uint32) int64 { return w.heap + int64(c-2)*w.cluster }

// put writes one file, folders on the way included. An older one of that name is replaced.
func (w *fatWriter) put(name string, data []byte) error {
	d := fatFile{dir: true, first: w.root, size: -1}
	parts := strings.Split(path.Clean(name), "/")
	for _, p := range parts {
		if p == "" || strings.Trim(p, ". ") == "" || len(p) > 200 || safeName(p) != p || strings.IndexFunc(p, func(r rune) bool { return r > 126 }) >= 0 {
			return errors.New("bad file name")
		}
	}
	for _, p := range parts[:len(parts)-1] {
		f, err := w.find(d, p)
		if err != nil {
			return err
		}
		if f == nil {
			if f, err = w.write(d, nil, p, nil, true); err != nil {
				return err
			}
		}
		if !f.dir {
			return errFat
		}
		d = *f
	}
	n := parts[len(parts)-1]
	old, err := w.find(d, n)
	if err != nil {
		return err
	}
	if old != nil && old.dir {
		return errFat
	}
	_, err = w.write(d, old, n, data, false)
	return err
}

func (w *fatWriter) find(d fatFile, name string) (*fatFile, error) {
	l, err := w.list(d)
	for i := range l {
		if strings.EqualFold(l[i].name, name) {
			return &l[i], nil
		}
	}
	return nil, err
}

func (w *fatWriter) write(d fatFile, old *fatFile, name string, data []byte, dir bool) (*fatFile, error) {
	var gone []fatRun
	if old != nil {
		var err error
		if gone, err = w.runs(*old); err != nil {
			return nil, err
		}
	}
	f := fatFile{name: name, dir: dir, size: int64(len(data)), solid: w.ex}
	if dir {
		f.size = w.cluster
		data = make([]byte, w.cluster)
	}
	now := time.Now()
	if len(data) > 0 {
		var err error
		if f.first, err = w.take(uint32((int64(len(data)) + w.cluster - 1) / w.cluster)); err != nil {
			return nil, err
		}
		if dir && !w.ex {
			dots := fatEntry(f.first, 0, true, now)
			copy(dots, ".          ")
			copy(data, dots)
			up := d.first
			if up == w.root {
				up = 0
			}
			dots = fatEntry(up, 0, true, now)
			copy(dots, "..         ")
			copy(data[32:], dots)
		}
		pad := append(append([]byte(nil), data...), make([]byte, -len(data)&(sector-1))...)
		if _, err := w.d.WriteAt(pad, w.place(f.first)); err != nil {
			return nil, err
		}
	}
	if err := w.enter(d, old, f, now, func() error {
		if err := w.save(); err != nil {
			return err
		}
		return flush(w.d)
	}); err != nil {
		return nil, err
	}
	if err := flush(w.d); err != nil {
		return nil, err
	}
	for _, r := range gone {
		for c := uint32((r.off-w.heap)/w.cluster) + 2; w.place(c) < r.off+r.n; c++ {
			w.set(c, 0)
		}
	}
	if dir && !w.ex {
		f.size = -1
	}
	return &f, w.save()
}

// enter puts the file's entry into the folder; before is called when all else is prepared.
func (w *fatWriter) enter(d fatFile, old *fatFile, f fatFile, now time.Time, before func() error) error {
	b, rs, err := w.folder(d)
	if err != nil {
		return err
	}
	if old != nil { // the same entries again, only what they point to changes
		e := b[old.at : old.at+32*old.n]
		le := binary.LittleEndian
		if w.ex {
			stamp := exStamp(now)
			copy(e[12:], stamp[4:8]) // changed; created stays
			copy(e[16:], stamp[8:12])
			e[21], e[23], e[24] = stamp[13], stamp[15], stamp[16]
			exPoint(e, f)
			le.PutUint16(e[2:], exSum(e))
		} else {
			s := e[32*(old.n-1):]
			n := fatEntry(f.first, uint32(f.size), false, now)
			copy(s[20:22], n[20:22])
			copy(s[22:32], n[22:32])
		}
		if err := before(); err != nil {
			return err
		}
		return writeRuns(w.d, rs, b, int64(old.at), int64(old.at+32*old.n))
	}
	var e []byte
	if w.ex {
		e = exEntry(f, now)
	} else {
		e = w.fatNames(f, b, now)
	}
	// a gap that is long enough: deleted entries, or the end
	at, run := -1, 0
	end := false
	for i := 0; i+32 <= len(b) && at < 0; i += 32 {
		end = end || b[i] == 0
		if end || w.ex && b[i]&0x80 == 0 || !w.ex && b[i] == 0xE5 {
			run += 32
		} else {
			run = 0
		}
		if run == len(e) {
			at = i + 32 - run
		}
	}
	if at < 0 {
		// one more cluster: only where the folder is a chain whose length nobody else notes
		if w.ex && d.first != w.root {
			return errFullFolder
		}
		c, err := w.take(1)
		if err != nil {
			return err
		}
		if _, err := w.d.WriteAt(make([]byte, w.cluster), w.place(c)); err != nil {
			return err
		}
		last := uint32((rs[len(rs)-1].off+rs[len(rs)-1].n-w.heap)/w.cluster) + 1
		if w.ex {
			for _, p := range [][2]uint32{{c, 0xFFFFFFFF}, {last, c}} {
				if _, err := w.d.WriteAt(binary.LittleEndian.AppendUint32(nil, p[1]), w.fat+int64(p[0])*4); err != nil {
					return err
				}
			}
			w.page = nil
		} else {
			w.set(last, c)
		}
		rs = append(rs, fatRun{w.place(c), w.cluster})
		at = len(b)
		for at >= 32 && (b[at-32] == 0 || !w.ex && b[at-32] == 0xE5 || w.ex && b[at-32]&0x80 == 0) {
			at -= 32
		}
		b = append(b, make([]byte, w.cluster)...)
	}
	copy(b[at:], e)
	if err := before(); err != nil {
		return err
	}
	return writeRuns(w.d, rs, b, int64(at), int64(at+len(e)))
}

// ---- FAT32's entries

func fatEntry(first, size uint32, dir bool, now time.Time) []byte {
	e := make([]byte, 32)
	le := binary.LittleEndian
	t := dosTime(now)
	e[11] = 0x20
	if dir {
		e[11] = 0x10
	}
	le.PutUint32(e[14:], t)
	le.PutUint16(e[18:], uint16(t>>16))
	le.PutUint16(e[20:], uint16(first>>16))
	le.PutUint32(e[22:], t)
	le.PutUint16(e[26:], uint16(first))
	le.PutUint32(e[28:], size)
	return e
}

// fatNames: the long name and a short one that the folder does not have yet.
func (w *fatWriter) fatNames(f fatFile, folder []byte, now time.Time) []byte {
	clean := func(s string, n int) string {
		s = strings.Map(func(r rune) rune {
			if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
				return r
			}
			return -1
		}, strings.ToUpper(s))
		return s[:min(n, len(s))]
	}
	ext := path.Ext(f.name)
	base := clean(strings.TrimSuffix(f.name, ext), 8)
	ext = clean(ext, 3)
	var short []byte
	for i := 1; ; i++ {
		t := "~" + itoa(i)
		short = []byte("           ")
		copy(short, base[:min(len(base), 8-len(t))]+t)
		copy(short[8:], ext)
		taken := false
		for k := 0; k+32 <= len(folder); k += 32 {
			taken = taken || folder[k+11] != 0x0F && bytes.Equal(folder[k:k+11], short)
		}
		if !taken {
			break
		}
	}
	sum := byte(0)
	for _, c := range short {
		sum = bits.RotateLeft8(sum, -1) + c
	}
	u := utf16.Encode([]rune(f.name))
	n := (len(u) + 12) / 13
	if len(u)%13 != 0 {
		u = append(u, 0)
	}
	for len(u) < 13*n {
		u = append(u, 0xFFFF)
	}
	var out []byte
	for i := n; i > 0; i-- {
		e := make([]byte, 32)
		e[0], e[11], e[13] = byte(i), 0x0F, sum
		if i == n {
			e[0] |= 0x40
		}
		p := u[13*(i-1):]
		for _, r := range [][2]int{{1, 11}, {14, 26}, {28, 32}} {
			for c := r[0]; c < r[1]; c += 2 {
				binary.LittleEndian.PutUint16(e[c:], p[0])
				p = p[1:]
			}
		}
		out = append(out, e...)
	}
	size := uint32(f.size)
	if f.dir {
		size = 0
	}
	e := fatEntry(f.first, size, f.dir, now)
	copy(e, short)
	return append(out, e...)
}

func dosTime(t time.Time) uint32 {
	y := min(max(t.Year(), 1980), 2107) - 1980
	return uint32(y)<<25 | uint32(t.Month())<<21 | uint32(t.Day())<<16 | uint32(t.Hour())<<11 | uint32(t.Minute())<<5 | uint32(t.Second()/2)
}

// ---- exFAT's entries

func exStamp(now time.Time) []byte {
	b := make([]byte, 17)
	t := dosTime(now)
	for i := range 3 {
		binary.LittleEndian.PutUint32(b[4*i:], t)
	}
	_, off := now.Zone()
	z := byte(off/900)&0x7F | 0x80
	b[12], b[13] = byte(now.Second()%2*100), byte(now.Second()%2*100)
	b[14], b[15], b[16] = z, z, z
	return b
}

func exEntry(f fatFile, now time.Time) []byte {
	u := utf16.Encode([]rune(f.name))
	n := 1 + (len(u)+14)/15
	e := make([]byte, 32*(n+1))
	le := binary.LittleEndian
	e[0], e[1], e[4] = 0x85, byte(n), 0x20
	if f.dir {
		e[4] = 0x10
	}
	copy(e[8:], exStamp(now))
	e[32], e[35] = 0xC0, byte(len(u))
	hash := uint16(0)
	for _, c := range u {
		if c >= 'a' && c <= 'z' {
			c -= 32
		}
		for _, x := range []byte{byte(c), byte(c >> 8)} {
			hash = bits.RotateLeft16(hash, -1) + uint16(x)
		}
	}
	le.PutUint16(e[36:], hash)
	for i, c := range u {
		k := 64 + i/15*32
		e[k] = 0xC1
		le.PutUint16(e[k+2+i%15*2:], c)
	}
	exPoint(e, f)
	le.PutUint16(e[2:], exSum(e))
	return e
}

// exPoint: where the content is and how long.
func exPoint(e []byte, f fatFile) {
	le := binary.LittleEndian
	e[33] = 1
	if f.first != 0 {
		e[33] = 3 // in one piece
	}
	le.PutUint64(e[40:], uint64(f.size))
	le.PutUint32(e[52:], f.first)
	le.PutUint64(e[56:], uint64(f.size))
}

func exSum(e []byte) (s uint16) {
	for i, c := range e {
		if i != 2 && i != 3 {
			s = bits.RotateLeft16(s, -1) + uint16(c)
		}
	}
	return s
}

// ---- a new file system

// The up-case table every exFAT carries, as in Microsoft's specification (section 7.2.5.1).
//
//go:embed handy_upcase.bin
var exUpcase []byte

func exTableSum(b []byte, skip func(i int) bool) (s uint32) {
	for i, c := range b {
		if skip == nil || !skip(i) {
			s = bits.RotateLeft32(s, -1) + uint32(c)
		}
	}
	return s
}

// formatExfat makes the piece of the card an empty exFAT, as Windows does it: clusters of
// 32 KB up to 32 GB, 128 KB above. The boot sector is written last: until then it is none.
func formatExfat(d Device, off, size int64, label string, step func(done, total int64)) error {
	le := binary.LittleEndian
	spc := int64(64)
	if size > 32<<30 {
		spc = 256
	}
	const align = 2048
	vol := size / sector
	fatAt := int64(align)
	fatLen := (((vol-fatAt)/spc+2)*4 + sector - 1) / sector
	heap := (fatAt + fatLen + align - 1) / align * align
	n := (vol - heap) / spc
	if n < 1024 || n > 0xFFFFFFF0 || size < 64<<20 {
		return errFat
	}
	cl := spc * sector
	need := func(b int64) uint32 { return uint32((b + cl - 1) / cl) }
	mapLen := (n + 7) / 8
	mapN, upN := need(mapLen), need(int64(len(exUpcase)))
	up := 2 + mapN
	root := up + upN
	total := heap*sector + int64(mapN+upN+1)*cl
	done := int64(0)
	write := func(b []byte, at int64) error {
		if _, err := d.WriteAt(b, off+at); err != nil {
			return err
		}
		done += int64(len(b))
		step(min(done, total), total)
		return nil
	}
	// everything before the first cluster empty, the boot sectors with it
	zero := make([]byte, 1<<20)
	for at := int64(0); at < heap*sector; at += int64(len(zero)) {
		if err := write(zero[:min(int64(len(zero)), heap*sector-at)], at); err != nil {
			return err
		}
	}
	if err := flush(d); err != nil {
		return err
	}
	fat := make([]byte, (int64(root+1)*4+sector-1)/sector*sector)
	le.PutUint32(fat, 0xFFFFFFF8)
	le.PutUint32(fat[4:], 0xFFFFFFFF)
	for c := uint32(2); c <= root; c++ {
		next := c + 1
		if c == up-1 || c == root-1 || c == root {
			next = 0xFFFFFFFF
		}
		le.PutUint32(fat[4*c:], next)
	}
	if err := write(fat, fatAt*sector); err != nil {
		return err
	}
	area := make([]byte, int64(mapN+upN+1)*cl)
	for c := uint32(0); c <= root-2; c++ {
		area[c/8] |= 1 << (c % 8)
	}
	copy(area[int64(mapN)*cl:], exUpcase)
	r := area[int64(mapN+upN)*cl:]
	u := utf16.Encode([]rune(label))
	r[0], r[1] = 0x83, byte(len(u))
	for i, c := range u {
		le.PutUint16(r[2+2*i:], c)
	}
	r[32] = 0x81
	le.PutUint32(r[32+20:], 2)
	le.PutUint64(r[32+24:], uint64(mapLen))
	r[64] = 0x82
	le.PutUint32(r[64+4:], exTableSum(exUpcase, nil))
	le.PutUint32(r[64+20:], up)
	le.PutUint64(r[64+24:], uint64(len(exUpcase)))
	for at := int64(0); at < int64(len(area)); at += 1 << 20 {
		if err := write(area[at:min(at+1<<20, int64(len(area)))], heap*sector+at); err != nil {
			return err
		}
	}
	boot := make([]byte, 12*sector)
	copy(boot, "\xEB\x76\x90EXFAT   ")
	le.PutUint64(boot[64:], uint64(off/sector))
	le.PutUint64(boot[72:], uint64(vol))
	le.PutUint32(boot[80:], uint32(fatAt))
	le.PutUint32(boot[84:], uint32(heap-fatAt))
	le.PutUint32(boot[88:], uint32(heap))
	le.PutUint32(boot[92:], uint32(n))
	le.PutUint32(boot[96:], root)
	le.PutUint32(boot[100:], uint32(time.Now().UnixNano()))
	le.PutUint16(boot[104:], 0x100)
	boot[108], boot[109], boot[110], boot[111] = 9, byte(bits.TrailingZeros64(uint64(spc))), 1, 0x80
	for i := 120; i < 510; i++ {
		boot[i] = 0xF4
	}
	for i := range 9 {
		boot[i*sector+510], boot[i*sector+511] = 0x55, 0xAA
	}
	sum := exTableSum(boot[:11*sector], func(i int) bool { return i == 106 || i == 107 || i == 112 })
	for i := 11 * sector; i < len(boot); i += 4 {
		le.PutUint32(boot[i:], sum)
	}
	if err := write(boot, 12*sector); err != nil {
		return err
	}
	if err := flush(d); err != nil {
		return err
	}
	if err := write(boot, 0); err != nil {
		return err
	}
	return flush(d)
}

// formatCard: the whole card one exFAT partition, as the PC does it for the Caddx firmware.
func formatCard(d Device, step func(done, total int64)) error {
	size := d.Size()
	const start = 1 << 20
	n := min((size-start)>>20<<20, 0xFFFFFFFF*sector>>20<<20)
	// away with every older table first, the copy at the card's end too
	zero := make([]byte, start)
	if _, err := d.WriteAt(zero, 0); err != nil {
		return err
	}
	if _, err := d.WriteAt(zero, size-start); err != nil {
		return err
	}
	if err := flush(d); err != nil {
		return err
	}
	if err := formatExfat(d, start, n, "DVR", step); err != nil {
		return err
	}
	mbr := make([]byte, sector)
	le := binary.LittleEndian
	le.PutUint32(mbr[440:], uint32(time.Now().UnixNano())|1)
	e := mbr[446:]
	copy(e, "\x00\x20\x21\x00\x07\xFE\xFF\xFF")
	le.PutUint32(e[8:], start/sector)
	le.PutUint32(e[12:], uint32(n/sector))
	mbr[510], mbr[511] = 0x55, 0xAA
	if _, err := d.WriteAt(mbr, 0); err != nil {
		return err
	}
	return flush(d)
}
