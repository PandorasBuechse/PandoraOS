// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// The phone version: this program is the core of the Android app. The app starts it
// and talks to it over stdin and stdout, one line each way: a number, a word, and
// fields, tab between them. Nobody else can listen in or speak up there, and when
// the app ends, stdin ends and so do we.
//
//	to the app:   7 \t resolve \t github.com
//	from the app: 7 \t ok \t 140.82.121.4      or   7 \t err \t <text>
//	to the app, no answer: 0 \t job \t ...

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type appBridge struct {
	mu   sync.Mutex
	out  io.Writer
	next int
	wait map[string]chan []string
}

var app *appBridge

var (
	lineOut = strings.NewReplacer("\\", "\\\\", "\t", "\\t", "\n", "\\n", "\r", "\\r")
	lineIn  = strings.NewReplacer("\\\\", "\\", "\\t", "\t", "\\n", "\n", "\\r", "\r")
)

func newBridge(in io.Reader, out io.Writer, gone func()) *appBridge {
	b := &appBridge{out: out, wait: map[string]chan []string{}}
	go func() {
		r := bufio.NewReaderSize(in, 64<<10)
		for {
			l, err := r.ReadString('\n')
			if err != nil {
				gone()
				return
			}
			f := strings.Split(strings.TrimRight(l, "\r\n"), "\t")
			for i := range f {
				f[i] = lineIn.Replace(f[i])
			}
			b.mu.Lock()
			c := b.wait[f[0]]
			delete(b.wait, f[0])
			b.mu.Unlock()
			if c != nil {
				c <- f[1:]
			}
		}
	}()
	return b
}

func (b *appBridge) send(f ...string) error {
	for i := range f {
		f[i] = lineOut.Replace(f[i])
	}
	_, err := io.WriteString(b.out, strings.Join(f, "\t")+"\n")
	return err
}

// tell: no answer expected.
func (b *appBridge) tell(f ...string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.send(append([]string{"0"}, f...)...)
}

// ask waits for the app's answer.
func (b *appBridge) ask(limit time.Duration, f ...string) ([]string, error) {
	c := make(chan []string, 1)
	b.mu.Lock()
	b.next++
	id := itoa(b.next)
	b.wait[id] = c
	err := b.send(append([]string{id}, f...)...)
	b.mu.Unlock()
	if err != nil {
		return nil, err
	}
	select {
	case a := <-c:
		if len(a) > 0 && a[0] == "ok" {
			return a[1:], nil
		}
		if len(a) > 1 {
			return nil, errors.New(a[1])
		}
		return nil, errors.New("Die App hat nicht verstanden, was der Patcher wollte.")
	case <-time.After(limit):
		b.mu.Lock()
		delete(b.wait, id)
		b.mu.Unlock()
		return nil, errors.New("Die App antwortet nicht. Bitte neu starten.")
	}
}

func appGone() { os.Exit(0) }
