// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// Quelle is where the picture comes from. Lies holds ONE connection and reports
// until it ends; the service calls it again. Another receiver (STAND-wlan-geraete.md:
// /live.h265 over USB) becomes a second Quelle that hands over fMP4 just the same.
type Quelle interface {
	Lies(ctx context.Context, e Empfaenger) error
}

// Empfaenger takes what a Quelle reads. The slices are kept: never write to them again.
type Empfaenger interface {
	Kopf(ftypMoov []byte, codec string)    // at each start of a stream
	Bild(moofMdat []byte, schluessel bool) // one picture
}

// Pausierer is an Empfaenger that wants to know that the source is there and holds its picture back.
type Pausierer interface{ Pause() }

// Ansager is a Quelle that has voice prompts too (the picture stream itself is silent).
type Ansager interface {
	// Ansagen reports prompts until ctx ends or an error comes.
	Ansagen(ctx context.Context, melde func(Ansage)) error
}

// Ansage is one voice prompt with its sound.
type Ansage struct {
	Datei string    // "de/battery.wav"
	Stufe int       // 1 important, 2 the rest
	Zeit  time.Time // when the VRX said it
	Wav   []byte
}

// What the later page shows as the source's state: keys, never the errors' text
// (Go puts the URL into those, and with it the VRX's code).
var (
	ErrCodeFehlt   = errors.New("code_fehlt")
	ErrCodeFalsch  = errors.New("code_falsch")
	ErrNichtPrivat = errors.New("nicht_privat")
	ErrNichtDa     = errors.New("nicht_da")
	ErrKeinBild    = errors.New("kein_bild")
)

// VRX is the VRX Pro's web page: /stream.mp4, with the guest code when it asks for one.
type VRX struct {
	host, code string
	client     *http.Client
	cookie     chan string // one slot: the guest cookie, shared by picture and prompts
	netz       atomic.Bool // it has the page for the WiFi, see ImNetz
	s          *sucher     // finds the number behind pandora.local; nil: host is one
}

// NeuVRX: address ("192.168.1.40", "pandora.local", with or without a port) and the guest
// code from the VRX's menu ("" over USB or its own hotspot). lokal allows 127.x, for tests.
func NeuVRX(adresse, code string, lokal bool) (*VRX, error) {
	adresse = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(adresse), "http://"), "/")
	h, p, err := net.SplitHostPort(adresse)
	if err != nil {
		h, p = adresse, ""
	}
	if ip, err := netip.ParseAddr(h); err == nil {
		if !privat(ip) || ip.IsLoopback() && !lokal {
			return nil, ErrNichtPrivat
		}
	} else if h = strings.ToLower(h); h != vrxName {
		return nil, ErrNichtPrivat
	}
	if n, err := strconv.Atoi(p); p != "" && (err != nil || n < 1 || n > 65535) {
		return nil, ErrNichtPrivat
	}
	if code = strings.TrimSpace(code); code != "" && !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
		return nil, ErrCodeFalsch
	}
	if p != "" {
		h = net.JoinHostPort(h, p)
	}
	d := net.Dialer{Timeout: 4 * time.Second, Control: func(_, a string, _ syscall.RawConn) error {
		// the address the name really led to
		ap, err := netip.ParseAddrPort(a)
		if err != nil || !privat(ap.Addr()) || ap.Addr().IsLoopback() && !lokal {
			return ErrNichtPrivat
		}
		return nil
	}}
	v := &VRX{host: h, code: code, cookie: make(chan string, 1)}
	if strings.HasPrefix(h, vrxName) {
		v.s = neuerSucher(v, lokal)
	}
	v.cookie <- ""
	v.client = &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			Proxy: nil, DisableKeepAlives: true, DisableCompression: true, ResponseHeaderTimeout: 20 * time.Second, MaxResponseHeaderBytes: 16 << 10,
			DialContext: func(ctx context.Context, _, a string) (net.Conn, error) {
				nr, fest := ctx.Value(festeNr{}).(netip.Addr)
				if !fest && v.s != nil {
					var err error
					if nr, err = v.s.finde(ctx); err != nil {
						return nil, &net.OpError{Op: "dial", Net: "tcp4", Err: err}
					}
				}
				if nr.IsValid() {
					_, p, err := net.SplitHostPort(a)
					if err != nil {
						return nil, err
					}
					a = net.JoinHostPort(nr.String(), p)
				}
				c, err := d.DialContext(ctx, "tcp4", a)
				if err != nil {
					if !fest && v.s != nil && ctx.Err() == nil {
						v.s.vergiss()
					}
					return nil, err
				}
				return stillConn{c}, nil
			},
		},
	}
	return v, nil
}

// stillConn: a VRX that went away without a word (armed, out of range) is given up after 20 s
// of silence on the prompts' long poll; the picture's reader has its own, shorter watch.
type stillConn struct{ net.Conn }

func (c stillConn) Read(b []byte) (int, error) {
	c.SetReadDeadline(time.Now().Add(20 * time.Second))
	return c.Conn.Read(b)
}

func (v *VRX) get(ctx context.Context, path, cookie string) (*http.Response, error) {
	q, err := http.NewRequestWithContext(ctx, "GET", "http://"+v.host+path, nil)
	if err != nil {
		return nil, ErrNichtDa
	}
	if cookie != "" {
		q.Header.Set("Cookie", cookie)
	}
	r, err := v.client.Do(q)
	if err != nil {
		if errors.Is(err, ErrNichtPrivat) {
			return nil, ErrNichtPrivat
		}
		return nil, ErrNichtDa // the real one carries the URL
	}
	return r, nil
}

