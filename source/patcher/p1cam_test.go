// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestP1ManifestCameras(t *testing.T) {
	for _, c := range []struct {
		dev  string
		cams []string
		ok   bool
	}{
		{"p1-air", nil, true}, {"p1-gnd", nil, true}, {"p1-air", []string{"sc231ai"}, true}, {"p1-air", []string{"sc231ai", "nt99235"}, true},
		{"p1-air", []string{}, false}, {"p1-air", []string{"nt99235"}, false}, {"p1-air", []string{"sc231ai", "imx1"}, false},
		{"p1-air", []string{"sc231ai", "sc231ai"}, false}, {"p1-gnd", []string{"sc231ai"}, false},
	} {
		if err := (&p1Manifest{Device: c.dev, Cameras: c.cams}).camerasOK(); (err == nil) != c.ok {
			t.Error(c, err)
		}
	}
}

// The page learns the cameras with the firmware, and nothing of an earlier package's.
func TestP1FirmwareCameras(t *testing.T) {
	p := filepath.Join(t.TempDir(), "PandoraOS-9-P1-Air.fwu")
	fw := airFwu(nil)
	os.WriteFile(p, fw, 0o644)
	defer func() { delete(p1Built, "p1-air"); delete(p1Cams, "p1-air") }()
	get := func() string {
		w := httptest.NewRecorder()
		if _, err := apiP1Firmware(w, httptest.NewRequest("GET", "/api/p1/firmware?board=p1-air", nil)); err != nil || !bytes.Equal(w.Body.Bytes(), fw) {
			t.Fatal(err)
		}
		return w.Header().Get("X-Cameras")
	}
	p1Built["p1-air"], p1Cams["p1-air"] = p, []string{"sc231ai", "nt99235"}
	if s := get(); s != "sc231ai,nt99235" {
		t.Error(s)
	}
	if err := p1Finish(&Job{}, "p1-air", p); err != nil { // a finished .fwu names none
		t.Fatal(err)
	}
	if s := get(); s != "" {
		t.Error(s)
	}
}

// airFwu: an air unit's package whose root holds /etc/pandora-cameras with this in it; nil: no such file.
func airFwu(cams *string) []byte {
	reg := [13]uint32{1, 0o100644, 0, 0, 1}
	l := []*cpioFile{{name: "etc/fpvos-version", h: reg, data: []byte("x\n")}}
	if cams != nil {
		l = append(l, &cpioFile{name: p1CamsFile, h: reg, data: []byte(*cams)})
	}
	var z bytes.Buffer
	g := gzip.NewWriter(&z)
	g.Write(cpioWrite(append(l, &cpioFile{name: "TRAILER!!!"})))
	g.Close()
	b := make([]byte, fwuHead)
	copy(b, "FPVOSUP1")
	le := binary.LittleEndian
	for i, d := range [][]byte{[]byte("kernel"), []byte("tree"), z.Bytes()} {
		p := &fwuPart{}
		copy(p.head[:], []string{"Image.gz", "x.dtb", "rootfs.cpio.gz"}[i])
		p.set(d)
		copy(b[96+104*i:], p.head[:])
		b = append(b, d...)
	}
	le.PutUint32(b[8:], 1)
	le.PutUint32(b[12:], p1Bases["p1-air"].board)
	le.PutUint32(b[16:], uint32(len(b)))
	le.PutUint32(b[20:], 3)
	le.PutUint32(b[508:], crc32.ChecksumIEEE(b[:fwuHead]))
	return b
}

