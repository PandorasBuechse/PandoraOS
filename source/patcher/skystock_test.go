// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/base64"
	"encoding/binary"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// skyFlash: a userapp partition with the image as volume 0, pieces in reverse order, one stale copy; returns the runner.
func skyFlash(t *testing.T, img []byte) (skyRunner, string) {
	part := []byte(strings.Repeat("\xff", skyPeb*skyPebs))
	n := (len(img) + skyLeb - 1) / skyLeb
	put := func(peb, l int, seq uint64, d []byte) {
		v := part[peb*skyPeb+2048:]
		copy(v, "UBI!\x01\x01\x00\x00\x00\x00\x00\x00")
		binary.BigEndian.PutUint32(v[12:], uint32(l))
		binary.BigEndian.PutUint64(v[40:], seq)
		copy(part[peb*skyPeb+4096:(peb+1)*skyPeb], d)
	}
	for l := 0; l < n; l++ {
		put(n-l+3, l, uint64(100+l), img[l*skyLeb:min(len(img), (l+1)*skyLeb)])
	}
	put(n+10, 0, 1, []byte("old"))
	f := filepath.Join(t.TempDir(), "mtd6ro")
	os.WriteFile(f, part, 0o600)
	vid := ""
	for i := 0; i < skyPebs; i++ {
		vid += string(part[i*skyPeb+2048:][:64])
	}
	return func(s string) (string, error) {
		if regexp.MustCompile(`\bof=|/dev/mtd\d+\b[^r]|ubi(attach|detach)|mount|erase`).MatchString(s) {
			t.Errorf("not read only: %s", s)
		}
		c := exec.Command("sh")
		c.Stdin = strings.NewReader(strings.ReplaceAll(s, "/dev/mtd6ro", f))
		o, err := c.Output()
		return string(o), err
	}, "vid userapp0 mtd6\n" + base64.StdEncoding.EncodeToString([]byte(vid)) + "\nend\n"
}

func TestSkyStock(t *testing.T) {
	if _, err := exec.LookPath("mksquashfs"); err != nil {
		t.Skip()
	}
	for _, c := range []struct{ comp, vers, board string }{{"lz4", "HGLRC_VRXPro_V2.0.0B07", "draco"}, {"xz", "SD10P_V2.0.0B03", "steadydigital"}, {"gzip", "2.1.4.rel", ""}, {"zstd", "HGLRC_X", "draco"}} {
		d := t.TempDir()
		os.MkdirAll(d+"/w/usr/usrdata", 0o755)
		os.WriteFile(d+"/w/usr/usrdata/sdk_version.json", []byte(`{"software_version": "`+c.vers+`", "product_version": "A1_GND", "serial_number": "GEHEIM"}`), 0o644)
		big := make([]byte, 700000)
		for i := range big {
			big[i] = byte(i * i >> 7)
		}
		os.WriteFile(d+"/w/usr/big", big, 0o644)
		if o, err := exec.Command("mksquashfs", d+"/w", d+"/i", "-comp", c.comp, "-quiet", "-no-progress").CombinedOutput(); err != nil {
			t.Fatal(string(o))
		}
		img, _ := os.ReadFile(d + "/i")
		run, vid := skyFlash(t, img)
		b := skyBanks(vid)
		if b[0] == nil || b[1] != nil {
			t.Fatal("banks")
		}
		if err := b[0].look(run, true); err != nil {
			t.Fatal(err)
		}
		if b[0].version["software_version"] != c.vers || b[0].board() != c.board || skyWhose(b) != c.board || strings.Contains(b[0].text(), "GEHEIM") || !sha256Is(img[:b[0].size], b[0].sum) {
			t.Errorf("%s: %+v", c.comp, *b[0])
		}
	}
	// a contradiction is not sure
	x, y := &skyBank{version: map[string]string{"a": "HGLRC_1"}}, &skyBank{version: map[string]string{"a": "SD10P"}}
	if skyWhose([2]*skyBank{x, y}) != "" || skyWhose([2]*skyBank{nil, x}) != "draco" {
		t.Error("whose")
	}
	run, vid := skyFlash(t, []byte("FPVOSUP1"+strings.Repeat("\x00", 500)))
	if b := skyBanks(vid); b[0].look(run, true) != nil || b[0].none != "fpvOS or PandoraOS" {
		t.Error(b[0].none)
	}
}

