package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"sync"
)

// The browser can drop a request although it has arrived: a network that comes or goes ends its
// connections. So that the page need not send anything twice, the program remembers what it
// answered to the last POSTs, by the number the page gives each of them (web/abruf.js).
type answer struct {
	Known bool            `json:"known"`
	Done  bool            `json:"done"`
	Error string          `json:"error,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

const answersKept = 64

var (
	answerMu  sync.Mutex
	answers   = map[string]answer{}
	answerIDs []string // the oldest first
)

// remember: a request has arrived. The function it gives takes what came of it.
func remember(r *http.Request) func(v any, err error) {
	id := r.Header.Get("X-Id")
	if id == "" || r.Method != http.MethodPost {
		return func(any, error) {}
	}
	answerMu.Lock()
	defer answerMu.Unlock()
	answers[id] = answer{Known: true}
	answerIDs = append(answerIDs, id)
	if len(answerIDs) > answersKept {
		delete(answers, answerIDs[0])
		answerIDs = answerIDs[1:]
	}
	return func(v any, err error) {
		a := answer{Known: true, Done: true}
		if err != nil {
			a.Error = err.Error()
		} else {
			a.Value, _ = json.Marshal(v)
		}
		answerMu.Lock()
		defer answerMu.Unlock()
		if _, ok := answers[id]; ok {
			answers[id] = a
		}
	}
}

// /api/answer?id=
func apiAnswer(w http.ResponseWriter, r *http.Request) (any, error) {
	answerMu.Lock()
	defer answerMu.Unlock()
	return answers[r.URL.Query().Get("id")], nil
}

// startLoad: startJob for what only loads and builds on this PC. The same again while it still
// runs is no error: the page watches the one that is on (old). key: the unit and the file (mu held).
func startLoad(key, kind, text string) (j *Job, old bool, err error) {
	if busy() && key != "" && job.key == key && loadCtx().Err() == nil {
		return job, true, nil
	}
	if j, err = startJob(kind, text); err == nil {
		j.key = key
	}
	return j, false, err
}

// caddxHere: Caddx's big zip has been loaded already. Only looks whether it is there: hashing it takes a moment.
func caddxHere() bool {
	_, err := os.Stat(caddxPath(caddxSHA))
	return caddxKnown(caddxSHA) != "" || !errors.Is(err, os.ErrNotExist)
}
