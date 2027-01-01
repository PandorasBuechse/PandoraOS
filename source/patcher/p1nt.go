// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The P1 Air Unit for both of its cameras (manifest version 3). What the second camera, the NT99235, needs is in
// fpvOS's public package for the P1 AIO, next to BETAFPV's own tuning of that camera. Our release holds none of it:
// the patcher fetches that package from fpvOS's release as well and takes the eight files out of it.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ulikunitz/xz"
)

const p1NtBase = "p1-aio" // in p1Bases: name, address, size and checksum

const loadP1Nt = "Lade die Kameradateien von fpvOS"

// p1AirFile: a file our package may put into the P1 Air Unit's system.
type p1AirFile struct {
	mode uint32 // as in the archive; 0: the base has it, and its mode stays
	from string // where it is in fpvOS's package for the P1 AIO; "": it is ours
	sha  string // of that file
}

const p1NtDir, p1NtMods = "usr/lib/p1-nt99235", "lib/modules/6.18.36-fpvos-ar9311/updates/"

// The whole list, by path. Version 1 knows only the first five.
var p1AirMay = map[string]p1AirFile{
	"usrdata/fpv/air/kestrel-air":         {},
	"usrdata/fpv/air/kestrel-air.version": {},
	"usr/bin/kestrel-air-run":             {},
	"etc/init.d/S44ar9311-radio":          {},
	"etc/init.d/S47radio-check":           {},

	"etc/inittab":                        {},
	"usr/bin/ar9311-camera-load":         {},
	p1NtDir:                              {mode: 0o40755},
	p1NtDir + "/pandora_p1cam.ko":        {mode: 0o100644},
	"usr/lib/ar9311-camera-env":          {mode: 0o100644},
	"etc/default/ar9311-camera.nt99235":  {mode: 0o100644},
	"usr/libexec/pandora-limit":          {mode: 0o100755},
	p1CamsFile:                           {mode: 0o100644},
	p1NtDir + "/nt99235.ko":              {0o100644, p1NtMods + "nt99235.ko", "0ee295215dc073f162832bbc7e3ed00b8ad53ecba4d830d7cf7977afc33c0794"},
	p1NtDir + "/ar-csi2.ko":              {0o100644, p1NtMods + "ar-csi2.ko", "a3e4abeb5e825a7a0a5ba082c1012d10ffc8c053be29aa81da96554c211acc07"},
	p1NtDir + "/ar-vif.ko":               {0o100644, p1NtMods + "ar-vif.ko", "2833cf1ee0498f3ca26f4b8cf99d8aed32b8523e7c4bcf16d3be1aa59f6fccd8"},
	p1NtDir + "/ar-isp.ko":               {0o100644, p1NtMods + "ar-isp.ko", "fb2f4e0edd5d15f8827e42a9a2ba5584a19b2dc05cd122253e8d5173ca92926f"},
	p1NtDir + "/ar-cvisp.ko":             {0o100644, p1NtMods + "ar-cvisp.ko", "908873bdcdecdf0f1f57a8f3903a6855243ffd571a3659b12a2569c60f006d40"},
	p1NtDir + "/ar9311-aed":              {0o100755, "usr/bin/ar9311-aed", "22218118a817b9413137a279d672338117c744e1dde2010b3a4498e8fda9d4af"},
	p1NtDir + "/ar9311-awbd":             {0o100755, "usr/bin/ar9311-awbd", "6949cb46ad906839986547e3037e588a0932bb3999625206021b8de6eaf46328"},
	"lib/firmware/artosyn/" + p1NtTuning: {0o100644, "lib/firmware/artosyn/" + p1NtTuning, "9255105ef5a9c2224e95091f5a20941bb017b7673e531519d12a24a960358c7f"},
}

const p1NtTuning = "nt99235-tuning-preview-fpv.bin" // BETAFPV's: never in a package of ours

var p1AirV1 = []string{"usrdata/fpv/air/kestrel-air", "usrdata/fpv/air/kestrel-air.version", "usr/bin/kestrel-air-run", "etc/init.d/S44ar9311-radio", "etc/init.d/S47radio-check"}

// airOK: the files of a package for the P1 Air Unit, versions 1 and 3: only what is on the list, each once, as the
// list has it. The checksums of our own parts are checked here as well.
func (m *p1Manifest) airOK() error {
	if m.Kernel != nil || m.Dtb != nil || m.Bridge != nil || m.Splice.Section != "" || (m.More != nil) != (m.V == 3) {
		return errP1Damaged
	}
	if b := p1Bases[p1NtBase]; m.V == 3 && m.More.SHA != b.sha {
		return errors.New("Diese PandoraOS-Datei braucht einen neueren Patcher.")
	}
	if m.V == 3 && (len(m.Remove) != 0 || m.MTime == 0) {
		return errP1Damaged
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		path := strings.TrimPrefix(f.Path, "./")
		may, ok := p1AirMay[path]
		if !ok && m.V == 3 {
			return errors.New("Diese PandoraOS-Datei braucht einen neueren Patcher.")
		}
		if !ok || seen[path] || f.Mode != may.mode || f.From != may.from || f.Caddx != nil || m.V == 1 && !slices.Contains(p1AirV1, path) {
			return errP1Damaged
		}
		seen[path] = true
		switch b, there := m.parts[f.Part]; {
		case may.mode>>12 == 4: // a directory
			if f.Part != "" || f.Size != 0 || f.SHA != "" {
				return errP1Damaged
			}
		case may.from != "":
			if f.Part != "" || f.SHA != may.sha {
				return errP1Damaged
			}
		case !there || f.Part == "manifest.json" || int64(len(b)) != f.Size || sha256hex(b) != f.SHA:
			return errP1Damaged
		}
	}
	return nil
}

