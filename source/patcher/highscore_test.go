// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"crypto/ed25519"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type hsMade struct {
	seed                  byte // whose VRX
	pilot, fw, air, start string
	seq                   uint32
	best                  int
	header, summary       string // instead of the right ones
	events                []byte
	nEvents               int
}

// file: a flight file as motion/flight_file.cpp makes it.
func (m hsMade) file() []byte {
	key := ed25519.NewKeyFromSeed([]byte(strings.Repeat(string(rune('a'+m.seed)), 32)))
	if m.best == 0 {
		m.best = 300
	}
	if m.fw == "" {
		m.fw, m.air = "1.12.4", "pandora-1.12"
	}
	if m.start == "" {
		m.start = `"2026-12-24T15:04:05Z"`
	}
	if m.header == "" {
		m.header = fmt.Sprintf(`{"v":1,"scoring":2,"fw":"%s","air":"%s","pilot":"%s","start":%s,"key":"%x","prev":"","seq":%d,"src":{"fc":3,"cam":0}}`,
			m.fw, m.air, hsEscape(m.pilot), m.start, key.Public(), m.seq)
	}
	if m.summary == "" {
		m.summary = fmt.Sprintf(`{"best":%d,"best_at":1667,"total":%d,"combo_max":1,"kinds":1,"tricks":[[1667,0,%d,1,0]],"crash":0,"armed_ms":9651}`, m.best, m.best, m.best)
	}
	if m.events == nil {
		m.events = append([]byte{'A', 0, 0, 0, 0}, []byte("S\x10\x00\x00\x00aabbccdd"+"S\x10\x00\x00\x00aabbccdd"+"D\x10\x00\x00\x00")...)
		m.nEvents = 4
	}
	b := []byte("PFLIGHT1")
	part := func(n int, x []byte) { b = append(binary.LittleEndian.AppendUint32(b, uint32(n)), x...) }
	part(len(m.header), []byte(m.header))
	part(m.nEvents, m.events)
	part(len(m.summary), []byte(m.summary))
	return append(b, ed25519.Sign(key, b)...)
}

