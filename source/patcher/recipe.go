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
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/klauspost/compress/zstd"
	lzo "github.com/rasky/go-lzo"
	"modernc.org/libc"
	"modernc.org/libz"
)

type RecipeSource struct {
	Kind   string              `json:"kind"` // zip, rkaf, ubifs, url, tar, edit, otra, ubivol
	Member string              `json:"member,omitempty"`
	Of     string              `json:"of,omitempty"`
	Part   string              `json:"part,omitempty"`
	Offset int64               `json:"offset,omitempty"`
	Length int64               `json:"length,omitempty"`
	Path   string              `json:"path,omitempty"`
	URL    string              `json:"url,omitempty"`
	Ops    [][]json.RawMessage `json:"ops,omitempty"`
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
	Kind   string `json:"kind"` // vrx, air, avrx (1.8-avrx1: the standard Ascent VRX's .fwu)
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
	if r.Format != 1 || (r.Kind != "vrx" && r.Kind != "air" && r.Kind != "avrx") || r.Out.Size <= 0 || len(r.Out.SHA256) != 64 {
		return nil, errors.New("Rezeptdatei: unbekanntes Format (neueren Patcher verwenden)")
	}
	if r.Kind == "air" && !airNameRe.MatchString(r.Name) {
		return nil, errors.New("Rezeptdatei: falscher Name für die Air Unit")
	}
	if r.Kind == "avrx" && !avrxNameRe.MatchString(r.Name) {
		return nil, errors.New("Rezeptdatei: falscher Name für den Ascent VRX")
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
	status func(string)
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
		var img []byte
		if img, err = a.source(s.Of); err == nil {
			b, err = rkafPart(img, s.Part)
		}
	case "ubifs":
		var img []byte
		if img, err = a.source(s.Of); err == nil {
			if s.Offset < 0 || s.Offset > int64(len(img)) {
				return nil, errors.New("Rezept: UBI-Bereich außerhalb")
			}
			u := img[s.Offset:]
			if s.Length > 0 && s.Length <= int64(len(u)) {
				u = u[:s.Length]
			}
			a.status("Lese das Dateisystem der Caddx-Firmware …")
			b, err = ubifsCached(a, s.Of, s.Offset, u, s.Path)
		}
	case "url":
		label := s.Label
		if label == "" {
			label = "HiSilicon-Bibliotheken"
		}
		b, err = fetchCached(s.URL, s.SHA256, a.cache, label)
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

var ubifsTrees = map[string]map[string][]byte{}

func ubifsCached(a *assembler, of string, off int64, u []byte, path string) ([]byte, error) {
	key := fmt.Sprintf("%s@%d", of, off)
	t, ok := ubifsTrees[key]
	if !ok {
		var err error
		if t, err = readUBIFS(u); err != nil {
			return nil, err
		}
		ubifsTrees[key] = t
	}
	b, ok := t[strings.TrimPrefix(path, "/")]
	if !ok {
		return nil, fmt.Errorf("%s fehlt in der Caddx-Firmware", path)
	}
	return b, nil
}

// assemble builds the image into out (via out.part) and checks its SHA-256.
func (r *Recipe) assemble(zipPath, cache, out string, prog func(phase string, done, total int64)) error {
	defer func() { ubifsTrees = map[string]map[string][]byte{} }()
	a := &assembler{r: r, zip: zipPath, cache: cache, data: map[string][]byte{},
		status: func(s string) { prog(s, 0, 0) }, skipped: map[string]string{}}
	r.Warn = ""
	// every source first: a missing or wrong one stops before anything is written
	prog("Prüfe die Caddx-Firmware …", 0, 0)
	for id, s := range r.Sources {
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
	z := newDeflater()
	defer z.close()
	for i, fl := range r.Fills {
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
			return io.ReadAll(rc)
		}
	}
	return nil, fmt.Errorf("%s fehlt in der Caddx-ZIP", member)
}

// rkafPart: a partition file out of a Rockchip update image (RKFW > RKAF).
func rkafPart(img []byte, name string) ([]byte, error) {
	base := bytes.Index(img, []byte("RKAF"))
	if base < 0 || base+0x8c > len(img) {
		return nil, errors.New("Caddx-VRX-Image: RKAF fehlt")
	}
	n := int(binary.LittleEndian.Uint32(img[base+0x88:]))
	for i := 0; i < n && i < 32; i++ {
		e := base + 0x8c + i*0x70
		if e+0x70 > len(img) {
			break
		}
		nm := string(bytes.TrimRight(img[e:e+32], "\x00"))
		if j := bytes.IndexByte(img[e:e+32], 0); j >= 0 {
			nm = string(img[e : e+j])
		}
		if nm != name {
			continue
		}
		pos := int(binary.LittleEndian.Uint32(img[e+96:]))
		size := int(binary.LittleEndian.Uint32(img[e+108:]))
		if base+pos+size > len(img) || size <= 0 {
			return nil, errors.New("Caddx-VRX-Image: Partition außerhalb")
		}
		return img[base+pos : base+pos+size], nil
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

func latin1(s string) []byte {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		b = append(b, byte(r))
	}
	return b
}

// --------------------------------------------------------------- UBIFS ----

// readUBIFS: every regular file of the UBIFS in volume 0 of a UBI image, by
// path. Enough for a freshly made image (Caddx's): the newest node of each
// key wins, directory entries name the inodes.
func readUBIFS(u []byte) (map[string][]byte, error) {
	if len(u) < 64 || string(u[:4]) != "UBI#" {
		return nil, errors.New("Caddx-Firmware: kein UBI-Dateisystem")
	}
	vidOff := int(binary.BigEndian.Uint32(u[0x10:]))
	dataOff := int(binary.BigEndian.Uint32(u[0x14:]))
	peb := bytes.Index(u[4:], []byte("UBI#")) + 4
	if peb < 4096 || vidOff+64 > peb || dataOff >= peb {
		return nil, errors.New("Caddx-Firmware: UBI-Kopf unbekannt")
	}
	type leb struct {
		off   int
		sqnum uint64
	}
	lebs := map[uint32]leb{}
	for p := 0; p+peb <= len(u); p += peb {
		b := u[p : p+peb]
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
			lebs[ln] = leb{p + dataOff, sq}
		}
	}
	lsz := peb - dataOff
	type dent struct {
		parent uint32
		name   string
		sq     uint64
	}
	type dnode struct {
		data  []byte
		compr uint16
		size  uint32
		sq    uint64
	}
	type ino struct {
		size uint64
		mode uint32
		sq   uint64
		link string
	}
	dents := map[uint64]dent{}
	inos := map[uint32]ino{}
	data := map[uint32]map[uint32]dnode{}
	for _, l := range lebs {
		d := u[l.off : l.off+lsz]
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
						data[in] = map[uint32]dnode{}
					}
					if o, ok := data[in][blk]; !ok || sq > o.sq {
						data[in][blk] = dnode{n[48:], binary.LittleEndian.Uint16(n[44:]), binary.LittleEndian.Uint32(n[40:]), sq}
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
	files := map[string][]byte{}
	links := map[string]string{}
	for in, info := range inos {
		if info.mode&0o170000 == 0o120000 {
			if p, ok := pathOf(uint64(in), 0); ok {
				links[p] = info.link
			}
			continue
		}
		if info.mode&0o170000 != 0o100000 || info.size > 512<<20 {
			continue
		}
		p, ok := pathOf(uint64(in), 0)
		if !ok {
			continue
		}
		b := make([]byte, info.size)
		for blk, dn := range data[in] {
			var raw []byte
			switch dn.compr {
			case 0:
				raw = dn.data
			case 1:
				var err error
				raw, err = lzo.Decompress1X(bytes.NewReader(dn.data), len(dn.data), int(dn.size))
				if err != nil {
					return nil, fmt.Errorf("Caddx-Firmware: %s nicht lesbar (lzo)", p)
				}
			case 2:
				var err error
				raw, err = io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(dn.data)), int64(dn.size)+1))
				if err != nil {
					return nil, fmt.Errorf("Caddx-Firmware: %s nicht lesbar (zlib)", p)
				}
			case 3:
				dec, _ := zstd.NewReader(nil)
				var err error
				raw, err = dec.DecodeAll(dn.data, nil)
				dec.Close()
				if err != nil {
					return nil, fmt.Errorf("Caddx-Firmware: %s nicht lesbar (zstd)", p)
				}
			default:
				return nil, fmt.Errorf("Caddx-Firmware: unbekannte Kompression in %s", p)
			}
			if len(raw) != int(dn.size) {
				return nil, fmt.Errorf("Caddx-Firmware: %s beschädigt", p)
			}
			off := int64(blk) * 4096
			if off+int64(len(raw)) > int64(len(b)) {
				if off >= int64(len(b)) {
					continue
				}
				raw = raw[:int64(len(b))-off]
			}
			copy(b[off:], raw)
		}
		files[p] = b
	}
	// symbolic links: point the link's path at the file it names
	for p, target := range links {
		cur := p
		for i := 0; i < 8; i++ {
			t := links[cur]
			if t == "" {
				break
			}
			if strings.HasPrefix(t, "/") {
				cur = strings.TrimPrefix(path.Clean(t), "/")
			} else {
				cur = strings.TrimPrefix(path.Clean("/"+path.Dir(cur)+"/"+t), "/")
			}
			if b, ok := files[cur]; ok {
				files[p] = b
				break
			}
		}
		_ = target
	}
	return files, nil
}

// fetchCached downloads url once into cache (checked by its SHA-256).
func fetchCached(url, want, cache, label string) ([]byte, error) {
	p := filepath.Join(cache, "quellen", want)
	if b, err := os.ReadFile(p); err == nil && sha256hex(b) == want {
		return b, nil
	}
	b, err := get(url)
	if err != nil {
		return nil, fmt.Errorf("%s nicht ladbar (%s): %w", label, url, err)
	}
	if sha256hex(b) != want {
		return nil, fmt.Errorf("%s: Prüfsumme stimmt nicht", label)
	}
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, b, 0o644)
	return b, nil
}
