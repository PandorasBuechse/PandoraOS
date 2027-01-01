// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12.4: the images built on this PC (gebaut/) pile up, 2.3 GB for each version
// of the VRX Pro. After a successful write only the two newest of each device
// stay, the one in use always among them. They can be built again at any time.

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const keepBuilt = 2

var builtDir = regexp.MustCompile(`^[0-9a-f]{16}$`)

// builtKind: whose image a file in gebaut/ is, "" for anything the patcher did not put there.
func builtKind(name string) string {
	name = strings.TrimSuffix(name, ".eingestellt")
	switch {
	case strings.HasSuffix(name, p1End["p1-gnd"]+".fwu"):
		return "p1-gnd"
	case strings.HasSuffix(name, p1End["vr04"]+".fwu"):
		return "vr04"
	case strings.HasSuffix(name, p1End["vr04-pro"]+".fwu"):
		return "vr04-pro"
	case strings.HasSuffix(name, p1End["p1-air"]+".fwu"):
		return "p1-air"
	case strings.HasSuffix(name, p1End["p1-aio"]+".fwu"):
		return "p1-aio"
	case strings.HasSuffix(name, p1End["steadydigital"]+".fwu"):
		return "steadydigital"
	case strings.HasSuffix(name, p1End["draco"]+".fwu"):
		return "draco"
	case strings.HasSuffix(name, p1End["cx10"]+".fwu"), strings.HasSuffix(name, p1End[watchKey]+".fwu"):
		return "cx10"
	case strings.HasSuffix(name, ".fwu"):
		return "avrx"
	case strings.HasPrefix(name, "Nexus_"):
		return "nexus"
	case strings.HasPrefix(name, "Ascent_H_Sky"):
		return "air"
	case strings.HasSuffix(name, ".img"):
		return "sd"
	}
	return ""
}

// tidyBuilt clears dir. Only real folders right in it, named like ours and with
// nothing but our images inside; links are neither followed nor touched. What
// cannot be removed stays for the next time.
func tidyBuilt(dir string, used map[string]bool) {
	if st, err := os.Lstat(dir); err != nil || st.Mode().Type() != fs.ModeDir {
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return
	}
	defer root.Close()
	l, _ := fs.ReadDir(root.FS(), ".")
	type built struct {
		name string
		used bool
		at   time.Time
	}
	kinds := map[string][]built{}
next:
	for _, e := range l {
		if e.Type() != fs.ModeDir || !builtDir.MatchString(e.Name()) {
			continue
		}
		files, err := fs.ReadDir(root.FS(), e.Name())
		if err != nil {
			continue
		}
		b, kind := built{name: e.Name(), used: used[e.Name()]}, ""
		for _, f := range files {
			k := builtKind(strings.TrimSuffix(strings.TrimSuffix(f.Name(), ".part"), ".neu"))
			st, err := f.Info()
			if err != nil || !st.Mode().IsRegular() || k == "" || kind != "" && k != kind {
				continue next
			}
			kind = k
			if st.ModTime().After(b.at) {
				b.at = st.ModTime()
			}
		}
		if kind != "" {
			kinds[kind] = append(kinds[kind], b)
		}
	}
	for _, l := range kinds {
		sort.Slice(l, func(i, j int) bool {
			if l[i].used != l[j].used {
				return l[i].used
			}
			return l[i].at.After(l[j].at)
		})
		for i, b := range l {
			if i < keepBuilt || b.used {
				continue
			}
			if err := root.RemoveAll(b.name); err != nil {
				log.Println("gebaut:", err)
			}
		}
	}
}

// tidyAfterWrite: a device has just been written. Never while something is being built.
func tidyAfterWrite() {
	mu.Lock()
	defer mu.Unlock()
	if busy() {
		return
	}
	used := map[string]bool{}
	for _, s := range []*Source{sdSrc, airSrc, nexusBuilt} {
		if s != nil {
			used[filepath.Base(filepath.Dir(s.Path))] = true
			used[filepath.Base(filepath.Dir(s.Checked))] = true
		}
	}
	for _, p := range p1Built {
		used[filepath.Base(filepath.Dir(p))] = true
	}
	tidyBuilt(filepath.Join(cacheDir(), "gebaut"), used)
}

// /api/tidy: the page has written a device over USB (a card reports to the program itself).
func apiTidy(w http.ResponseWriter, r *http.Request) (any, error) {
	go tidyAfterWrite()
	return map[string]bool{"ok": true}, nil
}
