// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Patcher 1.3: settings chosen before flashing. A PandoraOS VRX recipe (1.4
// and later) ships /etc/kestrel/kestrel-gnd.yaml as a file of fixed size,
// padded with comment lines, and says in "preset" which bytes of the image
// hold it, the text that always comes first (the stock fpvOS keys) and the
// catalogue of what can be chosen: groups of items, each a key, a default,
// options (value, label, tag: empfohlen / neutral / nicht_empfohlen /
// experimentell, note) and a description for the page. The page shows the
// catalogue, the choice comes back here, the yaml is composed exactly as
// the recipe's tools did it (tools/make_yaml.py) and written into a copy of
// the finished image - only those bytes change, the filesystem around them
// stays as checked, so a wrong choice can at worst give a wrong setting,
// which the VRX's menu puts right. With every item at its default the copy
// is byte for byte the checked image.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type PresetOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Tag   string `json:"tag"`
	Note  string `json:"note,omitempty"`
	// 1.4 (PandoraOS 1.5): the values this choice sets for other keys - the
	// profile's (RADIO > Profile); those keys' own choices give way to them.
	Sets map[string]string `json:"sets,omitempty"`
	// 1.12.4: lines written with this choice only (a language: ui_lang_set, so
	// the VRX does not ask). Patchers before it leave them out: then it asks.
	Also map[string]string `json:"also,omitempty"`
}

type PresetItem struct {
	Key         string            `json:"key"`
	Label       string            `json:"label"`
	Default     string            `json:"default"`
	Type        string            `json:"type,omitempty"` // "" (options) or "text"
	MaxLen      int               `json:"maxlen,omitempty"`
	Description string            `json:"description"`
	Also        map[string]string `json:"also,omitempty"`
	Options     []PresetOption    `json:"options,omitempty"`
}

type PresetGroup struct {
	Name  string       `json:"name"`
	Items []PresetItem `json:"items"`
}

type PresetCatalog struct {
	Version string        `json:"version"`
	Groups  []PresetGroup `json:"groups"`
}

type Preset struct {
	Size    int64         `json:"size"`
	Ranges  [][2]int64    `json:"ranges"` // offset, length in the image; in order, sum = Size
	Base    string        `json:"base"`   // the text before the chosen lines
	Catalog PresetCatalog `json:"catalog"`
}

func (p *Preset) item(key string) *PresetItem {
	for gi := range p.Catalog.Groups {
		for ii := range p.Catalog.Groups[gi].Items {
			if p.Catalog.Groups[gi].Items[ii].Key == key {
				return &p.Catalog.Groups[gi].Items[ii]
			}
		}
	}
	return nil
}

// validate: every chosen value must be one the catalogue offers (or, for a
// text item, short and plain). Unknown keys are refused: the page only
// sends what the catalogue has.
func (p *Preset) validate(chosen map[string]string) error {
	for k, v := range chosen {
		it := p.item(k)
		if it == nil {
			return fmt.Errorf("unbekannte Einstellung %q", k)
		}
		if it.Type == "text" {
			max := it.MaxLen
			if max <= 0 {
				max = 32
			}
			if len(v) > max {
				return fmt.Errorf("%s: höchstens %d Zeichen", it.Label, max)
			}
			for _, c := range v {
				ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ' ' || c == '.' || c == '-' || c == '_'
				if !ok {
					return fmt.Errorf("%s: nur Buchstaben, Ziffern, Leerzeichen, Punkt, Bindestrich und Unterstrich", it.Label)
				}
			}
			continue
		}
		found := false
		for _, o := range it.Options {
			if o.Value == v {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("%s: %q ist keine der Auswahlmöglichkeiten", it.Label, v)
		}
	}
	return nil
}

// effective: chosen with every chosen (or default) option's "sets" laid over
// it - a profile decides the keys it sets, whatever came for them.
func (p *Preset) effective(chosen map[string]string) map[string]string {
	out := make(map[string]string, len(chosen))
	for k, v := range chosen {
		out[k] = v
	}
	for _, g := range p.Catalog.Groups {
		for _, it := range g.Items {
			v, ok := chosen[it.Key]
			if !ok {
				v = it.Default
			}
			for _, o := range it.Options {
				if o.Value == v {
					for k, sv := range o.Sets {
						out[k] = sv
					}
				}
			}
		}
	}
	return out
}

func writeSorted(b *strings.Builder, also map[string]string) {
	keys := make([]string, 0, len(also))
	for k := range also {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "%s: %s\n", k, also[k])
	}
}

