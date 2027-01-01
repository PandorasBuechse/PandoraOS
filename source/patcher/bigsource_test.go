// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// smallUBIFS: a file of two blocks, one of them there twice (the newer counts), an
// empty one, links to the first, relative and absolute, and one to nowhere.
func smallUBIFS(file []byte) []byte {
	const peb, vid, dat = 16384, 2048, 4096
	le, be := binary.LittleEndian, binary.BigEndian
	var nodes []byte
	node := func(kind byte, sq uint64, body []byte) {
		n := make([]byte, 24, 24+len(body))
		le.PutUint32(n, 0x06101831)
		le.PutUint64(n[8:], sq)
		le.PutUint32(n[16:], uint32(24+len(body)))
		n[20] = kind
		n = append(n, body...)
		nodes = append(nodes, n...)
		for len(nodes)%8 != 0 {
			nodes = append(nodes, 0)
		}
	}
	ino := func(in, mode uint32, size int, link string) {
		b := make([]byte, 136)
		le.PutUint32(b, in)
		le.PutUint64(b[24:], uint64(size))
		le.PutUint32(b[80:], mode)
		le.PutUint32(b[88:], uint32(len(link)))
		node(0, 1, append(b, link...))
	}
	dent := func(parent uint32, in uint64, name string) {
		b := make([]byte, 32)
		le.PutUint32(b, parent)
		le.PutUint64(b[16:], in)
		le.PutUint16(b[26:], uint16(len(name)))
		node(2, 1, append(b, name...))
	}
	data := func(in, blk uint32, sq uint64, c []byte) {
		b := make([]byte, 24)
		le.PutUint32(b, in)
		le.PutUint32(b[4:], blk|1<<29)
		le.PutUint32(b[16:], uint32(len(c)))
		node(1, sq, append(b, c...))
	}
	dent(1, 2, "lib")
	ino(2, 0o040755, 0, "")
	dent(2, 3, "a.so")
	ino(3, 0o100755, len(file), "")
	dent(1, 4, "leer")
	ino(4, 0o100644, 0, "")
	dent(2, 5, "b.so")
	ino(5, 0o120777, 4, "a.so")
	dent(1, 6, "c.so")
	ino(6, 0o120777, 9, "/lib/b.so")
	dent(1, 7, "tot")
	ino(7, 0o120777, 4, "nein")
	data(3, 0, 5, file[:4096])
	data(3, 0, 4, bytes.Repeat([]byte{7}, 4096))
	data(3, 1, 5, file[4096:])
	img := bytes.Repeat([]byte{0xff}, 3*peb)
	for i := 0; i < 3; i++ {
		b := img[i*peb:]
		copy(b, "UBI#")
		be.PutUint32(b[0x10:], vid)
		be.PutUint32(b[0x14:], dat)
		copy(b[vid:], "UBI!")
		be.PutUint32(b[vid+8:], uint32(map[bool]int{true: 0, false: 5}[i == 1])) // only the middle one is volume 0
	}
	copy(img[peb+dat:], nodes)
	return img
}

func TestUBIFS(t *testing.T) {
	file := make([]byte, 6000)
	rand.New(rand.NewSource(3)).Read(file)
	l, err := readUBIFS(smallUBIFS(file))
	if err != nil || len(l) != 4 {
		t.Fatal(err, len(l))
	}
	for _, p := range []string{"lib/a.so", "lib/b.so", "c.so"} {
		if !bytes.Equal(l[p], file) {
			t.Error(p)
		}
	}
	if b, ok := l["leer"]; !ok || len(b) != 0 {
		t.Error("the empty file")
	}
	for _, b := range [][]byte{nil, []byte("UBI#"), make([]byte, 9000), smallUBIFS(file)[:5000]} {
		if _, err := readUBIFS(b); err == nil {
			t.Error("taken:", len(b))
		}
	}
}

