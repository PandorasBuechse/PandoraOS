// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Recipes (.pandora): a PandoraOS image without anything from Caddx or the
// HiSilicon SDK in it. The patcher puts the image back together from the
// user's own copy of Caddx's firmware zip (and, for the air unit, the SDK
// libraries fpvOS's build downloads too) - PandoraOS never distributes them.
//
// File: "PNDR1\n", u32 LE length, JSON (below), zstd(skeleton). The skeleton
// is the finished image with every filled range zeroed. A fill copies bytes
// from a source, or deflates them exactly as mkfs.ubifs did (zlib 1.3: level
// -1, raw deflate with a 2 KiB window, memLevel 8). Every source and the
// finished image are checked against their SHA-256: a single wrong byte and
// nothing is written to any device.

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unsafe"

	"github.com/klauspost/compress/zstd"
	"modernc.org/libc"
	"modernc.org/libz"
)

type RecipeSource struct {
	Kind   string              `json:"kind"` // zip, rkaf, ubifs, url, tar, edit, otra, ubivol, nexus, cut, fpvos (format 2, fpvos.go)
	Member string              `json:"member,omitempty"`
	Of     string              `json:"of,omitempty"`
	Part   string              `json:"part,omitempty"`
	Offset int64               `json:"offset,omitempty"`
	Length int64               `json:"length,omitempty"`
	Path   string              `json:"path,omitempty"`
	URL    string              `json:"url,omitempty"`
	Ops    [][]json.RawMessage `json:"ops,omitempty"`
	Pieces [][3]int64          `json:"pieces,omitempty"` // cut: [place in the file, place in Of, length], zeros between
	SHA256 string              `json:"sha256"`
	Size   int64               `json:"size,omitempty"`
	// PandoraOS 1.5: a source the image can do without (the NPU runtime,
	// fetched from Rockchip): when it cannot be had, its bytes stay zero and
	// the image is checked against Out.SHA256Without; Label names it.
	Optional bool   `json:"optional,omitempty"`
	Label    string `json:"label,omitempty"`
}

type Fill struct {
	O  int64  `json:"o"`
	N  int64  `json:"n"`
	S  string `json:"s"`
	SO int64  `json:"so"`
	SN int64  `json:"sn,omitempty"`
	M  string `json:"m"`
	// 1.8-avrx1: "lz4" fills take N bytes from D on in the decompressed block
	D int64 `json:"d,omitempty"`
}

type Recipe struct {
	Format int    `json:"format"`
	Kind   string `json:"kind"` // vrx, air, nexus, avrx (1.8-avrx1: the standard Ascent VRX's .fwu)
	Name   string `json:"name"` // file name of the finished image
	Out    struct {
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
		// the image with every optional source left out (zeros)
		SHA256Without string `json:"sha256_without_optional,omitempty"`
	} `json:"out"`
	Caddx struct {
		SHA256 string   `json:"sha256"`
		URLs   []string `json:"urls"`
		Page   string   `json:"page"`
		Name   string   `json:"name"`
	} `json:"caddx"`
	Sources map[string]RecipeSource `json:"sources"`
	Fills   []Fill                  `json:"fills"`
	Preset  *Preset                 `json:"preset,omitempty"` // 1.3: settings chosen before flashing (preset.go)

	path    string
	skelOff int64
	// set by assemble when an optional source was left out
	Warn string `json:"-"`
}

var recipeName = regexp.MustCompile(`(?i)^[a-z0-9][\w.+-]*\.(img|fwu)$`)

