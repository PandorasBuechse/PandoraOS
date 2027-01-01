// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pandoraos/patcher/zuschauer/nachbau"
)

// horch is a device that writes down all it is asked.
type horch struct {
	mu sync.Mutex
	h  http.Handler
	b  bytes.Buffer
}

func (g *horch) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	r.Header.Write(&g.b)
	g.b.WriteString(r.Method + " " + r.Host + r.URL.String() + "\n")
	h := g.h
	g.mu.Unlock()
	h.ServeHTTP(w, r)
}
func (g *horch) gehoert() string      { g.mu.Lock(); defer g.mu.Unlock(); return g.b.String() }
func (g *horch) jetzt(h http.Handler) { g.mu.Lock(); g.h = h; g.mu.Unlock() }

func horche(t *testing.T, adr string, h http.Handler) (*horch, string) {
	l, err := net.Listen("tcp4", adr)
	if err != nil {
		t.Fatal(err)
	}
	g := &horch{h: h}
	s := &httptest.Server{Listener: l, Config: &http.Server{Handler: g}}
	s.Start()
	t.Cleanup(s.Close)
	_, p, _ := net.SplitHostPort(l.Addr().String())
	return g, p
}

// beiName: a VRX by its name; what the ways find is set by the test, nothing leaves this PC.
func beiName(t *testing.T, port, code string, w ...weg) *VRX {
	v, err := NeuVRX("pandora.local:"+port, code, true)
	if err != nil {
		t.Fatal(err)
	}
	v.s.wege, v.s.netze = w, func() []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix("127.0.0.0/24")} }
	return v
}

func fest(zahl *atomic.Int32, nrs ...string) weg {
	return func(_ context.Context, _ []netip.Prefix, melde func(netip.Addr)) {
		if zahl != nil {
			zahl.Add(1)
		}
		for _, n := range nrs {
			melde(netip.MustParseAddr(n))
		}
	}
}

func TestNameEinmal(t *testing.T) {
	ctx := context.Background()
	m := nachbau.NeuesMenue("246810")
	g, port := horche(t, "127.0.0.1:0", &nachbau.VRX{Code: "123456", Menue: m})
	var n atomic.Int32
	haengt := func(ctx context.Context, _ []netip.Prefix, _ func(netip.Addr)) { <-ctx.Done() } // Windows, looking for the name
	v := beiName(t, port, "123456", haengt, fest(&n, "127.0.0.1"))
	me, a := NeuMenue(v), time.Now()
	if err := me.Anmelden(ctx, "246810"); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(a); d > time.Second {
		t.Error("held up by the way that hangs:", d)
	}
	for range 5 {
		if _, err := me.Lies(ctx, 0); err != nil {
			t.Fatal(err)
		}
	}
	if n.Load() != 1 {
		t.Errorf("searched %d times", n.Load())
	}
	if h, nr := v.Adresse(); h != "pandora.local:"+port || nr != "127.0.0.1" {
		t.Error(h, nr)
	}
	if s := g.gehoert(); !strings.Contains(s, "pandora.local:"+port+"/api/menu") || strings.Contains(s, "127.0.0.1") {
		t.Error("the Host is not the name:\n", s)
	}
}

// The number belongs to another device now: it gets no code, the VRX is found where it is.
func TestNummerFremd(t *testing.T) {
	ctx := context.Background()
	g, port := horche(t, "127.0.0.2:0", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("<title>Printer</title>")) }))
	m := nachbau.NeuesMenue("246810")
	horche(t, "127.0.0.1:"+port, &nachbau.VRX{Code: "123456", Menue: m})
	v := beiName(t, port, "123456", fest(nil, "127.0.0.2", "127.0.0.1"))
	v.Merke("127.0.0.2")
	if err := NeuMenue(v).Anmelden(ctx, "246810"); err != nil {
		t.Fatal(err)
	}
	if _, nr := v.Adresse(); nr != "127.0.0.1" {
		t.Error("found", nr)
	}
	// only the other one there, by name and by number, picture and menu
	v = beiName(t, port, "123456", fest(nil, "127.0.0.2"))
	will(t, "name, menu", NeuMenue(v).Anmelden(ctx, "246810"), ErrNichtDa)
	if _, nr := v.Adresse(); nr != "127.0.0.2" {
		t.Error("the page cannot say what was tried:", nr)
	}
	v, _ = NeuVRX("127.0.0.2:"+port, "123456", true)
	will(t, "number, menu", NeuMenue(v).Anmelden(ctx, "246810"), ErrMenueAlt)
	g.jetzt(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(403) }))
	will(t, "number, picture", v.Lies(ctx, nil), ErrKeinVRX)
	// it was the VRX, and is another device from the login on
	g.jetzt(&nachbau.VRX{Code: "123456", Menue: nachbau.NeuesMenue("111111")})
	v = beiName(t, port, "123456", fest(nil, "127.0.0.2"))
	if _, err := v.s.finde(ctx); err != nil {
		t.Fatal(err)
	}
	g.jetzt(http.NotFoundHandler())
	will(t, "changed", NeuMenue(v).Anmelden(ctx, "246810"), ErrMenueAlt)
	if s := g.gehoert(); strings.Contains(s, "246810") || strings.Contains(s, "123456") {
		t.Error("a code went to an unconfirmed address:\n", s)
	}
}

