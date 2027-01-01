// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// The HGLRC Draco VRX refuses fpvOS's installer on some units with one line that names no reason.
// This reads what that check looks at (fpvOS, backends/skyzone-steadydigital: storage.c p1_gpt_read,
// layout.h sd_layout) and says which part differs. READ ONLY: tools/draco-diag.sh opens nothing for
// writing. The text is built from single values, never from what the unit sent as it is.

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed tools/draco-diag.sh
var dracoDiagSh string

// dracoAsk: replaced by the tests.
var dracoAsk = func() (string, error) { return unitShFor(skyVidSh+dracoDiagSh, time.Minute, 180*time.Second) } // 18 s on the test bench, 109 under load; Windows may take long over the unit's network

const dracoPage = 2048

var dracoParts = []struct {
	name        string
	start, size uint64
}{{"vendor", 0x180000, 0x80000}, {"factory", 0x200000, 0x600000}, {"env0", 0x800000, 0x60000}, {"env1", 0x860000, 0x60000},
	{"uboot0", 0x8c0000, 0xc0000}, {"uboot1", 0x980000, 0xc0000}, {"kernel0", 0xa40000, 0x600000}, {"kernel1", 0x1040000, 0x600000},
	{"dtb0", 0x1640000, 0x60000}, {"dtb1", 0x16a0000, 0x60000}, {"userapp0", 0x1700000, 0x2d00000}, {"userapp1", 0x4400000, 0x2d00000},
	{"usr_data", 0x7100000, 0x600000}, {"usr_log", 0x7700000, 0x600000}}

var (
	dracoMtdRe   = regexp.MustCompile(`^mtd (mtd\d+) ([A-Za-z0-9_-]{1,36}) ((?:[0-9?]+ ){7})$`)
	dracoSumRe   = regexp.MustCompile(`^sum (kernel[01]|dtb[01]) ([0-9a-f]{64}|\?) empty (yes|no)$`)
	dracoModelRe = regexp.MustCompile(`^model ([A-Za-z0-9 ,()-]{1,64})$`)
	dracoEccRe   = regexp.MustCompile(`^ecc ([abc]) (\d+)$`)
	// the kernel's own sentences about the chip, nothing else of its log
	dracoChipRe = regexp.MustCompile(`([A-Za-z]+ SPI NAND was found|\d+ MiB, block size: \d+ KiB, page size: \d+, OOB size: \d+|unknown raw ID [0-9a-f]+|[Bb]ad eraseblock \d+ at 0x[0-9a-f]+|(?:Manufacturer ID: 0x[0-9a-f]+, Chip ID: 0x[0-9a-f]+))`)
	dracoSaidRe = regexp.MustCompile(`[^A-Za-z0-9 ./:(),'-]`)
)

