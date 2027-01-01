// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The sources that do not fit into the memory (1.12.5-beta2). Caddx's image for
// the VRX Pro is 180 MB and the files in it are more than that unpacked, but the
// recipe needs a dozen of them. The image is unpacked from the zip into a file
// beside the cache, and of its file system only the list is held in memory: a
// file is unpacked when it is asked for. On a phone that decides whether Android
// ends the app halfway through.

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"
	lzo "github.com/rasky/go-lzo"
)

var bigSource = uint64(32 << 20) // from here on into a file

type blob struct {
	io.ReaderAt
	size int64
}

func memBlob(b []byte) *blob { return &blob{bytes.NewReader(b), int64(len(b))} }

// index: where sep is first, -1 if nowhere.
func (b *blob) index(sep []byte) (int64, error) {
	buf := make([]byte, 1<<20)
	for at := int64(0); at < b.size; at += int64(len(buf) - len(sep) + 1) {
		n, err := b.ReadAt(buf, at)
		if i := bytes.Index(buf[:n], sep); i >= 0 {
			return at + int64(i), nil
		}
		if err != nil && err != io.EOF {
			return 0, err
		}
	}
	return -1, nil
}

func (a *assembler) blob(id string) (*blob, error) {
	if b := a.big[id]; b != nil {
		return b, nil
	}
	b, err := a.source(id)
	return memBlob(b), err
}

func (a *assembler) close() {
	for _, b := range a.big {
		if f, ok := b.ReaderAt.(*os.File); ok {
			f.Close()
			os.Remove(f.Name())
		}
	}
	if a.big != nil {
		os.Remove(filepath.Join(a.cache, "entpackt"))
	}
	a.big = nil
}

// unpack puts a big member of the Caddx zip into a file, checked as it goes.
// Small ones are left to source().
func (a *assembler) unpack(id string, s RecipeSource) error {
	if a.zip == "" {
		return errCaddxNeeded
	}
	zr, err := zip.OpenReader(a.zip)
	if err != nil {
		return fmt.Errorf("die Caddx-ZIP lässt sich nicht öffnen: %w", err)
	}
	defer zr.Close()
	for _, m := range zr.File {
		if m.Name != s.Member || m.UncompressedSize64 < bigSource {
			continue
		}
		dir := filepath.Join(a.cache, "entpackt")
		os.RemoveAll(dir) // of a patcher that was ended in the middle
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		f, err := os.CreateTemp(dir, "caddx-*.img")
		if err != nil {
			return err
		}
		bad := func(err error) error {
			f.Close()
			os.Remove(f.Name())
			return err
		}
		rc, err := m.Open()
		if err != nil {
			return bad(err)
		}
		defer rc.Close()
		h := sha256.New()
		n, err := io.CopyBuffer(struct{ io.Writer }{io.MultiWriter(f, h)}, rc, make([]byte, 1<<20))
		if err != nil {
			return bad(err)
		}
		if hex.EncodeToString(h.Sum(nil)) != s.SHA256 {
			return bad(fmt.Errorf("Datei %s aus der Caddx-Firmware passt nicht (Prüfsumme)", id))
		}
		if a.big == nil {
			a.big = map[string]*blob{}
		}
		a.big[id] = &blob{f, n}
		return nil
	}
	return nil
}