// SKY_USERAPP: a real userapp partition image (its first blocks), as the test bench has one.
func TestSkyStockReal(t *testing.T) {
	d, err := os.ReadFile(os.Getenv("SKY_USERAPP"))
	if err != nil {
		t.Skip()
	}
	raw := []byte(strings.Repeat("\xff", 64*skyPebs))
	for i := 0; i*skyPeb < len(d); i++ {
		copy(raw[64*i:][:64], d[i*skyPeb+2048:])
	}
	b := &skyBank{mtd: "mtd6"}
	b.pebs, b.none = skyPieces(raw)
	run := func(s string) (string, error) {
		c := exec.Command("sh")
		c.Stdin = strings.NewReader(strings.ReplaceAll(s, "/dev/mtd6ro", os.Getenv("SKY_USERAPP")))
		o, err := c.Output()
		return string(o), err
	}
	if err := b.look(run, true); err != nil || len(b.version) == 0 {
		t.Fatal(err, b.none)
	}
	t.Log(b.size, b.sum, b.text())
}

func skyVers(v string) *skyBank {
	return &skyBank{version: map[string]string{"software_version": v}}
}

// before the first write: only the chosen unit's own original lets it on
func TestSkyCheck(t *testing.T) {
	draco, steady, other := skyVers("HGLRC_VRXPro_V2.0.0B07"), skyVers("SD10P_V2.0.0B03"), skyVers("2.1.4.rel")
	ours, broken := &skyBank{none: skyOurs}, &skyBank{none: skyDamaged, kernel: true}
	empty, noFs, unread, lost, noVers := &skyBank{none: skyEmpty, kernel: true}, &skyBank{none: skyNoFs, kernel: true}, &skyBank{none: skyCut}, &skyBank{none: skyCut + ", the connection broke"}, &skyBank{none: "version not readable: x"}
	badOrig, badOrig2, badOrig3 := &skyBank{none: skyDamaged}, &skyBank{none: skyEmpty}, &skyBank{none: skyNoFs} // the maker's kernel
	for _, c := range []struct {
		board  string
		active int
		a, b   *skyBank
		want   error
	}{
		{"draco", 0, draco, draco, nil}, {"draco", 1, broken, draco, nil}, {"draco", 0, draco, empty, nil}, {"draco", 0, draco, other, nil},
		{"steadydigital", 0, steady, steady, nil}, {"steadydigital", 1, ours, steady, nil}, {"draco", -1, draco, draco, nil},
		{"steadydigital", 0, draco, draco, errSkyIsDraco}, {"draco", 1, steady, steady, errSkyIsSteady}, {"steadydigital", 0, unread, draco, errSkyIsDraco},
		{"draco", 0, draco, steady, errSkyUnknown}, {"draco", 0, other, other, errSkyUnknown}, {"draco", 0, other, draco, errSkyUnknown}, {"steadydigital", -1, other, empty, errSkyUnknown},
		{"draco", 0, nil, nil, errSkyUnread}, {"draco", -1, nil, nil, errSkyUnread},
		{"draco", 0, ours, draco, nil}, {"steadydigital", 0, ours, steady, nil}, {"draco", 1, draco, ours, nil}, // an update
		{"draco", 0, ours, steady, errSkyMixed}, {"steadydigital", 1, draco, ours, errSkyMixed}, // the other unit's system on it
		{"draco", 0, ours, nil, errSkyUnreadOn}, {"draco", 0, ours, ours, errSkyUnreadOn}, {"steadydigital", 1, broken, ours, errSkyUnreadOn}, {"steadydigital", 0, ours, other, errSkyUnknownOn},
		{"draco", 0, broken, draco, nil}, {"draco", 1, draco, empty, nil}, {"steadydigital", 0, noFs, steady, nil}, // an update that broke off: again
		{"steadydigital", 0, broken, draco, errSkyHalfDraco}, {"steadydigital", 1, draco, empty, errSkyHalfDraco}, {"draco", 0, noFs, steady, errSkyHalfSteady},
		{"draco", 0, broken, broken, errSkyUnreadOn}, {"draco", 0, broken, ours, errSkyUnreadOn}, {"draco", 0, empty, nil, errSkyUnreadOn}, {"draco", 0, broken, other, errSkyUnknownOn},
		{"draco", 0, unread, draco, errSkyUnread}, {"draco", 0, lost, draco, errSkyUnread}, {"draco", 0, noVers, draco, errSkyUnread}, {"draco", 0, nil, draco, errSkyUnread}, // not known to be half
		{"draco", -1, ours, ours, errSkyUnread},
		{"steadydigital", 0, badOrig, steady, errSkyUnread}, {"steadydigital", 0, badOrig2, steady, errSkyUnread}, {"draco", 1, draco, badOrig3, errSkyUnread}, // a Draco's own original, the other unit's beside it
		{"draco", 0, draco, nil, errSkyUnread}, {"draco", 0, draco, unread, errSkyUnread}, {"draco", 1, lost, draco, errSkyUnread}, {"draco", -1, draco, lost, errSkyUnread}, // the rest may contradict
		{"draco", 0, draco, badOrig, nil}, {"draco", 0, draco, noVers, nil},
	} {
		if err := skyCheck(c.board, c.active, [2]*skyBank{c.a, c.b}); err != c.want {
			t.Errorf("%s bank %d: %v, want %v", c.board, c.active, err, c.want)
		}
	}
}