func TestHighscoreParse(t *testing.T) {
	good := hsMade{pilot: "Fly_1", seq: 7}
	f, err := hsParse(good.file())
	if err != nil {
		t.Fatal(err)
	}
	if f.Pilot != "Fly_1" || f.Seq != 7 || f.Best != 300 || f.Tricks != 1 || f.Readings != 2 || f.Fw != "1.12.4" || f.Start != "2026-12-24T15:04:05Z" || f.ArmedMs != 9651 {
		t.Errorf("%+v", f)
	}
	for _, name := range []string{`a"b\c`, "Jürgen", "飞手", "<img src=x onerror=alert(1)>"} { // odd, but a name: shown as text
		if f, err := hsParse(hsMade{pilot: name}.file()); err != nil || f.Pilot != name {
			t.Errorf("%q: %v", name, err)
		}
	}
	if _, err := hsParse(hsMade{pilot: "x", start: "null"}.file()); err != nil {
		t.Error("without a clock:", err)
	}

	head := func(from, to string) []byte {
		key := ed25519.NewKeyFromSeed([]byte(strings.Repeat("a", 32)))
		h := fmt.Sprintf(`{"v":1,"scoring":2,"fw":"1.12","air":"a","pilot":"x","start":null,"key":"%x","prev":"","seq":1,"src":{"fc":3,"cam":0}}`, key.Public())
		n := strings.Replace(h, from, to, 1)
		if n == h {
			t.Fatal(from)
		}
		return hsMade{header: n}.file()
	}
	sum := func(s string) []byte { return hsMade{pilot: "x", summary: s}.file() }
	raw := good.file()
	edit := func(f func(b []byte) []byte) []byte { return f(append([]byte{}, raw...)) }
	for name, b := range map[string][]byte{
		"empty":               {},
		"text":                []byte(strings.Repeat("no flight ", 100)),
		"cut off":             raw[:len(raw)-20],
		"longer":              append(append([]byte{}, raw...), 0),
		"one bit of readings": edit(func(b []byte) []byte { b[len(b)/2] ^= 1; return b }),
		"one bit of the end":  edit(func(b []byte) []byte { b[len(b)-1] ^= 1; return b }),
		"huge header":         edit(func(b []byte) []byte { binary.LittleEndian.PutUint32(b[8:], 0xffffffff); return b }),
		"more readings":       hsMade{pilot: "x", events: []byte{'A', 0, 0, 0, 0}, nEvents: 1 << 24}.file(),
		"unknown reading":     hsMade{pilot: "x", events: []byte{'G', 0, 0, 0, 0}, nEvents: 1}.file(),
		"position smuggled":   head(`"seq":1`, `"lat":50.1,"seq":1`),
		"key twice":           head(`"pilot":"x"`, `"pilot":"C:\\Users\\me","pilot":"x"`),
		"key in capitals":     head(`"pilot":"x"`, `"PILOT":"x"`),
		"spaces":              head(`"seq":1`, `"seq": 1`),
		"other format":        head(`"v":1`, `"v":2`),
		"path as version":     head(`"fw":"1.12"`, `"fw":"C:\\Users\\me"`),
		"other key":           head(`"key":"`, `"key":"00`),
		"long name":           hsMade{pilot: strings.Repeat("x", 65)}.file(),
		"control characters":  hsMade{pilot: "a\nb"}.file(),
		"name turned round":   hsMade{pilot: "a\u202eb"}.file(),
		"no UTF-8":            hsMade{pilot: "a\xffb"}.file(),
		"no name":             hsMade{pilot: " "}.file(),
		"no date":             hsMade{pilot: "x", start: `"yesterday"`}.file(),
		"no points":           sum(`{"best":0,"best_at":0,"total":0,"combo_max":0,"kinds":0,"tricks":[],"crash":0,"armed_ms":9651}`),
		"points beyond":       sum(`{"best":99999999,"best_at":0,"total":99999999,"combo_max":1,"kinds":1,"tricks":[[1,0,100,1,0]],"crash":0,"armed_ms":9651}`),
		"negative":            sum(`{"best":100,"best_at":0,"total":100,"combo_max":1,"kinds":1,"tricks":[[-1,0,100,1,0]],"crash":0,"armed_ms":9651}`),
		"extra in the points": sum(`{"best":100,"best_at":0,"total":100,"combo_max":1,"kinds":1,"tricks":[[1,0,100,1,0]],"crash":0,"armed_ms":9651,"x":1}`),
		"trick with more":     sum(`{"best":100,"best_at":0,"total":100,"combo_max":1,"kinds":1,"tricks":[[1,0,100,1,0,5]],"crash":0,"armed_ms":9651}`),
	} {
		if f, err := hsParse(b); err == nil {
			t.Errorf("%s: taken: %+v", name, f)
		}
	}
	for i := range raw { // cut anywhere: refused, no panic
		if _, err := hsParse(raw[:i]); err == nil {
			t.Fatal("cut at", i)
		}
	}
}

func FuzzHighscoreParse(f *testing.F) {
	f.Add(hsMade{pilot: "x"}.file())
	f.Fuzz(func(t *testing.T, b []byte) { hsParse(b) })
}

// The server's own test flights, where its source is at hand.
func TestHighscoreServerFiles(t *testing.T) {
	dir := os.Getenv("PATCHER_TEST_FLIGHTS")
	l, _ := filepath.Glob(filepath.Join(dir, "*.pflight"))
	if dir == "" || len(l) == 0 {
		t.Skip("PATCHER_TEST_FLIGHTS not set")
	}
	for _, p := range l {
		b, _ := os.ReadFile(p)
		if _, err := hsParse(b); err != nil {
			t.Error(p, err)
		}
	}
}

// hsWorld: drives as folders, the server a stand-in. No test here talks to the real one.
type hsWorld struct {
	t      *testing.T
	vol    string
	mu     sync.Mutex
	got    [][]byte
	answer func(n int, b []byte) (int, string)
}

