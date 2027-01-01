// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12.4: the package for the BETAFPV P1, and for the Ascent VRX (without Pro),
// is put together on the user's PC. Our
// release holds only our own part (.pandora-p1); the rest - kernel, device tree
// and the parts of BETAFPV, Caddx and Artosyn - is in fpvOS's public package, which is
// fetched from fpvOS's own release. The result is the very file that was tested,
// bit for bit, or nothing. Format: tools/make-pandora-p1.py.

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"modernc.org/libc"
	"modernc.org/libz"
)

const fpvosBase = "https://github.com/gehee/fpvOS/releases/download/2026.11.beta1/"

type p1BaseFile struct {
	name, sha string
	size      int64
	board     uint32
	base      string // its release, if not fpvosBase
}

// fpvOS's public packages, pinned. Nothing else is ever used as the base.
var p1Bases = map[string]*p1BaseFile{
	"p1-gnd": {name: "fpvos-p1-hd-vrx-2026.11.beta1.fwu", sha: "23fc46a04141e4d501e560a08898504bfc9eeccb7072123f462740cf7f3b53c8", size: 21643203, board: 0x50314744},
	// the P1 HD VRX's package but for the device tree
	"vr04":   {name: "fpvos-vr04-hd-2026.11.beta1.fwu", sha: "e86218aa3b78eb73ae36605e11657fb9b20bbf947b6faf78d159a9dd153ff164", size: 21643133, board: 0x50314744},
	"p1-air": {name: "fpvos-p1-air-2026.11.beta1.fwu", sha: "e46eabd277ce483b05d001adf2098399e05469a6ac205f00ccf3654ca7c7cb35", size: 8626218, board: 1345409867},
	// its system is in a U-Boot image; Caddx's decoder file is in it, as in fpvOS's release
	"avrx": {name: "fpvos-ascent-vrx-2026.11.beta1.fwu", sha: "f2cb51ca5ef009e45c9d11e56976995cb004ab5d9be1e8ddb2e6eac6f52b70ae", size: 19823783, board: 485},
	// Caddx's Ascent Goggles (CX10): fpvOS has no package for them. The Ascent VRX's, with kernel, device tree and
	// panel of our own; board: the base's, the finished package says boardF401
	"cx10": {name: "fpvos-ascent-vrx-2026.11.beta1.fwu", sha: "f2cb51ca5ef009e45c9d11e56976995cb004ab5d9be1e8ddb2e6eac6f52b70ae", size: 19823783, board: 485},
	// the first whose kernel shows a picture on the Pro (fpvOS issue 29); its system is a squashfs, as the P1 AIO's
	"vr04-pro": {name: "fpvos-vr04-hd-pro-2026.12.beta1.fwu", sha: "58681cb2ddb01a0b81d8719eaad9e108d7e5107ef67d85ebdba9178149ba4ad2", size: 18889172, board: 0x50314744,
		base: "https://github.com/gehee/fpvOS/releases/download/2026.12.beta1/"},
	// its system is a squashfs that stays in the flash: manifest version 2
	"p1-aio": {name: "fpvos-p1-aio-2026.12.beta1.fwu", sha: "f0fc2fbd792ae80a960ea9347ceb60de11d2c198e385bd62e03c159029f3ce8a", size: 5789245, board: aioBoard,
		base: "https://github.com/gehee/fpvOS/releases/download/2026.12.beta1/"},
	// never looked at yet, only what GitHub says of them (sky.go)
	"steadydigital": {name: "fpvos-steadydigital-2026.12.beta1.fwu", sha: "1e63c4c690cf51c46fe6a8f776e012d1ffde0051c96f5363201c94ffd601ed64", size: 20326171, board: 21316,
		base: "https://github.com/gehee/fpvOS/releases/download/2026.12.beta1/"},
	"draco": {name: "fpvos-draco-2026.12.beta1.fwu", sha: "97336ca3a43fd931f0339f3ee68235170d46420df3de32a9528e5a094caf14bb", size: 20269174, board: 1146241871,
		base: "https://github.com/gehee/fpvOS/releases/download/2026.12.beta1/"},
}

func (b *p1BaseFile) from() string {
	if v := os.Getenv("PATCHER_FPVOS_BASE"); v != "" { // tests; the checksum decides all the same
		return v + b.name
	}
	if b.base != "" {
		return b.base + b.name
	}
	return fpvosBase + b.name
}

