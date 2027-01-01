// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// "Save diagnosis" for BETAFPV's ground units (P1 HD VRX, P1 VRX Nano, VR04 HD) and the P1 Air Unit with PandoraOS
// running: state and logs over the USB network, for a unit that starts but shows no picture and takes no card.
// READS ONLY: no service stopped, nothing restarted, firmware and settings as they were. The unit's own SSH
// server makes its host key at the first login ever (140 bytes among the settings' files).

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

const p1DiagAddr = "192.168.3.1:22" // the unit's end of the cable, no other address

type p1DiagCmd struct {
	name, sh string
	limit    time.Duration
	max      int
}

// Never read here: the pairing (peer), receiver.conf, ui.conf, location, ssh keys. Logs only by these names.
const p1DiagLogs = `for f in /var/lib/kestrel/start.txt /run/pandora-start/log /run/pandora-start/sd /run/pandora-start/radio /run/pandora-start/card-error /run/kestrel-gnd/current.log /run/kestrel-gnd/previous.log ` +
	`/run/kestrel-gnd/screen-mode /run/kestrel-radio.log /run/fpvos-update/status /run/fpvos-update-helper.log /run/wave5-choice /var/log/messages /run/*.log /var/lib/kestrel/*.log /run/pandora-start/mount; do ` +
	`[ -f "$f" ] && [ ! -L "$f" ] || continue; case " $seen " in *" $f "*) continue;; esac; seen="$seen $f"; ` +
	`n=$(wc -c < "$f"); echo "--- $f ($n bytes)"; if [ "$n" -le 40000 ]; then cat "$f"; else head -c 20000 "$f"; echo; echo "[...]"; tail -c 20000 "$f"; fi; echo; done`

// Room for every file of the list at its full 40,000 bytes and a few more *.log.
const p1DiagLogsMax = 800e3

var p1DiagCmds = []p1DiagCmd{
	{"system", "cat /etc/fpvos-version /proc/version /proc/uptime; tr '\\0' ' ' < /proc/device-tree/compatible", 10 * time.Second, 20e3},
	{"dmesg", "dmesg", 30 * time.Second, 2e6},
	{"lsmod", "lsmod", 10 * time.Second, 50e3},
	{"mmc_host", "ls -l /sys/class/mmc_host /sys/class/mmc_host/*/", 10 * time.Second, 50e3},
	{"leds", "ls -l /sys/class/leds", 10 * time.Second, 50e3},
	{"dri", "ls -l /dev/dri", 10 * time.Second, 50e3},
	{"drm status", `for f in /sys/class/drm/*/status; do echo "$f: $(cat "$f")"; done`, 15 * time.Second, 50e3},
	{"/proc/mounts", "cat /proc/mounts", 10 * time.Second, 50e3},
	{"mount", "mount", 10 * time.Second, 50e3},
	{"ps", "ps", 10 * time.Second, 100e3},
	{"kestrel-gnd status", "cat /run/kestrel-gnd/status", 10 * time.Second, 20e3},
	{"files", "ls -l /run /run/kestrel-gnd /run/pandora-start /var/lib/kestrel/", 10 * time.Second, 50e3},
	{"logs", p1DiagLogs, 45 * time.Second, p1DiagLogsMax},
	{"df", "df", 15 * time.Second, 50e3}, // these two last: a card that hangs, the flash
	{"fpvos-diag", "fpvos-diag", 60 * time.Second, 400e3},
}

// The air unit: only what tells why there is no picture or no link. Not read: settings, pairing, boot-state.
const p1DiagAirLogs = `for f in /run/kestrel-air/current.log /run/kestrel-air/previous.log /run/fpvos-update/status; do ` +
	`[ -f "$f" ] && [ ! -L "$f" ] || continue; ` +
	`n=$(wc -c < "$f"); echo "--- $f ($n bytes)"; if [ "$n" -le 200000 ]; then cat "$f"; else head -c 100000 "$f"; echo; echo "[...]"; tail -c 100000 "$f"; fi; echo; done`

var p1DiagAirCmds = []p1DiagCmd{
	p1DiagCmds[0],
	{"camera", `for f in /run/pandora/camera /run/ar9311-camera.sensor /etc/pandora-cameras /sys/module/nt99235/parameters/mode /sys/module/sc231ai/parameters/mode; do [ -r "$f" ] && echo "$f: $(head -c 200 "$f")"; done; ` +
		`ls -d /sys/bus/i2c/drivers/sc231ai/*-* /sys/bus/i2c/drivers/nt99235/*-* /dev/video* /dev/v4l-subdev* /dev/media* /dev/arlink0 2>/dev/null; true`, 10 * time.Second, 20e3},
	{"lsmod", "lsmod", 10 * time.Second, 50e3},
	{"dmesg: camera and radio", `dmesg | grep -iE 'sc231|nt99235|camera|sensor|csi|vif|isp|v4l|video|i2c|arlink|ar8030|radio|mmc0|sdio|pwrseq|firmware|calib|regulator|kestrel|oom|segfault|oops|panic|bug:|call trace|timed out|timeout|error|fail'`, 30 * time.Second, 500e3},
	{"ps", "ps", 10 * time.Second, 100e3},
	{"files", "ls -l /run /run/kestrel-air /run/pandora", 10 * time.Second, 50e3},
	{"logs", p1DiagAirLogs, 30 * time.Second, 500e3},
}

