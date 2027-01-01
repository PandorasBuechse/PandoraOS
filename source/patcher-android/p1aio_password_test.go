// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A unit that takes one password. It has no flash: after the login it says something
// that is no AIO, so every way ends there, before anything could be written.
type aioLock struct {
	right string
	tried []string
	runs  []string
}

func (u *aioLock) network(sayFunc) error { return nil }
func (u *aioLock) loader(sayFunc, time.Duration) (aioPort, error) {
	u.runs = append(u.runs, "loader")
	return nil, errAioLoader
}
func (u *aioLock) shell(password string, _ time.Duration) (aioShell, error) {
	u.tried = append(u.tried, password)
	if password != u.right {
		return nil, errAioPassword
	}
	return u, nil
}
func (u *aioLock) Close() error { return nil }
func (u *aioLock) run(cmd string, _ io.Reader, out io.Writer) (int, error) {
	u.runs = append(u.runs, cmd)
	io.WriteString(out, "mtd0: unknown\n")
	return 0, nil
}

// aioTinyFwu: a package as far as aioRead looks at it.
func aioTinyFwu(t *testing.T) string {
	le := binary.LittleEndian
	b := make([]byte, fwuHead)
	copy(b, "FPVOSUP1")
	le.PutUint32(b[8:], 1)
	le.PutUint32(b[12:], aioBoard)
	le.PutUint32(b[20:], 3)
	for i := 0; i < 3; i++ {
		x := []byte{byte(i + 1)}
		le.PutUint32(b[96+104*i+32:], 1)
		copy(b[96+104*i+36:], sha256hex(x))
		b = append(b, x...)
	}
	le.PutUint32(b[16:], uint32(len(b)))
	le.PutUint32(b[508:], crc32.ChecksumIEEE(b[:fwuHead]))
	f := filepath.Join(t.TempDir(), "x.fwu")
	if err := os.WriteFile(f, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

// aioCall: one call of the page until its job is over, and what the program printed meanwhile.
func aioCall(t *testing.T, u *aioLock, what, body string) (*Job, string) {
	t.Helper()
	call := map[string]func(http.ResponseWriter, *http.Request) (any, error){"install": apiP1AioInstall, "select": apiP1AioSelect}[what]
	oldPlat, oldUSB, oldBuilt, stdout := aioPlatform, p1USB, p1Built, os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	printed := make(chan string)
	go func() { b, _ := io.ReadAll(r); printed <- string(b) }()
	aioPlatform, os.Stdout = func() aioHost { return u }, w
	p1USB = func() ([]usbDev, error) {
		return []usbDev{{ID: usbP1Stock + `\1`}, {ID: usbP1Stock + `&MI_00\1`, Compat: []string{`USB\CLASS_E0`}}, {ID: usbP1Stock + `&MI_02\1`, Compat: []string{`USB\CLASS_02`}}}, nil
	}
	p1Built = map[string]string{aioBoardRe: aioTinyFwu(t)}
	var j *Job
	_, err = call(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/p1/aio/"+what, strings.NewReader(body)))
	for end := time.Now().Add(10 * time.Second); err == nil && time.Now().Before(end) && (j == nil || !j.Finished); time.Sleep(5 * time.Millisecond) {
		mu.Lock()
		j = job.copied()
		mu.Unlock()
	}
	aioPlatform, p1USB, p1Built, os.Stdout = oldPlat, oldUSB, oldBuilt, stdout
	w.Close()
	out := <-printed
	if err != nil || !j.Finished {
		t.Fatal(what, err, j)
	}
	return j, out
}

// Without a password of the user's it is the factory's. A unit that refuses it is left
// alone and the page asks; the user's own is the only one tried then. No password
// is in anything that is said or printed.
func TestAioPassword(t *testing.T) {
	const own = "mein-Eigenes-77"
	for _, what := range []string{"install", "select"} {
		for _, c := range []struct {
			name, right, body, tried string
			in                       bool
		}{
			{"factory", aioFactory, `{"password":""}`, aioFactory, true},
			{"factory, no field", aioFactory, `{}`, aioFactory, true},
			{"changed", own, `{"password":""}`, aioFactory, false},
			{"own", own, `{"password":"` + own + `"}`, own, true},
			{"own before factory", aioFactory, `{"password":"` + own + `"}`, own, false},
		} {
			t.Run(what+" "+c.name, func(t *testing.T) {
				u := &aioLock{right: c.right}
				j, out := aioCall(t, u, what, c.body)
				if !slices.Equal(u.tried, []string{c.tried}) {
					t.Errorf("tried %q", u.tried)
				}
				if c.in {
					if j.Need != "" || !slices.Equal(u.runs, []string{aioState}) || !strings.Contains(j.Error, "kein P1 AIO") {
						t.Errorf("not in: %+v, ran %q", j, u.runs)
					}
				} else if j.Need != "password" || len(u.runs) != 0 || j.Error != errAioPassword.Error() {
					t.Errorf("refused: %+v, ran %q", j, u.runs)
				}
				said, _ := json.Marshal(j)
				for _, p := range []string{aioFactory, own} {
					if strings.Contains(string(said)+out, p) {
						t.Errorf("a password in the job or the log: %s\n%s", said, out)
					}
				}
			})
		}
	}
}
