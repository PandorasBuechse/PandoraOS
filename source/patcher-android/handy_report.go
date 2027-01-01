// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// What happened, for a tester to share: the app, the phone's model, the reader, the
// steps and the errors. No names of files, no addresses, no serial numbers.

import (
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

type diaryLog struct {
	mu sync.Mutex
	l  []string
}

var diary diaryLog

var (
	privPath = regexp.MustCompile(`/(storage|sdcard|data|mnt)/[^\n":]*`)
	privAsk  = regexp.MustCompile(`\?[^\s"]+`)
	privNet  = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}(:\d+)?|\[[0-9a-fA-F:]*:[0-9a-fA-F:.%a-z]*\](:\d+)?`)
)

func private(s string) string {
	if token != "" {
		s = strings.ReplaceAll(s, token, "…")
	}
	s = privPath.ReplaceAllString(s, "/…")
	s = privAsk.ReplaceAllString(s, "")
	return privNet.ReplaceAllString(s, "(IP)")
}

func (d *diaryLog) Write(b []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.l = append(d.l, private(strings.TrimRight(string(b), "\n")))
	if len(d.l) > 400 {
		d.l = append(d.l[:40:40], d.l[len(d.l)-300:]...) // the beginning says most
	}
	return len(b), nil
}

var (
	cardsMu   sync.Mutex
	cardsSeen string
)

// noteCards: a line whenever something about the readers has changed.
func noteCards(l []phoneCard) {
	s := []string{}
	for _, c := range l {
		s = append(s, fmt.Sprintf("#%d %s %q %d B protected=%v %s", c.ID, c.State, c.Name, c.Size, c.Protected, c.Text))
	}
	now := strings.Join(s, " | ")
	cardsMu.Lock()
	defer cardsMu.Unlock()
	if now != cardsSeen {
		cardsSeen = now
		log.Printf("cards: %s", now)
	}
}

func apiReport(w http.ResponseWriter, r *http.Request) (any, error) {
	head := []string{"PandoraOS Patcher " + version + " (Android)"}
	if f, err := app.ask(5*time.Second, "info"); err == nil {
		head = append(head, f...)
	}
	head = append(head, fmt.Sprintf("beta=%v free=%d MB", beta.Load(), freeSpace(cacheDir())>>20))
	diary.mu.Lock()
	defer diary.mu.Unlock()
	t := private(strings.Join(head, "\n")) + "\n\n" + strings.Join(diary.l, "\n") + "\n"
	return map[string]string{"text": t}, nil
}

func apiShare(w http.ResponseWriter, r *http.Request) (any, error) {
	v, err := apiReport(w, r)
	if err != nil {
		return nil, err
	}
	_, err = app.ask(5*time.Second, "share", v.(map[string]string)["text"])
	return map[string]bool{"ok": err == nil}, err
}