func readRecipe(path string) (*Recipe, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, 10)
	if _, err := io.ReadFull(f, head); err != nil || string(head[:6]) != "PNDR1\n" {
		return nil, errors.New("keine PandoraOS-Rezeptdatei (.pandora)")
	}
	n := binary.LittleEndian.Uint32(head[6:])
	if n > 64<<20 {
		return nil, errors.New("Rezeptdatei beschädigt")
	}
	js := make([]byte, n)
	if _, err := io.ReadFull(f, js); err != nil {
		return nil, errors.New("Rezeptdatei beschädigt")
	}
	var r Recipe
	if err := json.Unmarshal(js, &r); err != nil {
		return nil, fmt.Errorf("Rezeptdatei beschädigt: %w", err)
	}
	if r.Format != 1 && r.Format != 2 || (r.Kind != "vrx" && r.Kind != "air" && r.Kind != "avrx" && r.Kind != "nexus") || r.Out.Size <= 0 || len(r.Out.SHA256) != 64 {
		return nil, errors.New("Rezeptdatei: unbekanntes Format (neueren Patcher verwenden)")
	}
	if !recipeName.MatchString(r.Name) { // it becomes a file on this PC: no folders, no ".."
		return nil, errors.New("Rezeptdatei: ungültiger Dateiname")
	}
	if r.Kind == "air" && !airNameRe.MatchString(r.Name) {
		return nil, errors.New("Rezeptdatei: falscher Name für die Air Unit")
	}
	if (r.Kind == "nexus") != nexusNameRe.MatchString(r.Name) {
		return nil, errors.New("Rezeptdatei: ungültiger Dateiname")
	}
	if r.Kind == "avrx" { // 1.8-avrx1 to 3 are the only ones there ever were
		return nil, errDeadAvrx
	}
	r.path, r.skelOff = path, int64(10+n)
	return &r, nil
}

