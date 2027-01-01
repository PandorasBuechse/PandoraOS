// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func dracoTable(mod func(g []byte)) []byte {
	le, g := binary.LittleEndian, make([]byte, 128*dracoPage)
	h := g[512:]
	copy(h, "EFI PART")
	le.PutUint32(h[8:], 0x10000)
	le.PutUint32(h[12:], 92)
	for o, v := range map[int]uint64{24: 1, 32: 0x3f7ff, 40: 0xc00, 48: 0x3f7de, 72: 2} {
		le.PutUint64(h[o:], v)
	}
	le.PutUint32(h[80:], 128)
	le.PutUint32(h[84:], 128)
	for i, p := range dracoParts {
		e := g[1024+128*i:]
		copy(e, []byte{0xaf, 0x3d, 0xc6, 0x0f, 0x83, 0x84, 0x72, 0x47, 0x8e, 0x79, 0x3d, 0x69, 0xd8, 0x47, 0x7d, 0xe4})
		copy(e[16:], []byte{0xde, 0xad, 0xbe, 0xef, 1, 2, 3, 0x4c, 0x8d, 5, 6, 7, 8, 9, 10, 11})
		le.PutUint64(e[32:], p.start/512)
		le.PutUint64(e[40:], (p.start+p.size)/512-1)
		if i < 2 || i > 11 || i%2 == 0 {
			le.PutUint64(e[48:], 1<<47)
		}
		for j, c := range p.name {
			e[56+2*j] = byte(c)
		}
	}
	if mod != nil {
		mod(g)
	}
	le.PutUint32(h[88:], crc32.ChecksumIEEE(g[1024:1024+16384]))
	le.PutUint32(h[16:], 0)
	le.PutUint32(h[16:], crc32.ChecksumIEEE(h[:92]))
	return g
}

func dracoOut(g0, g1 []byte) string {
	b := base64.StdEncoding.EncodeToString
	return "mtd mtd1 boot-state 1048576 524288 131072 2048 128 0 0 \nmodel HGLRC Draco VRX (AR9311)\n" +
		"chip [    1.2] spi-nand spi0.0: Toshiba SPI NAND was found.\nchip [    1.3] serial 12345678 nand mac=aa:bb:cc:dd:ee:ff\nssid=Geheim\n" +
		"ecc a 0\ngpt0\n" + b(g0) + "\nend\necc b 0\ngpt1\n" + b(g1) + "\nend\necc c 0\n"
}

func TestDracoReport(t *testing.T) {
	empty := []byte(strings.Repeat("\xff", 128*dracoPage))
	written := append(dracoTable(nil)[:10*dracoPage], empty[10*dracoPage:]...)
	banks := [2]*skyBank{{version: map[string]string{"software_version": "HGLRC_VRXPro_V2.0.0B07"}, size: 5, sum: "abc"}, nil}
	le := binary.LittleEndian
	for name, c := range map[string]struct {
		g0, g1 []byte
		want   string
	}{
		"heil":     {dracoTable(nil), empty, "nothing"},
		"gpt1":     {dracoTable(nil), written, "gpt1 is not empty"},
		"lba":      {dracoTable(func(g []byte) { le.PutUint64(g[512+32:], 0x3efff) }), empty, "backup LBA is 0x3efff, known Draco 0x3f7ff"},
		"groesse":  {dracoTable(func(g []byte) { g[1024+13*128+40]-- }), empty, "usr_log lies elsewhere"},
		"gemischt": {dracoTable(func(g []byte) { copy(g[1024+8*128+48:], make([]byte, 8)) }), empty, "the five pairs do not select one bank"},
		"name":     {dracoTable(func(g []byte) { g[1024+13*128+56] = '\n' }), empty, "unknown partition ?sr_log\n  usr_log is missing"},
	} {
		r := dracoReport(dracoOut(c.g0, c.g1), "Unrecognized Draco partition layout/selection", banks)
		if _, why, _ := strings.Cut(r, "known Draco VRX:\n  "); strings.TrimSpace(why) != c.want {
			t.Errorf("%s: %q", name, why)
		}
		if regexp.MustCompile(`12345678|aa:bb|Geheim|ssid`).MatchString(r) || !strings.Contains(r, "HGLRC_VRXPro_V2.0.0B07") || !strings.Contains(r, "Toshiba SPI NAND was found") || !strings.Contains(r, "Refusal: Unrecognized Draco partition layout/selection\n") {
			t.Errorf("%s:\n%s", name, r)
		}
	}
	if r := dracoReport("", "", banks); !strings.Contains(r, "chip was not recognized") {
		t.Error(r)
	}
	bad := dracoTable(nil)
	bad[1024+5]++
	if r := dracoReport(dracoOut(bad, empty), "", banks); !strings.Contains(r, "table CRC wrong") {
		t.Error(r)
	}
}

