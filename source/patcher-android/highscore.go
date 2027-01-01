// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12.5: the trick counter's flights from the card onto the online highscores.
//
// The VRX keeps every flight with tricks as a signed file on its card
// (kestrel-gnd motion/flight_file.cpp: PandoraOS/Flights/PF-<number>-<date>.pflight).
// The highscore page sends exactly these files to its server, without a login:
// the signature inside says whose flight it is. The patcher does the same, for
// what it finds on the cards at the PC, and only when the user clicks.
//
// Until that click nothing goes over the net, no question to the server either.
// What was sent before is kept here (hsSentFile). pilot.key, the secret half of
// the signature, is never opened.
//
// The search only reads, one file at a time, and stays away from the cards while
// the patcher itself works on one (hsQuiet).

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Where the highscore page (docs/highscores) sends its files; a variable for the tests.
var hsURL = "https://pandoraos-highscores.pandoraos.workers.dev"

const (
	hsMinFile  = 8 + 12 + 64
	hsMaxFile  = 16 << 20  // the server takes no more either
	hsMaxFiles = 300       // the newest of a folder; also what the server takes a day
	hsMaxRead  = 256 << 20 // for one search
	hsMaxNames = 20000     // entries looked at in a folder
	hsMaxTime  = time.Minute
)

// From a drive's root. The second: the receivers that record into a folder of the card.
var hsDirs = []string{"PandoraOS/Flights", "fpvos/recordings/PandoraOS/Flights"}

var hsName = regexp.MustCompile(`^PF-(\d{6,10})-(\d{8}-\d{4}|nodate)\.pflight$`)

// ------------------------------------------------------------ the file --

type hsHeader struct {
	V       int     `json:"v"`
	Scoring int     `json:"scoring"`
	Fw      string  `json:"fw"`
	Air     string  `json:"air"`
	Pilot   string  `json:"pilot"`
	Start   *string `json:"start"`
	Key     string  `json:"key"`
	Prev    string  `json:"prev"`
	Seq     uint32  `json:"seq"`
	Src     struct {
		FC  int `json:"fc"`
		Cam int `json:"cam"`
	} `json:"src"`
}

type hsSummary struct {
	Best     int      `json:"best"`
	BestAt   int      `json:"best_at"`
	Total    int      `json:"total"`
	ComboMax int      `json:"combo_max"`
	Kinds    int      `json:"kinds"`
	Tricks   [][5]int `json:"tricks"` // end ms, kind, points, combo, repeats
	Crash    int      `json:"crash"`
	ArmedMs  int      `json:"armed_ms"`
}

// hsFlight: all that a file says, for the page. Nothing else is in it: hsParse
// refuses a file with anything it does not show here.
type hsFlight struct {
	ID       string `json:"id"` // as the server names it: SHA-512, the first 32 bytes
	Pilot    string `json:"pilot"`
	Start    string `json:"start"` // UTC, "" unknown
	Best     int    `json:"best"`
	Total    int    `json:"total"`
	Tricks   int    `json:"tricks"`
	ArmedMs  int    `json:"ms"`
	Readings int    `json:"readings"`
	Fw       string `json:"fw"`
	Air      string `json:"air"`
	Key      string `json:"key"` // the public half: what the server knows this VRX by
	Seq      uint32 `json:"seq"`
	Bytes    int    `json:"bytes"`

	letter, rel string
	card        int // the phone's: which card, how big, and where the partition is (handy_highscore.go)
	size, off   int64
}

var (
	errHsFile   = errors.New("no flight file")
	errHsSig    = errors.New("the signature does not fit")
	errHsNoName = errors.New("no pilot name")
)

