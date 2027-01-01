// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// An air unit with BETAFPV's firmware, as far as the camera check looks at it.
type stockFake struct {
	net, login, broken error
	says               []string // one per run, the last one again and again
	block              chan struct{}
	runs               []string
	logins, closed     int
}

func (u *stockFake) network(sayFunc) error {
	if u.block != nil {
		<-u.block
	}
	return u.net
}
func (u *stockFake) loader(sayFunc, time.Duration) (aioPort, error) { panic("the loader writes") }
func (u *stockFake) shell(password string, _ time.Duration) (aioShell, error) {
	u.logins++
	if password != aioFactory {
		panic("another password")
	}
	return u, u.login
}
func (u *stockFake) Close() error { u.closed++; return nil }
func (u *stockFake) run(cmd string, in io.Reader, out io.Writer) (int, error) {
	u.runs = append(u.runs, cmd)
	io.WriteString(out, u.says[min(len(u.runs), len(u.says))-1])
	return 0, u.broken
}

func looks(l ...string) string {
	s := "unit=betafpv\n"
	for i, x := range l {
		s += "look" + string(rune('1'+i)) + "=" + x + " \n"
	}
	return s
}

const (
	libSC = "libsns_sc231ai"
	libNT = "libsns_nt99235"
)

func TestP1StockRead(t *testing.T) {
	for out, want := range map[string]string{
		looks(libSC, libSC, libSC): "sc231ai", looks(libNT, libNT, libNT): "nt99235",
		looks(libNT, libNT): "", looks("", libNT, libNT): "", looks(libNT, libSC, libNT): "", looks(libNT+" "+libSC, libNT, libNT): "",
		looks(libNT, libNT, ""): "", looks("libsns_sc2210", "libsns_sc2210", "libsns_sc2210"): "", looks("", "", ""): "", looks(): "", "": "",
		strings.TrimPrefix(looks(libSC, libSC, libSC), "unit=betafpv\n"):                "",
		"unit=betafpv\nlook1=" + libSC + "\nlook1=" + libSC + "\nlook1=" + libSC + "\n": "",
		"nt99235 probe sucess data 0x0300 is : 3\n":                                     "",
	} {
		if got := p1StockRead(out); got != want {
			t.Errorf("%q: %q, not %q", out, got, want)
		}
	}
}

// The script itself, on a /proc as the unit has it.
func TestP1StockScript(t *testing.T) {
	d := t.TempDir()
	put := func(pid, comm, maps string) {
		os.MkdirAll(filepath.Join(d, "proc", pid), 0o755)
		os.WriteFile(filepath.Join(d, "proc", pid, "comm"), []byte(comm+"\n"), 0o644)
		os.WriteFile(filepath.Join(d, "proc", pid, "maps"), []byte(maps), 0o644)
	}
	line := func(lib string) string {
		return "7f8a000000-7f8a008000 r-xp 00000000 1f:07 812  /usr/lib/" + lib + ".so\n7f8a017000-7f8a018000 rw-p 00007000 1f:07 812  /usr/lib/" + lib + ".so\n"
	}
	sh := strings.Fields(os.Getenv("PANDORA_SH")) // e.g. "busybox ash"
	if len(sh) == 0 {
		sh = []string{"sh"}
	}
	run := func() string {
		x := exec.Command(sh[0], append(sh[1:], "-c", p1CameraStockSh)...)
		x.Env = append(os.Environ(), "R="+d)
		out, err := x.CombinedOutput()
		if err != nil {
			t.Error(err)
		}
		return string(out)
	}
	put("1", "init", line("libc"))
	put("80", "arlink_daemon", line(libNT)) // another program does not count
	if out := run(); out != "unit=betafpv\n" {
		t.Errorf("%q", out)
	}
	for _, c := range [][2]string{{line(libSC), "sc231ai"}, {line(libNT), "nt99235"}, {line(libSC) + line(libNT), ""}, {line("libmpi_vin"), ""}} {
		put("97", "arlink_fpv", line("libc")+c[0])
		if out := run(); p1StockRead(out) != c[1] {
			t.Errorf("%q, not %s", out, c[1])
		}
	}
	for _, bad := range []string{">/", "> ", "rm ", "kill", "mount", "i2c"} { // reads only
		for _, l := range strings.Split(p1CameraStockSh, "\n") {
			if !strings.HasPrefix(l, "#") && strings.Contains(strings.ReplaceAll(l, "2>/dev/null", ""), bad) {
				t.Error(bad, l)
			}
		}
	}
}

