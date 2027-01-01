// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

const diagModel = "2026.12\nLinux version 5.10\n12.3 4.5\nbetafpv,p1-nano-vrx artosyn,ar9311 \n"

// diagUnit: a ground unit at the end of the cable. say answers a command (without the PATH before it): the output
// goes to w, the result is the exit status; -1: the connection goes, -2: no end.
type diagUnit struct {
	addr     string
	password string
	dials    atomic.Int32
	cmds     atomic.Int32
	say      func(cmd string, w io.Writer) int
	stop     chan struct{}
}

func newDiagUnit(t *testing.T, say func(string, io.Writer) int) *diagUnit {
	u := &diagUnit{password: "root", say: say, stop: make(chan struct{})}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	sg, _ := ssh.NewSignerFromKey(key)
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if c.User() == "root" && string(p) == u.password {
			return nil, nil
		}
		return nil, os.ErrPermission
	}}
	cfg.AddHostKey(sg)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	u.addr = l.Addr().String()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go u.serve(c, cfg)
		}
	}()
	dial, near, wait, total, cmds, usb := p1DiagDial, p1DiagNear, p1DiagWait, p1DiagTotal, p1DiagCmds, p1USB
	t.Cleanup(func() {
		close(u.stop)
		l.Close()
		p1DiagDial, p1DiagNear, p1DiagWait, p1DiagTotal, p1DiagCmds, p1USB = dial, near, wait, total, cmds, usb
	})
	p1DiagDial = func(string) (net.Conn, error) { u.dials.Add(1); return net.Dial("tcp4", u.addr) }
	p1DiagNear = func(_ string, ip net.IP) bool { return ip.IsLoopback() }
	p1DiagWait = 0
	p1USB = func() ([]usbDev, error) { return []usbDev{{ID: usbFpvos + `\FPVOS-P1-GND`}}, nil }
	h := t.TempDir()
	t.Setenv("HOME", h)
	os.Mkdir(filepath.Join(h, "Downloads"), 0o755)
	return u
}

func (u *diagUnit) serve(c net.Conn, cfg *ssh.ServerConfig) {
	defer c.Close()
	_, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, rq, _ := nc.Accept()
		go func() {
			for r := range rq {
				r.Reply(r.Type == "exec", nil)
				if r.Type != "exec" {
					continue
				}
				u.cmds.Add(1)
				_, cmd, _ := strings.Cut(string(r.Payload[4:]), "; ")
				switch n := u.say(cmd, ch); n {
				case -1:
					c.Close()
					return
				case -2:
					<-u.stop
					return
				default:
					ch.SendRequest("exit-status", false, []byte{0, 0, 0, byte(n)})
					ch.Close()
				}
			}
		}()
	}
}

