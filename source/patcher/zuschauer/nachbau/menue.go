// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package nachbau

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Menue is the VRX's menu over the network as web/organiser.cpp, web/webstream.cpp and hud/osd_remote.cpp
// have it: the same door, the same words, a few of its rows. tools/test_menue_echt.py asks it and the
// VRX's real code the same and compares.
type Menue struct {
	mu       sync.Mutex
	Code     string
	Arm      string // disarmed, armed, unknown
	Aus      bool   // Remote Menu OFF
	Rec      bool   // it records
	Safety   bool   // the AR games' note not read yet
	Offen    bool   // somebody is in the menu at the VRX
	Stumm    bool   // its HUD does not answer
	Reisst   bool   // takes the next change and breaks the connection before the answer
	Lahm     time.Duration
	sitzung  string
	nr, seq  int
	gesehen  time.Time
	falsch   int
	dran     bool // a change is under way
	stand    any  // the last reading, its language and when: the VRX makes a new one once a second at most
	standL   int
	standT   time.Time
	zu       time.Time
	Werte    map[string]string
	Aendern  int      // changes made
	Logins   int      // tries
	Gesehen  []string // the changes' raw headers
	Sprachen []string
}

func NeuesMenue(code string) *Menue {
	return &Menue{Code: code, Arm: "disarmed", Werte: map[string]string{}}
}

type mz struct {
	id, art, de, en, wert string // art: head switch choice info action; "-" in front: only at the VRX
	werte                 []string
	immer                 bool // in flight too
}

var strecken = []string{"OFF", "neon-canyon", "warehouse", "karte & größe +1"}
var spiele = []string{"OFF", "asteroids", "ring-rush"}
var an = []string{"OFF", "ON"}
var menueSeiten = []struct {
	id, de, en string
	z          []mz
}{
	{"signal", "FUNK", "SIGNAL", []mz{{art: "head", de: "FUNK", en: "RADIO"}, {id: "radio.channel", art: "-action", de: "Kanal", en: "Channel", wert: "CH 3"}, {id: "radio.radio-retries", art: "info", de: "Funk-Wiederholungen", en: "Radio Retries", wert: "50"}}},
	{"video", "VIDEO", "VIDEO", []mz{{id: "video.max-bitrate", art: "-choice", de: "Max. Bitrate", en: "Max Bitrate", wert: "50"}}},
	{"hud", "HUD//WARNUNGEN", "HUD//ALERTS", []mz{{art: "head", de: "AUSSEHEN", en: "LOOK"}, {id: "hud.hud-style", art: "choice", de: "HUD-Stil", en: "HUD Style", wert: "GLASS", werte: []string{"OFF", "GLASS", "MINIMAL", "FIGHTER JET"}, immer: true},
		{id: "display.betaflight-warnings", art: "switch", de: "Betaflight-Warnungen", en: "Betaflight Warnings", wert: "ON", werte: an}, {id: "hud.debug-info", art: "switch", de: "Debug-Infos", en: "Debug Info", wert: "OFF", werte: an},
		{art: "head", de: "WARNUNGEN", en: "WARNINGS"}, {id: "system.signal-compass", art: "switch", de: "Signalkompass", en: "Signal Compass", wert: "ON", werte: an},
		{id: "system.voice", art: "choice", de: "Stimme", en: "Voice", wert: "ALL", werte: []string{"OFF", "IMPORTANT", "ALL"}}, {id: "hud.reset-layout", art: "-action", de: "Layout zurücksetzen", en: "Reset Layout"}}},
	{"screen", "ANZEIGE//LOOK", "SCREEN//LOOK", []mz{{id: "display.night-mode", art: "choice", de: "Nachtmodus", en: "Night Mode", wert: "OFF", werte: []string{"OFF", "NORMAL", "STRONG", "S/W"}, immer: true}, {id: "display.brightness", art: "-choice", de: "Helligkeit", en: "Brightness", wert: "80"}}},
	{"recording", "AUFNAHME", "RECORDING", []mz{{id: "dvr.sound", art: "switch", de: "Ton", en: "Sound", wert: "ON", werte: an}}},
	{"games", "SPIELE//RENNEN//TRICKS", "GAMES//RACES//TRICKS", []mz{{id: "tricks-race.ar-games", art: "choice", de: "AR-Spiele", en: "AR Games", wert: "OFF", werte: spiele}, {id: "tricks-race.race-tracks", art: "choice", de: "Rennstrecken", en: "Race Tracks", wert: "OFF", werte: strecken},
		{id: "tricks-race.space", art: "choice", de: "Platz", en: "Space", wert: "LARGE", werte: []string{"SMALL", "MEDIUM", "LARGE"}}}},
	{"info", "INFOS//WLAN", "INFO//WI-FI", []mz{{id: "system.wifi", art: "-choice", de: "WLAN", en: "WiFi", wert: "HOME"}, {id: "system.organizer-code", art: "info", de: "Veranstalter-Code", en: "Organizer Code"}}},
}

