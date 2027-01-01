// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// Reading a card's files without Android's help: while the app holds the card reader,
// Android does not see the card. exFAT (what the VRX records on) and FAT32 (what
// small cards come with), only reading.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"unicode/utf16"
)

type fatVol struct {
	r        io.ReaderAt
	off      int64 // of the partition on the card
	ex       bool
	cluster  int64 // bytes
	heap     int64 // where cluster 2 is
	fat      int64
	clusters uint32
	root     uint32
	page     []byte // of the FAT
	pageAt   int64
	fats     int64 // FAT32: how many copies, how far apart, where the count of free clusters is
	fatLen   int64
	info     int64
	oneFat   bool // FAT32: only one copy counts, not the first perhaps
}

type fatFile struct {
	name  string
	dir   bool
	first uint32
	size  int64
	solid bool // exFAT: in one piece, the FAT says nothing about it
	at, n int  // its entries in the folder: where the first is, how many
}

var errFat = errors.New("Das Dateisystem der Karte ist beschädigt.")

func readN(r io.ReaderAt, off int64, n int) ([]byte, error) {
	b := make([]byte, n)
	m, err := r.ReadAt(b, off)
	if m == n {
		return b, nil
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}
	return nil, err
}

// openFat: the file system at off, nil if there is none of ours.
func openFat(r io.ReaderAt, off, size int64) (*fatVol, error) {
	b, err := readN(r, off, sector)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	if b[510] != 0x55 || b[511] != 0xAA {
		return nil, nil
	}
	v := &fatVol{r: r, off: off}
	if bytes.Equal(b[3:11], []byte("EXFAT   ")) {
		ss, cs := uint(b[108]), uint(b[109])
		if ss < 9 || ss > 12 || cs > 25-ss {
			return nil, errFat
		}
		v.ex = true
		v.cluster = 1 << (ss + cs)
		v.fat = off + int64(le.Uint32(b[80:]))<<ss
		v.heap = off + int64(le.Uint32(b[88:]))<<ss
		v.clusters = le.Uint32(b[92:])
		v.root = le.Uint32(b[96:])
	} else if bytes.Equal(b[82:87], []byte("FAT32")) {
		ss, spc := int64(le.Uint16(b[11:])), int64(b[13])
		res, nf, fl := int64(le.Uint16(b[14:])), int64(b[16]), int64(le.Uint32(b[36:]))
		if ss != 512 && ss != 1024 && ss != 2048 && ss != 4096 || spc == 0 || spc&(spc-1) != 0 || nf == 0 {
			return nil, errFat
		}
		v.cluster = ss * spc
		v.fat = off + res*ss
		v.heap = v.fat + nf*fl*ss
		data := int64(le.Uint32(b[32:])) - res - nf*fl
		if data <= 0 {
			return nil, errFat
		}
		v.clusters = uint32(data / spc)
		v.root = le.Uint32(b[44:])
		v.fats, v.fatLen, v.info, v.oneFat = nf, fl*ss, int64(le.Uint16(b[48:]))*ss, b[40]&0x80 != 0
	} else {
		return nil, nil
	}
	if v.clusters == 0 || v.heap+int64(v.clusters)*v.cluster > off+size+v.cluster || !v.good(v.root) {
		return nil, errFat
	}
	return v, nil
}

func (v *fatVol) good(c uint32) bool { return c >= 2 && c-2 < v.clusters }

func (v *fatVol) next(c uint32) (uint32, error) {
	at := v.fat + int64(c)*4
	pg := at &^ (32<<10 - 1)
	if v.page == nil || v.pageAt != pg {
		b := make([]byte, 32<<10)
		if n, err := v.r.ReadAt(b, pg); int64(n) < at-pg+4 {
			return 0, err
		}
		v.page, v.pageAt = b, pg
	}
	n := binary.LittleEndian.Uint32(v.page[at-pg:])
	if !v.ex {
		n &= 0x0FFFFFFF
	}
	return n, nil
}

type fatRun struct{ off, n int64 }