func diagAsk(board string) (map[string]string, error) {
	r, err := apiP1Diag(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"board":"`+board+`"}`)))
	if err != nil {
		return nil, err
	}
	return r.(map[string]string), nil
}

// diagSay: every command answers with its own words, those in odd in their own way.
func diagSay(odd map[string]func(io.Writer) int) func(string, io.Writer) int {
	cmds := p1DiagCmds
	return func(cmd string, w io.Writer) int {
		for i, q := range cmds {
			if q.sh != cmd {
				continue
			}
			if f := odd[q.name]; f != nil {
				return f(w)
			}
			if i == 0 {
				io.WriteString(w, diagModel)
			} else {
				io.WriteString(w, "answer of "+q.name+"\n")
			}
			return 0
		}
		io.WriteString(w, "UNKNOWN COMMAND "+cmd)
		return 127
	}
}

func TestP1DiagWhole(t *testing.T) {
	u := newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"kestrel-gnd status": func(w io.Writer) int { io.WriteString(w, "cat: no such file"); return 1 }}))
	for _, board := range []string{"p1-gnd", "vr04"} {
		r, err := diagAsk(board)
		if err != nil || r["part"] != "" {
			t.Fatal(board, r["part"], err)
		}
		last := -1
		for _, q := range p1DiagCmds {
			at := strings.Index(r["text"], "\n######## "+q.name+"\n")
			if at <= last {
				t.Errorf("%s: %q missing or out of order", board, q.name)
			}
			last = at
			if q.name != "system" && q.name != "kestrel-gnd status" && !strings.Contains(r["text"], "answer of "+q.name+"\n") {
				t.Errorf("%s: no answer of %q", board, q.name)
			}
		}
		if !strings.Contains(r["text"], "betafpv,p1-nano-vrx") || !strings.Contains(r["text"], "[exit 1]") || strings.Contains(r["text"], "UNKNOWN") {
			t.Error(r["text"])
		}
		b, err := os.ReadFile(r["path"])
		if err != nil || string(b) != r["text"] || filepath.Dir(r["path"]) != downloadsDir() {
			t.Error("the file", r["path"], err)
		}
	}
	if u.dials.Load() != 2 {
		t.Error("connections", u.dials.Load())
	}
	t.Setenv("HOME", filepath.Join(t.TempDir(), "gone")) // cannot be saved: the page hands the text over
	if r, err := diagAsk("p1-gnd"); err != nil || r["path"] != "" || r["name"] != "PandoraOS-P1-Diagnose.txt" || !strings.Contains(r["text"], "answer of dmesg") {
		t.Error("no folder", r["path"], r["name"], err)
	}
}

// The air unit: its own, short list, from its own address; no ground unit under its name.
func TestP1DiagAir(t *testing.T) {
	near := p1DiagNear
	for ip, want := range map[string]bool{"192.168.2.200": true, "192.168.2.209": true, "192.168.2.5": false, "192.168.3.200": false} {
		if near(p1AirAddr, net.ParseIP(ip)) != want {
			t.Error(ip)
		}
	}
	model := "2026.11\nbetafpv,p1-air artosyn,proxima-9311 \n"
	u := newDiagUnit(t, func(cmd string, w io.Writer) int {
		for i, q := range p1DiagAirCmds {
			switch {
			case q.sh != cmd:
			case i == 0:
				io.WriteString(w, model)
				return 0
			case q.name == "logs":
				io.WriteString(w, "board: paired, mac=[A1 B2 C3 D4]\nradio: mac A1 B2 C3 D4, link state 2\nradio: pairing: found ground A1B2C3D4 in slot 0\nradio: channel event: 00 01 02 03\ncamera=none\n")
				return 0
			default:
				io.WriteString(w, "answer of "+q.name+"\n")
				return 0
			}
		}
		io.WriteString(w, "UNKNOWN COMMAND "+cmd)
		return 127
	})
	var to []string
	dial := p1DiagDial
	p1DiagDial = func(addr string) (net.Conn, error) { to = append(to, addr); return dial(addr) }
	p1USB = func() ([]usbDev, error) { return []usbDev{{ID: usbFpvos + `\FPVOS-P1-AIR`}}, nil }
	r, err := diagAsk("p1-air")
	if err != nil || r["part"] != "" || int(u.cmds.Load()) != len(p1DiagAirCmds) || len(to) != 1 || to[0] != "192.168.2.1:22" {
		t.Fatal(err, r["part"], u.cmds.Load(), to)
	}
	for _, s := range []string{"(p1-air)", "betafpv,p1-air", "answer of camera", "answer of dmesg: camera and radio", "camera=none", "mac=[[address 1]]", "ground [address 1]", "channel event: 00 01 02 03"} {
		if !strings.Contains(r["text"], s) {
			t.Errorf("%q is missing in %s", s, r["text"])
		}
	}
	if regexp.MustCompile(`(?i)A1 ?B2|UNKNOWN`).MatchString(r["text"]) {
		t.Error(r["text"])
	}
	model = diagModel
	if _, err := diagAsk("p1-air"); err != errP1DiagOther {
		t.Error(err)
	}
}

// The air unit's log script: the two logs and the updater's word, large ones cut, links not followed, nothing changed.
func TestP1DiagAirLogScript(t *testing.T) {
	d := t.TempDir()
	for name, s := range map[string]string{"/run/kestrel-air/current.log": "BEGIN" + strings.Repeat("x\n", 150000) + "THEEND", "/run/kestrel-air/previous.log": "BEFORE",
		"/run/kestrel-air/other": "PRIVATE", "/var/lib/kestrel-air/peer.json": "PRIVATE"} {
		os.MkdirAll(filepath.Dir(d+name), 0o755)
		write(t, d+name, s)
	}
	os.MkdirAll(d+"/run/fpvos-update", 0o755)
	if err := os.Symlink(d+"/run/kestrel-air/other", d+"/run/fpvos-update/status"); err != nil {
		t.Skip(err)
	}
	b, err := exec.Command("sh", "-c", strings.ReplaceAll(p1DiagAirLogs, " /run/", " "+d+"/run/")).CombinedOutput()
	out := string(b)
	for _, s := range []string{"BEGIN", "[...]", "THEEND", "BEFORE"} {
		if strings.Count(out, s) != 1 {
			t.Errorf("%q %d times", s, strings.Count(out, s))
		}
	}
	if err != nil || strings.Contains(out, "PRIVATE") || len(out) > 201000 {
		t.Error(err, "private or too long", len(out))
	}
}

func TestP1DiagRefuses(t *testing.T) {
	u := newDiagUnit(t, diagSay(nil))
	for _, c := range []struct {
		board, id string
		want      error
	}{
		{"p1-gnd", "", errP1DiagAway},
		{"p1-gnd", usbP1Stock + `\x`, nil},
		{"p1-gnd", usbFpvos + `\FPVOS-P1-AIR`, errOtherP1},
		{"vr04", usbFpvos + `\openipc-ar9311`, errP1DiagOther},
		{"p1-gnd", usbBridge + `\x`, errP1DiagAway},
		{"p1-air", usbFpvos + `\FPVOS-P1-GND`, errOtherP1},
		{"p1-air", usbFpvos + `\openipc-ar9311`, errP1DiagOther},
		{"p1-air", usbP1Stock + `\x`, nil},
		{"p1-air", "", errP1DiagAway},
		{"p1-aio", usbFpvos + `\FPVOS-P1-AIO`, nil},
		{"draco", usbFpvos + `\FPVOS-P1-GND`, nil},
		{"", usbFpvos + `\FPVOS-P1-GND`, nil},
	} {
		p1USB = func() ([]usbDev, error) {
			if c.id == "" {
				return nil, nil
			}
			return []usbDev{{ID: c.id}}, nil
		}
		if r, err := diagAsk(c.board); err == nil || r != nil || c.want != nil && err.Error() != c.want.Error() {
			t.Errorf("%s %s: %v %v", c.board, c.id, r, err)
		}
	}
	two := usbDev{ID: usbFpvos + `\FPVOS-P1-GND`}
	p1USB = func() ([]usbDev, error) { return []usbDev{two, two}, nil }
	if _, err := diagAsk("p1-gnd"); err == nil {
		t.Error("two units")
	}
	p1USB = func() ([]usbDev, error) { return nil, errors.New("x") }
	if _, err := diagAsk("p1-gnd"); err != errP1DiagAway {
		t.Error(err)
	}
	if u.dials.Load() != 0 {
		t.Error("connected although the wrong thing is plugged in")
	}
}

// Another device with that address: it never gets the login, and one with the login but another model nothing more.
func TestP1DiagOtherDevice(t *testing.T) {
	near := p1DiagNear
	for ip, want := range map[string]bool{"192.168.3.200": true, "192.168.2.5": false, "10.0.0.1": false, "127.0.0.1": false} {
		if near(p1DiagAddr, net.ParseIP(ip)) != want {
			t.Error(ip)
		}
	}
	if p1DiagAddr != "192.168.3.1:22" {
		t.Error(p1DiagAddr)
	}
	u := newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"system": func(w io.Writer) int { io.WriteString(w, "some,router\n"); return 0 }}))
	if _, err := diagAsk("p1-gnd"); err != errP1DiagOther || u.cmds.Load() != 1 {
		t.Error(err, u.cmds.Load())
	}
	p1DiagNear = near
	if _, err := diagAsk("p1-gnd"); err != errP1DiagAway || u.cmds.Load() != 1 {
		t.Error(err, u.cmds.Load())
	}
}

func TestP1DiagLogin(t *testing.T) {
	u := newDiagUnit(t, diagSay(nil))
	u.password = "another"
	p1DiagWait = time.Minute // a refused login is not tried again
	start := time.Now()
	if _, err := diagAsk("p1-gnd"); err != errP1DiagLogin || u.dials.Load() != 1 || time.Since(start) > 10*time.Second {
		t.Error(err, u.dials.Load())
	}
	p1DiagWait = 0
	p1DiagDial = func(string) (net.Conn, error) { return nil, errors.New("no route") }
	if _, err := diagAsk("p1-gnd"); err != errP1DiagAway {
		t.Error(err)
	}
}

// A command that never ends costs its own time only.
func TestP1DiagHangs(t *testing.T) {
	newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"df": func(w io.Writer) int { io.WriteString(w, "half a line"); return -2 }}))
	p1DiagCmds = append([]p1DiagCmd{}, p1DiagCmds...)
	for i := range p1DiagCmds {
		if p1DiagCmds[i].name == "df" {
			p1DiagCmds[i].limit = 300 * time.Millisecond
		}
	}
	start := time.Now()
	r, err := diagAsk("p1-gnd")
	if err != nil || r["part"] != "yes" || !strings.Contains(r["text"], "half a line\n[time limit") || !strings.Contains(r["text"], "answer of fpvos-diag") || time.Since(start) > 5*time.Second {
		t.Error(r, err, time.Since(start))
	}
	// all of the time gone: the rest is named, not read
	p1DiagTotal = 1500 * time.Millisecond
	p1DiagCmds[1].limit = time.Minute
	newSay := diagSay(map[string]func(io.Writer) int{"dmesg": func(io.Writer) int { return -2 }})
	u := newDiagUnit(t, newSay)
	r, err = diagAsk("p1-gnd")
	if err != nil || r["part"] != "yes" || strings.Count(r["text"], "[not read]") != len(p1DiagCmds)-2 || u.cmds.Load() != 2 {
		t.Error(r, err, u.cmds.Load())
	}
}

func TestP1DiagCut(t *testing.T) {
	n := 0
	u := newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"lsmod": func(w io.Writer) int { io.WriteString(w, "some"); n++; return -1 }}))
	r, err := diagAsk("p1-gnd")
	if err != nil || r["part"] != "yes" || n != 1 || u.dials.Load() != 2 || strings.Count(r["text"], "[connection lost]") != 1 || !strings.Contains(r["text"], "answer of fpvos-diag") {
		t.Error("once", r, err, u.dials.Load())
	}
	gone := func(io.Writer) int { return -1 }
	u = newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"lsmod": gone, "leds": gone}))
	r, err = diagAsk("p1-gnd")
	if err != nil || r["part"] != "yes" || !strings.Contains(r["text"], "answer of dmesg") || !strings.Contains(r["text"], "######## fpvos-diag\n[not read]") {
		t.Error("twice", r, err)
	}
	newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"system": gone}))
	if _, err = diagAsk("p1-gnd"); err != errP1DiagAway {
		t.Error("at once", err)
	}
}

func TestP1DiagHuge(t *testing.T) {
	endless := func(w io.Writer) int {
		b := []byte(strings.Repeat("0123456789abcde\n", 4096))
		for {
			if _, err := w.Write(b); err != nil {
				return -2
			}
		}
	}
	newDiagUnit(t, diagSay(map[string]func(io.Writer) int{"dmesg": endless, "logs": endless}))
	r, err := diagAsk("p1-gnd")
	if err != nil || r["part"] != "yes" || len(r["text"]) > 2900e3 || !strings.Contains(r["text"], "[cut after 2000000 bytes]") || !strings.Contains(r["text"], "[cut after 800000 bytes]") || !strings.Contains(r["text"], "answer of fpvos-diag") {
		t.Error(len(r["text"]), r["part"], err)
	}
	sum := 0
	for _, q := range p1DiagCmds {
		sum += q.max
	}
	if sum > 4e6 {
		t.Error("too much altogether", sum)
	}
}

func TestP1DiagBlack(t *testing.T) {
	in := `arN: paired air units: 51:B2:C3:D4, 52:C7:D8:E9
arN: role=1 link slot0 state=0 (not linked) rx_mcs=25 peer=51:b2:c3:d4 local=53:D1:E2:F3
peer=51B2C3D4 usb0 HWaddr 02:11:22:AA:BB:CC 02-11-22-aa-bb-cc
Serial Number: SECRET1234 serialno=SECRET1234 cid: SECRET1234 "uuid": "SECRET1234"
root=PARTUUID=a1b2c3d4-0011-2233-4455-66778899aabb
wifi_ssid=SECRET home psk="SECRET1234" password: SECRET1234
gps 48.12345, 11.54321 lat=48.12345 "lon": "11.54321" fe80::1234:5678
[   12.345678] drm: 1920x1080 bo_fmt=0x34325258 modifier=0x0 surf=0x7f8a90be0 at 12:34:56 rate 5785000
ar8030: [sky_51B2C3D4] restored radio cfg: power=25mW
ar8030: settings key sky_51b2c3d4 -> sky_52C7D8E9
handshake (kestrel-air setting, sky_0A0B0C0D) [heard_1A1B1C1D] x
screen lock: air unit 51B2C3D4, camera -169.7 ppm
stray:xx51B2C3D4yy rx=43834184 bytes
Unable to handle kernel NULL pointer dereference at virtual address 0000000000000a10
Unable to handle kernel paging request at virtual address ffffffc0123456f8
hud: pilot name "SECRET Ace" from the web page
webstream: pilot name "SECRET Ace" from the web page
pilot_name=SECRET Ace
{"pilot":"SECRET Ace","start":7} pilots 4 (0.98) the pilot: free
` + "bell\x07 esc\x1b[0m bad\xff"
	out := p1DiagBlack(in)
	for _, s := range []string{"B2:C3", "b2:c3", "51B2C3D4", "D8:E9", "53:D1", "BB:CC", "bb-cc", "SECRET", "66778899aabb", "51b2c3d4", "52C7D8E9", "0A0B0C0D", "1A1B1C1D", "48.12", "11.54", "5678 ", "1234:5678", "\x07", "\x1b", "\xff"} {
		if strings.Contains(out, s) {
			t.Errorf("%q is still there:\n%s", s, out)
		}
	}
	for _, s := range []string{"paired air units: [address 1], [address 2]", "peer=[address 1] local=[address 3]", "peer=[address 1] usb0", "[address 4] [address 4]", "[sky_[address 1]] restored radio cfg: power=25mW", "settings key sky_[address 1] -> sky_[address 2]", "air unit [address 1], camera -169.7 ppm", "xx[address 1]yy rx=43834184 bytes",
		"virtual address 0000000000000a10\n", "virtual address ffffffc0123456f8\n", `hud: pilot name "[pilot]" from the web page`, "pilot_name=[pilot]\n", `{"pilot":"[pilot]","start":7} pilots 4 (0.98) the pilot: free`,
		"[   12.345678] drm: 1920x1080 bo_fmt=0x34325258 modifier=0x0 surf=0x7f8a90be0 at 12:34:56 rate 5785000"} {
		if !strings.Contains(out, s) {
			t.Errorf("%q is missing:\n%s", s, out)
		}
	}
	// real logs of testers, not part of the source
	for _, p := range filepath.SplitList(os.Getenv("PANDORA_DIAG_LOGS")) {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		out := p1DiagBlack(string(b))
		if m := regexp.MustCompile(`(?i)\b[0-9a-f]{2}(:[0-9a-f]{2}){3}`).FindString(out); m != "" || strings.Count(out, "\n") != strings.Count(string(b), "\n") {
			t.Error(p, m)
		}
		// no address named in it is left in any spelling
		for _, a := range regexp.MustCompile(`(?i)\b[0-9a-f]{2}(:[0-9a-f]{2}){3,5}\b`).FindAllString(string(b), -1) {
			k := strings.ToLower(strings.ReplaceAll(a, ":", ""))
			if strings.Trim(k, "0") != "" && strings.Trim(k, "f") != "" && strings.Contains(strings.ToLower(out), k) {
				t.Error(p, "an address is still there without separators")
				break
			}
		}
		if m := regexp.MustCompile(`(?i)(?:sky|heard|gnd)_[0-9a-f]{8}`).FindString(out); m != "" {
			t.Error(p, "a settings key with its address is still there")
		}
		t.Log(p, strings.Count(out, "[address"), "addresses blackened,", len(b), "->", len(out), "bytes")
	}
}

// The commands write nothing and name none of the private files.
func TestP1DiagScript(t *testing.T) {
	for _, q := range append(append([]p1DiagCmd{}, p1DiagCmds...), p1DiagAirCmds...) {
		s := strings.NewReplacer("2>&1", "", "2>/dev/null", "").Replace(q.sh)
		if m := regexp.MustCompile(`>|\btee\b|\bdd\b|\bof=|\brm\b|\bmv\b|\bcp\b|\bln\b|\btouch\b|\bmkdir\b|\bsync\b|\bkill|reboot|poweroff|flash_|nandwrite|\bubi|\bmount [^;]|umount|erase|insmod|rmmod|modprobe|\bsed -i|service|/etc/init|fpvos-(?:update |boot)|/dev/(?:mtd|ubi|mmc)`).FindString(s); m != "" {
			t.Errorf("%s: %q in %q", q.name, m, q.sh)
		}
		if m := regexp.MustCompile(`(?i)peer|receiver\.conf|ui\.conf|location|ssh|shadow|passwd|dropbear`).FindString(q.sh); m != "" {
			t.Errorf("%s: private: %q", q.name, m)
		}
		if q.limit <= 0 || q.max <= 0 {
			t.Error(q.name, "without a limit")
		}
	}
}

// The log script itself, on a tree of its own: only the logs, large ones cut, links not followed, nothing changed.
func TestP1DiagLogScript(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	d := t.TempDir()
	for name, s := range map[string]string{
		"/var/lib/kestrel/start.txt": "START", "/var/lib/kestrel/peer": "PRIVATE", "/var/lib/kestrel/receiver.conf": "PRIVATE", "/var/lib/kestrel/ui.conf": "PRIVATE",
		"/var/lib/kestrel/location": "PRIVATE", "/etc/shadow": "PRIVATE", "/run/kestrel-gnd/current.log": "BEGIN" + strings.Repeat("x\n", 50000) + "THEEND",
		"/run/kestrel-radio.log": "RADIO", "/run/pandora-start/log": "BOOT", "/run/pandora-start/sd": "SDCARD", "/run/pandora-start/radio": "CHIP", "/run/pandora-start/mount": "MOUNT", "/run/pandora-start/old": "PRIVATE", "/run/other.log": "OTHER",
	} {
		os.MkdirAll(filepath.Dir(d+name), 0o755)
		write(t, d+name, s)
	}
	if err := os.Symlink(d+"/etc/shadow", d+"/run/link.log"); err != nil {
		t.Skip(err)
	}
	list := func() string {
		b, _ := exec.Command("sh", "-c", "cd '"+d+"' && find . -type f -exec cksum {} + | sort").Output()
		return string(b)
	}
	before := list()
	b, err := exec.Command("sh", "-c", regexp.MustCompile(`/(var/lib|run)/`).ReplaceAllString(p1DiagLogs, d+"/$1/")).CombinedOutput()
	out := string(b)
	if err != nil || before == "" || before != list() {
		t.Error("changed", err)
	}
	for _, s := range []string{"START", "BEGIN", "[...]", "THEEND", "RADIO", "BOOT", "SDCARD", "CHIP", "MOUNT", "OTHER", "current.log (100011 bytes)"} {
		if strings.Count(out, s) != 1 {
			t.Errorf("%q %d times", s, strings.Count(out, s))
		}
	}
	if strings.Contains(out, "PRIVATE") || len(out) > 42000 {
		t.Error("private or too long", len(out))
	}
}

// The limit of the log command holds every file of its list at the size the script cuts it to.
func TestP1DiagLogRoom(t *testing.T) {
	n := strings.Count(strings.SplitN(p1DiagLogs, ";", 2)[0], " /")
	if n < 15 || float64(n)*40200 > p1DiagLogsMax {
		t.Error(n, "files do not fit into", p1DiagLogsMax)
	}
	for _, f := range []string{"/run/pandora-start/log", "/run/pandora-start/sd", "/run/pandora-start/radio", "/run/pandora-start/mount", "/var/lib/kestrel/start.txt"} {
		if !regexp.MustCompile(" " + f + "[ ;]").MatchString(p1DiagLogs) {
			t.Error(f, "is not in the list")
		}
	}
	for _, e := range []error{errP1DiagAway, errP1DiagLogin, errP1DiagOther} {
		if !strings.Contains(e.Error(), "An Firmware und Einstellungen wurde nichts verändert.") {
			t.Error(e)
		}
	}
}

// Neither the login nor the answers go into the program's own log.
func TestP1DiagSecret(t *testing.T) {
	u := newDiagUnit(t, diagSay(nil))
	was := os.Stdout
	rd, wr, _ := os.Pipe()
	os.Stdout = wr
	r, err := diagAsk("p1-gnd")
	u.password = "another"
	_, err2 := diagAsk("p1-gnd")
	os.Stdout = was
	wr.Close()
	b, _ := io.ReadAll(rd)
	if err != nil || err2 != errP1DiagLogin {
		t.Error(err, err2)
	}
	for _, s := range []string{string(b), r["text"], err2.Error()} {
		if regexp.MustCompile(`(?i)\broot\b|password`).MatchString(s) {
			t.Error("the login is named:", s)
		}
	}
	if strings.Contains(string(b), "answer of") {
		t.Error("answers in the program's log")
	}
}

// The unit's real system, started by hand at 192.168.3.1 (PANDORA_DIAG_REAL: where the report goes), over the real way in.
func TestP1DiagReal(t *testing.T) {
	to := os.Getenv("PANDORA_DIAG_REAL")
	if to == "" {
		t.Skip("PANDORA_DIAG_REAL is not set")
	}
	text, whole, err := p1DiagRead("p1-gnd")
	if err != nil {
		t.Fatal(err)
	}
	write(t, to, text)
	t.Log("whole:", whole, len(text), "bytes")
}