// the script itself: nothing in it can change the flash
func TestDracoScript(t *testing.T) {
	for _, l := range strings.Split(skyVidSh+dracoDiagSh, "\n") {
		if strings.HasPrefix(l, "#") {
			continue
		}
		if m := regexp.MustCompile(`\bof=|flash_|nandwrite|ubi(attach|detach|format)|\bmount\b|erase\b|reboot|nand (clean|install|update|boot)|fpvos-|> ?/dev/(?:mtd|\$)`).FindString(l); m != "" {
			t.Errorf("%q in %q", m, l)
		}
		for _, d := range regexp.MustCompile(`/dev/\$\{\w+\}\w*`).FindAllString(l, -1) {
			if !strings.HasSuffix(d, "ro") {
				t.Errorf("not a read-only node: %s", d)
			}
		}
	}
}

func TestDracoApi(t *testing.T) {
	old := dracoAsk
	defer func() { dracoAsk = old }()
	dracoAsk = func() (string, error) { return "", os.ErrDeadlineExceeded }
	req := func() (any, error) {
		return apiDracoDiag(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"said":"x"}`)))
	}
	if _, err := req(); err == nil || !strings.Contains(err.Error(), "nichts verändert") {
		t.Error(err)
	}
	for _, out := range []string{"", "\n", "model HGLRC Draco VRX (AR9311)\n", "mtd x\ncomplete\n", "model HGLRC Draco VRX (AR9311)\ngpt0\nAAAA\ncompl"} {
		dracoAsk = func() (string, error) { return out, nil }
		if r, err := req(); err == nil || r != nil || !strings.Contains(err.Error(), "nichts verändert") {
			t.Errorf("%q: %v %v", out, r, err)
		}
	}
	dracoAsk = func() (string, error) { return "model Skyzone SteadyDigital (AR9311)\ncomplete\n", nil }
	if r, err := req(); err == nil || r != nil || !strings.Contains(err.Error(), errSkyOther.Error()) {
		t.Error(r, err)
	}
	dracoAsk = func() (string, error) { return "model HGLRC Draco VRX (AR9311)\ncomplete\n", nil }
	if r, err := req(); err != nil || !strings.Contains(r.(map[string]string)["text"], "Refusal: x") {
		t.Error(r, err)
	}
}

// DRACO_AUS: the script's answers from fpvOS's real installer on the simulated flash; writes the reports beside them.
func TestDracoModel(t *testing.T) {
	l, _ := filepath.Glob(filepath.Join(os.Getenv("DRACO_AUS"), "*/bau/nand/aus/*.txt"))
	if os.Getenv("DRACO_AUS") == "" {
		t.Skip()
	}
	for _, f := range l {
		out, _ := os.ReadFile(f)
		said, _ := os.ReadFile(strings.TrimSuffix(f, ".txt") + ".said")
		r := dracoReport(string(out), string(said), skyBanks(string(out)))
		os.WriteFile(strings.TrimSuffix(f, ".txt")+".bericht", []byte(r), 0o644)
		_, why, _ := strings.Cut(r, "known Draco VRX:\n  ")
		t.Logf("%s: %s", filepath.Base(f), strings.ReplaceAll(strings.TrimSpace(why), "\n  ", "; "))
	}
}

// a device tree with only a root node
func testFdt(model, comp string) []byte {
	be := binary.BigEndian
	d := make([]byte, 40)
	u := func(v uint32) { d = be.AppendUint32(d, v) }
	prop := func(at int, v string) {
		u(3)
		u(uint32(len(v)))
		u(uint32(at))
		d = append(d, v...)
		for len(d)%4 != 0 {
			d = append(d, 0)
		}
	}
	u(1)
	u(0)
	prop(0, model+"\x00")
	prop(6, comp)
	u(2)
	u(9)
	copy(d, []byte{0xd0, 0x0d, 0xfe, 0xed})
	be.PutUint32(d[8:], 40)
	be.PutUint32(d[12:], uint32(len(d)))
	return append(d, "model\x00compatible\x00"...)
}

func TestDracoContents(t *testing.T) {
	g := dracoTable(nil)
	b := base64.StdEncoding.EncodeToString
	sum := strings.Repeat("ab", 32)
	mk := func(g []byte) string {
		return dracoReport("sum kernel0 "+sum+" empty no\nsum kernel1 "+sum+" empty yes\nsum dtb0 ? empty no\nsum dtb1 GEHEIM empty no\ndtb0\n"+
			b(append([]byte("xx"), testFdt("Artosyn \nBoard", "artosyn,a\x00b,c\x00")...))+"\nend\n"+dracoOut(g, g), "", [2]*skyBank{{none: "fpvOS or PandoraOS"}, nil})
	}
	r := mk(g)
	for _, w := range []string{"  kernel0: empty no, SHA-256 " + sum, "  kernel1: empty yes", "  dtb0: empty no, SHA-256 ?", `dtb0: model "Artosyn ?Board", compatible "artosyn,a b,c"`, "dtb1: no device tree found",
		"0x4400-0x5000: empty yes (all 00)", "0x5000-0x40000: empty yes", "disk null; partition random: 14; type known type (Linux filesystem): 14", "bank 0: fpvOS or PandoraOS\n  bank 1: not readable"} {
		if !strings.Contains(r, w) {
			t.Errorf("%q missing:\n%s", w, r)
		}
	}
	if regexp.MustCompile(`(?i)GEHEIM|deadbeef|efbeadde|de ad`).MatchString(r) {
		t.Error("a value that is none of ours")
	}
	g[0x4400] = 1
	if r := mk(g); !strings.Contains(r, "0x4400-0x5000: empty no, SHA-256 ") {
		t.Error(r)
	}
	for _, d := range [][]byte{nil, {0xd0, 0x0d, 0xfe, 0xed}, append([]byte{0xd0, 0x0d, 0xfe, 0xed}, make([]byte, 99)...)} {
		if dtbName(d) != "no device tree found" {
			t.Error(d)
		}
	}
}

func TestDiagFile(t *testing.T) {
	d := t.TempDir()
	for _, want := range []string{"a.txt", "a (2).txt", "a (3).txt"} {
		if p, err := saveNew(d, "a", ".txt", want); err != nil || p != filepath.Join(d, want) {
			t.Fatal(p, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(d, "a.txt")); string(b) != "a.txt" {
		t.Error("overwritten")
	}
	old := dracoAsk
	defer func() { dracoAsk = old }()
	dracoAsk = func() (string, error) { return "model Skyzone SteadyDigital (AR9311)\ncomplete\n", nil }
	req := func(home string) map[string]string {
		t.Setenv("HOME", home)
		r, err := apiDracoDiag(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"said":"x","board":"steadydigital"}`)))
		if err != nil {
			t.Fatal(err)
		}
		return r.(map[string]string)
	}
	if r := req(filepath.Join(d, "none")); r["path"] != "" || r["text"] == "" || r["name"] != "PandoraOS-SteadyDigital-Diagnose.txt" { // the browser takes it
		t.Error(r)
	}
	os.Mkdir(filepath.Join(d, "Downloads"), 0o755)
	r := req(d)
	if b, _ := os.ReadFile(r["path"]); r["path"] != filepath.Join(d, "Downloads", r["name"]) || string(b) != r["text"] || diagDir.Load() != filepath.Join(d, "Downloads") {
		t.Error(r["path"])
	}
}