// p1DiagFor: what is read, from which address, and the unit's own name for itself.
func p1DiagFor(board string) (cmds []p1DiagCmd, addr, tree string) {
	if board == "p1-air" {
		return p1DiagAirCmds, p1AirAddr, "betafpv,p1-air"
	}
	return p1DiagCmds, p1DiagAddr, "betafpv,p1-"
}

var (
	p1DiagWait  = 45 * time.Second // for its network: Windows takes long the first time
	p1DiagTotal = 4 * time.Minute
	// p1DiagDial: replaced by the tests.
	p1DiagDial = func(addr string) (net.Conn, error) {
		if addr == p1AirAddr { // many a router has it too: from the cable's own network
			l, err := p1AirConns()
			if err != nil {
				return nil, err
			}
			for _, c := range l[1:] {
				c.Close()
			}
			return l[0], nil
		}
		return net.DialTimeout("tcp4", addr, 4*time.Second)
	}

	errP1DiagAway  = errors.New("Das Gerät antwortet nicht über das USB-Kabel. An Firmware und Einstellungen wurde nichts verändert. Externen Strom und USB-Datenkabel prüfen, eine Minute warten und noch einmal auf „Diagnose speichern“ klicken.")
	errP1DiagLogin = errors.New("Das Gerät nimmt die Anmeldung des Patchers nicht an. An Firmware und Einstellungen wurde nichts verändert. Bitte im Discord melden.")
	errP1DiagOther = errors.New("Auf dem Gerät läuft kein PandoraOS, nur damit geht diese Diagnose. An Firmware und Einstellungen wurde nichts verändert.")
)

// p1DiagConnect: only through the cable's own network. A router of the same address behind another one never sees the login.
func p1DiagConnect(addr string, wait time.Duration) (*ssh.Client, error) {
	for end := time.Now().Add(wait); ; time.Sleep(time.Second) {
		c, err := p1DiagDial(addr)
		if err == nil {
			if a, ok := c.LocalAddr().(*net.TCPAddr); !ok || !p1DiagNear(addr, a.IP) {
				c.Close()
				err = errors.New("no address in the unit's network")
			} else {
				c.SetDeadline(time.Now().Add(20 * time.Second))
				conn, ch, rq, e := ssh.NewClientConn(c, addr, &ssh.ClientConfig{User: "root", // fpvOS's published login
					Auth: []ssh.AuthMethod{ssh.Password("root")}, HostKeyCallback: ssh.InsecureIgnoreHostKey()})
				if e == nil {
					c.SetDeadline(time.Time{})
					return ssh.NewClient(conn, ch, rq), nil
				}
				c.Close()
				if strings.Contains(e.Error(), "unable to authenticate") {
					return nil, errP1DiagLogin
				}
				err = e
			}
		}
		if time.Now().After(end) {
			p1Log("diagnosis: " + err.Error())
			return nil, errP1DiagAway
		}
	}
}

// p1DiagNear: replaced by the tests, whose unit is on this PC.
var p1DiagNear = func(addr string, ip net.IP) bool {
	if addr == p1AirAddr {
		return p1CamLocal(ip)
	}
	return ip.Mask(net.CIDRMask(24, 32)).Equal(net.IPv4(192, 168, 3, 0))
}

// p1DiagSink: the first max bytes; full is closed at the one after.
type p1DiagSink struct {
	buf  bytes.Buffer
	max  int
	full chan struct{}
}

func (s *p1DiagSink) Write(p []byte) (int, error) {
	n := min(len(p), s.max-s.buf.Len())
	s.buf.Write(p[:n])
	if n < len(p) {
		close(s.full)
		return n, io.ErrShortWrite // ends the copying: Write is not called again
	}
	return n, nil
}

var errP1DiagLost = errors.New("connection lost")

