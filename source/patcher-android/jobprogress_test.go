// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 1.12.2-t7: the helper's reports go into the job the watches hold; it ends when they say so, not at the first.
func TestJobStaysTheSame(t *testing.T) {
	defer func() { mu.Lock(); job = nil; mu.Unlock() }()
	mu.Lock()
	job = nil
	j, err := startJob("sd", "x")
	mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	started := j.Started
	h := routes(1234)
	post := func(body string) {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:1234/api/helper/progress", strings.NewReader(body))
		r.Header.Set("X-Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for i := 0; i < 3; i++ {
		post(fmt.Sprintf(`{"phase":"write","done":%d,"total":9}`, i))
		if job != j || j.Finished || j.Phase != "write" || j.Kind != "sd" || j.Started != started {
			t.Fatalf("report %d: %+v", i, j)
		}
	}
	post(`{"phase":"done","finished":true,"result":"ok"}`)
	if job != j || !j.Finished {
		t.Fatalf("end: %+v", j)
	}
	post(`{"phase":"write"}`) // late: nothing to it
	if !j.Finished {
		t.Fatal("a late report took the end back")
	}
}
