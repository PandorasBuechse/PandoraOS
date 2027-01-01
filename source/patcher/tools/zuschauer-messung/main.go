// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

// zuschauer-messung: how much the viewers' service costs. A rebuilt VRX (5 Mbit/s, 30
// pictures/s, a keyframe every 2 s) and N rebuilt viewers in this process, the service in
// one of its own, so that its CPU and RAM are its own. All over 127.0.0.x: no WiFi.
//
//	go run ./tools/zuschauer-messung [-dauer 40s] 12 24 50
//	go run ./tools/zuschauer-messung -seite 60s     (for a browser: prints address and code)
//	go run ./tools/zuschauer-messung -vrx 172.19.1.2:0  (the rebuilt VRX alone, for the real
//	    patcher, which refuses 127.x; see tools/test_seite_zentrale.py for its orders)
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"pandoraos/patcher/zuschauer"
	"pandoraos/patcher/zuschauer/nachbau"
)

const vrxCode = "123456"

func main() {
	dienst := flag.String("dienst", "", "")
	dauer := flag.Duration("dauer", 40*time.Second, "")
	seite := flag.Duration("seite", 0, "")
	allein := flag.String("vrx", "", "")
	flag.Parse()
	if *dienst != "" {
		q, err := zuschauer.NeuVRX(*dienst, vrxCode, true)
		if err != nil {
			log.Fatal(err)
		}
		d, err := zuschauer.Start(q, *dienst, 18100, zuschauer.Werte{Max: 60, Ton: true})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(d.Zustand().Port, d.Zustand().Code)
		io.Copy(io.Discard, os.Stdin) // until the parent is gone
		d.Stop()
		return
	}
	v, err := nachbau.Neu(vrxCode, 30, 5000)
	if err != nil {
		log.Fatal(err)
	}
	if *allein != "" {
		nurVRX(v.Kopie(fmt.Sprintf("%06d", rand.IntN(1e6))), *allein)
		return
	}
	if *seite > 0 {
		c, port, code := kind(v)
		fmt.Printf("http://127.0.0.1:%s/?c=%s\n", port, code)
		time.Sleep(*seite / 2)
		v.Reisst() // the VRX's connection breaks once
		time.Sleep(*seite / 2)
		c()
		return
	}
	fmt.Println("| Zuschauer | CPU (1 Kern=100 %) | RAM MB | Mbit/s raus | Verz. ms p50/p95/max | Bilder verloren normal | 1. Bild s Mittel/max | langsame: verloren, Verz. p95 ms | Abrisse | VRX-Verb. höchstens/gesamt |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|")
	for _, a := range flag.Args() {
		n, _ := strconv.Atoi(a)
		messe(v.Kopie(vrxCode), n, *dauer)
	}
}

// nurVRX serves the rebuilt VRX until stdin ends. Orders, one a line, each answered with one:
// reisst (the picture's connection breaks), stumm / spricht (connected, no pictures / again),
// menue neu / menue ... (the menu over the network, nachbau/menue.go),
// aus / an (the port closed / open again), stand (connections now, most at once, in all, wrong codes).
func nurVRX(v *nachbau.VRX, adresse string) {
	var s *http.Server
	var ln net.Listener
	an := func() {
		var err error
		ln, err = net.Listen("tcp", adresse)
		if err != nil {
			log.Fatal(err)
		}
		adresse = ln.Addr().String() // the same port the next time
		s = &http.Server{Handler: v}
		go s.Serve(ln)
	}
	an()
	fmt.Println(adresse, v.Code)
	for in := bufio.NewScanner(os.Stdin); in.Scan(); {
		if o, ok := strings.CutPrefix(in.Text(), "menue "); ok {
			if o == "neu" {
				v.Menue = nachbau.NeuesMenue("246810")
			} else if v.Menue != nil {
				fmt.Println(v.Menue.Befehl(o))
				continue
			}
			fmt.Println("ok")
			continue
		}
		switch in.Text() {
		case "reisst":
			v.Reisst()
		case "stumm", "spricht":
			v.Schweigt.Store(in.Text() == "stumm")
		case "ohnenetz", "mitnetz": // a receiver without WiFi: only the recordings' page over USB
			v.OhneNetz.Store(in.Text() == "ohnenetz")
			v.Reisst()
		case "aus":
			s.Close()
			ln.Close() // Serve may not have begun yet
		case "an":
			an()
		case "stand":
			fmt.Println(v.Offen.Load(), v.Hoechst.Load(), v.Gesamt.Load(), v.Falsch.Load())
			continue
		}
		fmt.Println("ok")
	}
	s.Close()
}

func kind(v *nachbau.VRX) (stop func(), port, code string) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	s := &http.Server{Handler: v}
	go s.Serve(ln)
	c := exec.Command(os.Args[0], "-dienst", ln.Addr().String())
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	c.Stderr = os.Stderr
	if err := c.Start(); err != nil {
		log.Fatal(err)
	}
	l, _ := bufio.NewReader(out).ReadString('\n')
	f := strings.Fields(l)
	if len(f) != 2 {
		log.Fatal("no service")
	}
	pid = c.Process.Pid
	return func() { in.Close(); c.Wait(); s.Close() }, f[0], f[1]
}

var pid int

