// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// skyFake: the loader as fpvOS's companion describes it: 64-byte packets, 15 characters a
// command, report 4 only once the PC has written it. The whole way, with the updaters of both
// units behind it, runs on the test bench (werkzeug/sky_seite.py).
type skyFake struct {
	mem      map[uint32]byte
	v        map[string]string
	at       uint32
	left     int
	frames   int
	lose     int // this data frame does not arrive
	deaf     bool
	q        [][]byte
	state    string
	booted   []string
	starts   string // what is on USB after bootm
	commands []string
}

func newSkyFake() *skyFake {
	f := &skyFake{mem: map[uint32]byte{}, v: map[string]string{}, state: "stock", starts: `USB\VID_1D6B&PID_0104\FPVOS-DRACO`}
	f.put(skyMagicAt, append([]byte{255}, aioMagic[1:]...))
	for i, p := range skyPrints {
		f.put(p.at, skyCode(i))
	}
	for i, c := range skyCallbacks {
		k := uint64(0)
		if i >= 4 {
			k = uint64(i)
		}
		b := binary.LittleEndian.AppendUint64(nil, k)
		b = binary.LittleEndian.AppendUint64(b, 0)
		f.put(skyTableAt+uint32(24*i), binary.LittleEndian.AppendUint64(b, c))
	}
	return f
}

func skyCode(i int) []byte { return bytes.Repeat([]byte{byte('1' + i)}, 64) }

func (f *skyFake) put(at uint32, b []byte) {
	for i, c := range b {
		f.mem[at+uint32(i)] = c
	}
}

func (f *skyFake) get(at uint32, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = f.mem[at+uint32(i)]
	}
	return b
}

func (f *skyFake) usb() ([]usbDev, error) {
	id := map[string]string{"stock": usbSDStock + `\1`, "loader": usbLoader + `\1`, "up": f.starts}[f.state]
	if id == "" {
		return nil, nil
	}
	return []usbDev{{ID: id}}, nil
}

func (f *skyFake) restart(p []byte) error {
	if !f.deaf && bytes.Equal(p, skyReboot) {
		f.state = "loader"
	}
	return nil
}

func (f *skyFake) loader(sayFunc, time.Duration) (aioPort, error) { return f, nil }
func (f *skyFake) Close() error                                   { return nil }
func (f *skyFake) drain()                                         { f.q = nil }
func (f *skyFake) next(time.Duration) ([]byte, error) {
	if len(f.q) == 0 {
		return nil, errors.New("no reply")
	}
	b := f.q[0]
	f.q = f.q[1:]
	return b, nil
}

func (f *skyFake) out(frames [][]byte) error {
	le := binary.LittleEndian
	for _, p := range frames {
		if len(p) > 64 || p[0] != 255 && p[0] != f.mem[skyMagicAt] {
			continue
		}
		b := p[48:]
		switch kind := le.Uint16(p[36:]); {
		case kind == 4 && len(b) == 16:
			f.left, f.at = int(le.Uint32(b[4:])), uint32(le.Uint64(b[8:]))
		case kind == 5 && len(b) == 16 && le.Uint32(b[4:]) <= 8:
			r := aioFrame(2, f.get(uint32(le.Uint64(b[8:])), int(le.Uint32(b[4:]))))
			f.q = append(f.q, r)
		case kind == 4 && len(b) <= f.left:
			if f.frames++; f.frames == f.lose {
				continue
			}
			f.put(f.at, b)
			f.at, f.left = f.at+uint32(len(b)), f.left-len(b)
		case kind == 6 && len(b) <= 15 && le.Uint64(f.get(skyCallAt, 8)) == skyCommand:
			f.do(string(b))
		}
	}
	return nil
}

func (f *skyFake) do(c string) {
	f.commands = append(f.commands, c)
	w := strings.Fields(c)
	for i := range w {
		if n, ok := strings.CutPrefix(w[i], "$"); ok {
			w[i] = f.v[n]
		}
	}
	x := func(s string) uint32 { n, _ := strconv.ParseUint(s, 16, 32); return uint32(n) }
	switch w[0] {
	case "set":
		f.v[w[1]] = w[2]
	case "crc32":
		f.put(x(w[3]), binary.BigEndian.AppendUint32(nil, crc32.ChecksumIEEE(f.get(x(w[1]), int(x(w[2]))))))
	case "bootm":
		f.booted, f.state = w[1:], "up"
	}
}

func TestSkyInstaller(t *testing.T) {
	usb, prints, rescue, pause, up, gone := p1USB, skyPrints, skyRescue["draco"], aioPause, skyUp, skyGone
	defer func() {
		p1USB, skyPrints, skyRescue["draco"], aioPause, skyUp, skyGone = usb, prints, rescue, pause, up, gone
	}()
	aioPause, skyUp, skyGone = 0, 50*time.Millisecond, 50*time.Millisecond
	skyPrints = append(prints[:0:0], prints...)
	for i := range skyPrints {
		skyPrints[i].sha = sha256hex(skyCode(i))
	}
	dir := t.TempDir()
	t.Setenv("PATCHER_BESIDE", dir)
	files := rescue
	for i := range files {
		b := bytes.Repeat([]byte{byte(i + 1), 7, 9}, 1000+i)
		files[i].size, files[i].sha = int64(len(b)), sha256hex(b)
		name := files[i].url[strings.LastIndex(files[i].url, "/")+1:]
		if err := os.WriteFile(filepath.Join(dir, "draco-"+name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	skyRescue["draco"] = files
	for name, c := range map[string]struct {
		set  func(*skyFake)
		want error
		text string
	}{
		"good":            {func(*skyFake) {}, nil, ""},
		"adapted before":  {func(f *skyFake) { f.mem[skyMagicAt] = 4 }, nil, ""},
		"does not listen": {func(f *skyFake) { f.deaf = true }, errSkyDeaf, ""},
		"other code":      {func(f *skyFake) { f.mem[skyPrints[2].at]++ }, errSkyBoot, ""},
		"other table":     {func(f *skyFake) { f.mem[skyTableAt+16]++ }, errSkyBoot, ""},
		"a frame lost":    {func(f *skyFake) { f.lose = 300 }, nil, "nicht heil"},
		"does not start":  {func(f *skyFake) { f.starts = "" }, errSkyUp, ""},
		"the other's":     {func(f *skyFake) { f.starts = usbFpvos + `\FPVOS-STEADYDIGITAL` }, errSkyUp, ""},
	} {
		f := newSkyFake()
		c.set(f)
		p1USB = f.usb
		err := skyInstaller(f, "draco", func(string, int64, int64) {})
		good := c.want == nil && c.text == ""
		if good && err != nil || c.want != nil && err != c.want || c.text != "" && (err == nil || !strings.Contains(err.Error(), c.text)) {
			t.Errorf("%s: %v", name, err)
		}
		if good && strings.Join(f.booted, " ") != "24400000 26000000 22080000" {
			t.Errorf("%s: %q", name, f.booted)
		}
		if !good && c.want != errSkyUp && f.booted != nil {
			t.Errorf("%s: started all the same", name)
		}
	}
}