type p1Manifest struct {
	Format  string `json:"format"`
	V       int    `json:"v"`
	Device  string `json:"device"`
	Version string `json:"version"`
	Label   string `json:"label"`
	Name    string `json:"name"`
	Base    p1Sum  `json:"base"`
	Files   []struct {
		Path string `json:"path"`
		Part string `json:"part"`
		p1Sum
		Before string   `json:"base_sha256"`
		Mode   uint32   `json:"mode"`  // v 2, the goggles: a file the base does not have
		Caddx  *p1Caddx `json:"caddx"` // v 2, the goggles: Caddx's file, with the part put in
		From   string   `json:"from"`  // v 3, the P1 Air Unit: no part of ours, a file of fpvOS's second package (p1nt.go)
	} `json:"files"`
	// v 2, the Ascent VRX: the same kernel for every version, with our updater in it
	Kernel *struct {
		Part string `json:"part"`
		p1Sum
		Before string `json:"base_sha256"`
	} `json:"kernel"`
	Dtb *struct { // v 2, the goggles
		Part string `json:"part"`
		p1Sum
	} `json:"dtb"`
	Remove []string `json:"remove"`
	Splice struct { // v 2, the P1 AIO: the squashfs is ours[:96] + the base's[96:keep] + our tail
		Section     string
		Keep        int64
		Cut         []int64 // from, to: a file of the base's left out of that, or nothing
		Super, Tail struct {
			Part string `json:"part"`
			p1Sum
		}
	} `json:"splice"`
	// v 2, the VR04 HD Pro: a package to go in first, in the format of fpvOS 2026.11 (p1Bridge)
	Bridge *struct {
		Part string `json:"part"`
		p1Sum
	} `json:"bridge"`
	// p1-air: the cameras this package runs with (p1cam.go). Only a package whose firmware also
	// writes /run/pandora/camera names them, here or in /etc/pandora-cameras (p1FwuCams). Neither: the
	// SC231AI, and nothing to read afterwards.
	Cameras []string `json:"cameras"`
	// v 3, the P1 Air Unit: fpvOS's second package, and the time the new files are given
	More  *p1Sum `json:"more"`
	MTime uint32 `json:"mtime"`
	Out   p1Sum  `json:"out"`
	parts map[string][]byte
	image []byte // Caddx's image for the goggles: p1Finish takes it from Caddx's zip
	more  []byte // fpvOS's second package, as p1Finish has fetched it
}

// p1Caddx: a file inside Caddx's image of the goggles. It is Caddx's, so our release holds only
// what goes into it and where; Size and SHA are those of the file as Caddx has it.
type p1Caddx struct {
	Member, Partition, File string
	ImageSize               int64  `json:"image_size"`
	ImageSHA                string `json:"image_sha256"`
	Insert                  int
	Edits                   []p1Edit // the few words that are changed in it, in order; places as in Caddx's file
	p1Sum
}

// p1Edit: [place, how many bytes go, the text for them]
type p1Edit struct {
	At, Cut int
	Put     string
}

func (e *p1Edit) UnmarshalJSON(b []byte) error {
	var l []json.RawMessage
	if json.Unmarshal(b, &l) != nil || len(l) != 3 || json.Unmarshal(l[0], &e.At) != nil || json.Unmarshal(l[1], &e.Cut) != nil || json.Unmarshal(l[2], &e.Put) != nil {
		return errP1Damaged
	}
	return nil
}

// grown: how much longer our bytes and the edits make Caddx's file; false if they do not fit into it.
func (c *p1Caddx) grown(ours int) (int64, bool) {
	n, end := ours, 0
	for _, e := range c.Edits {
		if e.At < end || e.Cut < 0 || int64(e.At)+int64(e.Cut) > c.Size || c.Insert > e.At && c.Insert < e.At+e.Cut {
			return 0, false
		}
		n, end = n+len(e.Put)-e.Cut, e.At+e.Cut
	}
	return int64(n), c.Insert > 0 && int64(c.Insert) < c.Size
}

type p1Sum struct {
	Name string `json:"name,omitempty"`
	Size int64  `json:"size"`
	SHA  string `json:"sha256"`
}

const p1PartMax = 64 << 20

var errP1Damaged = errors.New("Die PandoraOS-Datei ist beschädigt.")