// dracoGpt: one record's values, and why the installer would not take it.
func dracoGpt(w *strings.Builder, g []byte) (why []string) {
	le, h := binary.LittleEndian, g[512:604]
	no := func(f string, a ...any) { why = append(why, fmt.Sprintf(f, a...)) }
	if string(h[:8]) != "EFI PART" {
		fmt.Fprintln(w, "  no partition table here")
		return []string{"no partition table"}
	}
	c := append([]byte{}, h...)
	copy(c[16:20], []byte{0, 0, 0, 0})
	hOk, tOk := crc32.ChecksumIEEE(c) == le.Uint32(h[16:]), crc32.ChecksumIEEE(g[1024:1024+16384]) == le.Uint32(h[88:])
	fmt.Fprintf(w, "  header CRC ok: %v, table CRC ok: %v, number (offset 20): %d\n", hOk, tOk, le.Uint32(h[20:]))
	if !hOk {
		no("header CRC wrong")
	}
	if !tOk {
		no("table CRC wrong")
	}
	for _, f := range []struct {
		name      string
		got, want uint64
	}{{"revision", uint64(le.Uint32(h[8:])), 0x10000}, {"header size", uint64(le.Uint32(h[12:])), 92}, {"own LBA", le.Uint64(h[24:]), 1},
		{"backup LBA", le.Uint64(h[32:]), 0x3f7ff}, {"first usable LBA", le.Uint64(h[40:]), 0xc00}, {"last usable LBA", le.Uint64(h[48:]), 0x3f7de},
		{"table LBA", le.Uint64(h[72:]), 2}, {"entries", uint64(le.Uint32(h[80:])), 128}, {"entry size", uint64(le.Uint32(h[84:])), 128}} {
		fmt.Fprintf(w, "  %s: %#x\n", f.name, f.got)
		if f.got != f.want {
			no("%s is %#x, known Draco %#x", f.name, f.got, f.want)
		}
	}
	kinds := map[string]int{}
	found, active := map[string]bool{}, ""
	for i := 0; i < 128; i++ {
		e := g[1024+128*i:][:128]
		if bytes.Count(e, []byte{0}) == 128 {
			continue
		}
		kinds["type "+guidKind(e[:16])]++
		kinds["partition "+guidKind(e[16:32])]++
		name := ""
		for j := 56; j < 128 && (e[j] != 0 || e[j+1] != 0); j += 2 {
			if r := rune(le.Uint16(e[j:])); r < 128 && (r == '_' || r == '-' || r >= '0' && r <= '9' || r|32 >= 'a' && r|32 <= 'z') {
				name += string(r)
			} else {
				name += "?"
			}
		}
		start, end, attr := le.Uint64(e[32:]), le.Uint64(e[40:]), le.Uint64(e[48:])
		fmt.Fprintf(w, "  %3d %-10s %#8x - %#8x attribute %#x\n", i, name, start, end, attr)
		known := false
		for j, p := range dracoParts {
			if p.name != name {
				continue
			}
			known = true
			if found[name] {
				no("%s is there twice", name)
			}
			found[name] = true
			if start != p.start/512 || end != (p.start+p.size)/512-1 {
				no("%s lies elsewhere", name)
			}
			pair := j >= 2 && j <= 11
			if pair && attr&^(1<<47) != 0 || !pair && attr != 1<<47 {
				no("%s has another attribute", name)
			}
			if pair && attr != 0 {
				active += name[len(name)-1:]
			}
		}
		if !known {
			no("unknown partition %s", name)
		}
	}
	for _, p := range dracoParts {
		if !found[p.name] {
			no("%s is missing", p.name)
		}
	}
	fmt.Fprintf(w, "  GUIDs (only their kind): disk %s", guidKind(h[56:72]))
	for _, k := range slices.Sorted(maps.Keys(kinds)) {
		fmt.Fprintf(w, "; %s: %d", k, kinds[k])
	}
	fmt.Fprintln(w)
	switch active {
	case "00000":
		fmt.Fprintln(w, "  selected bank: 0")
	case "11111":
		fmt.Fprintln(w, "  selected bank: 1")
	default:
		fmt.Fprintf(w, "  selected bank: mixed (%s)\n", active)
		no("the five pairs do not select one bank")
	}
	return why
}

// guidKind: what sort of GUID it is, never its value: a random one can be the single unit's.
func guidKind(g []byte) string {
	le := binary.LittleEndian
	switch s := fmt.Sprintf("%08X-%04X-%04X-%X", le.Uint32(g), le.Uint16(g[4:]), le.Uint16(g[6:]), g[8:16]); {
	case bytes.Count(g, g[:1]) == 16 && g[0] == 0:
		return "null"
	case guidTypes[s] != "":
		return "known type (" + guidTypes[s] + ")"
	case g[7]>>4 == 4 && g[8]>>6 == 2:
		return "random"
	}
	return "other"
}

var guidTypes = map[string]string{
	"0FC63DAF-8483-4772-8E793D69D8477DE4": "Linux filesystem",
	"0657FD6D-A4AB-43C4-84E50933C84B4F4F": "Linux swap",
	"EBD0A0A2-B9E5-4433-87C068B6B72699C7": "basic data",
	"C12A7328-F81F-11D2-BA4B00A0C93EC93B": "EFI system",
	"21686148-6449-6E6F-744E656564454649": "BIOS boot",
}

// dracoRest: what lies behind the table. The maker's own table is at 0x4400 (fpvOS keeps it).
func dracoRest(w *strings.Builder, g []byte) {
	for _, a := range [][2]int{{0x4400, 0x5000}, {0x5000, len(g)}} {
		d := g[a[0]:a[1]]
		if n := bytes.Count(d, d[:1]); n == len(d) && (d[0] == 0 || d[0] == 0xff) {
			fmt.Fprintf(w, "  %#x-%#x: empty yes (all %02x)\n", a[0], a[1], d[0])
		} else {
			fmt.Fprintf(w, "  %#x-%#x: empty no, SHA-256 %x\n", a[0], a[1], sha256.Sum256(d))
		}
	}
}

// dtbName: model and compatible of the device trees in d.
func dtbName(d []byte) string {
	var all []string
	for off := 0; len(all) < 4; {
		i := bytes.Index(d[off:], []byte{0xd0, 0x0d, 0xfe, 0xed})
		if i < 0 {
			break
		}
		if n := fdtRoot(d[off+i:]); n != "" {
			all = append(all, n)
		}
		off += i + 4
	}
	if len(all) == 0 {
		return "no device tree found"
	}
	return strings.Join(all, " | ")
}