func TestNummerErlaubt(t *testing.T) {
	v, _ := NeuVRX("pandora.local", "", false)
	v.s.netze = func() []netip.Prefix {
		return []netip.Prefix{netip.MustParsePrefix("192.168.1.20/24"), netip.MustParsePrefix("127.0.0.1/8")}
	}
	var gefragt []string
	v.s.echt = func(_ context.Context, a netip.Addr) error { gefragt = append(gefragt, a.String()); return ErrKeinVRX }
	v.s.wege = []weg{fest(nil, "8.8.8.8", "192.168.2.5", "127.0.0.1", "10.0.0.1", "::1", "::ffff:192.168.1.40")}
	if _, err := v.s.finde(context.Background()); err != ErrNichtDa {
		t.Error(err)
	}
	if strings.Join(gefragt, " ") != "192.168.1.40" {
		t.Error("asked:", gefragt)
	}
	// not found: the next one asks nothing for a while
	if v.s.finde(context.Background()); len(gefragt) != 1 {
		t.Error("asked again at once")
	}
}

// The VRX moved: the old number is dropped when no connection comes about.
func TestNummerWechselt(t *testing.T) {
	ctx := context.Background()
	_, port := horche(t, "127.0.0.1:0", &nachbau.VRX{Menue: nachbau.NeuesMenue("246810")})
	v := beiName(t, port, "", fest(nil, "127.0.0.1"))
	v.s.nr, v.s.gilt = netip.MustParseAddr("127.0.0.9"), true
	if _, err := v.get(ctx, "/", ""); err != ErrNichtDa {
		t.Fatal(err)
	}
	if r, err := v.get(ctx, "/", ""); err != nil {
		t.Error("not found again:", err)
	} else {
		r.Body.Close()
	}
}

// The question as the VRX's mdns_answer() takes it, and its answer to the letter.
func TestMDNS(t *testing.T) {
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	go func() {
		b := make([]byte, 1500)
		for i := 0; ; i++ {
			n, von, err := c.ReadFrom(b)
			if err != nil {
				return
			}
			if i == 0 {
				continue // lost
			}
			if string(b[2:n]) != "\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x07pandora\x05local\x00\x00\x01\x00\x01" {
				t.Errorf("question %q", b[:n])
			}
			a := "\x84\x00\x00\x00\x00\x01\x00\x00\x00\x00\x07pandora\x05local\x00\x00\x01\x80\x01\x00\x00\x00\x78\x00\x04\xc0\xa8\x01\x28"
			c.WriteTo([]byte("\x00\x00"+a), von) // to somebody else's question
			c.WriteTo(append([]byte{b[0], b[1]}, a...), von)
		}
	}()
	var got []string
	mdnsFrage(context.Background(), netip.MustParseAddr("127.0.0.1"), c.LocalAddr().String(), func(a netip.Addr) { got = append(got, a.String()) })
	if strings.Join(got, " ") != "192.168.1.40" {
		t.Error(got)
	}
	u, _ := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	defer u.Close()
	if err := multicastUeber(u, netip.MustParseAddr("127.0.0.1")); err != nil {
		t.Error("the adapter cannot be chosen:", err)
	}
}

func FuzzMDNSAntwort(f *testing.F) {
	f.Add([]byte("\x00\x01\x84\x00\x00\x00\x00\x01\x00\x00\x00\x00\x07pandora\x05local\x00\x00\x01\x80\x01\x00\x00\x00\x78\x00\x04\xc0\xa8\x01\x28"))
	f.Add([]byte("\x00\x01\x84\x00\x00\x01\x00\x01\x00\x00\x00\x00\xc0\x0c\x00\x01\x00\x01"))
	f.Fuzz(func(t *testing.T, b []byte) { mdnsAntwort(b, 1) })
}