// p1DiagRun: one command in a session of its own. The limit is kept here, not on the unit: a process waiting for a
// dead card does not end there by any signal. note: why the output is not whole.
func p1DiagRun(cl *ssh.Client, q p1DiagCmd, limit time.Duration) (out, note string, err error) {
	type opened struct {
		s   *ssh.Session
		err error
	}
	t := time.NewTimer(limit)
	defer t.Stop()
	op := make(chan opened, 1)
	go func() { s, err := cl.NewSession(); op <- opened{s, err} }()
	var s *ssh.Session
	select {
	case o := <-op:
		if o.err != nil {
			return "", "", errP1DiagLost
		}
		s = o.s
	case <-t.C:
		return "", "", errP1DiagLost
	}
	pr, pw := io.Pipe()
	s.Stdout, s.Stderr = pw, pw
	sink := &p1DiagSink{max: q.max, full: make(chan struct{})}
	copied, done := make(chan struct{}), make(chan error, 1)
	go func() { io.Copy(sink, pr); pr.CloseWithError(io.ErrShortWrite); close(copied) }()
	go func() { done <- s.Run("PATH=/sbin:/bin:/usr/sbin:/usr/bin; " + q.sh) }()
	select {
	case e := <-done:
		var x *ssh.ExitError
		switch {
		case e == nil:
		case errors.As(e, &x):
			note = fmt.Sprintf("exit %d", x.ExitStatus())
		default:
			select {
			case <-sink.full:
			default:
				err = errP1DiagLost
			}
		}
	case <-sink.full:
	case <-t.C:
		note = fmt.Sprintf("time limit, %d s", int(limit.Seconds()))
	}
	pw.Close()
	<-copied
	select {
	case <-sink.full:
		note = fmt.Sprintf("cut after %d bytes", q.max)
	default:
	}
	go s.Close() // may wait for a dead connection
	return sink.buf.String(), note, err
}

// p1DiagRead: the report, blackened. whole: every command answered.
func p1DiagRead(board string) (text string, whole bool, err error) {
	end := time.Now().Add(p1DiagTotal)
	cmds, addr, tree := p1DiagFor(board)
	cl, err := p1DiagConnect(addr, p1DiagWait)
	if err != nil {
		return "", false, err
	}
	defer func() { go cl.Close() }()
	var w strings.Builder
	whole = true
	fmt.Fprintf(&w, "PandoraOS Patcher %s: diagnosis of a BETAFPV unit (%s), read only\n%s\n", version, board, time.Now().Format("2006-01-02 15:04:05 -0700"))
	lost := 0
	for i, q := range cmds {
		fmt.Fprintf(&w, "\n######## %s\n", q.name)
		left := time.Until(end)
		if left < time.Second || lost > 1 {
			fmt.Fprintln(&w, "[not read]")
			whole = false
			continue
		}
		out, note, e := p1DiagRun(cl, q, min(q.limit, left))
		if i == 0 && !strings.Contains(out, tree) {
			if e != nil || note != "" {
				return "", false, errP1DiagAway
			}
			return "", false, errP1DiagOther
		}
		w.WriteString(out)
		if note != "" {
			fmt.Fprintf(&w, "\n[%s]\n", note)
			whole = whole && strings.HasPrefix(note, "exit")
		}
		if e != nil {
			fmt.Fprintln(&w, "\n[connection lost]")
			whole = false
			lost++
			go cl.Close()
			if c, e := p1DiagConnect(addr, min(10*time.Second, time.Until(end))); e == nil {
				cl = c
			} else {
				lost = 2
			}
		}
	}
	return p1DiagBlack(w.String()), whole, nil
}

