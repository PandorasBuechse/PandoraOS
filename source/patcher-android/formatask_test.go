// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "testing"

func TestFormatQuestion(t *testing.T) {
	for _, c := range []struct {
		title string
		texts []string
		want  bool
	}{
		{"Microsoft Windows", []string{"Datenträger formatieren", "Abbrechen"}, true},
		{"Microsoft Windows", []string{"&Format disk", "Cancel"}, true},
		{"Microsoft Windows", []string{"Formatear disco", "Cancelar"}, true},
		{"Microsoft Windows", []string{"Formatta disco", "Annulla"}, true},
		{"Microsoft Windows", []string{"格式化磁盘", "取消"}, true},
		{"Microsoft Windows", []string{"ディスクのフォーマット", "キャンセル"}, true},
		{"Microsoft Windows", nil, true},
		{"Microsoft Windows", []string{"", " "}, true},
		{"Microsoft Windows", []string{"OK"}, false},
		{"Datei löschen", []string{"Ja", "Nein"}, false},
		{"Datei löschen", nil, false},
		{"Datei löschen", []string{"Formatierung.docx", "Ja", "Nein"}, false},
		{"Formatieren von USB-Laufwerk (F:)", []string{"&Formatierungsoptionen", "Sch&nellformatierung", "Starten"}, false},
		{"Eigenschaften von Information.txt", []string{"OK", "Information"}, false},
	} {
		if got := formatQuestion(c.title, c.texts); got != c.want {
			t.Errorf("%q %q: %v, want %v", c.title, c.texts, got, c.want)
		}
	}
}