func p1ReadManifest(p string) (*p1Manifest, error) {
	z, err := zip.OpenReader(p)
	if err != nil {
		return nil, errP1Damaged
	}
	defer z.Close()
	files := map[string][]byte{}
	var sum int64
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			return nil, errP1Damaged
		}
		b, err := io.ReadAll(io.LimitReader(r, p1PartMax))
		r.Close()
		if sum += int64(len(b)); err != nil || sum >= p1PartMax || files[f.Name] != nil {
			return nil, errP1Damaged
		}
		files[f.Name] = b
	}
	m := &p1Manifest{parts: files}
	if json.Unmarshal(files["manifest.json"], m) != nil || m.Format != "pandora-p1" {
		return nil, errP1Damaged
	}
	// v 2 means something of its own to each device: the P1 AIO's system is a squashfs
	// (splice), an Ascent VRX's package may bring its kernel. v 3 is the P1 Air Unit's for both
	// cameras; every patcher before it sends the user to a newer one. The other P1s know only v 1.
	if aio := p1Spliced(m.Device); m.V != 1 && m.V != 2 && (m.V != 3 || m.Device != "p1-air") || aio && m.V != 2 || m.V == 2 && !aio && m.Device != "avrx" && m.Device != "cx10" {
		return nil, errors.New("Diese PandoraOS-Datei braucht einen neueren Patcher.")
	}
	base := p1Bases[m.Device]
	if base == nil || m.Base.SHA != base.sha {
		return nil, errors.New("Diese PandoraOS-Datei braucht einen neueren Patcher.")
	}
	if !regexp.MustCompile(`^PandoraOS-[\w.-]+\.fwu$`).MatchString(m.Name) || !strings.HasPrefix(m.Label, "PandoraOS ") || len(m.Label) > 63 || len(m.Out.SHA) != 64 {
		return nil, errP1Damaged
	}
	if err := m.camerasOK(); err != nil {
		return nil, err
	}
	if m.Device == "p1-air" {
		if err := m.airOK(); err != nil {
			return nil, err
		}
		return m, nil
	}
	if p1Spliced(m.Device) {
		s := &m.Splice
		for _, x := range []struct {
			part string
			p1Sum
		}{{s.Super.Part, s.Super.p1Sum}, {s.Tail.Part, s.Tail.p1Sum}} {
			if b, ok := files[x.part]; !ok || int64(len(b)) != x.Size || sha256hex(b) != x.SHA {
				return nil, errP1Damaged
			}
		}
		if m.Kernel != nil || s.Section != aioNames[2] || s.Super.Size != 96 || s.Keep <= 96 {
			return nil, errP1Damaged
		}
		if c := s.Cut; len(c) != 0 && (len(c) != 2 || c[0] < 96 || c[1] < c[0] || s.Keep < c[1]) {
			return nil, errP1Damaged
		}
		if b := m.Bridge; (b != nil) != (m.Device == "vr04-pro") || b != nil && len(files[b.Part]) == 0 {
			return nil, errP1Damaged
		}
		return m, nil
	}
	goggles := m.Device == "cx10"
	for _, f := range m.Files {
		b, ok := files[f.Part]
		if c := f.Caddx; ok && c != nil {
			if n, fits := c.grown(len(b)); !goggles || m.caddx() != c || c.Member != caddxGogglesMember || c.ImageSHA != caddxGogglesSHA || !fits || c.Size+n != f.Size {
				return nil, errP1Damaged
			}
			continue // the sum is checked once Caddx's file is there
		}
		if !ok || int64(len(b)) != f.Size || sha256hex(b) != f.SHA || f.Mode != 0 && (!goggles || f.Mode != 0o100644 && f.Mode != 0o100755) {
			return nil, errP1Damaged
		}
	}
	if d := m.Dtb; (d != nil) != goggles || goggles && (m.caddx() == nil || int64(len(files[d.Part])) != d.Size || d.Size == 0 || sha256hex(files[d.Part]) != d.SHA) {
		return nil, errP1Damaged
	}
	if k := m.Kernel; (k != nil) != (m.V == 2) || k != nil && (m.Device != "avrx" && !goggles || int64(len(files[k.Part])) != k.Size || k.Size == 0 || sha256hex(files[k.Part]) != k.SHA) {
		return nil, errP1Damaged
	}
	return m, nil
}

// caddx: the one file of a package that needs Caddx's image, or nil.
func (m *p1Manifest) caddx() *p1Caddx {
	for _, f := range m.Files {
		if f.Caddx != nil {
			return f.Caddx
		}
	}
	return nil
}

// fill: Caddx's own file out of its image, with ours put in at the place for it and the edits made.
func (c *p1Caddx) fill(image, ours []byte) ([]byte, error) {
	if int64(len(image)) != c.ImageSize || sha256hex(image) != c.ImageSHA {
		return nil, errors.New("die Brillen-Firmware in der Caddx-ZIP ist nicht die erwartete")
	}
	raw, err := otraPart(image, c.Partition)
	if err != nil {
		return nil, err
	}
	u, err := openUBIFS(memBlob(raw))
	if err != nil {
		return nil, err
	}
	b, err := u.file(c.File)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) != c.Size || sha256hex(b) != c.SHA {
		return nil, errors.New("die Brillen-Firmware in der Caddx-ZIP ist nicht die erwartete")
	}
	return c.put(b, ours), nil
}

// put: theirs with the edits made and ours in its place (grown has checked them).
func (c *p1Caddx) put(b, ours []byte) []byte {
	var out []byte
	at, put := 0, false
	for _, e := range append(slices.Clone(c.Edits), p1Edit{At: len(b)}) {
		if !put && c.Insert <= e.At {
			out, at, put = slices.Concat(out, b[at:c.Insert], ours), c.Insert, true
		}
		out, at = append(append(out, b[at:e.At]...), e.Put...), e.At+e.Cut
	}
	return out
}