// A finished .fwu says in its root which cameras it runs with, next to the patcher and picked in the page alike.
func TestP1FwuCameras(t *testing.T) {
	defer func() { delete(p1Built, "p1-air"); delete(p1Cams, "p1-air") }()
	old := beta.Load()
	beta.Store(true)
	defer beta.Store(old)
	p := filepath.Join(t.TempDir(), "PandoraOS-9-P1-Air.fwu")
	ask := func(board string, b []byte) ([]string, error) {
		r, err := apiP1Cameras(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/p1/cameras?board="+board, bytes.NewReader(b)))
		if err != nil {
			return nil, err
		}
		return r.(map[string][]string)["cameras"], nil
	}
	both := "sc231ai,nt99235"
	for _, c := range []struct {
		file *string
		want string
		ok   bool
	}{
		{nil, "", true}, {new("sc231ai nt99235\n"), both, true}, {new("sc231ai\nnt99235"), both, true}, {new("# x\r\ncameras=sc231ai,nt99235\r\n"), both, true},
		{new("sc231ai\n"), "sc231ai", true}, {new(""), "", false}, {new("nt99235\n"), "", false}, {new("sc231ai imx1\n"), "", false}, {new(strings.Repeat("sc231ai ", 200)), "", false},
	} {
		b := airFwu(c.file)
		got, err := ask("p1-air", b)
		if (err == nil) != c.ok || strings.Join(got, ",") != c.want {
			t.Error(c.want, got, err)
		}
		os.WriteFile(p, b, 0o644)
		p1Cams["p1-air"], p1Built["p1-air"] = []string{"old"}, ""
		err = p1Finish(&Job{}, "p1-air", p)
		if (err == nil) != c.ok || c.ok && strings.Join(p1Cams["p1-air"], ",") != c.want || !c.ok && p1Built["p1-air"] != "" {
			t.Error("finish", c.want, p1Cams["p1-air"], err)
		}
	}
	b := airFwu(&both)
	if _, err := ask("vr04", b); err == nil {
		t.Error("another unit")
	}
	b[len(b)-1]++
	if _, err := ask("p1-air", b); err != errP1Damaged {
		t.Error(err)
	}
	if f := os.Getenv("PANDORA_AIR_FWU"); f != "" { // real ones, by commas: each has to be readable
		for _, f := range strings.Split(f, ",") {
			c, err := p1FileCams("p1-air", f)
			if err != nil {
				t.Error(f, err)
			}
			t.Log(filepath.Base(f), c)
		}
	}
}

// The script itself, on files as the unit has them.
func TestP1CameraScript(t *testing.T) {
	for _, c := range []struct{ pandora, fpvos, want string }{
		{"camera=sc231ai\n", "", "sc231ai"}, {"camera=nt99235\n", "", "nt99235"}, {"camera=none\n", "", "none"}, {"camera=none\n", "sc231ai\n", "none"},
		{"", "sc231ai\n", "sc231ai"}, {"", "nt99235\n", "nt99235"}, {"", "", ""}, {"camera=imx1\n", "", ""}, {"\n", "sc2210\n", ""}, {"", "\n", ""},
	} {
		d := t.TempDir()
		for n, s := range map[string]string{"run/pandora/camera": c.pandora, "run/ar9311-camera.sensor": c.fpvos, "proc/uptime": "41.25 80.00\n"} {
			if s != "" {
				os.MkdirAll(filepath.Dir(filepath.Join(d, n)), 0o755)
				os.WriteFile(filepath.Join(d, n), []byte(s), 0o644)
			}
		}
		x := exec.Command("sh")
		x.Env = append(os.Environ(), "R="+d)
		x.Stdin = strings.NewReader(p1CameraSh)
		out, err := x.Output()
		if r := p1CamRead(string(out)); err != nil || r.Camera != c.want || r.Up != 41.25 || !r.There {
			t.Errorf("%q: %+v %v\n%s", c, r, err, out)
		}
	}
}

func TestP1CameraAPI(t *testing.T) {
	old := p1CamAsk
	defer func() { p1CamAsk = old }()
	call := func(board string) (any, error) {
		return apiP1Camera(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"board":"`+board+`"}`)))
	}
	p1CamAsk = func() (string, error) { return "", errors.New("no network") }
	if r, err := call("p1-air"); err != nil || r != (p1Camera{}) {
		t.Error("no network means it does not say", r, err)
	}
	p1CamAsk = func() (string, error) { return "unit=p1\npandora=camera=nt99235\nup=5.5\n", nil }
	if r, err := call("p1-air"); err != nil || r != (p1Camera{true, "nt99235", 5.5}) {
		t.Error(r, err)
	}
	for _, b := range []string{"p1-gnd", "p1-aio", "vr04", "x"} {
		if _, err := call(b); err == nil {
			t.Error("asked", b)
		}
	}
	for ip, want := range map[string]bool{"192.168.2.200": true, "192.168.2.209": true, "192.168.2.100": false, "192.168.2.210": false, "192.168.3.200": false, "::1": false} {
		if p1CamLocal(net.ParseIP(ip)) != want {
			t.Error(ip)
		}
	}
}