// runs: where the file lies, neighbours together. size < 0: a folder, to the chain's end.
func (v *fatVol) runs(f fatFile) ([]fatRun, error) {
	if f.size == 0 {
		return nil, nil
	}
	at := func(c uint32) int64 { return v.heap + int64(c-2)*v.cluster }
	if f.solid {
		if !v.good(f.first) || int64(f.first-2)*v.cluster+f.size > int64(v.clusters)*v.cluster {
			return nil, errFat
		}
		return []fatRun{{at(f.first), f.size}}, nil
	}
	var out []fatRun
	left := f.size
	for c, k := f.first, uint32(0); ; k++ {
		if f.size < 0 && !v.good(c) && k > 0 {
			return out, nil
		}
		if !v.good(c) || k > v.clusters {
			return nil, errFat
		}
		n := v.cluster
		if f.size > 0 {
			n = min(n, left)
			left -= n
		}
		if l := len(out); l > 0 && out[l-1].off+out[l-1].n == at(c) {
			out[l-1].n += n
		} else {
			out = append(out, fatRun{at(c), n})
		}
		if f.size > 0 && left == 0 {
			return out, nil
		}
		var err error
		if c, err = v.next(c); err != nil {
			return nil, err
		}
	}
}

// copyTo writes the file to w; add is told the bytes.
func (v *fatVol) copyTo(w io.Writer, f fatFile, add func(int64)) error {
	rs, err := v.runs(f)
	if err != nil {
		return errSource{err}
	}
	buf := make([]byte, 1<<20)
	for _, r := range rs {
		for r.n > 0 {
			n := min(r.n, int64(len(buf)))
			m, err := v.r.ReadAt(buf[:n], r.off)
			if int64(m) < n {
				if err == nil {
					err = io.ErrUnexpectedEOF
				}
				return errSource{err}
			}
			if _, err := w.Write(buf[:n]); err != nil {
				return err
			}
			add(n)
			r.off, r.n = r.off+n, r.n-n
		}
	}
	return nil
}

func (v *fatVol) list(d fatFile) ([]fatFile, error) {
	if d.size < 0 && d.solid {
		return nil, errFat
	}
	b, _, err := v.folder(d)
	if err != nil {
		return nil, err
	}
	return v.entries(b), nil
}

func (v *fatVol) entries(b []byte) []fatFile {
	if v.ex {
		return exEntries(b)
	}
	return fatEntries(b)
}

// folder: a folder's bytes and where they lie.
func (v *fatVol) folder(d fatFile) ([]byte, []fatRun, error) {
	rs, err := v.runs(d)
	if err != nil {
		return nil, nil, err
	}
	var b []byte
	for _, r := range rs {
		if int64(len(b))+r.n > 64<<20 {
			return nil, nil, errFat
		}
		p, err := readN(v.r, r.off, int(r.n))
		if err != nil {
			return nil, nil, err
		}
		b = append(b, p...)
	}
	return b, rs, nil
}

func exEntries(b []byte) (out []fatFile) {
	le := binary.LittleEndian
	for i := 0; i+32 <= len(b) && b[i] != 0; i += 32 {
		if b[i] != 0x85 {
			continue
		}
		n := int(b[i+1])
		if n < 2 || i+32*(n+1) > len(b) || b[i+32] != 0xC0 {
			continue
		}
		s := b[i+32:]
		f := fatFile{dir: le.Uint16(b[i+4:])&0x10 != 0, first: le.Uint32(s[20:]), size: int64(le.Uint64(s[24:])), solid: s[1]&2 != 0, at: i, n: n + 1}
		var u []uint16
		for k := 2; k <= n; k++ {
			if e := b[i+32*k:]; e[0] == 0xC1 {
				for c := 2; c < 32; c += 2 {
					u = append(u, le.Uint16(e[c:]))
				}
			}
		}
		if nl := int(s[3]); nl > 0 && nl <= len(u) && f.size >= 0 {
			f.name = string(utf16.Decode(u[:nl]))
			out = append(out, f)
		}
		i += 32 * n
	}
	return out
}

