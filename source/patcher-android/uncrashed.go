// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12 (virtual race): race tracks from Uncrashed onto the card.
//
// Uncrashed keeps a map as <name>.json (the objects, and under "Race" the
// start and the checkpoints), <name>.info (its name, the creator's Steam ID,
// "Track") and a preview picture. The patcher looks for them where Uncrashed
// and Steam keep them (and in a folder the pilot picks), shows each with its
// name, the race's name and the preview, and writes the race as a PandoraOS
// track (race/track.hpp, "pandora-track/1") with its preview to the card:
// PandoraOS/Tracks/<name>.json and <name>.<png|jpg>.
//
// Units: Uncrashed (Unreal) uses centimetres, X forward, Y right, Z up; a
// PandoraOS track uses metres from the start pad, x forward, y left, z up.
// The race's start becomes the start pad.

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const uncrashedAppID = "1682970"

type ucMap struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`     // the map (.info "Name")
	Race                string `json:"race"`     // the race's own name, when it has one
	Creator             string `json:"creator"`  // Steam ID
	Own                 bool   `json:"own"`      // made with a Steam account of this PC
	Workshop            string `json:"workshop"` // the Workshop item, "" when it is a map of one's own
	Gates               int    `json:"gates"`
	Laps                int    `json:"laps"`
	Thumb               bool   `json:"thumb"`
	Problem             string `json:"problem,omitempty"`
	jsonPath, thumbPath string
	track               *pandoraTrack
}

type ptGate struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Z     float64 `json:"z"`
	Yaw   float64 `json:"yaw"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Kind  string  `json:"kind"`
	Split bool    `json:"split,omitempty"`
}

type pandoraTrack struct {
	Format  string   `json:"format"`
	Name    string   `json:"name"`
	Author  string   `json:"author"`
	Laps    int      `json:"laps"`
	Source  string   `json:"source,omitempty"`
	Map     string   `json:"map,omitempty"`
	Race    string   `json:"race,omitempty"`
	Preview string   `json:"preview,omitempty"`
	Gates   []ptGate `json:"gates"`
}

var (
	ucMu   sync.Mutex
	ucMaps = map[string]*ucMap{}
	ucDirs []string // folders the pilot added
)

// ---- where Uncrashed and Steam keep maps ----

func steamRoots() []string {
	var roots []string
	for _, p := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		if p != "" {
			roots = append(roots, filepath.Join(p, "Steam"))
		}
	}
	return roots
}