// hsIdle: until no search and no sending is under way. The last question of look starts one
// more search; left running, it would read the next test's drives and write into its state.
func hsIdle(t *testing.T) {
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		hs.Lock()
		on := hs.scanning || hs.sending
		hs.Unlock()
		if !on {
			return
		}
	}
	t.Fatal("no end")
}

func newHsWorld(t *testing.T) *hsWorld {
	hsIdle(t)
	clean(t)
	w := &hsWorld{t: t, vol: t.TempDir()}
	have := map[string]bool{}
	s := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.mu.Lock()
		w.got = append(w.got, b)
		n, id := len(w.got), sha512.Sum512(b)
		dup := have[string(id[:])]
		have[string(id[:])] = true
		w.mu.Unlock()
		if r.Method != "POST" || r.URL.Path != "/api/upload" || r.Header.Get("Content-Type") != "application/octet-stream" || r.Header.Get("Cookie")+r.Header.Get("Authorization") != "" {
			t.Error(r.Method, r.URL, r.Header)
		}
		if w.answer != nil {
			c, a := w.answer(n, b)
			rw.WriteHeader(c)
			io.WriteString(rw, a)
			return
		}
		if dup {
			io.WriteString(rw, `{"status":"duplicate","flight_status":"ok"}`)
			return
		}
		io.WriteString(rw, `{"status":"new","flight_status":"ok","rank":4,"personal_best":true}`)
	}))
	t.Cleanup(s.Close)
	old := hsURL
	hsURL = s.URL
	reset := func() {
		hs.Lock()
		hs.mark, hs.fails, hs.groups, hs.seen, hs.rev, hs.result = "", 0, nil, nil, 0, nil
		hs.Unlock()
	}
	reset()
	t.Cleanup(func() { hsURL = old; reset() })
	t.Setenv("PATCHER_FAKE_VOL", w.vol)
	t.Setenv("PATCHER_FAKE_DISKS", filepath.Join(w.vol, "disks.json"))
	t.Cleanup(func() { hsIdle(t) }) // runs first, while the drives are still this test's
	return w
}

func (w *hsWorld) disks(letters ...string) {
	var l []string
	for i, x := range letters {
		l = append(l, fmt.Sprintf(`{"Number":%d,"Name":"Card %s","Size":64000000000,"Bus":"SD","Serial":"%d","Media":"Removable Media","Parts":[{"L":"%s","O":0,"S":1}]}`, i+1, x, i, x))
		os.MkdirAll(filepath.Join(w.vol, x), 0o755)
	}
	os.WriteFile(filepath.Join(w.vol, "disks.json"), []byte("["+strings.Join(l, ",")+"]"), 0o644)
}

func (w *hsWorld) put(letter, dir, name string, b []byte) {
	p := filepath.Join(w.vol, letter, dir, name)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		w.t.Fatal(err)
	}
}

type hsPage struct {
	Rev     int        `json:"rev"`
	Groups  []*hsGroup `json:"groups"`
	Sending bool       `json:"sending"`
	Result  *hsResult  `json:"result"`
}

func (w *hsWorld) ask() hsPage {
	v, err := apiHighscores(nil, httptest.NewRequest("GET", "/", nil))
	if err != nil {
		w.t.Fatal(err)
	}
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), w.vol) || strings.Contains(string(b), "Flights") {
		w.t.Error("a path goes to the page", string(b))
	}
	var p hsPage
	json.Unmarshal(b, &p)
	return p
}

// look: until a search is over (the first ask starts it).
func (w *hsWorld) look() hsPage {
	w.ask()
	hsIdle(w.t)
	p := w.ask()
	hsIdle(w.t)
	return p
}

func (w *hsWorld) send(p hsPage) hsPage {
	var ids []string
	for _, g := range p.Groups {
		for _, f := range g.Flights {
			ids = append(ids, f.ID)
		}
	}
	b, _ := json.Marshal(map[string]any{"ids": ids})
	if _, err := post(apiHighscoresSend, "/", string(b)); err != nil {
		w.t.Fatal(err)
	}
	return w.look()
}

