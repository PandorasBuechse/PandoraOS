// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"pandoraos/patcher/zuschauer/nachbau"
)

// A slow WiFi: the menu takes 9 s, but it comes. One that stops halfway is given up after 6.
func TestMenueLangsam(t *testing.T) {
	n, stockt := nachbau.NeuesMenue("246810"), false
	m, _ := menueAn(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("X-Pandora-Session") == "" {
			n.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		s := `{"api":1,"arm":"disarmed","pages":[{"id":"hud","name":"HUD","rows":[]}]` + strings.Repeat(" ", 90) + "}"
		for i := range 9 {
			w.Write([]byte(s[i*len(s)/9 : (i+1)*len(s)/9]))
			w.(http.Flusher).Flush()
			if stockt && i == 2 {
				<-r.Context().Done()
				return
			}
			time.Sleep(time.Second)
		}
	}))
	if err := m.Anmelden(context.Background(), "246810"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Lies(context.Background(), 0); err != nil {
		t.Error("cut off while data still came:", err)
	}
	stockt = true
	a := time.Now()
	_, err := m.Lies(context.Background(), 0)
	will(t, "stands still", err, ErrNichtDa)
	if d := time.Since(a); d < menueZeit || d > menueZeit+4*time.Second {
		t.Error("took", d)
	}
}
