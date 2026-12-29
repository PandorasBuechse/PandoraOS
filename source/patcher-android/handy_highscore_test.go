//go:build handy && !android

package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// hsReaderDev counts, breaks off and says when it is let go; writing is an error.
type hsReaderDev struct {
	Device
	t     *testing.T
	reads *atomic.Int64
	open  *atomic.Int64
	at    func(n int64) error
}

func (d hsReaderDev) ReadAt(p []byte, off int64) (int, error) {
	if err := d.at(d.reads.Add(1)); err != nil {
		return 0, err
	}
	return d.Device.ReadAt(p, off)
}
func (d hsReaderDev) WriteAt([]byte, int64) (int, error) { d.t.Error("written to"); return 0, nil }
func (d hsReaderDev) Close() error                       { d.open.Add(-1); return nil }

type hsPhone struct {
	cards       []phoneCard
	devs        map[int]Device
	reads, open atomic.Int64
	at          func(n int64) error
	got         [][]byte
}

func newHsPhone(t *testing.T) *hsPhone {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &hsPhone{devs: map[int]Device{}, at: func(int64) error { return nil }}
	c, o, u := hsCards, hsOpen, hsURL
	hsCards = func() ([]phoneCard, error) { return p.cards, nil }
	hsOpen = func(q *phoneCard) (Device, error) {
		for _, c := range p.cards {
			if c.ID == q.ID && c.Size == q.Size && c.State == "ok" {
				p.open.Add(1)
				return hsReaderDev{p.devs[c.ID], t, &p.reads, &p.open, func(n int64) error { return p.at(n) }}, nil
			}
		}
		return nil, errOtherCard
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		p.got = append(p.got, b)
		io.WriteString(w, `{"status":"new","flight_status":"ok","rank":4,"personal_best":true}`)
	}))
	hsURL = s.URL
	reset := func() {
		hsIdle(t)
		hs.Lock()
		hs.mark, hs.fails, hs.groups, hs.seen, hs.rev, hs.result = "", 0, nil, nil, 0, nil
		hs.Unlock()
		mu.Lock()
		job = nil
		mu.Unlock()
	}
	reset()
	t.Cleanup(func() {
		reset()
		s.Close()
		hsCards, hsOpen, hsURL = c, o, u
		if p.open.Load() != 0 {
			t.Error("a card was not let go")
		}
	})
	return p
}

func (p *hsPhone) put(id int, d Device) {
	p.cards, p.devs[id] = append(p.cards, phoneCard{ID: id, State: "ok", Name: "Leser", Size: d.Size()}), d
}