func (w *hsWorld) sent() int { w.mu.Lock(); defer w.mu.Unlock(); return len(w.got) }

func TestHighscoreNothing(t *testing.T) {
	w := newHsWorld(t)
	if p := w.look(); len(p.Groups) != 0 || p.Rev != 0 {
		t.Error("without a card", p)
	}
	w.disks("E", "F")
	w.put("E", "PandoraOS", "pilot.key", []byte("seed=secret"))
	w.put("E", "PandoraOS", "highscores.txt", []byte("# PandoraOS trick counter v2\n900;4;ROLL;;x\n"))
	w.put("E", "PandoraOS/Flights", "chain.txt", []byte("seq=3\n"))
	w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", []byte("broken"))
	w.put("E", "PandoraOS/Flights", "PF-000002-nodate.pflight", []byte(strings.Repeat("broken", 100)))
	w.put("E", "PandoraOS/Flights", "holiday.pflight", hsMade{pilot: "x"}.file()) // not a name the VRX gives
	if p := w.look(); len(p.Groups) != 0 || p.Rev != 0 {
		t.Error("nothing but broken files", p)
	}
	if w.sent() != 0 {
		t.Error("sent")
	}
}

func TestHighscoreSeveral(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E", "F", "G")
	a1, a2 := hsMade{pilot: "Anna", seq: 1, best: 500}.file(), hsMade{pilot: "Anna", seq: 2, best: 200}.file()
	w.put("E", "PandoraOS/Flights", "PF-000002-nodate.pflight", a2)
	w.put("E", "PandoraOS/Flights", "PF-000001-20261224-1504.pflight", a1)
	w.put("E", "PandoraOS/Flights", "PF-000009-nodate.pflight", hsMade{seed: 1, pilot: "Ben", seq: 9}.file())
	w.put("F", "PandoraOS/Flights", "PF-000001-20261224-1504.pflight", a1) // a copy of the card
	w.put("G", "fpvos/recordings/PandoraOS/Flights", "PF-000003-nodate.pflight", hsMade{seed: 2, pilot: "Cem", seq: 3}.file())
	p := w.look()
	if len(p.Groups) != 3 {
		t.Fatalf("%+v", p.Groups)
	}
	for _, g := range p.Groups {
		if g.Pilot == "Anna" && (g.Letter != "E" || g.Best != 500 || len(g.Flights) != 2 || g.Flights[0].Seq != 1) {
			t.Errorf("%+v", g)
		}
	}
	if w.sent() != 0 {
		t.Fatal("sent before the click")
	}
	r := w.send(p)
	if r.Result == nil || r.Result.New != 4 || r.Result.Rank != 0 || r.Result.Best || len(r.Groups) != 0 || w.sent() != 4 {
		t.Fatalf("%+v %d", r.Result, w.sent())
	}
	if !slices.ContainsFunc(w.got, func(b []byte) bool { return string(b) == string(a1) }) {
		t.Error("not the file itself")
	}
	// the patcher started again: nothing on offer any more
	hs.Lock()
	hs.mark, hs.groups, hs.seen, hs.result = "", nil, nil, nil
	hs.Unlock()
	if p := w.look(); len(p.Groups) != 0 {
		t.Error("offered again")
	}
	// sent from another PC before: the server says so, and that is remembered as well
	os.Remove(hsSentFile())
	hs.Lock()
	hs.mark = ""
	hs.Unlock()
	if r := w.send(w.look()); r.Result == nil || r.Result.Dup != 4 || r.Result.New != 0 || len(r.Groups) != 0 || len(hsSent()) != 4 {
		t.Errorf("%+v", r.Result)
	}
}