var hsVersion = regexp.MustCompile(`^[0-9A-Za-z._+ ()/-]{0,64}$`)
var hsHex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// hsEscape: as motion/flight_file.cpp, json_escape.
func hsEscape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < 0x20:
			fmt.Fprintf(&b, "\\u%04x", c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// text: the header as the VRX writes it (build_flight_file).
func (h *hsHeader) text() string {
	start := "null"
	if h.Start != nil {
		start = `"` + hsEscape(*h.Start) + `"`
	}
	return fmt.Sprintf(`{"v":1,"scoring":2,"fw":"%s","air":"%s","pilot":"%s","start":%s,"key":"%s","prev":"%s","seq":%d,"src":{"fc":%d,"cam":%d}}`,
		hsEscape(h.Fw), hsEscape(h.Air), hsEscape(h.Pilot), start, h.Key, h.Prev, h.Seq, h.Src.FC, h.Src.Cam)
}

// text: as motion/tricks.cpp, summary_locked.
func (s *hsSummary) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, `{"best":%d,"best_at":%d,"total":%d,"combo_max":%d,"kinds":%d,"tricks":[`, s.Best, s.BestAt, s.Total, s.ComboMax, s.Kinds)
	for i, t := range s.Tricks {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "[%d,%d,%d,%d,%d]", t[0], t[1], t[2], t[3], t[4])
	}
	fmt.Fprintf(&b, `],"crash":%d,"armed_ms":%d}`, s.Crash, s.ArmedMs)
	return b.String()
}

func hsPlainName(s string) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 64 {
		return false
	}
	for _, r := range s {
		if r != ' ' && !unicode.IsGraphic(r) || unicode.Is(unicode.Cf, r) { // no control characters, none that turn the writing round
			return false
		}
	}
	return true
}

// hsParse reads and checks a file. The card is not to be trusted: every length and
// number has its limit, the signature must fit, and header and summary must be
// byte for byte what the VRX writes for the values in them. So nothing that the
// page does not show can hide in the text of a file. The points themselves are the
// server's to check, it scores the readings again.
func hsParse(b []byte) (*hsFlight, error) {
	if len(b) < hsMinFile || len(b) > hsMaxFile || string(b[:8]) != "PFLIGHT1" {
		return nil, errHsFile
	}
	signed := b[:len(b)-ed25519.SignatureSize]
	p := 8
	num := func() (int, bool) {
		if len(signed)-p < 4 {
			return 0, false
		}
		v := binary.LittleEndian.Uint32(signed[p:])
		p += 4
		return int(v), int64(v) <= hsMaxFile
	}
	n, ok := num()
	if !ok || n > 4096 || n > len(signed)-p {
		return nil, errHsFile
	}
	head := signed[p : p+n]
	p += n
	events, ok := num()
	if !ok {
		return nil, errHsFile
	}
	readings := 0
	for i := 0; i < events; i++ {
		if len(signed)-p < 5 {
			return nil, errHsFile
		}
		switch signed[p] {
		case 'S':
			p += 13
			readings++
		case 'A', 'D':
			p += 5
		default:
			return nil, errHsFile
		}
	}
	if p > len(signed) {
		return nil, errHsFile
	}
	if n, ok = num(); !ok || n > 1<<20 || n != len(signed)-p {
		return nil, errHsFile
	}
	sum := signed[p:]

	var h hsHeader
	var s hsSummary
	if json.Unmarshal(head, &h) != nil || json.Unmarshal(sum, &s) != nil || h.text() != string(head) || s.text() != string(sum) {
		return nil, errHsFile
	}
	if !hsHex.MatchString(h.Key) || h.Prev != "" && !hsHex.MatchString(h.Prev) ||
		!hsVersion.MatchString(h.Fw) || !hsVersion.MatchString(h.Air) || !hsPlainName(h.Pilot) {
		return nil, errHsFile
	}
	start := ""
	if h.Start != nil {
		t, err := time.Parse("2006-01-02T15:04:05Z", *h.Start)
		if err != nil || t.Year() < 2024 || t.Year() > 2099 {
			return nil, errHsFile
		}
		start = *h.Start
	}
	in := func(v, lo, hi int) bool { return v >= lo && v <= hi }
	const day = 24 * 3600 * 1000
	if !in(s.Best, 1, 1e7) || !in(s.Total, s.Best, 1e7) || !in(s.BestAt, 0, day) || !in(s.ArmedMs, 0, day) || !in(s.ComboMax, 0, 1e4) || !in(s.Kinds, 1, 64) ||
		!in(s.Crash, 0, 1) || !in(len(s.Tricks), 1, 20000) || !in(h.Src.FC, 0, hsMaxFile) || !in(h.Src.Cam, 0, hsMaxFile) {
		return nil, errHsFile
	}
	for _, t := range s.Tricks {
		if !in(t[0], 0, day) || !in(t[1], 0, 63) || !in(t[2], 0, 1e5) || !in(t[3], 0, 1e4) || !in(t[4], 0, 1e4) {
			return nil, errHsFile
		}
	}
	key, _ := hex.DecodeString(h.Key)
	if !ed25519.Verify(key, signed, b[len(signed):]) {
		return nil, errHsSig
	}
	if strings.TrimSpace(h.Pilot) == "" {
		return nil, errHsNoName // the server takes none without
	}
	id := sha512.Sum512(b)
	return &hsFlight{ID: hex.EncodeToString(id[:32]), Pilot: h.Pilot, Start: start, Best: s.Best, Total: s.Total, Tricks: len(s.Tricks), ArmedMs: s.ArmedMs,
		Readings: readings, Fw: h.Fw, Air: h.Air, Key: h.Key, Seq: h.Seq, Bytes: len(b)}, nil
}