// The goggles' own number in the package, and the name of their device tree.
const (
	boardF401 = 401
	dtbF401   = "ascent-f401.dtb"
)

type fwuPart struct {
	head  [104]byte // name 32, length, SHA-256 in hex 64, flags
	bytes []byte
}

func (p *fwuPart) set(b []byte) {
	p.bytes = b
	binary.LittleEndian.PutUint32(p.head[32:], uint32(len(b)))
	copy(p.head[36:100], sha256hex(b))
}

const fwuHead = 512

func fwuParse(b []byte, board uint32) ([]*fwuPart, error) {
	bad := errors.New("Die Grunddatei von fpvOS ist nicht die erwartete.")
	le := binary.LittleEndian
	if len(b) < fwuHead || string(b[:8]) != "FPVOSUP1" || le.Uint32(b[8:]) != 1 || le.Uint32(b[12:]) != board || int(le.Uint32(b[16:])) != len(b) || le.Uint32(b[20:]) != 3 {
		return nil, bad
	}
	h := append([]byte(nil), b[:fwuHead]...)
	le.PutUint32(h[508:], 0)
	if crc32.ChecksumIEEE(h) != le.Uint32(b[508:]) {
		return nil, bad
	}
	var out []*fwuPart
	o := fwuHead
	for i := 0; i < 3; i++ {
		p := &fwuPart{}
		copy(p.head[:], b[96+104*i:])
		n := int(le.Uint32(p.head[32:]))
		if n <= 0 || n > len(b)-o || sha256hex(b[o:o+n]) != string(p.head[36:100]) {
			return nil, bad
		}
		p.bytes = b[o : o+n]
		o += n
		out = append(out, p)
	}
	if o != len(b) {
		return nil, bad
	}
	return out, nil
}

type cpioFile struct {
	name string
	h    [13]uint32 // ino mode uid gid nlink mtime size maj min rmaj rmin namesize check
	data []byte
}

func cpioRead(b []byte) ([]*cpioFile, error) {
	bad := errors.New("Das System in der Grunddatei ist nicht lesbar.")
	var out []*cpioFile
	for o := 0; ; {
		if o+110 > len(b) || string(b[o:o+6]) != "070701" {
			return nil, bad
		}
		f := &cpioFile{}
		for i := range f.h {
			v, err := strconv.ParseUint(string(b[o+6+8*i:o+14+8*i]), 16, 32)
			if err != nil {
				return nil, bad
			}
			f.h[i] = uint32(v)
		}
		ne := o + 110 + int(f.h[11])
		d := (ne + 3) &^ 3
		if f.h[11] == 0 || d > len(b) || d+int(f.h[6]) > len(b) {
			return nil, bad
		}
		f.name, f.data = string(b[o+110:ne-1]), b[d:d+int(f.h[6])]
		out = append(out, f)
		if f.name == "TRAILER!!!" {
			return out, nil
		}
		o = (d + int(f.h[6]) + 3) &^ 3
	}
}

func cpioWrite(l []*cpioFile) []byte {
	var w bytes.Buffer
	pad := func(n int) {
		for w.Len()%n != 0 {
			w.WriteByte(0)
		}
	}
	for _, f := range l {
		h := f.h
		h[6], h[11] = uint32(len(f.data)), uint32(len(f.name)+1)
		w.WriteString("070701")
		for _, v := range h {
			fmt.Fprintf(&w, "%08X", v)
		}
		w.WriteString(f.name)
		w.WriteByte(0)
		pad(4)
		w.Write(f.data)
		pad(4)
	}
	pad(512)
	return w.Bytes()
}

