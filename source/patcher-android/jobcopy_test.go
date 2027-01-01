// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !android && !handy

// The PC's backup: the app has its own (handyBackup).

package main

import "testing"

// The answer is written without the lock, so it must be a copy, never the running job.
func TestAnswerIsCopy(t *testing.T) {
	clean(t)
	vol := t.TempDir()
	disksFile(t, vol, `{"Number":7,"Name":"Generic STORAGE DEVICE","Size":64000000000,"Bus":"USB","Serial":"S","Media":"Removable Media","Parts":[{"L":"F","O":1048576,"S":1}]}`)
	put(t, vol+"/F/DVR/a.mp4", "aaaa")
	r, err := post(apiBackup, "/", `{"disk":7,"serial":"S","size":64000000000}`)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	same := r.(*Job) == job
	mu.Unlock()
	if same {
		t.Error("backup: the running job itself")
	}
	waitDone(t)

	t.Setenv("PATCHER_NO_CADDX_DOWNLOAD", "1")
	r, err = post(apiCaddxAir, "/", "")
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	same = r.(*Job) == job
	mu.Unlock()
	if same {
		t.Error("Caddx's firmware: the running job itself")
	}
	waitDone(t)
}
