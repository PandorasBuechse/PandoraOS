package main

// 1.11 (English): the page's language. English unless the pilot chose
// German with the switch in the page's header; the choice is kept in the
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

// uiLang: "de" when the pilot chose German, else "en".
func uiLang() string {
	if f := langFile(); f != "" {
		if b, err := os.ReadFile(f); err == nil && strings.TrimSpace(string(b)) == "de" {
			return "de"
		}
	}
	return "en"
}

// /api/lang {"lang":"de"|"en"}: kept for the next start.
func apiLang(w http.ResponseWriter, r *http.Request) (any, error) {
	var q struct {
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		return nil, err
	}
	if q.Lang != "de" && q.Lang != "en" {
		return nil, errors.New("lang: de or en")
	}
	if f := langFile(); f != "" {
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte(q.Lang+"\n"), 0o644)
	}
	return map[string]string{"lang": q.Lang}, nil
}