// p1Assemble: the finished package. prog reports the packing, the long part of it.
func p1Assemble(m *p1Manifest, base []byte, prog func(done, total int64)) ([]byte, error) {
	b := p1Bases[m.Device]
	if sha256hex(base) != b.sha {
		return nil, errors.New("Die Grunddatei von fpvOS ist nicht die erwartete.")
	}
	parts, err := fwuParse(base, b.board)
	if err != nil {
		return nil, err
	}
	if k := m.Kernel; k != nil {
		if m.Device == "avrx" && sha256hex(parts[0].bytes) != k.Before {
			return nil, errP1Damaged
		}
		parts[0].set(m.parts[k.Part])
	}
	if d := m.Dtb; d != nil {
		clear(parts[1].head[:32])
		copy(parts[1].head[:32], dtbF401)
		parts[1].set(m.parts[d.Part])
	}
	root, uboot := parts[2].bytes, []byte(nil)
	if p1Spliced(m.Device) {
		s := m.Splice
		if s.Keep > int64(len(root)) {
			return nil, errP1Damaged
		}
		cut := []int64{s.Keep, s.Keep}
		if len(s.Cut) == 2 {
			cut = s.Cut
		}
		parts[2].set(slices.Concat(m.parts[s.Super.Part], root[96:cut[0]], root[cut[1]:s.Keep], m.parts[s.Tail.Part]))
		return p1Pack(m, base, parts)
	}
	if m.Device == "avrx" || m.Device == "cx10" {
		if uboot, root, err = ubootOpen(root); err != nil {
			return nil, err
		}
	}
	zr, err := gzip.NewReader(bytes.NewReader(root))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(zr, 256<<20))
	if err != nil {
		return nil, err
	}
	files, err := cpioRead(raw)
	if err != nil {
		return nil, err
	}
	at := map[string]*cpioFile{}
	ino := uint32(0)
	for _, f := range files {
		if at[f.name] != nil {
			return nil, errP1Damaged
		}
		at[f.name] = f
		ino = max(ino, f.h[0])
	}
	var more map[string][]byte
	if m.More != nil {
		if more, err = m.takeMore(); err != nil {
			return nil, err
		}
	}
	for _, n := range m.Files {
		f := at[n.Path]
		if n.Mode != 0 { // a new one: before the last entry, which ends the archive
			if f != nil {
				return nil, errP1Damaged
			}
			ino++
			f = &cpioFile{name: n.Path, h: files[0].h, data: m.parts[n.Part]}
			f.h[0], f.h[1], f.h[2], f.h[3], f.h[4], f.h[9], f.h[10], f.h[12] = ino, n.Mode, 0, 0, 1, 0, 0, 0
			if m.V == 3 {
				f.h[5] = m.MTime
			}
			if n.Mode>>12 == 4 {
				f.h[4] = 2 // an empty directory's
			}
			if n.From != "" {
				f.data = more[n.Path]
			}
			at[f.name] = f
			files = slices.Insert(files, len(files)-1, f)
			continue
		}
		if f == nil || f.h[1]>>12 != 8 || f.h[4] != 1 || sha256hex(f.data) != n.Before {
			return nil, errP1Damaged
		}
		f.data = m.parts[n.Part]
		if n.Caddx != nil {
			if f.data, err = n.Caddx.fill(m.image, f.data); err != nil {
				return nil, err
			}
			if int64(len(f.data)) != n.Size || sha256hex(f.data) != n.SHA {
				return nil, errP1Damaged
			}
		}
	}
	gone := map[string]bool{}
	for _, n := range m.Remove {
		if at[n] == nil || gone[n] || n == "TRAILER!!!" {
			return nil, errP1Damaged
		}
		gone[n] = true
	}
	keep := files[:0]
	for _, f := range files {
		if !gone[f.name] {
			keep = append(keep, f)
		}
	}
	z, err := gzip9(cpioWrite(keep), prog)
	if err != nil {
		return nil, err
	}
	if uboot != nil {
		z = ubootClose(uboot, z)
	}
	parts[2].set(z)
	return p1Pack(m, base, parts)
}

// p1Spliced: the unit's system is a squashfs that is put together from pieces (manifest version 2).
func p1Spliced(board string) bool {
	return board == aioBoardRe || board == "vr04-pro" || skyBoards[board]
}

// p1Bridge: what goes into a VR04 HD Pro before the real package. The installer that is loaded into a
// stock unit's memory (fpvOS 2026.11) takes only a rootfs.cpio.gz. So first the Pro's own kernel and
// device tree with an empty system: it starts into the installer inside that kernel, which takes the rest.
func p1Bridge(m *p1Manifest, base []byte) ([]byte, error) {
	b := p1Bases[m.Device]
	if m.Bridge == nil || sha256hex(base) != b.sha {
		return nil, errP1Damaged
	}
	parts, err := fwuParse(base, b.board)
	if err != nil {
		return nil, err
	}
	clear(parts[2].head[:32])
	copy(parts[2].head[:32], "rootfs.cpio.gz")
	parts[2].set(m.parts[m.Bridge.Part])
	n := *m
	n.Label, n.Out = "PandoraOS bridge", m.Bridge.p1Sum
	return p1Pack(&n, base, parts)
}

// p1Pack: the finished parts under fpvOS's header with our label; the very file that was tested, or an error.
func p1Pack(m *p1Manifest, base []byte, parts []*fwuPart) ([]byte, error) {
	size := fwuHead
	for _, p := range parts {
		size += len(p.bytes)
	}
	out := make([]byte, fwuHead, size) // not from the manifest: a damaged one must end in the error below
	copy(out, base[:fwuHead])
	for i, p := range parts {
		copy(out[96+104*i:], p.head[:])
	}
	le := binary.LittleEndian
	le.PutUint32(out[16:], uint32(size))
	if m.Device == "cx10" {
		le.PutUint32(out[12:], boardF401)
	}
	clear(out[24:88])
	copy(out[24:88], m.Label)
	le.PutUint32(out[508:], 0)
	le.PutUint32(out[508:], crc32.ChecksumIEEE(out[:fwuHead]))
	for _, p := range parts {
		out = append(out, p.bytes...)
	}
	if int64(len(out)) != m.Out.Size || sha256hex(out) != m.Out.SHA {
		return nil, errors.New("Die zusammengebaute Firmware stimmt nicht Bit für Bit mit der geprüften überein. Es wird nichts installiert. Bitte im Discord melden.")
	}
	return out, nil
}