func fatEntries(b []byte) (out []fatFile) {
	le := binary.LittleEndian
	long := map[int][]uint16{}
	first := -1 // the first entry of the long name
	for i := 0; i+32 <= len(b) && b[i] != 0; i += 32 {
		e := b[i : i+32]
		if e[0] == 0xE5 {
			long, first = map[int][]uint16{}, -1
			continue
		}
		if e[11] == 0x0F {
			if e[0]&0x40 != 0 {
				long, first = map[int][]uint16{}, i
			}
			var u []uint16
			for _, r := range [][2]int{{1, 11}, {14, 26}, {28, 32}} {
				for c := r[0]; c < r[1]; c += 2 {
					u = append(u, le.Uint16(e[c:]))
				}
			}
			long[int(e[0]&0x3F)] = u
			continue
		}
		var u []uint16
		for k := 1; long[k] != nil; k++ {
			u = append(u, long[k]...)
		}
		at := i
		if first >= 0 && len(u) > 0 {
			at = first
		}
		long, first = map[int][]uint16{}, -1
		if e[11]&0x08 != 0 {
			continue // the label
		}
		if z := indexZero(u); z >= 0 {
			u = u[:z]
		}
		name := string(utf16.Decode(u))
		if name == "" {
			name = strings.TrimRight(string(e[:8]), " ")
			if x := strings.TrimRight(string(e[8:11]), " "); x != "" {
				name += "." + x
			}
		}
		if name == "." || name == ".." {
			continue
		}
		f := fatFile{name: name, dir: e[11]&0x10 != 0, first: uint32(le.Uint16(e[20:]))<<16 | uint32(le.Uint16(e[26:])), size: int64(le.Uint32(e[28:])), at: at, n: (i-at)/32 + 1}
		if f.dir {
			f.size = -1
		}
		out = append(out, f)
	}
	return out
}

func indexZero(u []uint16) int {
	for i, c := range u {
		if c == 0 {
			return i
		}
	}
	return -1
}

// walk calls each for every file; bad gets what could not be read.
func (v *fatVol) walk(bad func(p string, err error), each func(p string, f fatFile) error) error {
	var in func(d fatFile, p string, depth int) error
	in = func(d fatFile, p string, depth int) error {
		l, err := v.list(d)
		if err != nil || depth > 32 {
			bad(p, err)
			return nil
		}
		for _, f := range l {
			q := path.Join(p, safeName(f.name))
			switch {
			case f.dir && (strings.EqualFold(f.name, "System Volume Information") || strings.EqualFold(f.name, "$RECYCLE.BIN")):
			case f.dir:
				err = in(f, q, depth+1)
			default:
				err = each(q, f)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	return in(fatFile{dir: true, first: v.root, size: -1}, "", 0)
}

// safeName: a name from a card must stay one name in one folder.
func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, s)
	if strings.Trim(s, ". ") == "" {
		return "_"
	}
	return s
}

// cardVolumes: every partition with files of the user's; PandoraOS's own system is left out.
func cardVolumes(dev Device) ([]*fatVol, error) {
	size := dev.Size()
	head, err := readN(dev, 0, 34*sector)
	if err != nil {
		return nil, err
	}
	if v, err := openFat(dev, 0, size); v != nil {
		return []*fatVol{v}, err
	}
	type part struct{ off, n int64 }
	var ps []part
	le := binary.LittleEndian
	if head[510] != 0x55 || head[511] != 0xAA {
		return nil, nil
	}
	gpt := bytes.Equal(head[sector:sector+8], []byte("EFI PART"))
	for i := 0; i < 4 && !gpt; i++ {
		e := head[446+16*i:]
		if e[4] != 0 && e[4] != 0xEE {
			ps = append(ps, part{int64(le.Uint32(e[8:])) * sector, int64(le.Uint32(e[12:])) * sector})
		}
	}
	if gpt {
		n, sz, at := int(le.Uint32(head[sector+80:])), int(le.Uint32(head[sector+84:])), le.Uint64(head[sector+72:])
		if n > 128 || sz != 128 || at != 2 {
			return nil, errFat
		}
	next:
		for i := 0; i < n; i++ {
			e := head[2*sector+i*sz:]
			a, z := le.Uint64(e[32:]), le.Uint64(e[40:])
			if bytes.Equal(e[:16], make([]byte, 16)) || z < a || z >= uint64(size/sector) {
				continue
			}
			for _, s := range vrxProLayout {
				if a == s.first && z == s.last {
					continue next
				}
			}
			ps = append(ps, part{int64(a) * sector, int64(z-a+1) * sector})
		}
	}
	var out []*fatVol
	var bad error
	for _, p := range ps {
		if p.off <= 0 || p.n < 1<<20 || p.off+p.n > size {
			continue
		}
		v, err := openFat(dev, p.off, p.n)
		if err != nil {
			bad = fmt.Errorf("%w", err)
		}
		if v != nil {
			out = append(out, v)
		}
	}
	return out, bad
}