func TestP1StockCamera(t *testing.T) {
	w, l, p, out := p1StockWait, p1StockLook, p1StockPause, os.Stdout
	defer func() { p1StockWait, p1StockLook, p1StockPause, os.Stdout = w, l, p, out }()
	p1StockWait, p1StockLook, p1StockPause = 5*time.Second, 50*time.Millisecond, 5*time.Millisecond
	log, _ := os.Create(filepath.Join(t.TempDir(), "log"))
	os.Stdout = log
	no := errors.New("no")
	for name, c := range map[string]struct {
		u            stockFake
		want         string
		logins, shut int
	}{
		"sc231ai":       {stockFake{says: []string{looks(libSC, libSC, libSC)}}, "sc231ai", 1, 1},
		"nt99235":       {stockFake{says: []string{looks(libNT, libNT, libNT)}}, "nt99235", 1, 1},
		"still trying":  {stockFake{says: []string{looks(), looks("", "", libNT), looks(libNT, libNT, libNT)}}, "nt99235", 1, 1},
		"never":         {stockFake{says: []string{looks("", "", "")}}, "", 1, 1},
		"declined":      {stockFake{net: no}, "", 0, 0},
		"no answer":     {stockFake{login: no}, "", 1, 0},
		"own password":  {stockFake{login: errAioPassword}, "", 1, 0},
		"cable is gone": {stockFake{says: []string{looks(libSC, libSC, libSC)}, broken: no}, "", 1, 1},
	} {
		if got := p1StockCamera(context.Background(), &c.u); got != c.want || c.u.logins != c.logins || c.u.closed != c.shut {
			t.Errorf("%s: %q, %d logins, %d closed", name, got, c.u.logins, c.u.closed)
		}
		for _, r := range c.u.runs {
			if r != p1CameraStockSh {
				t.Error(name, "another command", r)
			}
		}
	}

	// Windows' question stays open: the page goes on, a second question does not come, and a late yes logs in no more
	p1StockWait = 30 * time.Millisecond
	u := &stockFake{block: make(chan struct{})}
	if got := p1StockCamera(context.Background(), u); got != "" {
		t.Error(got)
	}
	v := &stockFake{says: []string{looks(libSC, libSC, libSC)}}
	if got := p1StockCamera(context.Background(), v); got != "" || v.logins != 0 {
		t.Error("two at once", got)
	}
	close(u.block)
	p1StockBusy.Lock()
	p1StockBusy.Unlock()
	if u.logins != 0 {
		t.Error("logged in after giving up")
	}

	// through the page's address
	p1StockWait = 5 * time.Second
	old := aioPlatform
	defer func() { aioPlatform = old }()
	for _, c := range []struct {
		u    *stockFake
		want p1Camera
	}{{&stockFake{says: []string{looks(libNT, libNT, libNT)}}, p1Camera{There: true, Camera: "nt99235"}}, {&stockFake{net: no}, p1Camera{}}} {
		aioPlatform = func() aioHost { return c.u }
		if r, err := apiP1Camera(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(`{"board":"p1-air","stock":true}`))); err != nil || r != c.want {
			t.Error(r, err)
		}
	}
	if b, _ := os.ReadFile(log.Name()); len(b) == 0 || strings.Contains(string(b), aioFactory) {
		t.Error("the log is empty or has the password")
	}
}