// cpu seconds used, RSS in MB
func last() (cpu float64, rss float64) {
	b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	f := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:]))
	u, _ := strconv.ParseFloat(f[11], 64)
	s, _ := strconv.ParseFloat(f[12], 64)
	p, _ := strconv.ParseFloat(f[21], 64)
	return (u + s) / 100, p * float64(os.Getpagesize()) / 1e6
}

type werte struct {
	mu       sync.Mutex
	verz     []float64
	erstes   []float64
	verloren int
	bilder   int
	bytes    int
	abrisse  int
}

func messe(v *nachbau.VRX, n int, dauer time.Duration) {
	stop, port, code := kind(v)
	defer stop()
	time.Sleep(3 * time.Second)
	begin := time.Now()
	end := begin.Add(dauer)
	var normal, langsam werte
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w, bps, reisst := &normal, 0, false
			switch i % 10 {
			case 7: // 3 Mbit/s: less than the picture needs
				w, bps = &langsam, 3e6/8
			case 8: // gone without a word every few seconds, back at once
				reisst = true
			case 9: // comes later
				time.Sleep(dauer * time.Duration(20+i) / 100)
			}
			schaue(v, w, fmt.Sprintf("127.0.2.%d", i+1), port, code, end, bps, reisst, i)
		}()
	}
	time.Sleep(dauer / 5) // settled
	c0, _ := last()
	t0, high := time.Now(), 0.0
	for time.Until(end) > time.Second {
		time.Sleep(500 * time.Millisecond)
		_, r := last()
		high = max(high, r)
	}
	c1, _ := last()
	cpu := (c1 - c0) / time.Since(t0).Seconds() * 100
	wg.Wait()
	slices.Sort(normal.verz)
	slices.Sort(langsam.verz)
	slices.Sort(normal.erstes)
	p := func(x []float64, q float64) float64 {
		if len(x) == 0 {
			return 0
		}
		return x[int(q*float64(len(x)-1))]
	}
	sum := 0.0
	for _, e := range normal.erstes {
		sum += e
	}
	fmt.Printf("| %d | %.1f %% | %.0f | %.0f | %.1f / %.1f / %.0f | %d von %d | %.1f / %.1f | %d von %d, %.0f | %d | %d / %d |\n", n, cpu, high,
		float64(normal.bytes+langsam.bytes)*8/1e6/dauer.Seconds(), p(normal.verz, .5), p(normal.verz, .95), p(normal.verz, 1),
		normal.verloren, normal.bilder+normal.verloren, sum/float64(max(1, len(normal.erstes))), p(normal.erstes, 1),
		langsam.verloren, langsam.bilder+langsam.verloren, p(langsam.verz, .95), normal.abrisse, v.Hoechst.Load(), v.Gesamt.Load())
}

type gebremst struct {
	r   io.Reader
	bps int
}

func (g gebremst) Read(b []byte) (int, error) {
	if g.bps == 0 {
		return g.r.Read(b)
	}
	n, err := g.r.Read(b[:min(len(b), 8192)])
	time.Sleep(time.Duration(float64(n) / float64(g.bps) * 1e9))
	return n, err
}

func schaue(v *nachbau.VRX, w *werte, ip, port, code string, end time.Time, bps int, reisst bool, i int) {
	d := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(ip)}}
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	c.Transport = &http.Transport{DisableKeepAlives: true, Dial: func(n, a string) (net.Conn, error) {
		k, err := d.Dial(n, a)
		if err == nil && bps > 0 {
			k.(*net.TCPConn).SetReadBuffer(64 << 10)
		}
		return k, err
	}}
	r, err := c.Get("http://127.0.0.1:" + port + "/?c=" + code)
	if err != nil || len(r.Cookies()) == 0 {
		log.Fatal("not let in: ", err)
	}
	r.Body.Close()
	for time.Now().Before(end) {
		q, _ := http.NewRequest("GET", "http://127.0.0.1:"+port+"/strom.mp4", nil)
		q.AddCookie(r.Cookies()[0])
		t0 := time.Now()
		a, err := c.Do(q)
		if err != nil || a.StatusCode != 200 {
			log.Fatal("no picture: ", err)
		}
		until := end
		if reisst {
			until = time.Now().Add(time.Duration(4+i%5) * time.Second)
		}
		rd := bufio.NewReaderSize(gebremst{a.Body, bps}, 8192)
		var seq, prev uint32
		for time.Now().Before(until) && time.Now().Before(end) {
			var h [8]byte
			if _, err := io.ReadFull(rd, h[:]); err != nil {
				log.Fatal("stream broke off: ", err)
			}
			b := make([]byte, binary.BigEndian.Uint32(h[:])-8)
			if _, err := io.ReadFull(rd, b); err != nil {
				log.Fatal("stream broke off: ", err)
			}
			w.mu.Lock()
			w.bytes += len(b) + 8
			switch string(h[4:]) {
			case "moof":
				seq = binary.BigEndian.Uint32(b[bytes.Index(b, []byte("mfhd"))+8:])
			case "mdat":
				if s, ok := v.Gesendet(seq); ok {
					w.verz = append(w.verz, float64(time.Since(s).Microseconds())/1000)
				}
				if prev == 0 {
					w.erstes = append(w.erstes, time.Since(t0).Seconds())
				} else {
					w.verloren += int(seq - prev - 1)
				}
				prev = seq
				w.bilder++
			}
			w.mu.Unlock()
		}
		a.Body.Close()
		if reisst {
			w.mu.Lock()
			w.abrisse++
			w.mu.Unlock()
		}
	}
}
