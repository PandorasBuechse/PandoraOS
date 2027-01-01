// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"net/http/httptest"
	"testing"
)

// The same load again joins the one that runs; another one, and one that is being stopped, do not. Writing never joins.
func TestStartLoadJoins(t *testing.T) {
	mu.Lock()
	defer mu.Unlock()
	job = nil
	defer func() { job = nil }()
	a, old, err := startLoad("p1build p1-air v1 ", "p1build", "x")
	if err != nil || old {
		t.Fatal(old, err)
	}
	if b, old, err := startLoad("p1build p1-air v1 ", "p1build", "x"); b != a || !old || err != nil {
		t.Fatal("the same load did not join", old, err)
	}
	if _, _, err := startLoad("p1build p1-air v2 ", "p1build", "x"); err == nil {
		t.Fatal("another version joined")
	}
	if _, err := startJob("sd", "x"); err == nil {
		t.Fatal("writing started next to a load")
	}
	loading.Load().stop()
	if _, old, err := startLoad("p1build p1-air v1 ", "p1build", "x"); old || err == nil {
		t.Fatal("joined a load that is being stopped")
	}
	job = nil
	startJob("sd", "x")
	if _, old, err := startLoad("", "p1build", "x"); old && err == nil {
		t.Fatal("joined the writing of a card")
	}
}

func TestAnswers(t *testing.T) {
	ask := func(id string) answer {
		v, _ := apiAnswer(nil, httptest.NewRequest("GET", "/api/answer?id="+id, nil))
		return v.(answer)
	}
	post := func(id string) func(any, error) {
		r := httptest.NewRequest("POST", "/api/x", nil)
		r.Header.Set("X-Id", id)
		return remember(r)
	}
	if ask("a").Known {
		t.Fatal("knows what never came")
	}
	done := post("a")
	if a := ask("a"); !a.Known || a.Done {
		t.Fatal(a)
	}
	done(map[string]int{"n": 1}, nil)
	if a := ask("a"); !a.Done || string(a.Value) != `{"n":1}` {
		t.Fatal(a)
	}
	post("b")(nil, errors.New("no"))
	if a := ask("b"); !a.Done || a.Error != "no" {
		t.Fatal(a)
	}
	for i := 0; i < answersKept; i++ {
		post("x" + string(rune('A'+i)))
	}
	if ask("a").Known || len(answers) != answersKept || len(answerIDs) != answersKept {
		t.Fatal("keeps too much", len(answers))
	}
}
