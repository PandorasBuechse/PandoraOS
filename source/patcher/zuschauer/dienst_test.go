// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"pandoraos/patcher/zuschauer/nachbau"
)

var einmal = sync.OnceValues(func() (*nachbau.VRX, error) { return nachbau.Neu("", 30, 2000) })

// auf: a VRX of its own with the pictures encoded once, and the service on it.
func auf(t *testing.T, code string, w Werte) (*nachbau.VRX, *Dienst, string) {
	t.Helper()
	m, err := einmal()
	if err != nil {
		t.Skip(err)
	}
	v := m.Kopie(code)
	s := httptest.NewServer(v)
	t.Cleanup(s.Close)
	q, err := NeuVRX(s.URL, code, true)
	if err != nil {
		t.Fatal(err)
	}
	d, err := Start(q, "", 18090, w)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Stop)
	return v, d, fmt.Sprintf("http://127.0.0.1:%d", d.port)
}

// geraetMit: a device with its own address (127.0.0.x) and cookie jar of one.
type handy struct {
	c      *http.Client
	base   string
	cookie *http.Cookie
}

func neuesHandy(base, ip string) *handy {
	d := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(ip)}}
	return &handy{base: base, c: &http.Client{Transport: &http.Transport{DialContext: d.DialContext, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (h *handy) frage(t *testing.T, method, path, host string) *http.Response {
	t.Helper()
	r, _ := http.NewRequest(method, h.base+path, nil)
	if h.cookie != nil {
		r.AddCookie(h.cookie)
	}
	if host != "" {
		r.Host = host
	}
	a, err := h.c.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Body.Close() })
	return a
}

func (h *handy) rein(t *testing.T, code string) *http.Response {
	t.Helper()
	a := h.frage(t, "GET", "/?c="+code, "")
	for _, c := range a.Cookies() {
		h.cookie = c
	}
	return a
}

func status(t *testing.T, what string, a *http.Response, want int) {
	t.Helper()
	if a.StatusCode != want {
		t.Errorf("%s: %d, want %d", what, a.StatusCode, want)
	}
}

func warte(t *testing.T, what string, max time.Duration, f func() bool) {
	t.Helper()
	for end := time.Now().Add(max); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatalf("not within %v: %s", max, what)
}

// bilder reads n pictures: their numbers, and whether the first is a keyframe.
func bilder(t *testing.T, r io.Reader, n int) (seq []uint32, key bool) {
	t.Helper()
	for len(seq) < n {
		typ, b, err := readBox(r)
		if err != nil {
			t.Fatalf("after %d pictures: %v", len(seq), err)
		}
		if typ == "moof" {
			if len(seq) == 0 {
				key = isKey(b, nil)
			}
			seq = append(seq, binary.BigEndian.Uint32(b[bytes.Index(b, []byte("mfhd"))+8:]))
		}
	}
	return
}

func TestBildUnveraendertUndEineVerbindung(t *testing.T) {
	v, d, base := auf(t, "123456", Werte{Max: 5})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		h := neuesHandy(base, fmt.Sprintf("127.0.0.%d", 10+i))
		status(t, "code", h.rein(t, d.Zustand().Code), 303)
		a := h.frage(t, "GET", "/strom.mp4", "")
		head := make([]byte, len(v.Kopf))
		if _, err := io.ReadFull(a.Body, head); err != nil || !bytes.Equal(head, v.Kopf) {
			t.Fatal("head differs", err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			seq, key := bilder(t, a.Body, 90)
			if !key || seq[89]-seq[0] != 89 {
				t.Errorf("key %v, %d..%d", key, seq[0], seq[89])
			}
		}()
	}
	wg.Wait()
	z := d.Zustand()
	if z.Quelle != "live" || z.Zahl != 4 || z.BilderS < 25 || z.BilderS > 35 || !strings.HasPrefix(z.Codec, "avc1.4d") {
		t.Errorf("%+v", z)
	}
	if v.Hoechst.Load() != 1 || v.Gesamt.Load() != 1 {
		t.Errorf("connections to the VRX: %d at once, %d in all", v.Hoechst.Load(), v.Gesamt.Load())
	}
}

func TestZugang(t *testing.T) {
	_, d, base := auf(t, "", Werte{Max: 2})
	code := d.Zustand().Code
	h := neuesHandy(base, "127.0.0.20")
	for _, p := range []string{"/strom.mp4", "/zustand", "/api/state", "/api/zuschauer", "/index.html", "/app.js", "/../main.go"} {
		status(t, "no code "+p, h.frage(t, "GET", p, ""), 403)
	}
	b, _ := io.ReadAll(h.frage(t, "GET", "/", "").Body)
	if !bytes.Contains(b, []byte("DRIN = false")) || bytes.Contains(b, []byte(code)) || bytes.Contains(b, []byte("__NONCE")) || bytes.Contains(b, []byte("__WARTE")) {
		t.Error("the door's page")
	}
	status(t, "a foreign name", h.frage(t, "GET", "/", "evil.example"), 403)
	status(t, "in", h.rein(t, code), 303)
	b, _ = io.ReadAll(h.frage(t, "GET", "/", "").Body)
	if !bytes.Contains(b, []byte("DRIN = true")) {
		t.Error("the picture's page")
	}
	for _, p := range []string{"/api/state", "/api/zuschauer", "/api/zuschauer/stop", "/api/control", "/dvr/x.mp4", "/app.js"} {
		status(t, "a viewer at "+p, h.frage(t, "GET", p, ""), 404)
	}
	for _, m := range []string{"POST", "PUT", "DELETE", "OPTIONS"} {
		status(t, m, h.frage(t, m, "/strom.mp4", ""), 405)
	}

	// the limit, and room again
	h2, h3 := neuesHandy(base, "127.0.0.21"), neuesHandy(base, "127.0.0.22")
	h2.rein(t, code)
	h3.rein(t, code)
	a := h.frage(t, "GET", "/strom.mp4", "")
	status(t, "1", a, 200)
	status(t, "2", h2.frage(t, "GET", "/strom.mp4", ""), 200)
	status(t, "3 of 2", h3.frage(t, "GET", "/strom.mp4", ""), 503)
	status(t, "2 again, its old one not noticed as gone", h2.frage(t, "GET", "/strom.mp4", ""), 200)
	if err := d.SetWerte(Werte{Max: 3}); err != nil {
		t.Fatal(err)
	}
	status(t, "3 of 3", h3.frage(t, "GET", "/strom.mp4", ""), 200)
	for _, w := range []Werte{{Max: 0}, {Max: 201}, {Max: 1, Verz: -1}, {Max: 1, Verz: 61}} {
		if d.SetWerte(w) == nil {
			t.Errorf("%+v taken", w)
		}
	}

	// one sent away: the picture ends, neither cookie nor code help, a new code does
	if d.Trenne(99) == nil {
		t.Error("nobody has number 99")
	}
	if err := d.Trenne(1); err != nil {
		t.Fatal(err)
	}
	end := make(chan bool)
	go func() { io.Copy(io.Discard, a.Body); close(end) }()
	select {
	case <-end:
	case <-time.After(2 * time.Second):
		t.Error("still gets the picture")
	}
	status(t, "sent away", h.frage(t, "GET", "/strom.mp4", ""), 403)
	status(t, "sent away, code", h.rein(t, code), 403)
	if d.NeuerCode() != nil || d.Zustand().Code == code {
		t.Error("new code")
	}
	status(t, "the old code", neuesHandy(base, "127.0.0.23").rein(t, code), 403)
	status(t, "the new code", h.rein(t, d.Zustand().Code), 303)
	status(t, "who is in stays in", h2.frage(t, "GET", "/zustand", ""), 200)
}

func TestVersucheBegrenzt(t *testing.T) {
	_, d, base := auf(t, "", Werte{Max: 2})
	code := d.Zustand().Code
	bad := "000000"
	if code == bad {
		bad = "000001"
	}
	h := neuesHandy(base, "127.0.0.30")
	for i := 0; i < 5; i++ {
		status(t, "wrong", h.rein(t, bad), 403)
	}
	b, _ := io.ReadAll(h.rein(t, code).Body)
	if h.cookie != nil || !bytes.Contains(b, []byte("WARTE = 60")) && !bytes.Contains(b, []byte("WARTE = 59")) {
		t.Error("the right code within the wait")
	}
	status(t, "another device", neuesHandy(base, "127.0.0.31").rein(t, code), 303)
	r, err := h.c.PostForm(base+"/anmelden", url.Values{"c": {code}})
	if err != nil || r.StatusCode != 403 {
		t.Error("the form is the same door")
	}
	for i := 0; i < 40; i++ {
		neuesHandy(base, fmt.Sprintf("127.0.1.%d", i+1)).rein(t, bad)
	}
	status(t, "after 40 wrong ones from all", neuesHandy(base, "127.0.0.32").rein(t, code), 403)
}

func TestVerzoegerung(t *testing.T) {
	v, d, base := auf(t, "", Werte{Max: 5, Verz: 3})
	h := neuesHandy(base, "127.0.0.40")
	h.rein(t, d.Zustand().Code)
	a := h.frage(t, "GET", "/strom.mp4", "")
	late := func(n int) time.Duration {
		seq, _ := bilder(t, a.Body, n)
		s, _ := v.Gesendet(seq[n-1])
		return time.Since(s)
	}
	if l := late(30); l < 2900*time.Millisecond || l > 3300*time.Millisecond {
		t.Errorf("3 s: %v", l)
	}
	d.SetWerte(Werte{Max: 5})
	if l := late(60); l > 300*time.Millisecond {
		t.Errorf("0 s: %v", l)
	}
	d.SetWerte(Werte{Max: 5, Verz: 1})
	if l := late(40); l < 900*time.Millisecond || l > 1300*time.Millisecond {
		t.Errorf("1 s: %v", l)
	}
	// the host's own picture is live all the same
	w := httptest.NewServer(http.HandlerFunc(d.Livebild))
	defer w.Close()
	r, err := http.Get(w.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	seq, key := bilder(t, r.Body, 5)
	if s, _ := v.Gesendet(seq[4]); !key || time.Since(s) > 300*time.Millisecond {
		t.Errorf("host: key %v, %v", key, time.Since(s))
	}
	if d.Zustand().Zahl != 1 {
		t.Error("the host counts as a viewer")
	}
}

func TestLangsamerBremstNiemanden(t *testing.T) {
	v, d, base := auf(t, "", Werte{Max: 5})
	slow, fast := neuesHandy(base, "127.0.0.50"), neuesHandy(base, "127.0.0.51")
	slow.rein(t, d.Zustand().Code)
	fast.rein(t, d.Zustand().Code)
	s := slow.frage(t, "GET", "/strom.mp4", "") // reads nothing for now
	f := fast.frage(t, "GET", "/strom.mp4", "")
	seq, _ := bilder(t, f.Body, 240)
	if seq[239]-seq[0] != 239 {
		t.Error("the fast one lost pictures")
	}
	if g, _ := v.Gesendet(seq[239]); time.Since(g) > 200*time.Millisecond {
		t.Errorf("the fast one is %v behind", time.Since(g))
	}
	seq, _ = bilder(t, s.Body, 240)
	gaps := 0
	for i := 1; i < len(seq); i++ {
		if seq[i] != seq[i-1]+1 {
			gaps++
			if (seq[i]-1)%60 != 0 { // a keyframe every 60
				t.Errorf("goes on at %d, no keyframe", seq[i])
			}
		}
	}
	if gaps == 0 || d.Zustand().Zuschauer[0].Verloren == 0 {
		t.Error("the slow one should have skipped")
	}
}

func TestVRXWegUndWieder(t *testing.T) {
	v, d, base := auf(t, "123456", Werte{Max: 5})
	h := neuesHandy(base, "127.0.0.60")
	h.rein(t, d.Zustand().Code)
	a := h.frage(t, "GET", "/strom.mp4", "")
	bilder(t, a.Body, 10)
	v.Reisst()
	bilder(t, a.Body, 100) // the viewer's connection outlives it
	v.Schweigt.Store(true)
	warte(t, "noticed", 5*time.Second, func() bool { return d.Zustand().Quelle != "live" })
	warte(t, "connected again", 12*time.Second, func() bool { return v.Gesamt.Load() >= 3 })
	v.Schweigt.Store(false)
	bilder(t, a.Body, 100)
	if v.Hoechst.Load() != 1 {
		t.Errorf("%d connections to the VRX at once", v.Hoechst.Load())
	}
}

func TestVRXCode(t *testing.T) {
	m, err := einmal()
	if err != nil {
		t.Skip(err)
	}
	v := m.Kopie("123456")
	s := httptest.NewServer(v)
	defer s.Close()
	q, _ := NeuVRX(s.URL, "654321", true)
	if err := q.Lies(context.Background(), neuerVerteiler(nil, func() {})); err != ErrCodeFalsch || strings.Contains(err.Error(), "654321") {
		t.Error(err)
	}
	s2 := httptest.NewServer(nil)
	s2.Close()
	q2, _ := NeuVRX(s2.URL, "654321", true)
	if err := q2.Lies(context.Background(), neuerVerteiler(nil, func() {})); err != ErrNichtDa {
		t.Error("the error must not carry the address with the code:", err)
	}
	v.Falsch.Store(0)
	d, err := Start(q, "", 18090, Werte{Max: 1, Ton: true})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	warte(t, "code_falsch", 3*time.Second, func() bool { return d.Zustand().Quelle == "code_falsch" })
	time.Sleep(3 * time.Second)
	if n := v.Falsch.Load(); n != 1 {
		t.Errorf("%d tries with a wrong code: the VRX locks after five", n)
	}
	if strings.Contains(fmt.Sprintf("%+v", d.Zustand()), "654321") {
		t.Error("the VRX's code is in the state")
	}
	q, _ = NeuVRX(s.URL, "123456", true)
	d.NeueQuelle(q, "")
	warte(t, "live", 4*time.Second, func() bool { return d.Zustand().Quelle == "live" })
	q, _ = NeuVRX(s.URL, "", true)
	d.NeueQuelle(q, "")
	warte(t, "code_fehlt", 4*time.Second, func() bool { return d.Zustand().Quelle == "code_fehlt" })
}

func TestTon(t *testing.T) {
	v, d, base := auf(t, "123456", Werte{Max: 1, Ton: true, Verz: 1})
	h := neuesHandy(base, "127.0.0.70")
	h.rein(t, d.Zustand().Code)
	a := h.frage(t, "GET", "/zustand", "")
	lines := make(chan string, 100)
	go func() {
		for s := bufio.NewScanner(a.Body); s.Scan(); {
			lines <- s.Text()
		}
	}()
	time.Sleep(3 * time.Second)
	said := time.Now()
	v.Sag("de/akku.wav")
	v.Sag("../etc/passwd")
	got := func(max time.Duration) bool {
		for end := time.After(max); ; {
			select {
			case l := <-lines:
				if strings.Contains(l, "UklGRnRlc3Q=") { // RIFFtest
					return true
				}
			case <-end:
				return false
			}
		}
	}
	if !got(3*time.Second) || time.Since(said) < 900*time.Millisecond {
		t.Error("the prompt, a second later like the picture", time.Since(said))
	}
	d.SetWerte(Werte{Max: 1})
	v.Sag("de/akku.wav")
	if got(1500 * time.Millisecond) {
		t.Error("sound is off")
	}
}

func TestNurPrivat(t *testing.T) {
	for a, want := range map[string]bool{"192.168.1.5": true, "10.0.0.1": true, "172.16.0.1": true, "172.32.0.1": false, "169.254.1.1": true,
		"127.0.0.1": true, "8.8.8.8": false, "100.64.0.1": false, "::ffff:8.8.8.8": false, "::ffff:192.168.0.1": true, "2001:db8::1": false, "0.0.0.0": false} {
		if privat(netip.MustParseAddr(a)) != want {
			t.Error(a)
		}
	}
	for _, a := range []string{"8.8.8.8", "example.com", "127.0.0.1", "localhost", "", "192.168.1.5:0", "192.168.1.5/x", "user@192.168.1.5"} {
		if _, err := NeuVRX(a, "", false); err == nil {
			t.Errorf("%q taken as a VRX", a)
		}
	}
	for _, a := range []string{"192.168.3.1", "pandora.local", "http://192.168.1.40/", " 10.0.0.2 "} {
		if _, err := NeuVRX(a, "123456", false); err != nil {
			t.Errorf("%q: %v", a, err)
		}
	}
	if privat(netip.Addr{}) {
		t.Error("no address at all")
	}
}

func TestStopSchliesst(t *testing.T) {
	v, d, base := auf(t, "", Werte{Max: 2})
	h := neuesHandy(base, "127.0.0.80")
	h.rein(t, d.Zustand().Code)
	bilder(t, h.frage(t, "GET", "/strom.mp4", "").Body, 5)
	d.Stop()
	if c, err := net.Dial("tcp", strings.TrimPrefix(base, "http://")); err == nil {
		c.Close()
		t.Error("the port is still open")
	}
	warte(t, "the VRX is left alone", 2*time.Second, func() bool { return v.Offen.Load() == 0 })
	if d.Zustand().An {
		t.Error("still on")
	}
}
