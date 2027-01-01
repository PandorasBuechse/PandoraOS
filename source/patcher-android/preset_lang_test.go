// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The catalogue's language: without a choice no line at all, so the VRX asks
// at its first start - also when something else was chosen; a language writes
// itself and that it has been picked. make_yaml.py, which makes the image's
// own file, writes the same bytes.
func TestLanguageAsk(t *testing.T) {
	b, err := os.ReadFile("tools/settings-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	p := &Preset{Size: 16384}
	if err := json.Unmarshal(b, &p.Catalog); err != nil {
		t.Fatal(err)
	}
	it := p.item("ui_lang")
	if it.Default != "" || it.Options[0].Value != "" || len(it.Options) != 8 || it.Options[7].Value != "6" {
		t.Fatal("the language's options", it.Options)
	}
	base, err := exec.Command("python3", "-c", "import sys; sys.path.insert(0,'tools'); from make_yaml import BASE; sys.stdout.write(BASE)").Output()
	if err != nil {
		t.Skip("no python3")
	}
	p.Base = string(base)
	for _, c := range []struct{ lang, want string }{{"", ""}, {"0", "ui_lang: 0\nui_lang_set: 1\n"}, {"1", "ui_lang: 1\nui_lang_set: 1\n"}, {"6", "ui_lang: 6\nui_lang_set: 1\n"}} {
		chosen, args := map[string]string{"bf_osd": "1"}, []string{"tools/make_yaml.py", "tools/settings-catalog.json", "bf_osd=1"}
		if c.lang != "" {
			chosen["ui_lang"] = c.lang
			args = append(args, "ui_lang="+c.lang)
		}
		if err := p.validate(chosen); err != nil {
			t.Fatal(err)
		}
		y, err := p.compose(chosen)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, l := range strings.SplitAfter(string(y), "\n") {
			if strings.HasPrefix(l, "ui_lang") {
				got += l
			}
		}
		if got != c.want {
			t.Fatalf("language %q: %q, not %q", c.lang, got, c.want)
		}
		py, err := exec.Command("python3", args...).Output()
		if err != nil || string(py) != string(y) {
			t.Fatalf("language %q: make_yaml.py writes something else (%v)", c.lang, err)
		}
	}
	if p.validate(map[string]string{"ui_lang": "7"}) == nil {
		t.Fatal("a language that is not there was accepted")
	}
}