func fdtRoot(d []byte) (name string) {
	defer func() { // every place in it comes from the unit
		if recover() != nil {
			name = ""
		}
	}()
	be := binary.BigEndian
	p, str := int(be.Uint32(d[8:])), d[be.Uint32(d[12:]):]
	if be.Uint32(d[p:]) != 1 || be.Uint32(d[p+4:]) != 0 { // the root node, without a name
		return ""
	}
	v := map[string]string{}
	for p += 8; ; {
		switch be.Uint32(d[p:]) {
		case 4: // nothing
			p += 4
			continue
		case 3:
			n := int(be.Uint32(d[p+4:]))
			k, _, _ := bytes.Cut(str[be.Uint32(d[p+8:]):], []byte{0})
			if string(k) == "model" || string(k) == "compatible" {
				t := strings.ReplaceAll(strings.TrimRight(string(d[p+12:][:n]), "\x00"), "\x00", " ")
				t = dracoSaidRe.ReplaceAllString(t, "?")
				v[string(k)] = t[:min(len(t), 160)]
			}
			p += 12 + (n+3)&^3
			continue
		}
		break
	}
	if len(v) == 0 {
		return ""
	}
	return fmt.Sprintf("model %q, compatible %q", v["model"], v["compatible"])
}

// dracoBanks: the original in both banks, each with what tells it from another.
func dracoBanks(banks [2]*skyBank) string {
	var w strings.Builder
	for i, b := range banks {
		fmt.Fprintf(&w, "  bank %d: ", i)
		if b == nil {
			fmt.Fprintln(&w, "not readable")
			continue
		}
		var l []string
		if t := b.text(); t != "" {
			l = append(l, t)
		}
		if b.none != "" {
			l = append(l, b.none)
		}
		if b.size > 0 {
			l = append(l, fmt.Sprintf("SquashFS %d bytes, SHA-256 %s", b.size, cmp.Or(b.sum, "not readable")))
		}
		fmt.Fprintln(&w, strings.Join(l, "; "))
	}
	return w.String()
}

// dracoReport: the file for the tester to send. out: the script's answer, said: the unit's own refusal.
func dracoReport(out, said string, banks [2]*skyBank) string {
	var w strings.Builder
	var why []string
	if said = strings.TrimSpace(dracoSaidRe.ReplaceAllString(said, "")); len(said) > 200 {
		said = said[:200]
	}
	fmt.Fprintf(&w, "PandoraOS Patcher %s: Draco VRX and SteadyDigital diagnosis. Only read, nothing was changed.\n\nRefusal: %s\n", version, said)
	raw, ecc, chip, parts, sums, model := map[string][]byte{}, map[string]string{}, "", "", "", "?"
	boot, in, b64 := false, "", ""
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		if in != "" {
			if l == "end" {
				raw[in], _ = base64.StdEncoding.DecodeString(b64)
				in, b64 = "", ""
			} else {
				b64 += l
			}
			continue
		}
		if l == "gpt0" || l == "gpt1" || l == "dtb0" || l == "dtb1" {
			in = l
		} else if m := dracoMtdRe.FindStringSubmatch(l); m != nil {
			f := strings.Fields(m[3])
			parts += fmt.Sprintf("  %-6s %-18s offset %s size %s block %s page %s OOB %s bad %s ECC failures %s\n", m[1], m[2], f[0], f[1], f[2], f[3], f[4], f[5], f[6])
			if m[2] == "boot-state" {
				boot = true
				if g := strings.Join(f[:5], " "); g != "1048576 524288 131072 2048 128" {
					why = append(why, "boot-state has another geometry")
				}
				if f[5] != "0" {
					why = append(why, "bad blocks in boot-state: "+f[5])
				}
			}
		} else if m := dracoSumRe.FindStringSubmatch(l); m != nil {
			sums += fmt.Sprintf("  %s: empty %s, SHA-256 %s\n", m[1], m[3], m[2])
		} else if m := dracoModelRe.FindStringSubmatch(l); m != nil {
			model = m[1]
		} else if m := dracoEccRe.FindStringSubmatch(l); m != nil {
			ecc[m[1]] = m[2]
		} else if strings.HasPrefix(l, "chip ") {
			if m := dracoChipRe.FindString(l); m != "" {
				chip += "  " + m + "\n"
			}
		}
	}
	fmt.Fprintf(&w, "Running: %s\nOriginal firmware:\n%s\nChip:\n%s\nParts:\n%s\nContents:\n%s", model, dracoBanks(banks), chip, parts, sums)
	for _, n := range []string{"dtb0", "dtb1"} {
		fmt.Fprintf(&w, "  %s: %s\n", n, dtbName(raw[n]))
	}
	if !boot {
		why = append(why, "no part named boot-state: the chip was not recognized")
	}
	fmt.Fprintln(&w, "\ngpt0:")
	if g := raw["gpt0"]; len(g) == 128*dracoPage {
		why = append(why, dracoGpt(&w, g)...)
		dracoRest(&w, g)
	} else {
		fmt.Fprintln(&w, "  not readable")
		why = append(why, "gpt0 not readable")
	}
	if ecc["a"] != ecc["b"] {
		why = append(why, "gpt0 has an ECC error")
	}
	fmt.Fprintln(&w, "\ngpt1:")
	if g := raw["gpt1"]; len(g) == 128*dracoPage {
		n, first := 0, -1
		for i := 0; i < 128; i++ {
			if bytes.Count(g[i*dracoPage:][:dracoPage], []byte{0xff}) != dracoPage {
				if n++; first < 0 {
					first = i
				}
			}
		}
		fmt.Fprintf(&w, "  written pages: %d of 128, first: %d\n", n, first)
		if n > 0 {
			why = append(why, "gpt1 is not empty")
			dracoGpt(&w, g)
		}
	} else {
		fmt.Fprintln(&w, "  not readable")
		why = append(why, "gpt1 not readable")
	}
	if ecc["b"] != ecc["c"] {
		why = append(why, "gpt1 has an ECC error")
	}
	if len(why) == 0 {
		why = []string{"nothing"}
	}
	fmt.Fprintf(&w, "\nDifferent from the known Draco VRX:\n  %s\n", strings.Join(why, "\n  "))
	return w.String()
}