// ---------------------------------------------------------- the search --

type hsGroup struct { // one VRX's flights on one drive
	Letter  string      `json:"letter"`
	Drive   string      `json:"drive"`
	Card    int         `json:"card,omitempty"` // on the phone, where a card has no letter: its number and size
	Size    int64       `json:"size,omitempty"`
	Pilot   string      `json:"pilot"` // on its newest flight
	Best    int         `json:"best"`
	Flights []*hsFlight `json:"flights"` // oldest first
}

type hsResult struct { // what became of the last click
	New     int    `json:"new"`
	Dup     int    `json:"dup"`
	Flagged int    `json:"flagged"` // taken, but not on the list
	Refused int    `json:"refused"`
	Why     string `json:"why,omitempty"` // of the last refused or flagged one: the server's code, if it is one the page knows
	Rank    int    `json:"rank,omitempty"`
	Best    bool   `json:"best,omitempty"` // a new personal best
	Stop    string `json:"stop,omitempty"` // ended early: network, limit, server, card, busy, user
	Left    int    `json:"left,omitempty"`
}

var hs struct {
	sync.Mutex
	mark     string // the drives as the last search saw them
	scanning bool
	fails    int // times in a row that Windows gave no list of drives
	groups   []*hsGroup
	seen     map[string]hsSeen // files read before, until the patcher ends
	rev      int               // goes up with every change, for the page
	acts     int               // goes up when the user sends or skips: a search under way knows nothing of it
	sending  bool
	done     int
	total    int
	cancel   context.CancelFunc
	result   *hsResult
}

type hsSeen struct {
	size int64
	mod  time.Time
	f    *hsFlight // nil: refused
}

// hsIO is held while a file of a card is open.
var hsIO sync.Mutex

var errHsBusy = errors.New("the patcher is at work")

// hsMayRead: not while the patcher works on a card or puts an image together.
// Only the firmware's download is no reason to wait: at the first start it takes minutes.
func hsMayRead() bool {
	mu.Lock()
	defer mu.Unlock()
	return !busy() || job.Kind == "download" && job.What != "" && (job.Phase == "" || job.Phase == "caddx")
}

// hsQuiet: called once a card job has started (mu not held). When it returns, no file
// of a card is open here, and none will be until the job is over. A card that does not
// answer must not hold up the job for longer than this.
func hsQuiet() {
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if hsIO.TryLock() {
			hsIO.Unlock()
			return
		}
	}
}

// hsRead: a regular file on that drive, whole. Links that lead off the drive are not followed.
func hsRead(root *os.Root, rel string) ([]byte, error) {
	hsIO.Lock()
	defer hsIO.Unlock()
	if !hsMayRead() {
		return nil, errHsBusy
	}
	st, err := root.Lstat(rel)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() < hsMinFile || st.Size() > hsMaxFile {
		return nil, errHsFile
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, hsMaxFile+1))
	if err == nil && int64(len(b)) != st.Size() {
		err = errHsFile
	}
	return b, err
}