func TestSkyActive(t *testing.T) {
	b := func(g []byte) string { return "gpt0\n" + base64.StdEncoding.EncodeToString(g) + "\nend\n" }
	g := dracoTable(nil)[:10*dracoPage]
	if n := skyActive(b(g)); n != 0 {
		t.Error(n)
	}
	for i := 2; i <= 11; i++ {
		g[1024+128*i+48+5] ^= 0x80
	}
	if n := skyActive(b(g)); n != 1 {
		t.Error(n)
	}
	g[1024+128*2+48+5] ^= 0x80
	if skyActive(b(g)) != -1 || skyActive("") != -1 || skyActive(b(g[:4096])) != -1 {
		t.Error("not one bank")
	}
}

func TestSkyKernel(t *testing.T) {
	k := make([]byte, dracoPage)
	copy(k, "OTRA")
	copy(k[64:], "\x27\x05\x19\x56")
	copy(k[96:], "fpvOS Draco recovery")
	b := func(k []byte) string {
		return "gpt0\n\nend\nkern kernel1\n" + base64.StdEncoding.EncodeToString(k) + "\nend\n"
	}
	maker := append([]byte{}, k...)
	copy(maker[96:], "Sirius\x00")
	if !skyKernel(b(k), 1) || skyKernel(b(k), 0) || skyKernel(b(maker), 1) || skyKernel(b(k[:1000]), 1) || skyKernel(b(make([]byte, dracoPage)), 1) || skyKernel("", 0) {
		t.Error("kernel")
	}
}

func TestSkyOriginalApi(t *testing.T) {
	old := skyAsk
	defer func() { skyAsk = old }()
	req := func(body, out string, err error) error {
		skyAsk = func(time.Duration) skyRunner { return func(string) (string, error) { return out, err } }
		_, e := apiSkyOriginal(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(body)))
		return e
	}
	gone := os.ErrDeadlineExceeded
	for _, c := range []struct {
		body, out string
		err, want error
	}{
		{`{"board":"draco"}`, "", gone, errSkySilent}, {`{"board":"steadydigital"}`, "", nil, errSkyUnread}, {`{"board":"draco"}`, "vid userapp0 mtd6\nAAAA", gone, errSkyUnread},
		{`{"board":"draco","installed":true}`, "", gone, errSkySilent}, {`{"board":"steadydigital","installed":true}`, "", gone, errSkySilent}, // whatever USB says
		{`{"board":"draco","installed":true}`, "vid", gone, errSkyUnread}, {`{"board":"draco","installed":true}`, "", nil, errSkyUnread},
	} {
		if e := req(c.body, c.out, c.err); e != c.want {
			t.Errorf("%s %q %v: %v", c.body, c.out, c.err, e)
		}
	}
	if req(`{"board":"p1-gnd"}`, "", nil) == nil {
		t.Error("board")
	}
}
