package main

// 1.8-avrx1 (test): the standard Ascent VRX (AR9311). Its PandoraOS bundle
// (.fwu) is fpvOS's, with the PandoraOS receiver program in it. One file in
// it comes from Caddx: the video decoder's firmware, usr/bin/chagall.bin of
// Caddx's own VRX system. The recipe (kind "avrx") leaves it out, and the
// patcher takes it from the user's Caddx zip: Ascent_G_Gnd_18_21_10.img ->
// its NAND partition userapp0 (OTRA, LZO segments) -> UBI volume "userapp"
// (a SquashFS) -> the file's LZ4 blocks, which the bundle's root filesystem
// keeps as stored (uncompressed) deflate blocks, so a fill can put them in.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"

	lzo "github.com/rasky/go-lzo"
)

var avrxNameRe = regexp.MustCompile(`^PandoraOS-[A-Za-z0-9._-]+-AscentVRX\.fwu$`)

// otraPart: a NAND partition of a Caddx Ascent VRX image (ASW header, OTRA
// table, LZO segments) as the image writes it; 0xff where it writes nothing.
func otraPart(b []byte, name string) ([]byte, error) {
	const otra, body = 0x80, 0x2a0
	if len(b) < body || string(b[:4]) != "ASW\x00" || string(b[otra:otra+4]) != "OTRA" {
		return nil, errors.New("keine Caddx-VRX-Firmware (ASW/OTRA)")
	}
	sum := sha256.Sum256(b[body:])
	if !bytes.Equal(sum[:], b[0x180:0x1a0]) {
		return nil, errors.New("die Caddx-VRX-Firmware ist beschädigt (SHA-256)")
	}
	le := binary.LittleEndian
	u16 := func(o int) int { return int(le.Uint16(b[o:])) }
	u32 := func(o int) int { return int(le.Uint32(b[o:])) }
	u64 := func(o int) int64 { return int64(le.Uint64(b[o:])) }
	pc, sc := u16(otra+32), u16(otra+34)
	tables := body + u16(otra+8) + u32(otra+24) + u32(otra+28)
	if pc <= 0 || pc > 128 || sc <= 0 || tables+pc*52+sc*32 > len(b) {
		return nil, errors.New("Caddx-VRX-Firmware: Tabellen außerhalb")
	}
	var start, size int64 = -1, 0
	for i := 0; i < pc; i++ {
		o := tables + i*52
		n := bytes.TrimRight(b[o:o+32], "\x00")
		if string(n) == name {
			start, size = u64(o+32), u64(o+40)
		}
	}
	if start < 0 || size <= 0 || size > 256<<20 {
		return nil, fmt.Errorf("Partition %s fehlt in der Caddx-VRX-Firmware", name)
	}
	out := bytes.Repeat([]byte{0xff}, int(size))
	any := false
	for i := 0; i < sc; i++ {
		o := tables + pc*52 + i*32
		off, fo, ln, raw := otra+u64(o), u64(o+8), u64(o+16), u64(o+24)
		if fo < start || fo+raw > start+size {
			continue
		}
		if off < 0 || ln <= 0 || off+ln > int64(len(b)) || raw <= 0 {
			return nil, errors.New("Caddx-VRX-Firmware: Abschnitt außerhalb")
		}
		seg, err := lzo.Decompress1X(bytes.NewReader(b[off:off+ln]), int(ln), int(raw))
		if err != nil || int64(len(seg)) != raw {
			return nil, errors.New("Caddx-VRX-Firmware: Abschnitt lässt sich nicht entpacken")
		}
		copy(out[fo-start:], seg)
		any = true
	}
	if !any {
		return nil, fmt.Errorf("Partition %s ist in der Caddx-VRX-Firmware leer", name)
	}
	return out, nil
}