// hsList: the flight files in a folder, the newest hsMaxFiles.
func hsList(root *os.Root, dir string) ([]fs.FileInfo, error) {
	hsIO.Lock()
	defer hsIO.Unlock()
	if !hsMayRead() {
		return nil, errHsBusy
	}
	d, err := root.Open(dir)
	if err != nil {
		return nil, nil // most drives have none
	}
	defer d.Close()
	var es []fs.DirEntry
	for read := 0; read < hsMaxNames; {
		l, err := d.ReadDir(500)
		read += len(l)
		for _, e := range l {
			if hsName.MatchString(e.Name()) {
				es = append(es, e)
			}
		}
		if err != nil || len(l) == 0 {
			break
		}
	}
	seq := func(e fs.DirEntry) uint64 {
		n, _ := strconv.ParseUint(hsName.FindStringSubmatch(e.Name())[1], 10, 64)
		return n
	}
	sort.Slice(es, func(a, b int) bool { return seq(es[a]) > seq(es[b]) })
	var out []fs.FileInfo
	for _, e := range es {
		if len(out) == hsMaxFiles {
			break
		}
		if i, err := e.Info(); err == nil && i.Mode().IsRegular() && i.Size() >= hsMinFile && i.Size() <= hsMaxFile {
			out = append(out, i)
		}
	}
	return out, nil
}

// hsScan looks through every drive Windows lists as USB, SD or MMC. errHsBusy: broken off.
func hsScan(disks []Disk, seen map[string]hsSeen, sent map[string]bool) ([]*hsGroup, error) {
	var out []*hsGroup
	have := map[string]bool{} // the same flight on a second drive counts once
	left, end := int64(hsMaxRead), time.Now().Add(hsMaxTime)
	for _, d := range disks {
		for _, l := range d.Letters {
			if slices.Contains(d.sys, l) {
				continue
			}
			root, err := os.OpenRoot(volumeRoot(l))
			if err != nil {
				continue
			}
			by := map[string]*hsGroup{}
			for _, dir := range hsDirs {
				files, err := hsList(root, dir)
				if err != nil {
					root.Close()
					return nil, err
				}
				for _, i := range files {
					rel := dir + "/" + i.Name()
					at := fmt.Sprintf("%d/%s/%s/%s", d.Number, d.Serial, l, rel)
					s, ok := seen[at]
					if !ok || s.size != i.Size() || !s.mod.Equal(i.ModTime()) {
						if left -= i.Size(); left < 0 || time.Now().After(end) {
							break
						}
						b, err := hsRead(root, rel)
						if errors.Is(err, errHsBusy) {
							root.Close()
							return nil, err
						}
						s = hsSeen{size: i.Size(), mod: i.ModTime()}
						if err == nil {
							s.f, _ = hsParse(b)
						}
						if err == nil || errors.Is(err, errHsFile) {
							seen[at] = s
						}
					}
					if s.f == nil || sent[s.f.ID] || have[s.f.ID] {
						continue
					}
					have[s.f.ID] = true
					f := *s.f
					f.letter, f.rel = l, rel
					g := by[f.Key]
					if g == nil {
						g = &hsGroup{Letter: l, Drive: hsDrive(d.Name), Pilot: f.Pilot}
						by[f.Key] = g
						out = append(out, g)
					}
					g.Flights = append(g.Flights, &f)
					g.Best = max(g.Best, f.Best)
				}
			}
			root.Close()
		}
	}
	for _, g := range out {
		sort.SliceStable(g.Flights, func(a, b int) bool { return g.Flights[a].Seq < g.Flights[b].Seq })
	}
	return out, nil
}

