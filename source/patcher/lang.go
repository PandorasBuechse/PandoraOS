// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.11: the page's language, 1.12.4: any of the firmware's seven. The
// first start takes the one Windows (the phone) is set to, English if it is none
// of ours; what the pilot chooses in the page's header is kept in the
// user's config folder (Windows: %AppData%\PandoraOS-Patcher\lang) and the
// page is opened with ?lang=.. from then on.

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func langFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "PandoraOS-Patcher", "lang")
}

var uiLangs = map[string]bool{"en": true, "de": true, "es": true, "it": true, "fr": true, "zh": true, "ja": true}

// uiLang: what the pilot chose, else the system's language, else "en".
func uiLang() string {
	if f := langFile(); f != "" {
		if b, err := os.ReadFile(f); err == nil && uiLangs[strings.TrimSpace(string(b))] {
			return strings.TrimSpace(string(b))
		}
	}
	return knownLang(osLangs())
}

// knownLang: the first of the system's languages ("de-AT", "zh-Hans-CN", "fr_FR.UTF-8") that is one of ours.
func knownLang(tags []string) string {
	for _, t := range tags {
		if i := strings.IndexAny(t, "-_."); i >= 0 {
			t = t[:i]
		}
		if t = strings.ToLower(strings.TrimSpace(t)); uiLangs[t] {
			return t
		}
	}
	return "en"
}

// /api/lang {"lang":"de"}: kept for the next start.
func apiLang(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if !uiLangs[q.Lang] {
		return nil, errors.New("unknown language")
	}
	if f := langFile(); f != "" {
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte(q.Lang+"\n"), 0o644)
	}
	return map[string]string{"lang": q.Lang}, nil
}
