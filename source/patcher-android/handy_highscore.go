//go:build android || handy

package main

// The flights for the online highscores (highscore.go) from the card in the phone's reader.
// Android does not see the card, so they are read as in a backup: block by block, and only
// reading. The search holds the card for a moment; a card job takes it away (hsQuiet).

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The reader; the tests put a file in its place.
var hsCards = phoneCards
var hsOpen = func(c *phoneCard) (Device, error) {
	b, err := takeCard(c, false)
	if err != nil {
		return nil, err
	}
	return hsReader{b, c}, nil
}

type hsReader struct {
	*BlockClient
	c *phoneCard
}

func (r hsReader) Close() error {
	defer closeCard(r.c)
	return r.BlockClient.Close()
}

// hsMark: a card put in, changed or written to has another number.
func hsMark() string {
	l, err := hsCards()
	if err != nil {
		return "?"
	}
	var b strings.Builder
	for _, c := range l {
		if c.State == "ok" {
			fmt.Fprintf(&b, "%d/%d ", c.ID, c.Size)
		}
	}
	return b.String()
}

// hsDev: nothing more is read once the app itself has work to do.
type hsDev struct{ Device }

func (d hsDev) ReadAt(p []byte, off int64) (int, error) {
	if !hsMayRead() {
		return 0, errHsBusy
	}
	return d.Device.ReadAt(p, off)
}

func (d hsDev) WriteAt([]byte, int64) (int, error) { return 0, errors.New("read only") }

// hsHold: f with the card's partitions.
func hsHold(c *phoneCard, f func(vs []*fatVol) error) error {
	hsIO.Lock()
	defer hsIO.Unlock()
	if !hsMayRead() {
		return errHsBusy
	}
	card, err := hsOpen(c)
	if err != nil {
		return err
	}
	defer card.Close()
	vs, err := cardVolumes(hsDev{card})
	if err != nil {
		return err
	}
	return f(vs)
}

func hsFile(v *fatVol, f fatFile) ([]byte, error) {
	if f.dir || f.size < hsMinFile || f.size > hsMaxFile {
		return nil, errHsFile
	}
	var b bytes.Buffer
	err := v.copyTo(&b, f, func(int64) {})
	return b.Bytes(), err
}

// hsFolder: the flight files in a folder, the newest hsMaxFiles.
func hsFolder(v *fatVol, dir string) ([]fatFile, error) {
	d, err := v.at(dir)
	if err != nil || d == nil || !d.dir {
		return nil, err
	}
	l, err := v.list(*d)
	if err != nil {
		return nil, err
	}
	l = slices.DeleteFunc(l, func(f fatFile) bool {
		return f.dir || f.size < hsMinFile || f.size > hsMaxFile || !hsName.MatchString(f.name)
	})
	seq := func(f fatFile) uint64 {
		n, _ := strconv.ParseUint(hsName.FindStringSubmatch(f.name)[1], 10, 64)
		return n
	}
	slices.SortStableFunc(l, func(a, b fatFile) int {
		if seq(a) > seq(b) {
			return -1
		} else if seq(a) < seq(b) {
			return 1
		}
		return 0
	})
	return l[:min(len(l), hsMaxFiles)], nil
}

// hsGone: the reader or the card, not a file on it.
func hsGone(err error) bool {
	var b *BlockError
	return errors.As(err, &b) && b.Code != BlockMedium
}

func init() { hsFind, hsAgain = hsFindCards, hsAgainCard }

// hsFindCards: as hsScan on the PC. With an error the groups are those found so far.
func hsFindCards(seen map[string]hsSeen, sent map[string]bool) ([]*hsGroup, error) {
	cards, err := hsCards()
	if err != nil {
		return nil, err
	}
	var out []*hsGroup
	var bad error
	have := map[string]bool{}
	left, end := int64(hsMaxRead), time.Now().Add(hsMaxTime)
	for _, c := range cards {
		if c.State != "ok" {
			continue
		}
		by := map[string]*hsGroup{}
		one := func(v *fatVol, dir string, i fatFile) error {
			at := fmt.Sprintf("%d/%d/%s/%s", c.ID, v.off, dir, i.name)
			s, ok := seen[at]
			if !ok || s.size != i.size {
				if left -= i.size; left < 0 || time.Now().After(end) {
					return nil
				}
				b, err := hsFile(v, i)
				if errors.Is(err, errHsBusy) || hsGone(err) {
					return err
				}
				s = hsSeen{size: i.size}
				if err == nil {
					s.f, _ = hsParse(b)
				}
				seen[at] = s
			}
			if s.f == nil || sent[s.f.ID] || have[s.f.ID] {
				return nil
			}
			have[s.f.ID] = true
			f := *s.f
			f.rel, f.card, f.size, f.off = dir+"/"+i.name, c.ID, c.Size, v.off
			g := by[f.Key]
			if g == nil {
				g = &hsGroup{Card: c.ID, Size: c.Size, Drive: hsDrive(c.Name), Pilot: f.Pilot}
				by[f.Key] = g
				out = append(out, g)
			}
			g.Flights = append(g.Flights, &f)
			g.Best = max(g.Best, f.Best)
			return nil
		}
		err := hsHold(&c, func(vs []*fatVol) error {
			for _, v := range vs {
				for _, dir := range hsDirs {
					l, err := hsFolder(v, dir)
					if errors.Is(err, errHsBusy) || hsGone(err) {
						return err
					}
					for _, i := range l { // a damaged folder: none
						if err := one(v, dir, i); err != nil {
							return err
						}
					}
				}
			}
			return nil
		})
		if errors.Is(err, errHsBusy) {
			return nil, err
		}
		if err != nil && !errors.Is(err, errFat) {
			bad = err
		}
	}
	for _, g := range out {
		slices.SortStableFunc(g.Flights, func(a, b *hsFlight) int { return int(int64(a.Seq) - int64(b.Seq)) })
	}
	return out, bad
}

// hsAgainCard reads a flight once more, from the very card it was found on.
func hsAgainCard(f *hsFlight) (b []byte, err error) {
	c := phoneCard{ID: f.card, Size: f.size}
	err = hsHold(&c, func(vs []*fatVol) error {
		for _, v := range vs {
			if v.off != f.off {
				continue
			}
			i, err := v.at(f.rel)
			if err != nil {
				return err
			}
			if i == nil {
				break
			}
			b, err = hsFile(v, *i)
			return err
		}
		return errHsFile
	})
	return b, err
}

func hsSending() bool {
	hs.Lock()
	defer hs.Unlock()
	return hs.sending
}
