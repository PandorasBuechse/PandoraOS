// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

// Package nachbau: a VRX for tests and measurements. The same fMP4 as web/webstream.cpp
// makes it (one moof+mdat per picture, with tfdt, a keyframe every 2 s), the same door with a
// guest code, the voice prompts. Nothing of it is in the patcher.
package nachbau

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type VRX struct {
	Menue    *Menue // nil: a VRX without the menu over the network
	Code     string // "" : open, as over USB
	FPS      int
	Offen    atomic.Int32 // picture connections now
	Hoechst  atomic.Int32 // the most at one time
	Gesamt   atomic.Int32
	Falsch   atomic.Int32 // wrong codes given
	OhneNetz atomic.Bool  // a receiver without WiFi: no picture, no menu (web/usb_page.cpp)
	Schweigt atomic.Bool  // sends nothing: the VRX is gone without a word
	Pause    atomic.Bool  // the WiFi too weak: a sign of life instead of pictures
	Kopf     []byte
	bilder   [][]byte // AVCC samples
	keys     []bool

	mu    sync.Mutex
	zeit  map[uint32]time.Time // sequence number -> when it was sent
	seq   uint32
	trenn chan struct{}
	said  []string
	neu   chan struct{}
}

func box(typ string, parts ...[]byte) []byte {
	b := append(make([]byte, 4), typ...)
	for _, p := range parts {
		b = append(b, p...)
	}
	binary.BigEndian.PutUint32(b, uint32(len(b)))
	return b
}

func u32(v ...uint32) (b []byte) {
	for _, x := range v {
		b = binary.BigEndian.AppendUint32(b, x)
	}
	return
}

// Neu encodes a moving test picture with ffmpeg: H.264 Main, kbit/s as given, 6 s, looped.
func Neu(code string, fps, kbit int) (*VRX, error) {
	k := strconv.Itoa(kbit) + "k"
	raw, err := exec.Command("ffmpeg", "-v", "error", "-threads", "2", "-f", "lavfi", "-i",
		fmt.Sprintf("testsrc2=s=1280x720:r=%d,noise=alls=22:allf=t", fps), "-t", "6", "-pix_fmt", "yuv420p", "-c:v", "libx264",
		"-preset", "veryfast", "-profile:v", "main", "-level", "4.2", "-bf", "0", "-g", strconv.Itoa(2*fps), "-sc_threshold", "0",
		"-b:v", k, "-maxrate", k, "-bufsize", k, "-x264-params", "slices=2:nal-hrd=none", "-f", "mp4", "-movflags",
		"frag_every_frame+empty_moov+default_base_moof", "-").Output()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg: %w", err)
	}
	v := &VRX{Code: code, FPS: fps, zeit: map[uint32]time.Time{}, trenn: make(chan struct{}), neu: make(chan struct{})}
	for len(raw) >= 8 {
		n := int(binary.BigEndian.Uint32(raw))
		if n < 8 || n > len(raw) {
			break
		}
		switch string(raw[4:8]) {
		case "ftyp", "moov":
			v.Kopf = append(v.Kopf, raw[:n]...)
		case "mdat":
			s, key := raw[8:n], false
			for b := s; len(b) > 4; b = b[4+binary.BigEndian.Uint32(b):] {
				key = key || b[4]&31 == 5
			}
			v.bilder, v.keys = append(v.bilder, s), append(v.keys, key)
		}
		raw = raw[n:]
	}
	if len(v.bilder) != 6*fps || !v.keys[0] {
		return nil, fmt.Errorf("%d pictures", len(v.bilder))
	}
	return v, nil
}

// bild as minimp4 writes it (mp4e_write_fragment_header).
func (v *VRX) bild(i int, seq, nr uint32) []byte {
	s, dur := v.bilder[i], uint32(15360/v.FPS)
	trun := func(off uint32) []byte {
		if v.keys[i] {
			return box("trun", u32(0x305, 1, off, 0x2000000, dur, uint32(len(s))))
		}
		return box("trun", u32(0x301, 1, off, dur, uint32(len(s))))
	}
	moof := func(off uint32) []byte {
		return box("moof", box("mfhd", u32(0, seq)), box("traf", box("tfhd", u32(0x20020, 1, 0x1010000)), box("tfdt", u32(0x01000000, 0, nr*dur)), trun(off)))
	}
	m := moof(uint32(len(moof(0)) + 8))
	return append(m, box("mdat", s)...)
}

// Gesendet: when the picture with this number left the VRX.
func (v *VRX) Gesendet(seq uint32) (time.Time, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	t, ok := v.zeit[seq]
	return t, ok
}

// Letztes: the newest number.
func (v *VRX) Letztes() uint32 { v.mu.Lock(); defer v.mu.Unlock(); return v.seq }