// takeMore: the files that come out of fpvOS's second package, by their path in our system.
func (m *p1Manifest) takeMore() (map[string][]byte, error) {
	b := p1Bases[p1NtBase]
	if sha256hex(m.more) != b.sha {
		return nil, errors.New("Die Datei von fpvOS mit den Kameradateien ist nicht die erwartete.")
	}
	parts, err := fwuParse(m.more, b.board)
	if err != nil {
		return nil, err
	}
	s, err := squashOpen(parts[2].bytes)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, f := range m.Files {
		if f.From == "" {
			continue
		}
		d, err := s.file(f.From)
		if err != nil {
			return nil, err
		}
		if int64(len(d)) != f.Size || sha256hex(d) != f.SHA {
			return nil, errP1Damaged
		}
		out[f.Path] = d
	}
	return out, nil
}

// squash: reads single files out of a squashfs 4.0 packed with xz, as fpvOS's packages have it.
type squash struct {
	b                   []byte
	block               int
	root                uint64
	inodes, dirs, frags uint64
}

var errSquash = errors.New("Das System in der Grunddatei ist nicht lesbar.")

func squashOpen(b []byte) (*squash, error) {
	le := binary.LittleEndian
	if len(b) < 96 || string(b[:4]) != "hsqs" || le.Uint16(b[20:]) != 4 || le.Uint16(b[28:]) != 4 {
		return nil, errSquash
	}
	s := &squash{b: b, block: int(le.Uint32(b[12:])), root: le.Uint64(b[32:]), inodes: le.Uint64(b[64:]), dirs: le.Uint64(b[72:]), frags: le.Uint64(b[80:])}
	if s.block < 4096 || s.block > 1<<20 {
		return nil, errSquash
	}
	return s, nil
}

func (s *squash) unpack(b []byte, raw bool, most int) []byte {
	if raw {
		return b
	}
	r, err := xz.NewReader(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	out, err := io.ReadAll(io.LimitReader(r, int64(most)+1))
	if err != nil || len(out) > most {
		panic(fmt.Sprint("xz ", err))
	}
	return out
}

// meta: n bytes of a table of metadata blocks: off bytes into the block at `at`.
func (s *squash) meta(at uint64, off, n int) []byte {
	var out []byte
	for len(out) < off+n {
		h := binary.LittleEndian.Uint16(s.b[at:])
		l := uint64(h & 0x7fff)
		b := s.unpack(s.b[at+2:at+2+l], h&0x8000 != 0, 8192)
		if len(b) == 0 {
			panic("empty")
		}
		out, at = append(out, b...), at+2+l
	}
	return out[off : off+n]
}

// file: what the file at this path holds. No links are followed. Everything that points outside the image ends in
// the error.
func (s *squash) file(path string) (data []byte, err error) {
	defer func() {
		if recover() != nil {
			data, err = nil, errSquash
		}
	}()
	le := binary.LittleEndian
	inode := func(ref uint64, n int) []byte { return s.meta(s.inodes+ref>>16, int(ref&0xffff), n) }
	ref := s.root
next:
	for _, name := range strings.Split(path, "/") {
		var at, size, off int
		switch b := inode(ref, 32); le.Uint16(b) {
		case 1:
			at, size, off = int(le.Uint32(b[16:])), int(le.Uint16(b[24:])), int(le.Uint16(b[26:]))
		case 8:
			b = inode(ref, 40)
			size, at, off = int(le.Uint32(b[20:])), int(le.Uint32(b[24:])), int(le.Uint16(b[34:]))
		default:
			return nil, errSquash
		}
		if size < 3 {
			return nil, errSquash
		}
		for l := s.meta(s.dirs+uint64(at), off, size-3); len(l) > 0; {
			n, start := int(le.Uint32(l))+1, uint64(le.Uint32(l[4:]))
			for l = l[12:]; n > 0; n-- {
				end := 9 + int(le.Uint16(l[6:]))
				if string(l[8:end]) == name {
					ref = start<<16 | uint64(le.Uint16(l))
					continue next
				}
				l = l[end:]
			}
		}
		return nil, errSquash
	}
	var at, size uint64
	var frag uint32
	var off, head int
	switch b := inode(ref, 32); le.Uint16(b) {
	case 2:
		at, frag, off, size, head = uint64(le.Uint32(b[16:])), le.Uint32(b[20:]), int(le.Uint32(b[24:])), uint64(le.Uint32(b[28:])), 32
	case 9:
		b = inode(ref, 56)
		at, size, frag, off, head = le.Uint64(b[16:]), le.Uint64(b[24:]), le.Uint32(b[44:]), int(le.Uint32(b[48:])), 56
	default:
		return nil, errSquash
	}
	if size > p1PartMax {
		return nil, errSquash
	}
	n := int(size) / s.block
	if frag == 0xffffffff && int(size)%s.block != 0 {
		n++
	}
	const raw = 1 << 24
	for l := inode(ref, head+4*n)[head:]; len(l) > 0; l = l[4:] {
		v := le.Uint32(l)
		want := min(s.block, int(size)-len(data))
		d := make([]byte, want) // none stored: zeros
		if k := uint64(v &^ raw); k != 0 {
			d, at = s.unpack(s.b[at:at+k], v&raw != 0, s.block), at+k
		}
		if len(d) != want {
			return nil, errSquash
		}
		data = append(data, d...)
	}
	if rest := int(size) - len(data); rest > 0 {
		e := s.meta(le.Uint64(s.b[s.frags+8*uint64(frag/512):]), int(frag%512)*16, 16)
		at, v := le.Uint64(e), le.Uint32(e[8:])
		data = append(data, s.unpack(s.b[at:at+uint64(v&^raw)], v&raw != 0, s.block)[off:off+rest]...)
	}
	return data, nil
}