// The Steam libraries (libraryfolders.vdf: "path" "D:\\SteamLibrary").
func steamLibraries() []string {
	var libs []string
	seen := map[string]bool{}
	add := func(p string) {
		k := strings.ToLower(filepath.Clean(p))
		if p != "" && !seen[k] {
			seen[k] = true
			libs = append(libs, p)
		}
	}
	re := regexp.MustCompile(`"path"\s+"([^"]+)"`)
	for _, root := range steamRoots() {
		add(root)
		b, err := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			add(strings.ReplaceAll(m[1], `\\`, `\`))
		}
	}
	return libs
}

// The Steam accounts of this PC (config/loginusers.vdf), as SteamID64.
func steamUsers() map[string]bool {
	users := map[string]bool{}
	re := regexp.MustCompile(`"(7656\d{13})"`)
	for _, root := range steamRoots() {
		b, err := os.ReadFile(filepath.Join(root, "config", "loginusers.vdf"))
		if err != nil {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			users[m[1]] = true
		}
	}
	return users
}

func uncrashedRoots() []string {
	var roots []string
	for _, base := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"), documentsDir()} {
		if base == "" {
			continue
		}
		es, _ := os.ReadDir(base)
		for _, e := range es {
			if e.IsDir() && strings.Contains(strings.ToLower(e.Name()), "uncrashed") {
				roots = append(roots, filepath.Join(base, e.Name()))
			}
		}
	}
	for _, lib := range steamLibraries() {
		roots = append(roots, filepath.Join(lib, "steamapps", "workshop", "content", uncrashedAppID))
		es, _ := os.ReadDir(filepath.Join(lib, "steamapps", "common"))
		for _, e := range es {
			if e.IsDir() && strings.Contains(strings.ToLower(e.Name()), "uncrashed") {
				roots = append(roots, filepath.Join(lib, "steamapps", "common", e.Name()))
			}
		}
	}
	ucMu.Lock()
	roots = append(roots, ucDirs...)
	ucMu.Unlock()
	if extra := os.Getenv("PATCHER_UNCRASHED_DIR"); extra != "" { // tests
		roots = append(roots, extra)
	}
	return roots
}

// ---- reading a map ----

type ucTransform struct {
	Rotation    struct{ X, Y, Z, W float64 }
	Translation struct{ X, Y, Z float64 }
	Scale3D     *struct{ X, Y, Z float64 }
}

func quatYaw(x, y, z, w float64) float64 { // radians, about Z
	return math.Atan2(2*(w*z+x*y), 1-2*(y*y+z*z))
}

// keyFold: a key of m, any case.
func keyFold(m map[string]any, k string) (any, bool) {
	for kk, v := range m {
		if strings.EqualFold(kk, k) {
			return v, true
		}
	}
	return nil, false
}

func asTransform(v any) (*ucTransform, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	_, a := keyFold(m, "Translation")
	_, b := keyFold(m, "Rotation")
	if !a || !b {
		return nil, false
	}
	raw, _ := json.Marshal(m)
	var t ucTransform
	if json.Unmarshal(raw, &t) != nil {
		return nil, false
	}
	return &t, true
}

type ucCheckpoint struct {
	t   *ucTransform
	tag string // the type's name, e.g. DefaultGate, SideNeon
}

// All transforms under v but the start and the spline points, in order, each
// with the strings of the objects around it (the checkpoint's type).
func collectCheckpoints(v any, key string, tag string, out *[]ucCheckpoint) {
	if strings.EqualFold(key, "StartTransform") || strings.Contains(strings.ToLower(key), "spoint") {
		return
	}
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			collectCheckpoints(e, key, tag, out)
		}
	case map[string]any:
		if t, ok := asTransform(x); ok {
			*out = append(*out, ucCheckpoint{t, tag})
			return
		}
		own := tag
		keys := make([]string, 0, len(x))
		for k, e := range x {
			if s, ok := e.(string); ok {
				own += " " + s
			}
			keys = append(keys, k)
		}
		sort.Strings(keys) // a stable order (json objects have none); arrays keep theirs
		for _, k := range keys {
			collectCheckpoints(x[k], k, own, out)
		}
	}
}

func raceName(race map[string]any) string {
	for k, v := range race {
		if s, ok := v.(string); ok && strings.Contains(strings.ToLower(k), "name") && s != "" && s != "None" {
			return s
		}
	}
	return ""
}

func raceLaps(race map[string]any) int {
	for k, v := range race {
		if f, ok := v.(float64); ok && strings.Contains(strings.ToLower(k), "lap") && f >= 1 && f <= 20 {
			return int(f)
		}
	}
	return 3
}

// readUncrashed: the race of an Uncrashed map file as a PandoraOS track.
func readUncrashed(jsonPath string) (*pandoraTrack, string, int, error) {
	b, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, "", 0, err
	}
	var top map[string]any
	if err := json.Unmarshal(b, &top); err != nil {
		return nil, "", 0, errors.New("keine lesbare Uncrashed-Map")
	}
	rv, ok := keyFold(top, "Race")
	race, _ := rv.(map[string]any)
	if !ok || race == nil {
		return nil, "", 0, errors.New("die Map hat keine Strecke")
	}
	sv, _ := keyFold(race, "StartTransform")
	st, ok := asTransform(sv)
	if !ok {
		return nil, "", 0, errors.New("die Strecke hat keinen Startpunkt")
	}
	var cps []ucCheckpoint
	keys := make([]string, 0, len(race))
	for k := range race {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		collectCheckpoints(race[k], k, "", &cps)
	}
	if len(cps) < 2 {
		return nil, "", 0, errors.New("weniger als 2 Checkpoints")
	}
	psi := quatYaw(st.Rotation.X, st.Rotation.Y, st.Rotation.Z, st.Rotation.W)
	c, s := math.Cos(psi), math.Sin(psi)
	r2 := func(v float64) float64 { return math.Round(v*100) / 100 }
	t := &pandoraTrack{Format: "pandora-track/1", Laps: raceLaps(race), Source: "uncrashed", Race: raceName(race)}
	for _, cp := range cps {
		dx := (cp.t.Translation.X - st.Translation.X) / 100
		dy := (cp.t.Translation.Y - st.Translation.Y) / 100
		fwd, right := dx*c+dy*s, -dx*s+dy*c
		yaw := -(quatYaw(cp.t.Rotation.X, cp.t.Rotation.Y, cp.t.Rotation.Z, cp.t.Rotation.W) - psi) * 180 / math.Pi
		yaw = math.Mod(math.Mod(yaw, 360)+360, 360)
		sy, sz := 1.0, 1.0
		if cp.t.Scale3D != nil {
			sy, sz = cp.t.Scale3D.Y, cp.t.Scale3D.Z
		}
		kind := "gate"
		if strings.Contains(strings.ToLower(cp.tag), "neon") || strings.Contains(strings.ToLower(cp.tag), "flag") {
			kind = "flag"
		}
		// The gate's opening: Uncrashed does not store it; 2 m, scaled. Its
		// position is the foot of the gate: the centre is a metre up.
		t.Gates = append(t.Gates, ptGate{X: r2(fwd), Y: r2(-right), Z: r2(math.Max(0.5, (cp.t.Translation.Z-st.Translation.Z)/100+1.0)),
			Yaw: math.Round(yaw), W: r2(clamp(2.0*math.Abs(sy), 0.5, 20)), H: r2(clamp(2.0*math.Abs(sz), 0.5, 20)), Kind: kind})
	}
	if len(t.Gates) > 64 {
		t.Gates = t.Gates[:64]
	}
	return t, t.Race, len(t.Gates), nil
}

func clamp(v, a, b float64) float64 { return math.Max(a, math.Min(b, v)) }

func findImage(dir, base string) string {
	es, _ := os.ReadDir(dir)
	var any1, thumb string
	for _, e := range es {
		n := strings.ToLower(e.Name())
		ext := filepath.Ext(n)
		if e.IsDir() || (ext != ".png" && ext != ".jpg" && ext != ".jpeg") {
			continue
		}
		if strings.TrimSuffix(n, ext) == strings.ToLower(base) {
			return filepath.Join(dir, e.Name())
		}
		if strings.Contains(n, "thumb") || strings.Contains(n, "preview") {
			thumb = filepath.Join(dir, e.Name())
		}
		if any1 == "" {
			any1 = filepath.Join(dir, e.Name())
		}
	}
	if thumb != "" {
		return thumb
	}
	return any1
}

func scanUncrashed() []*ucMap {
	users := steamUsers()
	found := map[string]*ucMap{}
	for _, root := range uncrashedRoots() {
		rootDepth := strings.Count(filepath.Clean(root), string(filepath.Separator))
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if strings.Count(p, string(filepath.Separator))-rootDepth > 6 {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.EqualFold(filepath.Ext(p), ".info") {
				return nil
			}
			dir := filepath.Dir(p)
			base := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			var info struct {
				Name           string
				CreatorSteamID string
				Track          *bool
			}
			if b, err := os.ReadFile(p); err == nil {
				json.Unmarshal(b, &info)
			}
			jp := filepath.Join(dir, base+".json")
			if _, err := os.Stat(jp); err != nil {
				return nil
			}
			sum := sha1.Sum([]byte(strings.ToLower(jp)))
			id := hex.EncodeToString(sum[:6])
			m := &ucMap{ID: id, Name: info.Name, Creator: info.CreatorSteamID, jsonPath: jp}
			if m.Name == "" {
				m.Name = base
			}
			m.Own = users[info.CreatorSteamID]
			mark := filepath.Join("workshop", "content", uncrashedAppID) + string(filepath.Separator)
			if i := strings.Index(p, mark); i >= 0 {
				m.Workshop = strings.SplitN(p[i+len(mark):], string(filepath.Separator), 2)[0]
			}
			m.thumbPath = findImage(dir, base)
			m.Thumb = m.thumbPath != ""
			if t, rn, n, err := readUncrashed(jp); err != nil {
				m.Problem = err.Error()
			} else {
				m.track, m.Race, m.Gates, m.Laps = t, rn, n, t.Laps
			}
			found[id] = m
			return nil
		})
	}
	out := make([]*ucMap, 0, len(found))
	for _, m := range found {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Own != out[j].Own {
			return out[i].Own
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	ucMu.Lock()
	ucMaps = found
	ucMu.Unlock()
	return out
}

// ---- the API ----

// /api/uncrashed/list [{"dir": "..."}]: the maps found (a folder of the pilot's added first).
func apiUncrashedList(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Dir string `json:"dir"`
	}
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(&q)
	}
	if q.Dir != "" {
		if st, err := os.Stat(q.Dir); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s: kein Ordner", q.Dir)
		}
		ucMu.Lock()
		ucDirs = append(ucDirs, q.Dir)
		ucMu.Unlock()
	}
	maps := scanUncrashed()
	return map[string]any{"maps": maps, "roots": uncrashedRoots()}, nil
}

// /api/uncrashed/thumb?id=..: the preview picture.
func apiUncrashedThumb(w http.ResponseWriter, r *http.Request) (any, error) {
	ucMu.Lock()
	m := ucMaps[r.URL.Query().Get("id")]
	ucMu.Unlock()
	if m == nil || m.thumbPath == "" {
		return nil, errors.New("kein Vorschaubild")
	}
	b, err := os.ReadFile(m.thumbPath)
	if err != nil {
		return nil, err
	}
	ct := "image/png"
	if e := strings.ToLower(filepath.Ext(m.thumbPath)); e == ".jpg" || e == ".jpeg" {
		ct = "image/jpeg"
	}
	w.Header().Set("Content-Type", ct)
	w.Write(b)
	return nil, nil
}

// /api/uncrashed/open {id}: the map's folder in Explorer (to look at it, or send it).
func apiUncrashedOpen(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	ucMu.Lock()
	m := ucMaps[q.ID]
	ucMu.Unlock()
	if m == nil || m.jsonPath == "" {
		return nil, errors.New("diese Strecke lässt sich nicht übernehmen")
	}
	openFolder(filepath.Dir(m.jsonPath))
	return map[string]bool{"ok": true}, nil
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func trackSlug(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(s)
	s = strings.Trim(slugRe.ReplaceAllString(s, "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" {
		s = "strecke"
	}
	return s
}

// onCard: the track as it goes onto the card, and its file's name without the ending.
func (m *ucMap) onCard() (string, pandoraTrack) {
	slug := trackSlug(m.Name)
	if m.Race != "" && !strings.EqualFold(m.Race, m.Name) {
		slug = trackSlug(m.Name + "-" + m.Race)
	}
	t := *m.track
	t.Name = strings.ToUpper(m.Name)
	t.Map = m.Name
	t.Author = "Uncrashed"
	if m.Workshop != "" {
		t.Author = "Uncrashed Workshop " + m.Workshop
	}
	return slug, t
}

// /api/uncrashed/copy {id, disk, serial, size}: the track and its preview onto the card.
func apiUncrashedCopy(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		diskReq
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	ucMu.Lock()
	m := ucMaps[q.ID]
	ucMu.Unlock()
	if m == nil || m.track == nil {
		return nil, errors.New("diese Strecke lässt sich nicht übernehmen")
	}
	d, err := findDisk(q.Disk, q.Serial, q.Size)
	if err != nil {
		return nil, err
	}
	if len(d.Letters) == 0 {
		// A freshly patched card: the VRX makes its recordings partition (exFAT,
		// the one Windows reads) at its first start (S35dvrpart).
		return nil, errors.New("Die Karte hat noch keinen Aufnahme-Bereich. Mit diesem Patcher neu patchen (er legt ihn an) oder einmal im VRX starten, dann nochmal.")
	}
	dir := filepath.Join(volumeRoot(d.Letters[0]), "PandoraOS", "Tracks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	slug, t := m.onCard()
	if m.thumbPath != "" {
		// as a small JPEG, which the VRX's track page shows (1.12); a picture
		// that will not read just leaves the track without one (the VRX draws its map)
		t.Preview = slug + ".jpg"
		if err := writePreviewJPEG(m.thumbPath, filepath.Join(dir, t.Preview)); err != nil {
			t.Preview = ""
		}
	}
	b, _ := json.MarshalIndent(t, "", " ")
	if err := os.WriteFile(filepath.Join(dir, slug+".json"), b, 0o644); err != nil {
		if isFull(err) {
			return nil, errCardFull
		}
		return nil, err
	}
	writeCardDate(filepath.Dir(dir)) // PandoraOS/date.txt: the VRX's date for the season greeting
	return map[string]any{"file": "PandoraOS/Tracks/" + slug + ".json", "preview": t.Preview}, nil
}

// /api/tracks/card {disk, serial, size}: the tracks already on the card.
func apiTracksCard(w http.ResponseWriter, r *http.Request) (any, error) {
	var q diskReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	d, err := findDisk(q.Disk, q.Serial, q.Size)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, l := range d.Letters {
		es, _ := os.ReadDir(filepath.Join(volumeRoot(l), "PandoraOS", "Tracks"))
		for _, e := range es {
			if strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
				f, err := os.Open(filepath.Join(volumeRoot(l), "PandoraOS", "Tracks", e.Name()))
				if err != nil {
					continue
				}
				var t pandoraTrack
				json.NewDecoder(bufio.NewReader(f)).Decode(&t)
				f.Close()
				n := t.Name
				if t.Race != "" {
					n += " · " + t.Race
				}
				names = append(names, n)
			}
		}
		break
	}
	return map[string]any{"tracks": names}, nil
}