func TestHighscoreAnswers(t *testing.T) {
	for _, c := range []struct {
		code       int
		answer     string
		want       hsResult
		again, all bool // still on offer; every file was tried
	}{
		{409, `{"error":"name_taken"}`, hsResult{Refused: 3, Why: "name_taken"}, true, false},
		{400, `{"error":"signature"}`, hsResult{Refused: 3, Why: "signature"}, false, true},
		{429, `{"error":"limit"}`, hsResult{Stop: "limit", Left: 3}, true, false},
		{500, `{"error":"server"}`, hsResult{Stop: "server", Left: 3}, true, false},
		{502, `<html>bad gateway</html>`, hsResult{Stop: "server", Left: 3}, true, false},
		{200, `{"error":"<b>x</b>"}`, hsResult{Stop: "server", Left: 3}, true, false},
		{302, `{"status":"new","flight_status":"ok"}`, hsResult{Stop: "server", Left: 3}, true, false},
		{200, `{"status":"new","flight_status":"flagged","flags":["<b>","rates"]}`, hsResult{Flagged: 3, Why: "flag_rates"}, false, true},
		{200, `{"status":"new","flight_status":"ok","rank":4,"personal_best":true}`, hsResult{New: 3, Rank: 4, Best: true}, false, true},
		{200, `{"status":"new","flight_status":"ok","rank":-5}`, hsResult{New: 3}, false, true},
	} {
		w := newHsWorld(t)
		w.disks("E")
		for i := uint32(1); i <= 3; i++ {
			w.put("E", "PandoraOS/Flights", fmt.Sprintf("PF-%06d-nodate.pflight", i), hsMade{pilot: "x", seq: i}.file())
		}
		w.answer = func(int, []byte) (int, string) { return c.code, c.answer }
		r := w.send(w.look())
		if r.Result == nil || *r.Result != c.want || (len(r.Groups) > 0) != c.again || w.sent() == 3 != c.all {
			t.Errorf("%s: %+v, on offer %d, sent %d", c.answer, r.Result, len(r.Groups), w.sent())
		}
	}
}

func TestHighscoreOffline(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E")
	w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", hsMade{pilot: "x"}.file())
	hsURL = "http://127.0.0.1:1"
	r := w.send(w.look())
	if r.Result == nil || r.Result.Stop != "network" || r.Result.Left != 1 || len(r.Groups) != 1 || len(hsSent()) != 0 {
		t.Errorf("%+v", r.Result)
	}
}

// Another file under the same name between showing and sending: not sent.
func TestHighscoreSwapped(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E")
	w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", hsMade{pilot: "x"}.file())
	p := w.look()
	w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", hsMade{pilot: "other"}.file())
	if r := w.send(p); r.Result == nil || r.Result.Stop != "card" || w.sent() != 0 {
		t.Errorf("%+v %d", r.Result, w.sent())
	}
	if _, err := post(apiHighscoresSend, "/", `{"ids":["../../x"]}`); err == nil {
		t.Error("something that is not on offer")
	}
}

// Windows gives no list of drives: asked three times, then only when the drives change.
func TestHighscoreNoList(t *testing.T) {
	w := newHsWorld(t)
	os.WriteFile(filepath.Join(w.vol, "disks.json"), []byte("no list"), 0o644)
	for i := 1; i <= 3; i++ {
		w.ask()
		hsIdle(t)
		if marked := hs.mark != ""; marked != (i == 3) {
			t.Error(i, hs.mark)
		}
	}
}

// A second card comes, and while it is searched the user skips or sends the first card's
// flight: the search began before that and must not put the flight back or lose the result.
func TestHighscoreMeanwhile(t *testing.T) {
	for _, send := range []bool{false, true} {
		w := newHsWorld(t)
		w.disks("E")
		w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", hsMade{pilot: "x"}.file())
		p := w.look()
		if len(p.Groups) != 1 {
			t.Fatal(p)
		}
		w.disks("E", "F")
		w.put("F", "PandoraOS/Flights", "PF-000002-nodate.pflight", hsMade{seed: 1, pilot: "y", seq: 2}.file())
		at, on := make(chan bool), make(chan bool)
		var once sync.Once
		hsScanned = func() { once.Do(func() { at <- true; <-on }) }
		t.Cleanup(func() { hsIdle(t); hsScanned = func() {} })
		w.ask()
		<-at
		b := `{"ids":["` + p.Groups[0].Flights[0].ID + `"]}`
		if send {
			if _, err := post(apiHighscoresSend, "/", b); err != nil {
				t.Fatal(err)
			}
			for sending := true; sending; time.Sleep(time.Millisecond) {
				hs.Lock()
				sending = hs.sending
				hs.Unlock()
			}
		} else if _, err := post(apiHighscoresSkip, "/", b); err != nil {
			t.Fatal(err)
		}
		on <- true
		hsIdle(t)
		hs.Lock()
		if r := hs.result; send && (r == nil || r.New != 1) {
			t.Errorf("the result is lost: %+v", r)
		}
		hs.Unlock()
		if p := w.look(); len(p.Groups) != 1 || p.Groups[0].Pilot != "y" {
			t.Errorf("send %v: %+v", send, p.Groups)
		}
	}
}