// The U-Boot image around the Ascent VRX's system: 64 bytes, its own CRC at 4,
// the length of what follows at 12, the CRC of that at 24.
func ubootOpen(b []byte) (head, data []byte, err error) {
	be := binary.BigEndian
	if len(b) > 64 {
		head, data = append([]byte(nil), b[:64]...), b[64:]
		sum := be.Uint32(head[4:])
		clear(head[4:8])
		if be.Uint32(head) == 0x27051956 && be.Uint32(head[12:]) == uint32(len(data)) && be.Uint32(head[24:]) == crc32.ChecksumIEEE(data) && sum == crc32.ChecksumIEEE(head) {
			return head, data, nil
		}
	}
	return nil, nil, errors.New("Das System in der Grunddatei ist nicht lesbar.")
}

func ubootClose(head, data []byte) []byte {
	be := binary.BigEndian
	be.PutUint32(head[12:], uint32(len(data)))
	be.PutUint32(head[24:], crc32.ChecksumIEEE(data))
	clear(head[4:8])
	be.PutUint32(head[4:], crc32.ChecksumIEEE(head))
	return append(head, data...)
}

// gzip9: what Python's gzip.compress(b, 9, mtime=0) writes, byte for byte. The
// head is written here: zlib would put the system it runs on into it.
func gzip9(in []byte, prog func(done, total int64)) ([]byte, error) {
	bad := errors.New("die Firmware ließ sich nicht packen")
	tls := libc.NewTLS()
	defer tls.Close()
	const chunk = 1 << 20
	n := int(unsafe.Sizeof(libz.Tz_stream{}))
	strm := libc.Xcalloc(tls, 1, uint64(n))
	cin := libc.Xmalloc(tls, uint64(len(in)+1))
	cout := libc.Xmalloc(tls, chunk)
	if strm == 0 || cin == 0 || cout == 0 {
		return nil, errors.New("zu wenig Arbeitsspeicher frei")
	}
	defer libc.Xfree(tls, strm)
	defer libc.Xfree(tls, cin)
	defer libc.Xfree(tls, cout)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(cin)), len(in)), in)
	if libz.XdeflateInit2_(tls, strm, 9, 8, -15, 8, 0, libz.XzlibVersion(tls), int32(n)) != 0 {
		return nil, bad
	}
	defer libz.XdeflateEnd(tls, strm)
	s := (*libz.Tz_stream)(unsafe.Pointer(strm))
	s.Fnext_in, s.Favail_in = cin, uint32(len(in))
	out := bytes.NewBuffer([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 2, 3})
	for {
		s.Fnext_out, s.Favail_out = cout, chunk
		rc := libz.Xdeflate(tls, strm, 4) // Z_FINISH
		if rc != 0 && rc != 1 {
			return nil, bad
		}
		out.Write(unsafe.Slice((*byte)(unsafe.Pointer(cout)), chunk-int(s.Favail_out)))
		prog(int64(len(in))-int64(s.Favail_in), int64(len(in)))
		if rc == 1 {
			break
		}
	}
	runtime.KeepAlive(s)
	return binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(out.Bytes(), crc32.ChecksumIEEE(in)), uint32(len(in))), nil
}

// ------------------------------------------------------------- the page --

