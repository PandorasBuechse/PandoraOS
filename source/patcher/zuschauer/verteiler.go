// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"sync"
	"time"
)

// One picture, shared by everybody it goes to.
type paket struct {
	daten []byte
	kopf  []byte // ftyp+moov of its stream
	gen   uint   // which stream: another one needs its head first
	key   bool
	an    time.Time // when it came from the VRX
}

// What a viewer may have waiting. More, and it skips to the next keyframe: about two
// seconds at 5 Mbit/s, so a short dip of the WiFi loses nothing.
const (
	maxWarten     = 3 << 19 // 1.5 MB
	maxWartezeit  = 3 * time.Second
	maxSpeicher   = 96 << 20 // the delay's store
	maxVerzoegern = 60       // seconds
)

// abo is one picture connection. It never makes anybody wait: gib only puts pointers in.
type abo struct {
	mu       sync.Mutex
	q        []*paket
	bytes    int
	gen      uint
	wartet   bool // for a keyframe
	begonnen bool
	verloren int
	bilder   int
	wach     chan struct{}
}

func neuesAbo() *abo { return &abo{wartet: true, wach: make(chan struct{}, 1)} }

func (a *abo) gib(p *paket) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.q) > 0 && (a.bytes+len(p.daten) > maxWarten || p.an.Sub(a.q[0].an) > maxWartezeit) {
		// Behind: out with all of it, or up to a keyframe that is fresh enough to go on from.
		cut := len(a.q)
		for i, n := len(a.q)-1, 0; i > 0; i-- {
			if n += len(a.q[i].daten); n > maxWarten/2 {
				break
			}
			if a.q[i].key && p.an.Sub(a.q[i].an) < maxWartezeit/2 {
				cut = i
				break
			}
		}
		a.wartet = cut == len(a.q)
		a.verloren += cut
		a.q = append([]*paket(nil), a.q[cut:]...)
		a.bytes = 0
		for _, x := range a.q {
			a.bytes += len(x.daten)
		}
	}
	if a.wartet || p.gen != a.gen {
		if !p.key {
			if a.begonnen {
				a.verloren++
			}
			return
		}
		a.wartet, a.gen = false, p.gen
	}
	a.begonnen = true
	a.q = append(a.q, p)
	a.bytes += len(p.daten)
	select {
	case a.wach <- struct{}{}:
	default:
	}
}

// luecke: pictures were left out for all; go on at a keyframe.
func (a *abo) luecke() {
	a.mu.Lock()
	a.wartet = true
	a.mu.Unlock()
}

func (a *abo) nimm() *paket {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.q) == 0 {
		return nil
	}
	p := a.q[0]
	a.q[0] = nil
	a.q = a.q[1:]
	a.bytes -= len(p.daten)
	a.bilder++
	return p
}

func (a *abo) stand() (bilder, verloren int, hinten time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.q) > 0 {
		hinten = time.Since(a.q[0].an)
	}
	return a.bilder, a.verloren, hinten
}

// verteiler: from one source to all. The host's own picture (sofort) is live, the viewers'
// comes after the delay; prompts wait along with the picture.
type verteiler struct {
	mu      sync.Mutex
	kopf    []byte
	codec   string
	gen     uint
	sofort  map[*abo]bool
	abos    map[*abo]bool
	lager   []lagerteil
	bytes   int
	verz    time.Duration
	riss    bool // the next one released does not follow the last: keyframe needed
	timer   *time.Timer
	ansage  func(Ansage) // a prompt is due
	letztes time.Time    // the last picture from the VRX
	pause   time.Time    // its last word that it holds the picture back
	zaehler [2]int       // pictures, bytes: for the rates
	aus     bool
	neu     func() // the codec changed
}

type lagerteil struct {
	p  *paket
	a  *Ansage
	an time.Time
}

func neuerVerteiler(ansage func(Ansage), neu func()) *verteiler {
	return &verteiler{sofort: map[*abo]bool{}, abos: map[*abo]bool{}, ansage: ansage, neu: neu}
}

func (v *verteiler) Kopf(k []byte, codec string) {
	v.mu.Lock()
	v.kopf, v.gen = k, v.gen+1
	other := v.codec != codec
	v.codec = codec
	v.mu.Unlock()
	if other {
		v.neu()
	}
}

func (v *verteiler) Pause() {
	v.mu.Lock()
	v.pause = time.Now()
	v.mu.Unlock()
}

func (v *verteiler) Bild(b []byte, key bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	p := &paket{daten: b, kopf: v.kopf, gen: v.gen, key: key, an: time.Now()}
	v.letztes = p.an
	v.zaehler[0]++
	v.zaehler[1] += len(b)
	for a := range v.sofort {
		a.gib(p)
	}
	v.lager = append(v.lager, lagerteil{p: p, an: p.an})
	v.bytes += len(b)
	v.raus()
}

func (v *verteiler) sage(a Ansage) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lager = append(v.lager, lagerteil{a: &a, an: time.Now()})
	v.raus()
}

func (v *verteiler) setVerz(d time.Duration) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.verz = d
	v.raus()
}

// raus releases what is due and comes back for the next. Called with mu held.
func (v *verteiler) raus() {
	if v.aus {
		return
	}
	now, n := time.Now(), 0
	for n < len(v.lager) && (now.Sub(v.lager[n].an) >= v.verz || v.bytes > maxSpeicher) {
		if p := v.lager[n].p; p != nil {
			v.bytes -= len(p.daten)
		}
		n++
	}
	due := v.lager[:n]
	// Much at once: the delay was shortened. Only the newest from a keyframe on, or nobody
	// would ever see the shorter delay.
	if n > 1 && due[n-1].an.Sub(due[0].an) > time.Second {
		cut := n
		for i := n - 1; i >= 0; i-- {
			if due[i].p != nil && due[i].p.key {
				cut = i
				break
			}
		}
		due, v.riss = due[cut:], true
	}
	for _, t := range due {
		if t.a != nil {
			v.ansage(*t.a)
			continue
		}
		for a := range v.abos {
			if v.riss {
				a.luecke()
			}
			a.gib(t.p)
		}
		v.riss = false
	}
	clear(v.lager[:n])
	v.lager = v.lager[n:]
	if len(v.lager) == 0 {
		v.lager = nil
	}
	if v.timer != nil {
		v.timer.Stop()
		v.timer = nil
	}
	if len(v.lager) > 0 {
		v.timer = time.AfterFunc(v.verz-now.Sub(v.lager[0].an), func() {
			v.mu.Lock()
			defer v.mu.Unlock()
			v.raus()
		})
	}
}

func (v *verteiler) dazu(a *abo, sofort bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if sofort {
		v.sofort[a] = true
	} else {
		v.abos[a] = true
	}
}

func (v *verteiler) weg(a *abo) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.sofort, a)
	delete(v.abos, a)
}

func (v *verteiler) schluss() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.aus, v.lager = true, nil
	if v.timer != nil {
		v.timer.Stop()
	}
}