func TestHighscoreSkip(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E")
	b := hsMade{pilot: "x"}.file()
	w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", b)
	w.look()
	id := sha512.Sum512(b)
	if _, err := post(apiHighscoresSkip, "/", `{"ids":["`+hex.EncodeToString(id[:32])+`"]}`); err != nil {
		t.Fatal(err)
	}
	hs.Lock()
	hs.mark = ""
	hs.Unlock()
	if p := w.look(); len(p.Groups) != 0 || w.sent() != 0 {
		t.Error("offered again")
	}
}

// A link that leads off the card is not followed.
func TestHighscoreLink(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E")
	out := filepath.Join(t.TempDir(), "f")
	os.WriteFile(out, hsMade{pilot: "x"}.file(), 0o644)
	os.MkdirAll(filepath.Join(w.vol, "E/PandoraOS/Flights"), 0o755)
	os.Symlink(out, filepath.Join(w.vol, "E/PandoraOS/Flights/PF-000001-nodate.pflight"))
	if p := w.look(); len(p.Groups) != 0 {
		t.Error("followed")
	}
}

// While a card is written nothing is read from one, and hsQuiet waits for a file still open.
func TestHighscoreStaysAway(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E")
	w.put("E", "PandoraOS/Flights", "PF-000001-nodate.pflight", hsMade{pilot: "x"}.file())
	for _, kind := range []string{"sd", "backup", "p1", "build"} {
		mu.Lock()
		job = nil
		j, _ := startJob(kind, "x")
		mu.Unlock()
		if p := w.look(); len(p.Groups) != 0 {
			t.Error("searched during", kind)
		}
		finishJob(j, nil)
	}
	p := w.look()
	if len(p.Groups) != 1 {
		t.Fatal("not found after the job")
	}
	mu.Lock()
	j, _ := startJob("sd", "x")
	mu.Unlock()
	if r := w.send(p); r.Result == nil || r.Result.Stop != "busy" || w.sent() != 0 || len(r.Groups) != 1 {
		t.Errorf("%+v", r.Result)
	}
	finishJob(j, nil)

	hsIO.Lock()
	go func() { time.Sleep(100 * time.Millisecond); hsIO.Unlock() }()
	at := time.Now()
	hsQuiet()
	if d := time.Since(at); d < 90*time.Millisecond || d > 2*time.Second {
		t.Error(d)
	}
}

func TestHighscoreLimits(t *testing.T) {
	w := newHsWorld(t)
	w.disks("E")
	for i := uint32(1); i <= hsMaxFiles+20; i++ {
		w.put("E", "PandoraOS/Flights", fmt.Sprintf("PF-%06d-nodate.pflight", i), hsMade{pilot: "x", seq: i}.file())
	}
	big := filepath.Join(w.vol, "E/PandoraOS/Flights/PF-999999-nodate.pflight")
	os.WriteFile(big, nil, 0o644)
	os.Truncate(big, 1<<40) // never read
	p := w.look()
	if len(p.Groups) != 1 || len(p.Groups[0].Flights) != hsMaxFiles || p.Groups[0].Flights[0].Seq != 21 {
		t.Errorf("%+v", p.Groups)
	}
}