// compose: the yaml as tools/make_yaml.py writes it - the base, a marker
// line, one line per catalogue item in catalogue order (its chosen value or
// its default; an empty value writes no line: the setting stays unset), the
// item's "also" lines and the chosen option's, then lines of '#' up to exactly Size bytes.
func (p *Preset) compose(chosen map[string]string) ([]byte, error) {
	chosen = p.effective(chosen)
	var b strings.Builder
	b.WriteString(p.Base)
	b.WriteString("# --- chosen in the PandoraOS Patcher (or the catalogue's defaults) ---\n")
	for _, g := range p.Catalog.Groups {
		for _, it := range g.Items {
			v, ok := chosen[it.Key]
			if !ok {
				v = it.Default
			}
			if v != "" {
				fmt.Fprintf(&b, "%s: %s\n", it.Key, v)
			}
			writeSorted(&b, it.Also)
			for _, o := range it.Options {
				if o.Value == v {
					writeSorted(&b, o.Also)
				}
			}
		}
	}
	text := b.String()
	if int64(len(text)) >= p.Size-2 {
		return nil, errors.New("die Einstellungen passen nicht in den Block")
	}
	pad := p.Size - int64(len(text))
	line := strings.Repeat("#", 79) + "\n"
	text += strings.Repeat(line, int(pad/80))
	if rest := p.Size - int64(len(text)); rest > 0 {
		text += strings.Repeat("#", int(rest)-1) + "\n"
	}
	if int64(len(text)) != p.Size {
		return nil, errors.New("der Block hat nicht die erwartete Größe")
	}
	return []byte(text), nil
}

// piece: bytes that take the place of the image's own at off.
type piece struct {
	off int64
	b   []byte
}

// pieces: the yaml, cut into the image's ranges for it.
func (p *Preset) pieces(yaml []byte) ([]piece, error) {
	var total int64
	for _, r := range p.Ranges {
		total += r[1]
	}
	if total != p.Size || int64(len(yaml)) != p.Size {
		return nil, errors.New("das Rezept beschreibt den Einstellungs-Block falsch")
	}
	var out []piece
	for _, r := range p.Ranges {
		out = append(out, piece{r[0], yaml[:r[1]]})
		yaml = yaml[r[1]:]
	}
	return out, nil
}

// write: the checked image copied to out, the yaml's ranges replaced.
func (p *Preset) write(checked, out string, yaml []byte, prog func(int64)) error {
	var total int64
	for _, r := range p.Ranges {
		total += r[1]
	}
	if total != p.Size || int64(len(yaml)) != p.Size {
		return errors.New("das Rezept beschreibt den Einstellungs-Block falsch")
	}
	tmp := out + ".part"
	os.MkdirAll(filepath.Dir(tmp), 0o755)
	ok := false
	defer func() {
		if !ok {
			os.Remove(tmp)
		}
	}()
	if err := copyFile(checked, tmp, prog); err != nil {
		return err
	}
	f, err := os.OpenFile(tmp, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	pos := int64(0)
	for _, r := range p.Ranges {
		if _, err := f.WriteAt(yaml[pos:pos+r[1]], r[0]); err != nil {
			f.Close()
			return err
		}
		pos += r[1]
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		return err
	}
	ok = true
	return nil
}

// /api/preset: {"values": {key: value}} - the choice, applied to the VRX
// image that is ready; {} puts every item back to its default (the checked
// image itself is used again).
func apiPreset(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Values map[string]string `json:"values"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	mu.Lock()
	s := sdSrc
	mu.Unlock()
	if s == nil {
		return nil, errors.New("noch kein VRX-Image gewählt")
	}
	if s.Preset == nil {
		return nil, errors.New("diese Firmware nimmt keine Einstellungen vom Patcher an (ab PandoraOS 1.4)")
	}
	if err := s.Preset.validate(q.Values); err != nil {
		return nil, err
	}
	// only what differs from the default counts as chosen
	chosen := map[string]string{}
	for k, v := range q.Values {
		if it := s.Preset.item(k); it != nil && it.Default != v {
			chosen[k] = v
		}
	}
	if len(chosen) == 0 {
		mu.Lock()
		defer mu.Unlock()
		if busy() { // a card may be being written from the other one
			return nil, errors.New("es läuft schon ein Vorgang")
		}
		s.Path, s.Chosen = s.Checked, nil
		return map[string]any{"changed": 0}, nil
	}
	yaml, err := s.Preset.compose(chosen)
	if err != nil {
		return nil, err
	}
	// a copy of the whole image, over a gigabyte: a job with its bar
	mu.Lock()
	j, err := startJob("preset", "Übernehme die Einstellungen ins Image")
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	go func() {
		out := s.Checked + ".eingestellt"
		var done int64
		setJob(j, func(j *Job) { j.Art, j.Total = "bauen", s.size })
		err := s.Preset.write(s.Checked, out, yaml, func(n int64) {
			done += n
			setJob(j, func(j *Job) { j.Done = done })
		})
		if err == nil {
			mu.Lock()
			s.Path, s.Chosen = out, chosen
			mu.Unlock()
		}
		finishJob(j, err)
	}()
	return map[string]any{"changed": len(chosen), "job": true}, nil
}
