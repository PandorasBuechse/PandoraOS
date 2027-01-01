// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLang(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// the first start: the system's language, English if it is none of ours
	for tags, want := range map[string]string{"": "en", "C.UTF-8": "en", "de-DE": "de", "de_AT.UTF-8": "de", "en-US": "en", "zh-Hans-CN": "zh", "ja": "ja",
		"sq-AL": "en", "sq-AL,it-IT,en-US": "it", "FR-ca": "fr", "deu": "en", "en-GB,de-DE": "en"} {
		if t.Setenv("PATCHER_LANGS", tags); uiLang() != want {
			t.Errorf("%q: %s, want %s", tags, uiLang(), want)
		}
	}
	t.Setenv("PATCHER_LANGS", "fr-FR") // the choices below win over it
	for l := range uiLangs {
		if _, err := apiLang(nil, httptest.NewRequest("POST", "/", strings.NewReader(`{"lang":"`+l+`"}`))); err != nil || uiLang() != l {
			t.Error(l, err, uiLang())
		}
	}
	before := uiLang()
	for _, l := range []string{"", "xx", "DE", "../de", "de\n"} {
		if _, err := apiLang(nil, httptest.NewRequest("POST", "/", strings.NewReader(`{"lang":"`+l+`"}`))); err == nil || uiLang() != before {
			t.Errorf("%q taken", l)
		}
	}
	if len(uiLangs) != 7 {
		t.Error(len(uiLangs))
	}
}

// The list of languages is in the page itself, before any script has run, and the page never
// shows its German words by itself.
func TestLangList(t *testing.T) {
	b, err := webFS.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, `id="lang"`)
	if i < 0 {
		t.Fatal("no list")
	}
	list := s[i : i+strings.Index(s[i:], "</select>")]
	for l := range uiLangs {
		if !strings.Contains(list, `<option value="`+l+`">`) {
			t.Error("not in the list:", l)
		}
	}
	if strings.Count(list, "<option") != len(uiLangs) || !strings.Contains(s, `<script src="bereit.js">`) || strings.Contains(s, "<script>") {
		t.Error("index.html")
	}
}