func (p *hsPhone) find(t *testing.T) []*hsGroup {
	t.Helper()
	g, err := hsFind(map[string]hsSeen{}, hsSent())
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func hsPut(t *testing.T, w *fatWriter, name string, b []byte) {
	t.Helper()
	if err := w.put(name, b); err != nil {
		t.Fatal(err)
	}
}

func hsExfat(t *testing.T) (*cutDev, *fatWriter) { return hsExfatOf(t, 1e9) }

func hsExfatOf(t *testing.T, n int64) (*cutDev, *fatWriter) {
	d := newCutDev(t, n/sector*sector)
	if err := formatCard(d, func(int64, int64) {}); err != nil {
		t.Fatal(err)
	}
	return d, volOf(t, d)
}

func hsFat32(t *testing.T) (*cutDev, *fatWriter) {
	d := newCutDev(t, 1<<30)
	fat32(d, 0, d.n, 8)
	return d, volOf(t, d)
}

const hsA, hsB = "PandoraOS/Flights/", "fpvos/recordings/PandoraOS/Flights/"

func TestHandyHighscoreCard(t *testing.T) {
	for name, mk := range map[string]func(*testing.T) (*cutDev, *fatWriter){"exfat": hsExfat, "fat32": hsFat32} {
		t.Run(name, func(t *testing.T) {
			p := newHsPhone(t)
			d, w := mk(t)
			one, two, other := hsMade{pilot: "Fly_1", seq: 1}.file(), hsMade{pilot: "Fly_2", seq: 2, best: 900}.file(), hsMade{seed: 1, pilot: "飞手", seq: 5}.file()
			broken := append([]byte{}, one...)
			broken[len(broken)/2] ^= 1
			hsPut(t, w, hsB+"PF-000002-20261224-1504.pflight", two)
			hsPut(t, w, hsA+"PF-000001-nodate.pflight", one)
			hsPut(t, w, hsB+"PF-000001-20261224-1504.pflight", one) // the same twice
			hsPut(t, w, hsA+"PF-000005-20261224-1504.pflight", other)
			hsPut(t, w, hsA+"PF-000009-20261224-1504.pflight", broken)
			hsPut(t, w, hsA+"PF-000010-20261224-1504.pflight", hsMade{seq: 10}.file()) // no name
			hsPut(t, w, hsA+"PF-000011-20261224-1504.pflight", make([]byte, 3))
			hsPut(t, w, hsA+"PF-000012-20261224-1504.pflight/PF-000013-20261224-1504.pflight", one)
			hsPut(t, w, hsA+"notes.txt", one)
			hsPut(t, w, "PF-000020-20261224-1504.pflight", hsMade{pilot: "falscher Ort", seq: 20}.file())
			p.put(3, d)
			p.cards = append(p.cards, phoneCard{ID: 4, State: "ask", Size: d.n}, phoneCard{ID: 5, State: "empty"})
			g := p.find(t)
			if len(g) != 2 || g[0].Pilot == g[1].Pilot {
				t.Fatalf("%+v", g)
			}
			for _, g := range g {
				if g.Card != 3 || g.Size != d.n || g.Letter != "" || g.Drive != "Leser" {
					t.Errorf("%+v", g)
				}
				if g.Pilot == "飞手" && len(g.Flights) != 1 || g.Pilot != "飞手" && (len(g.Flights) != 2 || g.Best != 900 || g.Flights[0].Seq != 1 || g.Flights[1].Pilot != "Fly_2") {
					t.Errorf("%+v", g)
				}
			}
			if len(p.got) != 0 {
				t.Error("sent without a click")
			}
			// what is sent is the file, byte for byte
			var f *hsFlight
			for _, g := range g {
				if g.Pilot == "飞手" {
					f = g.Flights[0]
				}
			}
			if b, err := hsAgain(f); err != nil || string(b) != string(other) {
				t.Error(len(b), err)
			}
			// another file in its place is not sent
			hsPut(t, w, hsA+"PF-000005-20261224-1504.pflight", hsMade{seed: 1, pilot: "anders", seq: 5}.file())
			if r := hsSend(t.Context(), []*hsFlight{f}); r.Stop != "card" || len(p.got) != 0 {
				t.Errorf("%+v", r)
			}
			// another card in the reader: nothing is read from it
			n := p.reads.Load()
			p.cards[0].ID = 9
			if _, err := hsAgain(f); err == nil || p.reads.Load() != n {
				t.Error("read from another card")
			}
			// what was sent is not offered again
			if err := hsRemember(f.ID); err != nil {
				t.Fatal(err)
			}
			p.devs[9] = p.devs[3]
			for _, g := range p.find(t) {
				for _, x := range g.Flights {
					if x.ID == f.ID {
						t.Error("offered again")
					}
				}
			}
		})
	}
}

// Only the newest flights, and a damaged card gives none.
func TestHandyHighscoreLimits(t *testing.T) {
	p := newHsPhone(t)
	d, w := hsExfatOf(t, 64e9) // its folders have room for so many
	for i := 1; i <= hsMaxFiles+3; i++ {
		hsPut(t, w, hsA+"PF-"+strings.Repeat("0", 6-len(itoa(i)))+itoa(i)+"-nodate.pflight", hsMade{pilot: "Viel", seq: uint32(i)}.file())
	}
	p.put(1, d)
	g := p.find(t)
	if len(g) != 1 || len(g[0].Flights) != hsMaxFiles || g[0].Flights[0].Seq != 4 {
		t.Fatal(len(g))
	}
	e, _ := hsExfat(t)
	e.File.WriteAt(make([]byte, 64), 1<<20+64) // the boot sector's numbers
	q := newHsPhone(t)
	q.put(1, e)
	if g := q.find(t); len(g) != 0 {
		t.Error(g)
	}
	q.devs[1] = newCutDev(t, 1<<28) // nothing on it at all
	q.cards[0].Size = 1 << 28
	if g := q.find(t); len(g) != 0 {
		t.Error(g)
	}
}

// A card job takes the card at once; pulled out is said as an error, not as "no flights".
func TestHandyHighscoreInterrupted(t *testing.T) {
	p := newHsPhone(t)
	d, w := hsExfat(t)
	for i := 1; i <= 40; i++ {
		hsPut(t, w, hsA+"PF-0000"+string(rune('0'+i/10))+string(rune('0'+i%10))+"-nodate.pflight", hsMade{pilot: "A", seq: uint32(i)}.file())
	}
	p.put(1, d)
	stop, begun := p.at, make(chan bool, 1)
	p.at = func(n int64) error {
		if n == 20 {
			begun <- true
		}
		time.Sleep(5 * time.Millisecond)
		return nil
	}
	res := make(chan error, 1)
	go func() { _, err := hsFind(map[string]hsSeen{}, nil); res <- err }()
	<-begun
	mu.Lock()
	startJob("card", "x")
	mu.Unlock()
	t0 := time.Now()
	hsQuiet()
	if n := p.open.Load(); n != 0 || time.Since(t0) > time.Second {
		t.Error("the card is still held", n, time.Since(t0))
	}
	if err := <-res; !errors.Is(err, errHsBusy) {
		t.Error(err)
	}
	n := p.reads.Load()
	if _, err := hsFind(map[string]hsSeen{}, nil); !errors.Is(err, errHsBusy) || p.reads.Load() != n {
		t.Error("read during a job", err)
	}
	mu.Lock()
	job = nil
	mu.Unlock()
	from := p.reads.Load()
	p.at = func(n int64) error {
		if n > from+15 {
			return &BlockError{BlockRemoved, "weg"}
		}
		return nil
	}
	seen := map[string]hsSeen{}
	if _, err := hsFind(seen, nil); !hsGone(err) {
		t.Error(err)
	}
	p.at = stop
	if g, err := hsFind(seen, nil); err != nil || len(g) != 1 || len(g[0].Flights) != 40 {
		t.Error(g, err)
	}
}

// The page's way: offered, only the chosen flights sent and only after the click.
func TestHandyHighscoreSend(t *testing.T) {
	p := newHsPhone(t)
	token = "geheim"
	h := handyRoutes(4711)
	type page struct {
		Rev     int
		Groups  []*hsGroup
		Sending bool
		Result  *hsResult
		Error   string
	}
	ask := func(path, body string) (o page) {
		r := httptest.NewRequest("POST", "http://127.0.0.1:4711"+path, strings.NewReader(body))
		r.Header.Set("X-Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		json.Unmarshal(w.Body.Bytes(), &o)
		return o
	}
	until := func(f func(o page) bool) (o page) {
		t.Helper()
		for range 300 {
			if o = ask("/api/highscores", ""); f(o) {
				return o
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("%+v", o)
		return o
	}
	d, w := hsExfat(t)
	a, b := hsMade{pilot: "A", seq: 1}.file(), hsMade{seed: 1, pilot: "B", seq: 1}.file()
	hsPut(t, w, hsA+"PF-000001-nodate.pflight", a)
	hsPut(t, w, hsB+"PF-000001-nodate.pflight", b)
	p.put(1, d)
	o := until(func(o page) bool { return len(o.Groups) == 2 })
	if len(p.got) != 0 {
		t.Fatal("sent without a click")
	}
	if ask("/api/highscores/send", `{"ids":[]}`).Error == "" || ask("/api/highscores/send", `{"ids":["x"]}`).Error == "" || len(p.got) != 0 {
		t.Error("sent something")
	}
	ask("/api/highscores/send", `{"ids":["`+o.Groups[0].Flights[0].ID+`"]}`)
	o = until(func(o page) bool { return !o.Sending && o.Result != nil })
	if len(p.got) != 1 || string(p.got[0]) != string(a) || o.Result.New != 1 || o.Result.Rank != 4 || len(o.Groups) != 1 || o.Groups[0].Pilot != "B" {
		t.Errorf("%+v %+v", o, o.Result)
	}
	ask("/api/highscores/skip", `{"ids":["`+o.Groups[0].Flights[0].ID+`"]}`)
	until(func(o page) bool { return len(o.Groups) == 0 })
	p.cards = nil
	until(func(o page) bool { hs.Lock(); defer hs.Unlock(); return hs.mark == "" })
	p.put(1, d)
	until(func(o page) bool { hs.Lock(); defer hs.Unlock(); return hs.mark != "" })
	if o = ask("/api/highscores", ""); len(o.Groups) != 0 || len(p.got) != 1 {
		t.Errorf("%+v", o)
	}
}