// ubiVolume: a UBI volume by name, its logical erase blocks in order (each
// full length, as ubireader writes them), from a raw UBI partition.
func ubiVolume(p []byte, name string) ([]byte, error) {
	const peb = 128 << 10
	be := binary.BigEndian
	if len(p) < peb || string(p[:4]) != "UBI#" {
		return nil, errors.New("kein UBI in der Partition")
	}
	vidOff, dataOff := int(be.Uint32(p[16:])), int(be.Uint32(p[20:]))
	if vidOff <= 0 || dataOff <= vidOff || dataOff >= peb {
		return nil, errors.New("UBI-Kopf unbrauchbar")
	}
	leb := peb - dataOff
	type blk struct{ vol, lnum, at int }
	var blks []blk
	for at := 0; at+peb <= len(p); at += peb {
		if string(p[at:at+4]) != "UBI#" || string(p[at+vidOff:at+vidOff+4]) != "UBI!" {
			continue
		}
		v := p[at+vidOff:]
		blks = append(blks, blk{int(be.Uint32(v[8:])), int(be.Uint32(v[12:])), at})
	}
	// the layout volume (0x7fffefff) names the volumes: 172-byte records
	vol := -1
	for _, k := range blks {
		if k.vol != 0x7fffefff || k.lnum != 0 {
			continue
		}
		t := p[k.at+dataOff : k.at+peb]
		for i := 0; i*172+172 <= len(t) && i < 128; i++ {
			r := t[i*172:]
			nl := int(be.Uint16(r[14:]))
			if nl > 0 && nl <= 127 && string(r[16:16+nl]) == name {
				vol = i
			}
		}
	}
	if vol < 0 {
		return nil, fmt.Errorf("UBI-Volume %s fehlt", name)
	}
	last := -1
	for _, k := range blks {
		if k.vol == vol && k.lnum > last {
			last = k.lnum
		}
	}
	if last < 0 || last > 4096 {
		return nil, fmt.Errorf("UBI-Volume %s ist leer", name)
	}
	out := bytes.Repeat([]byte{0xff}, (last+1)*leb)
	seen := make([]bool, last+1)
	for _, k := range blks {
		if k.vol != vol {
			continue
		}
		if seen[k.lnum] {
			return nil, fmt.Errorf("UBI-Volume %s: Block %d doppelt", name, k.lnum)
		}
		seen[k.lnum] = true
		copy(out[k.lnum*leb:], p[k.at+dataOff:k.at+peb])
	}
	return out, nil
}

// lz4Block: one LZ4 block (no frame) that decompresses to exactly n bytes.
func lz4Block(src []byte, n int) ([]byte, error) {
	bad := errors.New("LZ4-Block beschädigt")
	out := make([]byte, 0, n)
	i := 0
	for i < len(src) {
		tok := int(src[i])
		i++
		lit := tok >> 4
		if lit == 15 {
			for {
				if i >= len(src) {
					return nil, bad
				}
				c := int(src[i])
				i++
				lit += c
				if c != 255 {
					break
				}
			}
		}
		if i+lit > len(src) || len(out)+lit > n {
			return nil, bad
		}
		out = append(out, src[i:i+lit]...)
		i += lit
		if i == len(src) {
			break // the last sequence has literals only
		}
		if i+2 > len(src) {
			return nil, bad
		}
		off := int(src[i]) | int(src[i+1])<<8
		i += 2
		ml := tok & 15
		if ml == 15 {
			for {
				if i >= len(src) {
					return nil, bad
				}
				c := int(src[i])
				i++
				ml += c
				if c != 255 {
					break
				}
			}
		}
		ml += 4
		if off == 0 || off > len(out) || len(out)+ml > n {
			return nil, bad
		}
		from := len(out) - off
		for k := 0; k < ml; k++ { // byte by byte: a match may overlap what it writes
			out = append(out, out[from+k])
		}
	}
	if len(out) != n {
		return nil, bad
	}
	return out, nil
}

// /api/vrx/file: the Ascent VRX bundle built from its recipe, checked again.
func apiVrxFile(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	s := avrxSrc
	mu.Unlock()
	if s == nil {
		return nil, errors.New("noch keine Firmware für den Ascent VRX gebaut")
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	if sha256File(s.Checked) == "" || sha256hex(b) != sha256File(s.Checked) {
		return nil, errors.New("die gebaute Firmware ist nicht mehr die geprüfte")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-File-Name", s.Name)
	w.Write(b)
	return nil, nil
}