// needsCaddx: does it need the Caddx zip (every recipe so far does)?
func (r *Recipe) needsCaddx() bool {
	for _, s := range r.Sources {
		if s.Kind == "zip" {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------- assembly ----

type assembler struct {
	r      *Recipe
	zip    string
	cache  string
	data   map[string][]byte
	big    map[string]*blob // sources too big for the memory: in files (bigsource.go)
	trees  map[string]*ubifs
	status func(string)
	load   func(phase string, done, total int64) // the bar while something is downloaded
	// optional sources that could not be had, and why
	skipped map[string]string
}

func (a *assembler) source(id string) ([]byte, error) {
	if b, ok := a.data[id]; ok {
		return b, nil
	}
	s, ok := a.r.Sources[id]
	if !ok {
		return nil, fmt.Errorf("Rezept: Quelle %q fehlt", id)
	}
	var b []byte
	var err error
	switch s.Kind {
	case "zip":
		b, err = zipMember(a.zip, s.Member)
	case "rkaf":
		var img *blob
		if img, err = a.blob(s.Of); err == nil {
			b, err = rkafPart(img, s.Part)
		}
	case "ubifs":
		var img *blob
		if img, err = a.blob(s.Of); err == nil {
			if s.Offset < 0 || s.Offset > img.size {
				return nil, errors.New("Rezept: UBI-Bereich außerhalb")
			}
			n := img.size - s.Offset
			if s.Length > 0 && s.Length <= n {
				n = s.Length
			}
			a.status("Lese das Dateisystem der Caddx-Firmware …")
			b, err = a.ubifsFile(s.Of, s.Offset, blob{io.NewSectionReader(img, s.Offset, n), n}, s.Path)
		}
	case "url":
		label := s.Label
		if label == "" {
			label = "Die HiSilicon-Bibliotheken"
		}
		b, err = fetchCached(s.URL, s.SHA256, a.cache, label, s.Size, func(d, t int64) {
			if a.load != nil {
				a.load("Lade "+strings.ToLower(label[:1])+label[1:], d, t)
			}
		})
		a.status("Prüfe die Caddx-Firmware …")
	case "tar":
		var tgz []byte
		if tgz, err = a.source(s.Of); err == nil {
			b, err = tgzMember(tgz, s.Path)
		}
	case "edit":
		var base []byte
		if base, err = a.source(s.Of); err == nil {
			b, err = applyEdit(base, s.Ops)
		}
	case "cut": // tables out of a bigger file, at other places
		var base []byte
		if base, err = a.source(s.Of); err == nil {
			b, err = cutPieces(base, s.Size, s.Pieces)
		}
	case "nexus": // Caddx's image for the Nexus X5 / X5S (nexus.go)
		b, err = nexusStock(func(d, t int64) {
			if a.load != nil {
				a.load(map[bool]string{true: "Lade die Original-Firmware des Nexus von Caddx", false: loadCaddx17}[a.r.Kind == "nexus"], d, t)
			}
		})
	case "otra": // 1.8-avrx1: a NAND partition of Caddx's Ascent VRX image
		var img []byte
		if img, err = a.source(s.Of); err == nil {
			a.status("Lese die Caddx-VRX-Firmware …")
			b, err = otraPart(img, s.Part)
		}
	case "ubivol": // 1.8-avrx1: a UBI volume of such a partition
		var part []byte
		if part, err = a.source(s.Of); err == nil {
			b, err = ubiVolume(part, s.Part)
		}
	default:
		err = fmt.Errorf("Rezept: unbekannte Quellart %q", s.Kind)
	}
	if err != nil {
		return nil, err
	}
	if got := sha256hex(b); got != s.SHA256 {
		return nil, fmt.Errorf("Datei %s aus der Caddx-Firmware passt nicht (Prüfsumme)", id)
	}
	a.data[id] = b
	return b, nil
}

// assemble builds the image into out (via out.part) and checks its SHA-256.
func (r *Recipe) assemble(zipPath, cache, out string, prog func(phase string, done, total int64)) error {
	a := &assembler{r: r, zip: zipPath, cache: cache, data: map[string][]byte{},
		status: func(s string) { prog(s, 0, 0) }, load: prog, skipped: map[string]string{}}
	defer a.close()
	r.Warn = ""
	// every source first: a missing or wrong one stops before anything is written
	prog("Prüfe die Caddx-Firmware …", 0, 0)
	for id, s := range r.Sources { // the big ones into files, before others ask for them
		if s.Kind == "zip" {
			if err := a.unpack(id, s); err != nil {
				return err
			}
		}
	}
	base := map[string]string{} // fpvOS's packed images, on this PC
	for id, s := range r.Sources {
		if s.Kind == "fpvos" {
			p, err := a.fpvosFile(s)
			if err != nil {
				return err
			}
			base[id] = p
			prog("Prüfe die Caddx-Firmware …", 0, 0)
			continue
		}
		if a.big[id] != nil {
			continue
		}
		if _, err := a.source(id); err != nil {
			if s.Optional && r.Out.SHA256Without != "" {
				a.skipped[id] = err.Error()
				log.Println("optionale Quelle fehlt:", id, err)
				continue
			}
			return err
		}
	}
	for id := range a.skipped {
		label := r.Sources[id].Label
		if label == "" {
			label = id
		}
		r.Warn = label + " konnte nicht geladen werden (keine Internetverbindung?). PandoraOS wird ohne sie geschrieben: " +
			"die Objektwarnung fehlt dann, alles andere funktioniert. Später einfach noch einmal patchen."
	}
	tmp := out + ".part"
	os.MkdirAll(filepath.Dir(out), 0o755)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(tmp)
		}
	}()
	src, err := os.Open(r.path)
	if err != nil {
		return err
	}
	defer src.Close()
	src.Seek(r.skelOff, io.SeekStart)
	zr, err := zstd.NewReader(bufio.NewReaderSize(src, 1<<20), zstd.WithDecoderMaxMemory(4<<30))
	if err != nil {
		return err
	}
	defer zr.Close()
	w := bufio.NewWriterSize(f, 4<<20)
	buf := make([]byte, 4<<20)
	var n int64
	for {
		m, rerr := zr.Read(buf)
		if m > 0 {
			if n+int64(m) > r.Out.Size {
				return errors.New("Rezeptdatei beschädigt (zu lang)")
			}
			w.Write(buf[:m])
			n += int64(m)
			prog("Baue das Image zusammen …", n, r.Out.Size)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return fmt.Errorf("Rezeptdatei beschädigt: %w", rerr)
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if n != r.Out.Size {
		return errors.New("Rezeptdatei beschädigt (zu kurz)")
	}
	for id, p := range base {
		var l []Fill
		for _, fl := range r.Fills {
			if fl.S == id {
				l = append(l, fl)
			}
		}
		if err := fpvosFills(p, l, f, r.Out.Size, func(d, t int64) { prog(unpackFpvos, d, t) }); err != nil {
			return err
		}
	}
	z := newDeflater()
	defer z.close()
	for i, fl := range r.Fills {
		if base[fl.S] != "" {
			continue
		}
		if _, skip := a.skipped[fl.S]; skip {
			continue // stays zero, as in the image checked without it
		}
		b, err := a.source(fl.S)
		if err != nil {
			return err
		}
		if fl.O < 0 || fl.N <= 0 || fl.O+fl.N > r.Out.Size || fl.SO < 0 {
			return errors.New("Rezeptdatei beschädigt (Bereich)")
		}
		var piece []byte
		switch fl.M {
		case "copy":
			if fl.SO+fl.N > int64(len(b)) {
				return errors.New("Rezeptdatei beschädigt (Quelle zu kurz)")
			}
			piece = b[fl.SO : fl.SO+fl.N]
		case "zlib":
			if fl.SN <= 0 || fl.SO+fl.SN > int64(len(b)) {
				return errors.New("Rezeptdatei beschädigt (Quelle zu kurz)")
			}
			piece = z.deflate(b[fl.SO : fl.SO+fl.SN])
			if int64(len(piece)) != fl.N {
				return errors.New("die Kompression ergibt nicht dasselbe Ergebnis - abgebrochen, es wird nichts geschrieben")
			}
		case "lz4": // 1.8-avrx1: an LZ4 block of the source, decompressed, N bytes from D on
			if fl.SN <= 0 || fl.SO+fl.SN > int64(len(b)) || fl.D < 0 || fl.D+fl.N > 1<<20 {
				return errors.New("Rezeptdatei beschädigt (Quelle zu kurz)")
			}
			dec, err := lz4Block(b[fl.SO:fl.SO+fl.SN], int(fl.D+fl.N))
			if err != nil {
				// a block that decompresses to more than D+N: try the squashfs block size
				if dec, err = lz4Block(b[fl.SO:fl.SO+fl.SN], 131072); err != nil || fl.D+fl.N > int64(len(dec)) {
					return errors.New("ein Teil der Caddx-VRX-Firmware lässt sich nicht entpacken - abgebrochen, es wird nichts geschrieben")
				}
			}
			piece = dec[fl.D : fl.D+fl.N]
		default:
			return fmt.Errorf("Rezept: unbekannte Füllart %q", fl.M)
		}
		if _, err := f.WriteAt(piece, fl.O); err != nil {
			return err
		}
		if i%64 == 0 {
			prog("Setze die Caddx-Teile ein …", int64(i), int64(len(r.Fills)))
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	f.Seek(0, io.SeekStart)
	h := sha256.New()
	cw := &progWriter{h: h, total: r.Out.Size, prog: func(d, t int64) { prog("Prüfe das fertige Image …", d, t) }}
	if _, err := io.Copy(cw, bufio.NewReaderSize(f, 4<<20)); err != nil {
		return err
	}
	want := r.Out.SHA256
	if len(a.skipped) > 0 {
		want = r.Out.SHA256Without
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return errors.New("das zusammengebaute Image stimmt nicht Bit für Bit mit dem geprüften überein - abgebrochen, es wird nichts geschrieben")
	}
	f.Close()
	os.Remove(out)
	if err := os.Rename(tmp, out); err != nil {
		return err
	}
	ok = true
	return nil
}

type progWriter struct {
	h     io.Writer
	n     int64
	total int64
	prog  func(d, t int64)
}

func (p *progWriter) Write(b []byte) (int, error) {
	p.h.Write(b)
	p.n += int64(len(b))
	p.prog(p.n, p.total)
	return len(b), nil
}

func sha256hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// ------------------------------------------------------------ deflate -----

// The same raw deflate mkfs.ubifs (mtd-utils) runs: zlib 1.3 (a pure-Go
// translation of it, so the output is the same byte for byte).
type deflater struct {
	tls  *libc.TLS
	strm uintptr
	in   uintptr
	out  uintptr
}

const deflBuf = 64 << 10

func newDeflater() *deflater {
	tls := libc.NewTLS()
	d := &deflater{tls: tls}
	d.strm = libc.Xcalloc(tls, 1, uint64(unsafe.Sizeof(libz.Tz_stream{})))
	d.in = libc.Xmalloc(tls, deflBuf)
	d.out = libc.Xmalloc(tls, deflBuf*2)
	return d
}

func (d *deflater) close() {
	libc.Xfree(d.tls, d.strm)
	libc.Xfree(d.tls, d.in)
	libc.Xfree(d.tls, d.out)
	d.tls.Close()
}

func (d *deflater) deflate(in []byte) []byte {
	if len(in) > deflBuf {
		return nil
	}
	*(*libz.Tz_stream)(unsafe.Pointer(d.strm)) = libz.Tz_stream{}
	if libz.XdeflateInit2_(d.tls, d.strm, -1, 8, -11, 8, 0, libz.XzlibVersion(d.tls), int32(unsafe.Sizeof(libz.Tz_stream{}))) != 0 {
		return nil
	}
	defer libz.XdeflateEnd(d.tls, d.strm)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(d.in)), len(in)), in)
	s := (*libz.Tz_stream)(unsafe.Pointer(d.strm))
	s.Fnext_in, s.Favail_in = d.in, uint32(len(in))
	s.Fnext_out, s.Favail_out = d.out, deflBuf*2
	if libz.Xdeflate(d.tls, d.strm, 4) != 1 { // Z_FINISH -> Z_STREAM_END
		return nil
	}
	n := deflBuf*2 - int(s.Favail_out)
	return append([]byte(nil), unsafe.Slice((*byte)(unsafe.Pointer(d.out)), n)...)
}

// ------------------------------------------------------------- sources ----

func zipMember(zipPath, member string) ([]byte, error) {
	if zipPath == "" {
		return nil, errCaddxNeeded
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("die Caddx-ZIP lässt sich nicht öffnen: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == member {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			b := bytes.NewBuffer(make([]byte, 0, min(f.UncompressedSize64, 256<<20)+bytes.MinRead))
			_, err = b.ReadFrom(rc) // in one go: io.ReadAll copies it again and again while it grows
			return b.Bytes(), err
		}
	}
	return nil, fmt.Errorf("%s fehlt in der Caddx-ZIP", member)
}

// rkafPart: a partition file out of a Rockchip update image (RKFW > RKAF).
func rkafPart(img *blob, name string) ([]byte, error) {
	base, err := img.index([]byte("RKAF"))
	if err != nil {
		return nil, err
	}
	head := make([]byte, 0x8c+32*0x70)
	if base < 0 || base+0x8c > img.size {
		return nil, errors.New("Caddx-VRX-Image: RKAF fehlt")
	}
	if n, err := img.ReadAt(head, base); err != nil && err != io.EOF {
		return nil, err
	} else {
		head = head[:n]
	}
	n := int(binary.LittleEndian.Uint32(head[0x88:]))
	for i := 0; i < n && i < 32; i++ {
		e := 0x8c + i*0x70
		if e+0x70 > len(head) {
			break
		}
		nm := string(bytes.TrimRight(head[e:e+32], "\x00"))
		if j := bytes.IndexByte(head[e:e+32], 0); j >= 0 {
			nm = string(head[e : e+j])
		}
		if nm != name {
			continue
		}
		pos := int64(binary.LittleEndian.Uint32(head[e+96:]))
		size := int64(binary.LittleEndian.Uint32(head[e+108:]))
		if base+pos+size > img.size || size <= 0 {
			return nil, errors.New("Caddx-VRX-Image: Partition außerhalb")
		}
		b := make([]byte, size)
		_, err := img.ReadAt(b, base+pos)
		if err == io.EOF {
			err = nil
		}
		return b, err
	}
	return nil, fmt.Errorf("Caddx-VRX-Image: Partition %s fehlt", name)
}

func tgzMember(tgz []byte, path string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err != nil {
			return nil, fmt.Errorf("%s fehlt im Archiv", path)
		}
		if h.Name == path {
			return io.ReadAll(tr)
		}
	}
}

func applyEdit(base []byte, ops [][]json.RawMessage) ([]byte, error) {
	lines := bytes.Split(base, []byte("\n"))
	var out [][]byte
	for _, op := range ops {
		if len(op) < 2 {
			return nil, errors.New("Rezept: Änderung beschädigt")
		}
		var k string
		json.Unmarshal(op[0], &k)
		switch k {
		case "k":
			var a, b int
			if len(op) != 3 || json.Unmarshal(op[1], &a) != nil || json.Unmarshal(op[2], &b) != nil || a < 0 || b > len(lines) || a > b {
				return nil, errors.New("Rezept: Änderung beschädigt")
			}
			out = append(out, lines[a:b]...)
		case "i":
			var add []string
			if json.Unmarshal(op[1], &add) != nil {
				return nil, errors.New("Rezept: Änderung beschädigt")
			}
			for _, s := range add {
				out = append(out, latin1(s))
			}
		default:
			return nil, errors.New("Rezept: Änderung beschädigt")
		}
	}
	return bytes.Join(out, []byte("\n")), nil
}

func cutPieces(base []byte, size int64, l [][3]int64) ([]byte, error) {
	bad := errors.New("Rezeptdatei beschädigt (Bereich)")
	if size <= 0 || size > 64<<20 {
		return nil, bad
	}
	b := make([]byte, size)
	for _, p := range l {
		to, from, n := p[0], p[1], p[2]
		if n <= 0 || n > size || to < 0 || to > size-n || from < 0 || from > int64(len(base))-n {
			return nil, bad
		}
		copy(b[to:to+n], base[from:from+n])
	}
	return b, nil
}

func latin1(s string) []byte {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		b = append(b, byte(r))
	}
	return b
}

// fetchCached downloads url once into cache (checked by its SHA-256). size 0: not known.
func fetchCached(url, want, cache, label string, size int64, prog func(done, total int64)) ([]byte, error) {
	p := filepath.Join(cache, "quellen", want)
	if b, err := os.ReadFile(p); err == nil && sha256hex(b) == want {
		return b, nil
	}
	prog(0, size)
	if err := fetchFile(url, p, want, size, prog); err != nil {
		log.Println(label, url, err)
		var no net.Error
		switch {
		case !strings.Contains(label, "HiSilicon"): // optional: it goes on without
			return nil, fmt.Errorf("%s: %w", label, err)
		case errors.As(err, &no) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, context.Canceled):
			return nil, errors.New("Die HiSilicon-Bibliotheken konnte der Patcher nicht laden. Internetverbindung prüfen und nochmal versuchen.")
		}
		return nil, fmt.Errorf("HiSilicon-Bibliotheken nicht ladbar: %w", err)
	}
	return os.ReadFile(p)
}