func hsDrive(s string) string {
	s = strings.Map(func(r rune) rune {
		if !unicode.IsGraphic(r) {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > 40 {
		s = string(r[:40])
	}
	return s
}

// hsFind looks through the cards that are there, hsAgain reads a flight once more. On the
// phone both go through the card reader (handy_highscore.go).
var hsFind = func(seen map[string]hsSeen, sent map[string]bool) ([]*hsGroup, error) {
	disks, err := allDisks()
	if err != nil {
		return nil, err
	}
	return hsScan(disks, seen, sent)
}

var hsAgain = func(f *hsFlight) ([]byte, error) {
	root, err := os.OpenRoot(volumeRoot(f.letter))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return hsRead(root, f.rel)
}

var hsScanned = func() {} // a test holds a finished search here

// hsLook starts a search when the drives have changed (hs held). hsMark costs next to
// nothing; the list of drives, a PowerShell, is asked for only then.
func hsLook() {
	if hs.scanning || hs.sending || !hsMayRead() {
		return
	}
	hs.scanning = true
	last, acts := hs.mark, hs.acts
	if hs.seen == nil {
		hs.seen = map[string]hsSeen{}
	}
	seen := hs.seen // the search's own while it runs
	go func() {
		m := hsMark()
		var g []*hsGroup
		var err error
		if m != last {
			g, err = hsFind(seen, hsSent())
			hsScanned()
		}
		hs.Lock()
		defer hs.Unlock()
		hs.scanning = false
		if m == last || acts != hs.acts || errors.Is(err, errHsBusy) { // broken off or out of date: once more, later
			return
		}
		if err != nil {
			if hs.fails++; hs.fails < 3 { // Windows gave no list: again, but not a PowerShell every few seconds for ever
				return
			}
		}
		hs.mark, hs.fails = m, 0
		if len(g) > 0 || len(hs.groups) > 0 || hs.result != nil {
			hs.groups, hs.result = g, nil
			hs.rev++
		}
	}()
}

// ------------------------------------------------ what was sent before --

func hsSentFile() string {
	if f := langFile(); f != "" {
		return filepath.Join(filepath.Dir(f), "highscores")
	}
	return ""
}

func hsSent() map[string]bool {
	m := map[string]bool{}
	f, err := os.Open(hsSentFile())
	if err != nil {
		return m
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, 8<<20))
	for l := range strings.Lines(string(b)) {
		if l = strings.TrimSpace(l); hsHex.MatchString(l) {
			m[l] = true
		}
	}
	return m
}

func hsRemember(ids ...string) error {
	p := hsSentFile()
	if p == "" || len(ids) == 0 {
		return nil
	}
	os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(strings.Join(ids, "\n") + "\n")
	return errors.Join(err, f.Close())
}

// hsDrop takes flights out of the offer (hs held).
func hsDrop(ids map[string]bool) {
	var out []*hsGroup
	for _, g := range hs.groups {
		n := *g
		n.Flights, n.Best = nil, 0
		for _, f := range g.Flights {
			if !ids[f.ID] {
				n.Flights = append(n.Flights, f)
				n.Best = max(n.Best, f.Best)
			}
		}
		if len(n.Flights) > 0 {
			out = append(out, &n)
		}
	}
	hs.groups = out
	hs.rev++
}

// --------------------------------------------------------- the sending --

// Only the server's own words that the page has a text for.
var hsCodes = map[string]bool{"size": true, "magic": true, "short": true, "kind": true, "json": true, "signature": true, "replay": true, "score": true,
	"noname": true, "name_taken": true, "limit": true, "server": true}
var hsFlags = map[string]bool{"short": true, "rate": true, "timing": true, "still": true, "rates": true, "fw": true, "air": true, "format": true, "chain": true}

var hsClient = &http.Client{Timeout: time.Minute,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }} // a flight goes to that server or nowhere

type hsAnswer struct {
	Status string   `json:"status"`
	Error  string   `json:"error"`
	Flight string   `json:"flight_status"`
	Flags  []string `json:"flags"`
	Rank   *int     `json:"rank"`
	Best   bool     `json:"personal_best"`
}

// hsPost: as the page's own upload, the file and nothing else.
func hsPost(ctx context.Context, b []byte) (*hsAnswer, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", hsURL+"/api/upload", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("User-Agent", "PandoraOS-Patcher/"+version)
	resp, err := hsClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var a hsAnswer
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&a); err != nil {
		return &hsAnswer{Error: "server"}, nil
	}
	switch {
	case a.Error == "" && resp.StatusCode == 200 && (a.Status == "new" || a.Status == "duplicate"):
	case hsCodes[a.Error]:
	default:
		a = hsAnswer{Error: "server"}
	}
	return &a, nil
}