func (a *assembler) ubifsFile(of string, off int64, u blob, name string) ([]byte, error) {
	key := fmt.Sprintf("%s@%d", of, off)
	t, ok := a.trees[key]
	if !ok {
		var err error
		if t, err = openUBIFS(&u); err != nil {
			return nil, err
		}
		if a.trees == nil {
			a.trees = map[string]*ubifs{}
		}
		a.trees[key] = t
	}
	b, err := t.file(strings.TrimPrefix(name, "/"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s fehlt in der Caddx-Firmware", name)
	}
	return b, err
}

// --------------------------------------------------------------- UBIFS ----

type ubiNode struct { // a data node: where its content is
	off   int64
	n     uint32
	size  uint32
	sq    uint64
	compr uint16
}

type ubifs struct {
	r     io.ReaderAt
	files map[string]uint32 // path: inode
	sizes map[uint32]uint64
	links map[string]string
	data  map[uint32]map[uint32]ubiNode
}

// readUBIFS: every regular file, by path.
func readUBIFS(b []byte) (map[string][]byte, error) {
	t, err := openUBIFS(memBlob(b))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for p := range t.files {
		if files[p], err = t.file(p); err != nil {
			return nil, err
		}
	}
	for p := range t.links {
		if b, err := t.file(p); err == nil {
			files[p] = b
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return files, nil
}

// openUBIFS lists the UBIFS in volume 0 of a UBI image. Enough for a freshly
// made image (Caddx's): the newest node of each key wins, directory entries
// name the inodes.
func openUBIFS(u *blob) (*ubifs, error) {
	head := make([]byte, 64)
	if n, _ := u.ReadAt(head, 0); n < 64 || string(head[:4]) != "UBI#" {
		return nil, errors.New("Caddx-Firmware: kein UBI-Dateisystem")
	}
	vidOff := int(binary.BigEndian.Uint32(head[0x10:]))
	dataOff := int(binary.BigEndian.Uint32(head[0x14:]))
	next, err := (&blob{io.NewSectionReader(u, 4, u.size-4), u.size - 4}).index([]byte("UBI#"))
	if err != nil {
		return nil, err
	}
	peb := int(next) + 4
	if peb < 4096 || peb > 16<<20 || vidOff > peb-64 || dataOff >= peb {
		return nil, errors.New("Caddx-Firmware: UBI-Kopf unbekannt")
	}
	type leb struct {
		off   int64
		sqnum uint64
	}
	lebs := map[uint32]leb{}
	b := make([]byte, vidOff+64)
	for p := int64(0); p+int64(peb) <= u.size; p += int64(peb) {
		if _, err := u.ReadAt(b, p); err != nil {
			return nil, err
		}
		if string(b[:4]) != "UBI#" || string(b[vidOff:vidOff+4]) != "UBI!" {
			continue
		}
		vol := binary.BigEndian.Uint32(b[vidOff+8:])
		ln := binary.BigEndian.Uint32(b[vidOff+12:])
		sq := binary.BigEndian.Uint64(b[vidOff+40:])
		if vol != 0 {
			continue
		}
		if old, ok := lebs[ln]; !ok || sq >= old.sqnum {
			lebs[ln] = leb{p + int64(dataOff), sq}
		}
	}
	lsz := peb - dataOff
	type dent struct {
		parent uint32
		name   string
		sq     uint64
	}
	type ino struct {
		size uint64
		mode uint32
		sq   uint64
		link string
	}
	dents := map[uint64]dent{}
	inos := map[uint32]ino{}
	data := map[uint32]map[uint32]ubiNode{}
	d := make([]byte, lsz)
	for _, l := range lebs {
		if _, err := u.ReadAt(d, l.off); err != nil && err != io.EOF {
			return nil, err
		}
		for i := 0; i+24 <= len(d); {
			if binary.LittleEndian.Uint32(d[i:]) != 0x06101831 {
				i += 8
				continue
			}
			nl := int(binary.LittleEndian.Uint32(d[i+16:]))
			if nl < 24 || i+nl > len(d) {
				i += 8
				continue
			}
			n := d[i : i+nl]
			sq := binary.LittleEndian.Uint64(n[8:])
			switch n[20] {
			case 0: // inode
				if nl >= 160 {
					in := binary.LittleEndian.Uint32(n[24:])
					if o, ok := inos[in]; !ok || sq > o.sq {
						dl := int(binary.LittleEndian.Uint32(n[112:]))
						link := ""
						if dl > 0 && 160+dl <= nl {
							link = string(n[160 : 160+dl])
						}
						inos[in] = ino{binary.LittleEndian.Uint64(n[48:]), binary.LittleEndian.Uint32(n[104:]), sq, link}
					}
				}
			case 1: // data
				if nl >= 48 {
					in := binary.LittleEndian.Uint32(n[24:])
					blk := binary.LittleEndian.Uint32(n[28:]) & 0x1FFFFFFF
					if data[in] == nil {
						data[in] = map[uint32]ubiNode{}
					}
					if o, ok := data[in][blk]; !ok || sq > o.sq {
						data[in][blk] = ubiNode{l.off + int64(i) + 48, uint32(nl - 48), binary.LittleEndian.Uint32(n[40:]), sq, binary.LittleEndian.Uint16(n[44:])}
					}
				}
			case 2: // directory entry
				if nl >= 56 {
					target := binary.LittleEndian.Uint64(n[40:])
					nlen := int(binary.LittleEndian.Uint16(n[50:]))
					if 56+nlen <= nl && target != 0 {
						if o, ok := dents[target]; !ok || sq > o.sq {
							dents[target] = dent{binary.LittleEndian.Uint32(n[24:]), string(n[56 : 56+nlen]), sq}
						}
					}
				}
			}
			i += (nl + 7) &^ 7
		}
	}
	var pathOf func(in uint64, depth int) (string, bool)
	pathOf = func(in uint64, depth int) (string, bool) {
		if in == 1 {
			return "", true
		}
		d, ok := dents[in]
		if !ok || depth > 64 {
			return "", false
		}
		p, ok := pathOf(uint64(d.parent), depth+1)
		if !ok {
			return "", false
		}
		if p == "" {
			return d.name, true
		}
		return p + "/" + d.name, true
	}
	t := &ubifs{u, map[string]uint32{}, map[uint32]uint64{}, map[string]string{}, data}
	for in, info := range inos {
		p, ok := pathOf(uint64(in), 0)
		if !ok {
			continue
		}
		switch info.mode & 0o170000 {
		case 0o120000:
			t.links[p] = info.link
		case 0o100000:
			if info.size <= 512<<20 {
				t.files[p], t.sizes[in] = in, info.size
			}
		}
	}
	return t, nil
}

// file unpacks one file. A symbolic link gives the file it names.
func (t *ubifs) file(p string) ([]byte, error) {
	in, ok := t.files[p]
	for i := 0; !ok && i < 8 && t.links[p] != ""; i++ {
		if l := t.links[p]; strings.HasPrefix(l, "/") {
			p = strings.TrimPrefix(path.Clean(l), "/")
		} else {
			p = strings.TrimPrefix(path.Clean("/"+path.Dir(p)+"/"+l), "/")
		}
		in, ok = t.files[p]
	}
	if !ok {
		return nil, os.ErrNotExist
	}
	b := make([]byte, t.sizes[in])
	var dec *zstd.Decoder
	for blk, dn := range t.data[in] {
		c := make([]byte, dn.n)
		if _, err := t.r.ReadAt(c, dn.off); err != nil && err != io.EOF {
			return nil, err
		}
		raw := c
		var err error
		switch dn.compr {
		case 0:
		case 1:
			if raw, err = lzo.Decompress1X(bytes.NewReader(c), len(c), int(dn.size)); err != nil {
				return nil, fmt.Errorf("Caddx-Firmware: %s nicht lesbar (lzo)", p)
			}
		case 2:
			if raw, err = io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(c)), int64(dn.size)+1)); err != nil {
				return nil, fmt.Errorf("Caddx-Firmware: %s nicht lesbar (zlib)", p)
			}
		case 3:
			if dec == nil {
				dec, _ = zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
				defer dec.Close()
			}
			if raw, err = dec.DecodeAll(c, nil); err != nil {
				return nil, fmt.Errorf("Caddx-Firmware: %s nicht lesbar (zstd)", p)
			}
		default:
			return nil, fmt.Errorf("Caddx-Firmware: unbekannte Kompression in %s", p)
		}
		if len(raw) != int(dn.size) {
			return nil, fmt.Errorf("Caddx-Firmware: %s beschädigt", p)
		}
		if off := int64(blk) * 4096; off < int64(len(b)) {
			copy(b[off:], raw)
		}
	}
	return b, nil
}