var (
	p1BlackMac = regexp.MustCompile(`\b(?:[0-9A-Fa-f]{2}:){3,}[0-9A-Fa-f]{2}\b|\b(?:[0-9A-Fa-f]{2}-){5}[0-9A-Fa-f]{2}\b`)
	// PandoraOS on the air unit: mac=[A1 B2 C3 D4], mac A1 B2 C3 D4
	p1BlackGap  = regexp.MustCompile(`(?i)\b(mac[=: ]+\[?)((?:[0-9a-f]{2} ){3}[0-9a-f]{2})\b`)
	p1BlackPeer = regexp.MustCompile(`(?i)\b((?:peer|local|mac)[=: ]+(?:0x)?)([0-9a-f]{8}|[0-9a-f]{12})\b`)
	// PandoraOS's logs also write an address without separators: [sky_A1B2C3D4], air unit A1B2C3D4.
	// Only whole ones: the 16 digits of a kernel address (virtual address 0000000000000010) stay, a crash needs them
	p1BlackBare = regexp.MustCompile(`(?i)((?:sky|gnd|ground|heard|paired|unit|addr|address)[_=: ]+(?:0x)?)([0-9a-f]{12}|[0-9a-f]{8})([^0-9a-f]|$)`)
	// "pilot name "X" from the web page", pilot_name=X, "pilot": "X": a name may hold spaces
	p1BlackPilot = regexp.MustCompile(`(?i)(pilot(?:[ _-]?name)?"?\s*[=:]\s*"|pilot[ _-]?name\s+")[^"\n]*("?)|(pilot[ _-]?name\s*[=:][ \t]*)[^"\s][^\n]*`)
	p1BlackSn    = regexp.MustCompile(`(?i)\b((?:serial(?:[ _-]?(?:number|num|no))?|s/?n|chip[ _-]?id|cid|csd|uid|udid|uuid)"?\s*[=:]\s*"?)([^\s",;]{6,})`)
	p1BlackUUID  = regexp.MustCompile(`\b[0-9A-Fa-f]{8}(?:-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}\b`)
	p1BlackWord  = regexp.MustCompile(`(?i)\b((?:[a-z0-9]+[_-])?(?:ssid|psk|pass(?:word|wd|phrase)?|secret|token|private[ _-]?key)"?\s*[=:]\s*|\b(?:ssid|psk)\s+)(\S.*)`)
	p1BlackGps   = regexp.MustCompile(`-?\d{1,3}\.\d{4,}\s*,\s*-?\d{1,3}\.\d{4,}`)
	p1BlackLat   = regexp.MustCompile(`(?i)\b(lat|lon|latitude|longitude)("?\s*[=:]\s*"?)-?\d{1,3}\.\d{3,}`)
	p1BlackIp6   = regexp.MustCompile(`(?i)\bfe80::[0-9a-f:]+`)
)

// p1DiagBlack: radio and network addresses, serial numbers, the pilot's name, places and Wi-Fi data go. An address keeps
// one number throughout the file, so that two of them can still be told apart. Control characters go too.
func p1DiagBlack(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r >= ' ' && r != 0x7f && r != 0xfffd {
			return r
		}
		return -1
	}, strings.ToValidUTF8(s, ""))
	known := map[string]int{}
	addr := func(m string) string {
		k := strings.ToLower(strings.NewReplacer(":", "", "-", "", " ", "").Replace(m))
		if known[k] == 0 {
			known[k] = len(known) + 1
		}
		return fmt.Sprintf("[address %d]", known[k])
	}
	s = p1BlackWord.ReplaceAllString(s, "${1}[removed]")
	s = p1BlackPilot.ReplaceAllString(s, "${1}${3}[pilot]${2}")
	s = p1BlackIp6.ReplaceAllString(s, "[address]")
	s = p1BlackUUID.ReplaceAllString(s, "[serial]")
	s = p1BlackMac.ReplaceAllStringFunc(s, addr)
	s = p1BlackGap.ReplaceAllStringFunc(s, func(m string) string {
		p := p1BlackGap.FindStringSubmatch(m)
		return p[1] + addr(p[2])
	})
	s = p1BlackPeer.ReplaceAllStringFunc(s, func(m string) string {
		p := p1BlackPeer.FindStringSubmatch(m)
		return p[1] + addr(p[2])
	})
	s = p1BlackBare.ReplaceAllStringFunc(s, func(m string) string {
		p := p1BlackBare.FindStringSubmatch(m)
		return p[1] + addr(p[2]) + p[3]
	})
	for k := range known { // an address known by now, wherever else it stands
		if strings.Trim(k, "0") != "" && strings.Trim(k, "f") != "" {
			s = regexp.MustCompile("(?i)"+k).ReplaceAllStringFunc(s, addr)
		}
	}
	s = p1BlackSn.ReplaceAllString(s, "${1}[serial]")
	s = p1BlackGps.ReplaceAllString(s, "[place]")
	return p1BlackLat.ReplaceAllString(s, "${1}${2}[place]")
}

// /api/p1/diag {board}: only with exactly one such unit on USB that says it runs fpvOS or PandoraOS. Changes nothing.
func apiP1Diag(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct{ Board string }
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !p1Boards[q.Board] || p1Usb(q.Board) != "p1-gnd" && q.Board != "p1-air" {
		return nil, errors.New("unbekanntes Gerät")
	}
	devs, err := p1USB()
	if err != nil {
		p1Log("USB devices: " + err.Error())
		return nil, errP1DiagAway
	}
	switch st := p1Detect(devs, q.Board); {
	case st.State == "stop":
		return nil, errors.New(st.Text)
	case st.State == "none" || st.State == "fpvos" && !st.Sure: // that one has its radio on USB, not its network
		return nil, errP1DiagAway
	case st.State != "fpvos":
		return nil, errP1DiagOther
	}
	text, whole, err := p1DiagRead(q.Board)
	if err != nil {
		p1Log("diagnosis: no report")
		return nil, err
	}
	out := diagSave("PandoraOS-P1-Diagnose", text)
	if !whole {
		out["part"] = "yes"
	}
	return out, nil
}