func besideUs() string {
	if d := os.Getenv("PATCHER_BESIDE"); d != "" { // tests
		return d
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

var p1End = map[string]string{"p1-gnd": "-P1-HD-VRX", "vr04": "-VR04-HD", "vr04-pro": "-VR04-HD-Pro", "p1-air": "-P1-Air", "p1-aio": "-P1-AIO",
	"avrx": "-AscentVRX", "cx10": "-AscentGoggles", "cx10-watch": "-AscentGoggles-Spectator", "steadydigital": "-SteadyDigital", "draco": "-Draco"}

// The first test versions for the Ascent VRX (1.8-avrx1 to 3) never start on it: not offered, not taken.
const deadAvrx = "1.8-avrx"

var errDeadAvrx = errors.New("Diese alte Testversion startet auf dem Ascent VRX nicht. Bitte die aktuelle Version nehmen.")

// p1Local: a package next to the patcher, for test builds: ours (.pandora-p1) or a finished .fwu.
func p1Local(board string) []Option {
	var out []Option
	for _, ext := range []string{".pandora-p1", ".fwu"} {
		l, _ := filepath.Glob(filepath.Join(besideUs(), "PandoraOS-*"+p1End[board]+ext))
		for _, p := range l {
			if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && !strings.Contains(filepath.Base(p), deadAvrx) {
				out = append(out, Option{File: filepath.Base(p), Size: st.Size(), Beta: true, Local: true})
			}
		}
	}
	return out
}

var p1Built = map[string]string{} // board, or watchKey -> the finished package; under mu

// p1Watch: is this the label of the goggles' spectator mode?
func p1Watch(label string) bool { return strings.HasSuffix(label, " Spectator") }

// p1RightKind: a package for the goggles is of the kind it was chosen as. Its name is not enough: the spectator mode
// under a normal name would go on as an update.
func p1RightKind(what, src string) error {
	if p1Dev(what) != "cx10" {
		return nil
	}
	label := ""
	if strings.HasSuffix(strings.ToLower(src), ".fwu") {
		f, err := os.Open(src)
		if err != nil {
			return err
		}
		defer f.Close()
		b := make([]byte, 88) // label: 24 to 88
		if _, err := io.ReadFull(f, b); err != nil {
			return errP1Damaged
		}
		label, _, _ = strings.Cut(string(b[24:]), "\x00")
	} else {
		m, err := p1ReadManifest(src)
		if err != nil {
			return err
		}
		label = m.Label
	}
	switch {
	case p1Watch(label) && what != watchKey:
		return errors.New("Diese Datei enthält den Zuschauermodus und ist kein normales Update. Es wird nichts installiert.")
	case !p1Watch(label) && what == watchKey:
		return errors.New("Diese Datei enthält nicht den Zuschauermodus. Es wird nichts installiert.")
	}
	return nil
}

// p1Finish: src (ours) -> the finished package in the cache.
func p1Finish(j *Job, board, src string) error {
	if err := lockedErr(board); err != nil {
		return err
	}
	say := func(art, text string) {
		setJob(j, func(j *Job) { j.Art, j.Text, j.Done, j.Total = art, text, 0, 0 })
	}
	prog := func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) }
	if strings.Contains(filepath.Base(src), deadAvrx) {
		return errDeadAvrx
	}
	if strings.HasSuffix(strings.ToLower(src), ".fwu") { // finished already: the page checks it like any
		cams, err := p1FileCams(board, src)
		if err != nil {
			return err
		}
		mu.Lock()
		p1Built[board] = src
		p1Cams[board] = cams
		mu.Unlock()
		return nil
	}
	say("pruefen", "Prüfe die PandoraOS-Datei")
	m, err := p1ReadManifest(src)
	if err != nil {
		return err
	}
	if m.Device != p1Dev(board) {
		return errors.New("Diese PandoraOS-Datei ist für ein anderes Gerät.")
	}
	out := filepath.Join(cacheDir(), "gebaut", m.Out.SHA[:16], m.Name)
	bridge := ""
	if m.Bridge != nil {
		bridge = p1BridgeOf(out)
	}
	if sha256File(out) != m.Out.SHA || bridge != "" && sha256File(bridge) != m.Bridge.SHA {
		fetch := func(b *p1BaseFile, text string) ([]byte, error) {
			dst := filepath.Join(cacheDir(), "fpvos", b.name)
			if near := filepath.Join(besideUs(), b.name); sha256File(near) == b.sha {
				dst = near
			} else {
				say("laden", text)
				if err := fetchFile(b.from(), dst, b.sha, b.size, prog); err != nil {
					return nil, err
				}
			}
			return os.ReadFile(dst)
		}
		base, err := fetch(p1Bases[p1Dev(board)], loadFpvos)
		if err != nil {
			return err
		}
		if m.More != nil {
			if m.more, err = fetch(p1Bases[p1NtBase], loadP1Nt); err != nil {
				return err
			}
		}
		if m.caddx() != nil {
			if m.image, err = caddxGoggles(j, func(d, t int64) {
				setJob(j, func(j *Job) { j.Art, j.Text, j.Done, j.Total = "laden", loadCaddx10, d, t })
			}); err != nil {
				return err
			}
		}
		say("bauen", "Baue die Firmware zusammen")
		fw, err := p1Assemble(m, base, prog)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if bridge != "" {
			b, err := p1Bridge(m, base)
			if err != nil {
				return err
			}
			if err := os.WriteFile(bridge, b, 0o644); err != nil {
				return err
			}
		}
		if err := os.WriteFile(out+".part", fw, 0o644); err != nil {
			return err
		}
		os.Remove(out)
		if err := os.Rename(out+".part", out); err != nil {
			return err
		}
	}
	say("pruefen", "Prüfe die fertige Firmware")
	if sha256File(out) != m.Out.SHA || bridge != "" && sha256File(bridge) != m.Bridge.SHA {
		return errors.New("Die fertige Firmware ließ sich nicht fehlerfrei auf dem PC speichern. Es wird nichts installiert.")
	}
	cams := m.Cameras
	if cams == nil { // or the firmware itself says it
		if cams, err = p1FileCams(board, out); err != nil {
			return err
		}
	}
	mu.Lock()
	p1Built[board] = out
	p1Cams[board] = cams
	mu.Unlock()
	return nil
}