// Reisst breaks the picture connection off.
func (v *VRX) Reisst() {
	v.mu.Lock()
	defer v.mu.Unlock()
	close(v.trenn)
	v.trenn = make(chan struct{})
}

// Sag: a voice prompt.
func (v *VRX) Sag(f string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.said = append(v.said, f)
	close(v.neu)
	v.neu = make(chan struct{})
}

func (v *VRX) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if v.OhneNetz.Load() {
		w.WriteHeader(404)
		return
	}
	if v.Menue != nil && strings.HasPrefix(r.URL.Path, "/api/menu") { // a door of its own
		v.Menue.ServeHTTP(w, r)
		return
	}
	if c, _ := r.Cookie("pandora"); v.Code != "" && (c == nil || c.Value != "gast") {
		switch {
		case r.URL.Path == "/" && r.URL.Query().Get("c") == v.Code:
			w.Header().Set("Set-Cookie", "pandora=gast; Path=/; HttpOnly; SameSite=Strict")
			w.Header().Set("Location", "/")
			w.WriteHeader(303)
		default:
			if r.URL.Query().Has("c") {
				v.Falsch.Add(1)
			}
			if r.URL.Path == "/" { // the page that asks for the code
				if w.Header().Set("Content-Type", "text/html; charset=utf-8"); r.URL.Query().Has("c") {
					w.WriteHeader(403)
				}
				io.WriteString(w, "<!DOCTYPE html><html><head><title>PandoraOS</title>")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(403)
			io.WriteString(w, `{"error":"not in this WiFi: use the VRX's own hotspot or USB"}`)
		}
		return
	}
	switch {
	case r.URL.Path == "/":
		io.WriteString(w, "<!DOCTYPE html><html><head><title>PandoraOS</title>")
	case r.URL.Path == "/stream.mp4":
		v.strom(w, r)
	case r.URL.Path == "/api/sound":
		v.mu.Lock()
		since, err := strconv.Atoi(r.URL.Query().Get("since"))
		if err != nil || since < 0 {
			since = len(v.said)
			v.mu.Unlock()
			fmt.Fprintf(w, `{"id":%d,"say":[]}`, since)
			return
		}
		neu := v.neu
		if len(v.said) <= since {
			v.mu.Unlock()
			select {
			case <-neu:
			case <-r.Context().Done():
			case <-time.After(15 * time.Second):
			}
			v.mu.Lock()
		}
		var b bytes.Buffer
		for i := since; i < len(v.said); i++ {
			if i > since {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"f":%q,"l":1,"age":20}`, v.said[i])
		}
		fmt.Fprintf(w, `{"id":%d,"say":[%s]}`, len(v.said), b.String())
		v.mu.Unlock()
	case len(r.URL.Path) > 7 && r.URL.Path[:7] == "/voice/":
		w.Write([]byte("RIFFtest"))
	default:
		w.WriteHeader(404)
	}
}

func (v *VRX) strom(w http.ResponseWriter, r *http.Request) {
	n := v.Offen.Add(1)
	defer v.Offen.Add(-1)
	v.Gesamt.Add(1)
	if n > v.Hoechst.Load() {
		v.Hoechst.Store(n)
	}
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Connection", "close")
	w.Write(v.Kopf)
	v.mu.Lock()
	trenn := v.trenn
	v.mu.Unlock()
	t := time.NewTicker(time.Second / time.Duration(v.FPS))
	defer t.Stop()
	nr := uint32(0) // since this connection began, as the VRX's muxer counts
	for i := 0; ; i = (i + 1) % len(v.bilder) {
		select {
		case <-r.Context().Done():
			return
		case <-trenn:
			return
		case <-t.C:
		}
		if v.Schweigt.Load() {
			i--
			if i < 0 {
				i = len(v.bilder) - 1
			}
			continue
		}
		if v.Pause.Load() {
			w.Write(box("free", []byte("PD-PAUSE")))
			w.(http.Flusher).Flush()
			time.Sleep(200 * time.Millisecond)
			i = len(v.bilder) - 1 // on from a keyframe
			continue
		}
		v.mu.Lock()
		v.seq++
		seq := v.seq
		v.zeit[seq] = time.Now()
		v.mu.Unlock()
		if _, err := w.Write(v.bild(i, seq, nr)); err != nil {
			return
		}
		nr++
		w.(http.Flusher).Flush()
	}
}

// Kopie: another VRX with the same pictures.
func (v *VRX) Kopie(code string) *VRX {
	return &VRX{Code: code, FPS: v.FPS, Kopf: v.Kopf, bilder: v.bilder, keys: v.keys,
		zeit: map[uint32]time.Time{}, trenn: make(chan struct{}), neu: make(chan struct{})}
}