// /api/p1/draco-diag {said, board}: the unit must be running fpvOS's installer. Changes nothing.
func apiDracoDiag(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct{ Said, Board string }
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	out, err := dracoAsk()
	model := ""
	for _, l := range strings.Split(out, "\n") {
		if m, ok := strings.CutPrefix(l, "model "); ok {
			model = m
		}
	}
	if err == nil && (model == "" || !strings.HasSuffix(out, "\ncomplete\n")) {
		err = fmt.Errorf("answer incomplete, %d bytes", len(out))
	}
	if err != nil {
		p1Log("Draco diagnosis: " + err.Error())
		return nil, errors.New("Die Diagnose hat nicht geklappt, das Gerät antwortet nicht. Es wurde nichts verändert.")
	}
	if want := map[string]string{"steadydigital": "Skyzone SteadyDigital"}[q.Board]; !strings.HasPrefix(model, cmp.Or(want, "HGLRC Draco VRX")) {
		return nil, errors.New(errSkyOther.Error() + " Es wurde nichts verändert.")
	}
	text := dracoReport(out, q.Said, skyLook(skyAsk(time.Minute), out, true))
	name := "PandoraOS-Draco-Diagnose"
	if q.Board == "steadydigital" {
		name = "PandoraOS-SteadyDigital-Diagnose"
	}
	return diagSave(name, text), nil
}

// diagSave: into the downloads folder; without a path in the answer the page hands the text to the browser.
func diagSave(name, text string) map[string]string {
	out := map[string]string{"text": text, "name": name + ".txt"}
	path, err := saveNew(downloadsDir(), name, ".txt", text)
	if err != nil {
		p1Log("diagnosis: " + err.Error())
		return out
	}
	diagDir.Store(filepath.Dir(path))
	out["path"] = path
	return out
}

var diagDir atomic.Value // where the last diagnosis lies

// saveNew: a new file, never over an existing one: "name (2).txt" and so on. A half one does not stay.
func saveNew(dir, name, ext, text string) (string, error) {
	for i := 1; i < 1000; i++ {
		p := filepath.Join(dir, name+ext)
		if i > 1 {
			p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", name, i, ext))
		}
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(text)
		if err = cmp.Or(err, f.Sync(), f.Close()); err != nil {
			f.Close()
			os.Remove(p)
			return "", err
		}
		return p, nil
	}
	return "", errors.New("no free name in " + dir)
}

// /api/p1/diag-folder: opens the folder of the last diagnosis, no other.
func apiDiagFolder(w http.ResponseWriter, r *http.Request) (any, error) {
	d, _ := diagDir.Load().(string)
	if d == "" {
		return nil, errors.New("nicht erlaubt")
	}
	openFolder(d)
	return map[string]bool{"ok": true}, nil
}