// Caddx's image from the memory and by way of a file: the same result, nothing left behind.
func TestBigSource(t *testing.T) {
	if alone(t) {
		return
	}
	rnd := rand.New(rand.NewSource(4))
	file, boot := make([]byte, 6000), make([]byte, 5000)
	rnd.Read(file)
	rnd.Read(boot)
	img := make([]byte, 1<<20-2) // RKAF lies over the edge of the part that is searched at a time
	img = append(img, "RKAF"...)
	head := make([]byte, 0x8c-4+0x70)
	binary.LittleEndian.PutUint32(head[0x84:], 1)
	copy(head[0x88:], "boot\x00")
	binary.LittleEndian.PutUint32(head[0x88+96:], 0x200)
	binary.LittleEndian.PutUint32(head[0x88+108:], uint32(len(boot)))
	img = append(img, head...)
	img = append(img, make([]byte, 1<<20-2+0x200-len(img))...)
	img = append(img, boot...)
	at := int64(len(img))
	img = append(img, smallUBIFS(file)...)

	dir := t.TempDir()
	zp := filepath.Join(dir, "caddx.zip")
	zf, _ := os.Create(zp)
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("x/vrx.img")
	w.Write(img)
	zw.Close()
	zf.Close()

	out := make([]byte, 20000)
	copy(out[100:], boot[10:4000])
	copy(out[9000:], file)
	r := &Recipe{Format: 1, Kind: "vrx", Name: "a.img", Sources: map[string]RecipeSource{
		"img":  {Kind: "zip", Member: "x/vrx.img", SHA256: sha256hex(img)},
		"boot": {Kind: "rkaf", Of: "img", Part: "boot", SHA256: sha256hex(boot)},
		"so":   {Kind: "ubifs", Of: "img", Offset: at, Path: "/c.so", SHA256: sha256hex(file)},
	}, Fills: []Fill{{O: 100, N: 3990, S: "boot", SO: 10, M: "copy"}, {O: 9000, N: 6000, S: "so", M: "copy"}}}
	r.Out.Size, r.Out.SHA256 = int64(len(out)), sha256hex(out)
	js, _ := json.Marshal(r)
	e, _ := zstd.NewWriter(nil)
	p := filepath.Join(dir, "a.pandora")
	os.WriteFile(p, e.EncodeAll(make([]byte, len(out)), append(binary.LittleEndian.AppendUint32([]byte("PNDR1\n"), uint32(len(js))), js...)), 0o644)

	defer func(n uint64) { bigSource = n }(bigSource)
	for _, limit := range []uint64{1, 1 << 40} {
		bigSource = limit
		cache := filepath.Join(dir, "cache")
		os.MkdirAll(filepath.Join(cache, "entpackt"), 0o755)
		if limit == 1 {
			os.WriteFile(filepath.Join(cache, "entpackt", "caddx-1.img"), img, 0o644) // of a patcher that was ended
		}
		o := filepath.Join(dir, "a.img")
		run := func(bend func(r *Recipe)) error {
			r, err := readRecipe(p)
			if err != nil {
				t.Fatal(err)
			}
			bend(r)
			os.Remove(o)
			err = r.assemble(zp, cache, o, func(string, int64, int64) {})
			if l, _ := filepath.Glob(cache + "/entpackt/*"); len(l) != 0 {
				t.Error("left behind:", l)
			}
			return err
		}
		if err := run(func(*Recipe) {}); err != nil || sha256File(o) != r.Out.SHA256 {
			t.Fatal(limit, err)
		}
		for name, c := range map[string]struct {
			src  string
			bend func(s *RecipeSource)
			want string
		}{
			"checksum":  {"img", func(s *RecipeSource) { s.SHA256 = strings.Repeat("0", 64) }, "Prüfsumme"},
			"member":    {"img", func(s *RecipeSource) { s.Member = "y" }, "fehlt in der Caddx-ZIP"},
			"partition": {"boot", func(s *RecipeSource) { s.Part = "root" }, "Partition root fehlt"},
			"file":      {"so", func(s *RecipeSource) { s.Path = "/tot" }, "/tot fehlt in der Caddx-Firmware"},
			"outside":   {"so", func(s *RecipeSource) { s.Offset = 1 << 40 }, "außerhalb"},
		} {
			err := run(func(r *Recipe) { s := r.Sources[c.src]; c.bend(&s); r.Sources[c.src] = s })
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Error(limit, name, err)
			}
			if _, err := os.Stat(o); err == nil {
				t.Error(name, "wrote an image")
			}
		}
	}
	// no room for the unpacked image
	bigSource = 1
	free := full(t, 1<<20)
	rr, _ := readRecipe(p)
	if err := rr.assemble(zp, filepath.Join(dir, "cache"), filepath.Join(dir, "b.img"), func(string, int64, int64) {}); !isFull(err) {
		t.Error("full:", err)
	}
	free()
	if l, _ := filepath.Glob(filepath.Join(dir, "cache/entpackt/*")); len(l) != 0 {
		t.Error("left behind:", l)
	}
}