// p1BridgeOf: where the bridge of a finished package lies, next to it.
func p1BridgeOf(fwu string) string { return strings.TrimSuffix(fwu, ".fwu") + "-Bruecke" }

// /api/p1/build {board, tag, file}: the version chosen in the page. tag: a
// release; file alone: one next to the patcher. watch: the goggles' spectator mode. Touches no device.
func apiP1Build(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Board, Tag, File string
		Watch            bool
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if p1Bases[q.Board] == nil || q.Watch && q.Board != "cx10" {
		return nil, errors.New("unbekanntes Gerät")
	}
	if err := lockedErr(q.Board); err != nil {
		return nil, err
	}
	kind := q.Board
	if q.Watch {
		kind = watchKey
	}
	mu.Lock()
	defer mu.Unlock()
	src := ""
	var rl *Release
	var a *Asset
	if q.Tag == "" {
		if !beta.Load() { // test builds
			return nil, errBetaOff
		}
		for _, o := range p1Local(kind) {
			if o.File == q.File {
				src = filepath.Join(besideUs(), o.File)
			}
		}
		if src == "" {
			return nil, errors.New("diese Datei liegt nicht mehr neben dem Patcher")
		}
	} else {
		var err error
		if rl, a, err = pickRelease(kind, q.Tag); err != nil {
			return nil, err
		}
	}
	what := "Lade PandoraOS für das P1"
	if q.Board == "avrx" {
		what = "Lade PandoraOS für den Ascent VRX"
	}
	if skyBoards[q.Board] {
		what = "Lade PandoraOS für das Gerät"
	}
	if q.Board == "cx10" {
		what = "Lade PandoraOS für die Ascent Goggles"
	}
	j, old, err := startLoad("p1build "+kind+" "+q.Tag+" "+q.File, "p1build", what)
	if err != nil || old {
		return j.copied(), err
	}
	j.Art = "laden"
	delete(p1Built, kind)
	go func() {
		var err error
		if src == "" {
			src, err = rl.download(a, cacheDir(), func(d, t int64) { setJob(j, func(j *Job) { j.Done, j.Total = d, t }) })
		}
		if err == nil {
			err = p1RightKind(kind, src)
		}
		if err == nil {
			err = p1Finish(j, kind, src)
		}
		finishJob(j, err)
	}()
	return j.copied(), nil
}

// uploadP1: /api/upload?what=p1&board=: a .pandora-p1 of the user's own.
func uploadP1(w http.ResponseWriter, r *http.Request, name string) (func() (any, error), error) {
	board := r.URL.Query().Get("board")
	if p1Bases[board] == nil || !strings.HasSuffix(strings.ToLower(name), ".pandora-p1") {
		return nil, errors.New("unbekanntes Gerät")
	}
	if err := lockedErr(board); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, p1PartMax))
	if err != nil {
		return nil, fmt.Errorf("Datei nicht übernommen: %w", err)
	}
	dir := filepath.Join(cacheDir(), "eigene", board)
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, "eigene.pandora-p1")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		return nil, err
	}
	return func() (any, error) {
		j, err := startJob("p1build", "Prüfe die PandoraOS-Datei")
		if err != nil {
			return nil, err
		}
		delete(p1Built, board)
		go func() { finishJob(j, p1Finish(j, board, p)) }()
		return j.copied(), nil
	}, nil
}

// /api/p1/firmware?board=[&bridge=1][&watch=1]: what was built last. The page checks it as it checks any file.
func apiP1Firmware(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := lockedErr(r.URL.Query().Get("board")); err != nil {
		return nil, err
	}
	kind := r.URL.Query().Get("board")
	if kind == "cx10" && r.URL.Query().Get("watch") != "" {
		kind = watchKey
	}
	mu.Lock()
	p, cams := p1Built[kind], p1Cams[kind]
	mu.Unlock()
	if p == "" {
		return nil, errors.New("Die Firmware ist noch nicht gebaut.")
	}
	if r.URL.Query().Get("bridge") != "" {
		p = p1BridgeOf(p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-File-Name", filepath.Base(p))
	if kind == "p1-air" && len(cams) > 0 {
		w.Header().Set("X-Cameras", strings.Join(cams, ","))
	}
	w.Write(b)
	return nil, nil
}