func (m *Menue) wert(z mz) string {
	if v, ok := m.Werte[z.id]; ok {
		return v
	}
	return z.wert
}

func (m *Menue) lock(z mz) string {
	spiel := z.id == "tricks-race.ar-games" || z.id == "tricks-race.race-tracks"
	switch {
	case z.art == "info":
		return "info"
	case z.art[0] == '-':
		return "vrx_only"
	case m.Arm == "armed" && !z.immer:
		return "armed"
	case m.Arm != "disarmed" && !z.immer:
		return "arm_unknown"
	case m.Safety && spiel && z.id == "tricks-race.ar-games":
		return "safety"
	}
	return ""
}

func (m *Menue) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sag := func(st int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(st)
		json.NewEncoder(w).Encode(v)
	}
	type o = map[string]any
	if m.sitzung != "" && time.Since(m.gesehen) > 30*time.Second {
		m.sitzung = ""
	}
	if m.Aus {
		m.sitzung = ""
		sag(403, o{"error": "off"})
		return
	}
	if fremd(r) {
		sag(403, o{"error": "foreign"})
		return
	}
	if r.URL.Path == "/api/menu/login" {
		if r.Method != "POST" {
			sag(400, o{"error": "request"})
			return
		}
		m.Logins++
		if s := time.Until(m.zu); s > 0 {
			sag(429, o{"error": "wait", "wait_s": int(s.Seconds()) + 1})
		} else if r.Header.Get("X-Pandora-Code") != m.Code {
			if m.falsch++; m.falsch%5 == 0 {
				n := min(m.falsch/5, 30) // a minute longer each time
				m.zu = time.Now().Add(time.Duration(n) * time.Minute)
				sag(429, o{"error": "wait", "wait_s": 60 * n})
				return
			}
			sag(403, o{"error": "code"})
		} else if m.sitzung != "" {
			sag(409, o{"error": "busy"})
		} else {
			m.nr++
			m.sitzung, m.gesehen, m.falsch = fmt.Sprintf("%032x", m.nr), time.Now(), 0
			sag(200, o{"session": m.sitzung})
		}
		return
	}
	if m.sitzung == "" || r.Header.Get("X-Pandora-Session") != m.sitzung {
		sag(401, o{"error": "login"})
		return
	}
	m.gesehen = time.Now()
	switch {
	case r.URL.Path == "/api/menu/logout" && r.Method == "POST":
		m.sitzung = ""
		sag(200, o{"ok": true})
	case r.URL.Path != "/api/menu" || r.Method != "GET" && r.Method != "POST":
		sag(400, o{"error": "request"})
	case r.Method == "GET" && m.Stumm:
		sag(503, o{"error": "no_answer"})
	case r.Method == "GET":
		m.Sprachen = append(m.Sprachen, r.URL.RawQuery)
		l := 0 // not asked for: the VRX's own
		if q := r.URL.RawQuery; len(q) == 6 && q[:5] == "lang=" && q[5] >= '0' && q[5] <= '6' {
			l = int(q[5] - '0')
		}
		if m.stand == nil || m.standL != l || time.Since(m.standT) > time.Second {
			m.seq++
			m.stand, m.standL, m.standT = m.lies(l), l, time.Now()
		}
		sag(200, m.stand)
	default:
		id, wert := entziffert(r.Header.Get("X-Menu-Id")), entziffert(r.Header.Get("X-Menu-Value"))
		if !brauchbar(id) || !brauchbar(wert) {
			sag(400, o{"ok": false, "error": "request"})
			return
		}
		if m.dran {
			sag(409, o{"ok": false, "error": "busy"})
			return
		}
		if m.Stumm {
			sag(503, o{"ok": false, "error": "no_answer"})
			return
		}
		m.dran = true
		defer func() { m.dran = false }()
		d := m.Lahm
		m.mu.Unlock() // the test asks meanwhile
		time.Sleep(d)
		m.mu.Lock()
		m.Gesehen = append(m.Gesehen, id+"="+r.Header.Get("X-Menu-Value"))
		m.stand = nil
		if e := m.setz(id, wert); e != "" {
			sag(409, o{"ok": false, "error": e})
			return
		}
		m.Aendern++
		if m.Reisst {
			m.Reisst = false
			panic(http.ErrAbortHandler)
		}
		sag(200, o{"ok": true, "value": wert})
	}
}

