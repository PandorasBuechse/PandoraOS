// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The download at the start gives way to the beta switch; nothing else does.
func TestStop(t *testing.T) {
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("PK12"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer hang.Close()
	old := job
	defer func() { job = old }()
	job = nil
	mu.Lock()
	j, err := startJob("download", "x")
	mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	j.What = "air"
	dst := filepath.Join(t.TempDir(), "x")
	got := make(chan error, 1)
	go func() {
		err := fetchFile(hang.URL, dst, "00", 1000, func(int64, int64) {})
		got <- err
		finishJob(j, err)
	}()
	time.Sleep(200 * time.Millisecond)
	apiStop(nil, nil)
	select {
	case err := <-got:
		if err != errStopped {
			t.Error(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("still loading")
	}
	if st, err := os.Stat(dst + ".part"); err != nil || st.Size() != 4 {
		t.Error("what was there is gone")
	}
	for _, k := range []Job{{Kind: "sd", What: "air"}, {Kind: "p1build"}, {Kind: "download", What: "sd"}} {
		mu.Lock()
		job = &k
		newLoad()
		mu.Unlock()
		if apiStop(nil, nil); loadCtx().Err() != nil {
			t.Error("stopped", k.Kind, k.What)
		}
	}
	mu.Lock()
	job = nil
	newLoad()
	mu.Unlock()
}