func hsSend(ctx context.Context, list []*hsFlight) *hsResult {
	r := &hsResult{}
	defer func() {
		if slices.ContainsFunc(list, func(f *hsFlight) bool { return f.Key != list[0].Key }) {
			r.Rank, r.Best = 0, false // of several pilots: nobody could tell whose
		}
	}()
	taken := map[string]bool{} // key and name of a VRX whose name belongs to another
	for i, f := range list {
		hs.Lock()
		hs.done = i
		hs.rev++
		hs.Unlock()
		if ctx.Err() != nil {
			r.Stop, r.Left = "user", len(list)-i
			return r
		}
		who := f.Key + f.Pilot
		if taken[who] {
			r.Refused++
			continue
		}
		// read again: what goes out must be the very file that was shown
		b, err := hsAgain(f)
		if err == nil {
			if id := sha512.Sum512(b); hex.EncodeToString(id[:32]) != f.ID {
				err = errHsFile
			}
		}
		if err != nil {
			r.Stop, r.Left = "card", len(list)-i
			if errors.Is(err, errHsBusy) {
				r.Stop = "busy"
			}
			return r
		}
		a, err := hsPost(ctx, b)
		if err != nil {
			r.Stop, r.Left = "network", len(list)-i
			if ctx.Err() != nil {
				r.Stop = "user"
			}
			return r
		}
		over := false // for good: not offered again
		switch {
		case a.Error == "server" || a.Error == "limit":
			r.Stop, r.Left = a.Error, len(list)-i
			return r
		case a.Error == "name_taken":
			taken[who] = true
			r.Refused++
			r.Why = a.Error
		case a.Error != "":
			r.Refused++
			r.Why = a.Error
			over = true
		case a.Status == "duplicate":
			r.Dup++
			over = true
		case a.Flight != "ok":
			r.Flagged++
			for _, x := range a.Flags {
				if hsFlags[x] {
					r.Why = "flag_" + x
				}
			}
			over = true
		default:
			r.New++
			over = true
			if a.Rank != nil && *a.Rank > 0 && *a.Rank < 1e6 {
				r.Rank = *a.Rank
			}
			r.Best = r.Best || a.Best
		}
		if over {
			hsRemember(f.ID)
			hs.Lock()
			hsDrop(map[string]bool{f.ID: true})
			hs.Unlock()
		}
	}
	return r
}

// ---------------------------------------------------------- for the page --

// /api/highscores: what is on offer. Asked every few seconds; looks for new drives by the way.
func apiHighscores(w http.ResponseWriter, r *http.Request) (any, error) {
	hs.Lock()
	defer hs.Unlock()
	hsLook()
	if q := r.URL.Query().Get("rev"); q == strconv.Itoa(hs.rev) {
		return map[string]any{"rev": hs.rev}, nil
	}
	return map[string]any{"rev": hs.rev, "groups": append([]*hsGroup{}, hs.groups...), "sending": hs.sending, "done": hs.done, "total": hs.total, "result": hs.result}, nil
}

// hsChosen: the flights the page names, of those on offer (hs held).
func hsChosen(r *http.Request) ([]*hsFlight, error) {
	var q struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&q); err != nil {
		return nil, err
	}
	var l []*hsFlight
	for _, g := range hs.groups {
		for _, f := range g.Flights {
			if slices.Contains(q.IDs, f.ID) {
				l = append(l, f)
			}
		}
	}
	if len(l) == 0 {
		return nil, errors.New("nothing chosen")
	}
	return l, nil
}

// /api/highscores/send {ids}: the user's click.
func apiHighscoresSend(w http.ResponseWriter, r *http.Request) (any, error) {
	hs.Lock()
	defer hs.Unlock()
	if hs.sending {
		return nil, errors.New("already sending")
	}
	l, err := hsChosen(r)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	hs.sending, hs.done, hs.total, hs.cancel, hs.result = true, 0, len(l), cancel, nil
	hs.acts++
	hs.rev++
	go func() {
		res := hsSend(ctx, l)
		cancel()
		hs.Lock()
		hs.sending, hs.result = false, res
		hs.rev++
		hs.Unlock()
	}()
	return map[string]bool{"ok": true}, nil
}

// /api/highscores/stop: after the flight under way.
func apiHighscoresStop(w http.ResponseWriter, r *http.Request) (any, error) {
	hs.Lock()
	defer hs.Unlock()
	if hs.sending {
		hs.cancel()
	}
	return map[string]bool{"ok": true}, nil
}

// /api/highscores/skip {ids}: these flights are not offered again. Only kept on this PC.
func apiHighscoresSkip(w http.ResponseWriter, r *http.Request) (any, error) {
	hs.Lock()
	defer hs.Unlock()
	if hs.sending {
		return nil, errors.New("already sending")
	}
	l, err := hsChosen(r)
	if err != nil {
		return nil, err
	}
	ids, m := []string{}, map[string]bool{}
	for _, f := range l {
		ids, m[f.ID] = append(ids, f.ID), true
	}
	if err := hsRemember(ids...); err != nil {
		return nil, err
	}
	hs.acts++
	hsDrop(m)
	return map[string]bool{"ok": true}, nil
}