// ImNetz: this unit has answered, and has the page for the WiFi. The receivers without WiFi have
// only the one for recordings over USB, which knows no /stream.mp4; so no menu either.
func (v *VRX) ImNetz() bool { return v.netz.Load() }

// Wie: the same unit as before with another code; what is known of it stays.
func (v *VRX) Wie(alt *VRX) {
	if v.host == alt.host {
		v.netz.Store(alt.netz.Load())
		if v.s != nil && alt.s != nil {
			nr, gilt, _ := alt.s.bekannt()
			v.s.mu.Lock()
			v.s.nr, v.s.gilt = nr, gilt
			v.s.mu.Unlock()
		}
	}
}

// open: GET as a guest; asked for the code, it logs in once and asks again. The login's
// connection is closed before the next one opens.
func (v *VRX) open(ctx context.Context, path string) (*http.Response, error) {
	c := <-v.cookie
	v.cookie <- c
	r, err := v.get(ctx, path, c)
	if err != nil || r.StatusCode != http.StatusForbidden {
		return r, err
	}
	r.Body.Close()
	if c, err = v.login(ctx, c); err != nil {
		return nil, err
	}
	if r, err = v.get(ctx, path, c); err == nil && r.StatusCode == http.StatusForbidden {
		r.Body.Close()
		return nil, ErrCodeFalsch
	}
	return r, err
}

// login: a new guest cookie, unless picture or prompts have fetched one since old was refused.
func (v *VRX) login(ctx context.Context, old string) (string, error) {
	if v.code == "" {
		return "", ErrCodeFehlt
	}
	c := <-v.cookie
	defer func() { v.cookie <- c }()
	if c != old {
		return c, nil
	}
	c = ""
	ctx, err := v.bestaetigt(ctx)
	if err != nil {
		return "", err
	}
	l, err := v.get(ctx, "/?c="+url.QueryEscape(v.code), "")
	if err != nil {
		return "", err
	}
	l.Body.Close()
	for _, k := range l.Cookies() {
		if k.Name == "pandora" {
			c = "pandora=" + k.Value
		}
	}
	if c == "" {
		return "", ErrCodeFalsch // five of these and the VRX locks: the service does not try again by itself
	}
	return c, nil
}

const stillBild = 8 * time.Second // nothing at all for so long: connect again

func (v *VRX) Lies(ctx context.Context, e Empfaenger) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	r, err := v.open(ctx, "/stream.mp4")
	if err != nil {
		if errors.Is(err, ErrCodeFehlt) || errors.Is(err, ErrCodeFalsch) {
			v.netz.Store(true) // only the page for the WiFi asks for a code
		} else if v.s != nil && ctx.Err() == nil {
			v.s.vergiss()
		}
		return err
	}
	v.netz.Store(r.StatusCode != http.StatusNotFound)
	defer r.Body.Close()
	if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "video/mp4") {
		if v.s != nil {
			v.s.vergiss() // perhaps another device has the number now
		}
		return ErrKeinBild
	}
	watch := time.AfterFunc(stillBild, cancel)
	defer watch.Stop()
	if err = readFMP4(stillReader{r.Body, watch, stillBild}, e); errors.Is(err, errStrom) {
		return ErrKeinBild
	}
	return ErrNichtDa
}

type stillReader struct {
	r io.Reader
	t *time.Timer
	d time.Duration
}

func (s stillReader) Read(b []byte) (int, error) {
	n, err := s.r.Read(b)
	if n > 0 {
		s.t.Reset(s.d)
	}
	return n, err
}

var stimmeRe = regexp.MustCompile(`^[a-z0-9_]{1,24}/[a-z0-9_]{1,40}\.wav$`)

func (v *VRX) Ansagen(ctx context.Context, melde func(Ansage)) error {
	since, wavs := "-1", map[string][]byte{}
	read := func(path string, max int64) ([]byte, error) {
		r, err := v.open(ctx, path)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()
		b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
		if err != nil || r.StatusCode != 200 || int64(len(b)) > max {
			return nil, ErrNichtDa
		}
		return b, nil
	}
	for ctx.Err() == nil {
		b, err := read("/api/sound?since="+since, 64<<10)
		if err != nil {
			return err
		}
		var a struct {
			ID  uint32 `json:"id"`
			Say []struct {
				F   string `json:"f"`
				L   int    `json:"l"`
				Age int    `json:"age"`
			} `json:"say"`
		}
		if json.Unmarshal(b, &a) != nil {
			return ErrNichtDa
		}
		since = strconv.FormatUint(uint64(a.ID), 10)
		now := time.Now()
		for _, s := range a.Say {
			if !stimmeRe.MatchString(s.F) {
				continue
			}
			w := wavs[s.F]
			if w == nil {
				if w, err = read("/voice/"+s.F, 1<<20); err != nil {
					continue
				}
				wavs[s.F] = w
			}
			melde(Ansage{Datei: s.F, Stufe: s.L, Zeit: now.Add(-time.Duration(s.Age) * time.Millisecond), Wav: w})
		}
		if len(a.Say) == 0 { // a VRX that answers at once must not be asked in a tight loop
			select {
			case <-ctx.Done():
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
	return ctx.Err()
}

// privat: home networks (10/8, 172.16/12, 192.168/16), link-local, this PC. Nothing else,
// carrier and VPN ranges (100.64/10) included.
func privat(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback()
}