// fremd: not by number or pandora.local, or from the page of another site.
func fremd(r *http.Request) bool {
	host, _, _ := strings.Cut(strings.ToLower(r.Host), ":")
	if host != "pandora.local" && (host == "" || strings.Trim(host, "0123456789.") != "") {
		return true
	}
	if o := r.Header.Get("Origin"); o != "" && !strings.EqualFold(o, "http://"+r.Host) {
		return true
	}
	s := r.Header.Get("Sec-Fetch-Site")
	return s != "" && s != "same-origin" && s != "none"
}

// entziffert: %20 is a space, + stays a plus, as in the VRX.
func entziffert(s string) string {
	if t, err := url.PathUnescape(s); err == nil {
		return t
	}
	return s
}

func brauchbar(s string) bool {
	return s != "" && len(s) <= 64 && !strings.ContainsFunc(s, func(r rune) bool { return r < 32 })
}

func (m *Menue) setz(id, wert string) string {
	if m.Offen {
		return "vrx_menu"
	}
	for _, s := range menueSeiten {
		for _, z := range s.z {
			if z.id != id || id == "" {
				continue
			}
			if l := m.lock(z); l != "" {
				return l
			}
			for _, w := range z.werte {
				if w != wert {
					continue
				}
				m.Werte[id] = wert
				if wert != "OFF" { // a game or a race, never both
					switch id {
					case "tricks-race.ar-games":
						m.Werte["tricks-race.race-tracks"] = "OFF"
					case "tricks-race.race-tracks":
						m.Werte["tricks-race.ar-games"] = "OFF"
					}
				}
				return ""
			}
			return "value"
		}
	}
	return "unknown_row"
}

var deutsch = map[string]string{"OFF": "AUS", "ON": "EIN", "SMALL": "KLEIN", "MEDIUM": "MITTEL", "LARGE": "GROSS", "FIGHTER JET": "KAMPFJET", "IMPORTANT": "WICHTIGES", "ALL": "ALLES", "HOME": "HEIM-WLAN",
	"asteroids": "ASTEROIDEN", "ring-rush": "RINGJAGD", "neon-canyon": "Neon Canyon", "warehouse": "Lagerhalle", "karte & größe +1": "Karte & Größe +1"}

func (m *Menue) lies(lang int) any {
	de := lang == 0
	type o = map[string]any
	t := func(d, e string) string {
		if de {
			return d
		}
		return e
	}
	text := func(v string) string {
		if s := deutsch[v]; de && s != "" {
			return s
		}
		return v
	}
	var seiten []o
	for _, s := range menueSeiten {
		var zeilen []o
		for _, z := range s.z {
			if z.art == "head" {
				zeilen = append(zeilen, o{"kind": "head", "name": t(z.de, z.en)})
				continue
			}
			werte := []o{}
			for _, v := range z.werte {
				werte = append(werte, o{"value": v, "text": text(v)})
			}
			v := m.wert(z)
			zeilen = append(zeilen, o{"id": z.id, "name": t(z.de, z.en), "kind": strings.TrimPrefix(z.art, "-"), "value": v, "text": text(v), "lock": m.lock(z),
				"help": t("Hilfe zu ", "Help on ") + t(z.de, z.en) + ".", "values": werte})
		}
		seiten = append(seiten, o{"id": s.id, "name": t(s.de, s.en), "rows": zeilen})
	}
	return o{"api": 1, "seq": m.seq, "arm": m.Arm, "rec": m.Rec, "system": 0, "lang": lang, "vrx_menu_open": m.Offen, "pages": seiten}
}

// Befehl for the test of the page: arm X, rec 1/0, aus, an, safety, gelesen, offen, zu, stumm, spricht, reisst,
// weg (the session ends), fremder (another organiser gets in), code X, wert ID, zahl (changes), logins, lahm.
func (m *Menue) Befehl(s string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	was, x, _ := strings.Cut(s, " ")
	switch was {
	case "arm":
		m.Arm = x
	case "aus", "an":
		m.Aus = was == "aus"
	case "rec":
		m.Rec = x == "1"
	case "safety", "gelesen":
		m.Safety = was == "safety"
	case "offen", "zu":
		m.Offen = was == "offen"
	case "stumm", "spricht":
		m.Stumm = was == "stumm"
	case "reisst":
		m.Reisst = true
	case "lahm":
		m.Lahm, _ = time.ParseDuration(x)
	case "weg":
		m.sitzung = ""
	case "fremder":
		m.sitzung, m.gesehen = "fremd", time.Now()
	case "code":
		m.Code, m.sitzung, m.falsch, m.zu = x, "", 0, time.Time{}
	case "wert":
		return m.Werte[x]
	case "zahl":
		return fmt.Sprint(m.Aendern)
	case "logins":
		return fmt.Sprint(m.Logins)
	default:
		return "?"
	}
	return "ok"
}
