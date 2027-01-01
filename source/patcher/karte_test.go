// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

// Finds of the review of 1.12.4-beta1 (card and downloads), each with its test.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

// clean: no job, no release, switch off, the files in folders of the test's own.
func clean(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	op := fetchPause
	fetchPause = time.Millisecond
	set := func() {
		mu.Lock()
		job, task, rel, rels, relErr, sdSrc, airSrc = nil, nil, nil, nil, "", nil, nil
		newLoad()
		mu.Unlock()
		beta.Store(false)
	}
	set()
	t.Cleanup(func() { set(); fetchPause = op })
}

// alone: the test runs once more in a process of its own, true in the one that started it. For
// full: its limit holds for the whole process, and go test keeps a log (testlog.txt) in it. When
// that had to be written just then, the package failed with every test passed.
func alone(t *testing.T) bool {
	if os.Getenv("PATCHER_TEST_ALONE") == t.Name() {
		return false
	}
	c := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	c.Env = append(os.Environ(), "PATCHER_TEST_ALONE="+t.Name())
	b, err := c.CombinedOutput()
	if err != nil || !bytes.Contains(b, []byte("--- ")) {
		t.Fatalf("%v\n%s", err, b)
	}
	if bytes.Contains(b, []byte("--- SKIP")) {
		t.Skipf("%s", b)
	}
	return true
}

// full: no file grows over n (EFBIG in place of ENOSPC; both are "no room"). Only after alone.
func full(t *testing.T, n uint64) (free func()) {
	signal.Ignore(syscall.SIGXFSZ)
	var old syscall.Rlimit
	syscall.Getrlimit(syscall.RLIMIT_FSIZE, &old)
	syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: n, Max: old.Max})
	free = func() { syscall.Setrlimit(syscall.RLIMIT_FSIZE, &old) }
	t.Cleanup(free)
	return free
}

func post(h func(http.ResponseWriter, *http.Request) (any, error), url, body string) (any, error) {
	return h(httptest.NewRecorder(), httptest.NewRequest("POST", url, strings.NewReader(body)))
}

func waitDone(t *testing.T) Job {
	// long: a job that ends with fsync waits for whatever else the PC is writing (4 s were not enough)
	for end := time.Now().Add(2 * time.Minute); time.Now().Before(end); {
		mu.Lock()
		j := job.copied()
		mu.Unlock()
		if j != nil && j.Finished {
			return *j
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the job does not end")
	return Job{}
}

func put(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ---- 1: the backup says what it did not get

func disksFile(t *testing.T, vol, js string) {
	p := filepath.Join(t.TempDir(), "disks.json")
	put(t, p, js)
	t.Setenv("PATCHER_FAKE_DISKS", p)
	t.Setenv("PATCHER_FAKE_VOL", vol)
}

const oneCard = `{"Number":7,"Name":"Generic STORAGE DEVICE","Size":64000000000,"Bus":"USB","Serial":"S","Media":"Removable Media","Parts":[%s]}`

func TestBackupMissing(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("root only: it takes rights away from itself")
	}
	clean(t)
	vol := t.TempDir()
	disksFile(t, vol, fmt.Sprintf(oneCard, `{"L":"F","O":1048576,"S":1},{"L":"G","O":83886080,"S":649068544},{"L":"H","O":1,"S":1}`))
	put(t, vol+"/F/DVR/a.mp4", "aaaa")
	put(t, vol+"/F/DVR/closed/b.mp4", "bbbb")
	put(t, vol+"/F/DVR/c.mp4", "cccc")
	put(t, vol+"/F/DVR/z.mp4", "zz")
	put(t, vol+"/F/System Volume Information/x", "x")
	os.Chmod(vol+"/F/DVR/closed", 0)
	os.Chmod(vol+"/F/DVR/c.mp4", 0)
	os.Chmod(vol+"/F/System Volume Information", 0)
	// G: is where PandoraOS's root file system lies (Windows can never read it), H: a partition of the user's that is broken
	dest := filepath.Join(os.Getenv("HOME"), "PandoraOS-Sicherung")
	os.MkdirAll(dest, 0o777)
	for _, p := range []string{dest, vol, vol + "/F", vol + "/F/DVR", filepath.Dir(os.Getenv("HOME")), filepath.Dir(vol), os.Getenv("HOME")} {
		os.Chmod(p, 0o777)
	}
	for p := filepath.Dir(vol); p != "/" && p != "/tmp"; p = filepath.Dir(p) {
		if st, err := os.Stat(p); err == nil && st.Mode().Perm()&1 == 0 {
			t.Skip(p, "is closed to others")
		}
	}
	if err := syscall.Setresuid(-1, 65534, -1); err != nil {
		t.Fatal(err)
	}
	_, err := post(apiBackup, "/", `{"disk":7,"serial":"S","size":64000000000}`)
	var j Job
	if err == nil {
		j = waitDone(t)
	}
	syscall.Setresuid(-1, 0, -1)
	if err != nil || j.Error != "" || j.Missed != 3 || strings.Join(j.MissedOf, " ") != "F:/DVR/c.mp4 F:/DVR/closed H:/" || j.Text != "2 Dateien gesichert" {
		t.Fatalf("%v %+v", err, j)
	}
	for f, want := range map[string]bool{"F/DVR/a.mp4": true, "F/DVR/z.mp4": true, "F/DVR/c.mp4": false} {
		if exists(filepath.Join(j.Result, f)) != want {
			t.Error(f, !want)
		}
	}
}

// Nothing readable at all is not "no files"; an empty card is.
func TestBackupUnreadable(t *testing.T) {
	clean(t)
	vol := t.TempDir()
	disksFile(t, vol, fmt.Sprintf(oneCard, `{"L":"F","O":1,"S":1}`))
	const q = `{"disk":7,"serial":"S","size":64000000000}`
	if _, err := post(apiBackup, "/", q); err != nil {
		t.Fatal(err)
	}
	if j := waitDone(t); j.Missed != 1 || j.MissedOf[0] != "F:/" || j.Result != "" {
		t.Fatalf("%+v", j)
	}
	os.Mkdir(vol+"/F", 0o755)
	post(apiBackup, "/", q)
	if j := waitDone(t); j.Missed != 0 || j.Result != "" || j.Error != "" || j.Text != "Keine Dateien auf der Karte" {
		t.Fatalf("%+v", j)
	}
	if l, _ := os.ReadDir(filepath.Join(documentsDir(), "PandoraOS-Sicherung")); len(l) != 0 {
		t.Error("empty folders left", l)
	}
}

func TestBackupPCFull(t *testing.T) {
	if alone(t) {
		return
	}
	clean(t)
	vol := t.TempDir()
	disksFile(t, vol, fmt.Sprintf(oneCard, `{"L":"F","O":1,"S":1}`))
	put(t, vol+"/F/a.mp4", strings.Repeat("a", 1<<20))
	free := full(t, 300<<10)
	post(apiBackup, "/", `{"disk":7,"serial":"S","size":64000000000}`)
	j := waitDone(t)
	free()
	if j.Error != "Sicherung fehlgeschlagen: "+errFull.Error() {
		t.Fatalf("%+v", j)
	}
}

// 13: two cards in the same minute
func TestOwnNames(t *testing.T) {
	clean(t)
	in, now := filepath.Join(t.TempDir(), "x"), time.Now()
	a, _ := newFolder(in, now)
	b, err := newFolder(in, now)
	if err != nil || a == b || b != a+"-2" {
		t.Error(a, b, err)
	}
	vol := t.TempDir()
	disksFile(t, vol, fmt.Sprintf(oneCard, `{"L":"F","O":1,"S":1}`))
	for i := 0; i < 3; i++ {
		put(t, vol+"/F/PandoraOS/settings.yaml", fmt.Sprint("n: ", i))
		if _, err := post(apiSettingsSave, "/", `{"disk":7,"serial":"S","size":64000000000}`); err != nil {
			t.Fatal(err)
		}
	}
	l, _ := os.ReadDir(settingsDir())
	seen := map[string]bool{}
	for _, e := range l {
		b, _ := os.ReadFile(filepath.Join(settingsDir(), e.Name()))
		seen[string(b)] = true
	}
	if len(l) != 3 || len(seen) != 3 {
		t.Error(l, seen)
	}
}

// ---- 2: which drives are offered

func TestDisks(t *testing.T) {
	// the first as this PC's Windows lists its own; what USB drives report is Microsoft's documented list
	d := func(name, bus, media string, size int64) string {
		return fmt.Sprintf(`{"Number":3,"Name":%q,"Size":%d,"Bus":%q,"Serial":" 12 ","Media":%q,"Parts":[{"L":"E","O":135266304,"S":125898326016}]}`, name, size, bus, media)
	}
	const offered, doubt, card = 1, 2, 4
	for _, c := range []struct {
		js   string
		want int
	}{
		{d("SDHC Card", "SD", "Removable Media", 32e9), offered | card},
		{d("SD512", "SD", "", 512e9), offered | card},
		{d("Generic STORAGE DEVICE", "USB", "Removable Media", 128e9), offered},
		{d("Generic- SD/MMC", "USB", "Removable Media", 128e9), offered | card},
		{d("Mass Storage Device", "USB", "Removable Media", 1000204886016), offered | doubt}, // a 1 TB card in a reader: still possible
		{d("SanDisk Ultra", "USB", "Removable Media", 62e9), offered},                        // a stick: offered as ever, never by itself
		{d("Samsung Portable SSD T7", "USB", "External hard disk media", 500e9), 0},
		{d("WD Elements 25A3", "USB", "External hard disk media", 1000170586112), 0},
		{d("WD Elements 25A3", "USB", "Removable Media", 128e9), offered | doubt},
		{d("ASMT 2115", "USB", "Fixed hard disk media", 128e9), 0},
		{d("Reader", "USB", "", 64e9), offered | doubt}, // Windows did not say
		{d("Seagate", "USB", "", 2e12), 0},
		{d("eMMC", "MMC", "Fixed hard disk media", 64e9), offered | doubt},
	} {
		l, err := disksFrom([]byte(c.js))
		if err != nil || len(l) != 1 {
			t.Fatal(err, l)
		}
		got := 0
		if !l[0].Hard {
			got |= offered
		}
		if l[0].Doubt {
			got |= doubt
		}
		if l[0].Card {
			got |= card
		}
		if got != c.want {
			t.Errorf("%s: %d, want %d", c.js, got, c.want)
		}
		if l[0].Serial != "12" || len(l[0].Letters) != 1 || l[0].Letters[0] != "E" {
			t.Error(l[0])
		}
	}
	for _, s := range []string{"", "null", "[]", `[{"Number":1,"Parts":null},{"Number":2,"Parts":[]}]`, `{"Number":1,"Parts":{"L":"E","O":1,"S":1}}`} {
		if _, err := disksFrom([]byte(s)); err != nil {
			t.Error(s, err)
		}
	}
}

// The program itself refuses what the page would not ask for.
func TestDiskRefused(t *testing.T) {
	clean(t)
	img := filepath.Join(t.TempDir(), "a.img")
	put(t, img, "0123456789")
	sdSrc = &Source{Path: img, Checked: img, size: 10}
	const q = `{"disk":7,"serial":"S","size":%d%s}`
	disksFile(t, "", `{"Number":7,"Name":"WD","Size":64000000000,"Bus":"USB","Serial":"S","Media":"External hard disk media","Parts":[]}`)
	if _, err := post(apiSDWrite, "/", fmt.Sprintf(q, int64(64e9), `,"sure":true`)); err == nil || job != nil {
		t.Error("a hard disk was taken", err)
	}
	disksFile(t, "", `{"Number":7,"Name":"X","Size":64000000000,"Bus":"USB","Serial":"S","Media":"","Parts":[]}`)
	if _, err := post(apiSDWrite, "/", fmt.Sprintf(q, int64(64e9), "")); err == nil || !strings.Contains(err.Error(), "Häkchen") || job != nil {
		t.Error("written without the tick", err)
	}
	os.Truncate(img, 5)
	if _, err := post(apiSDWrite, "/", fmt.Sprintf(q, int64(64e9), `,"sure":true`)); err == nil || !strings.Contains(err.Error(), "nicht mehr vollständig") || job != nil {
		t.Error("half an image was taken", err)
	}
	if otherDisk(7, "S") || !otherDisk(7, "T") || otherDisk(8, "S") {
		t.Error("otherDisk")
	}
}

// ---- 3: the switch goes off while GitHub still answers

func TestBetaRace(t *testing.T) {
	clean(t)
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	const exe = `{"name":"PandoraOS-Patcher.exe","browser_download_url":"x","size":1}`
	st := `{"tag_name":"v1.12.3","published_at":"2026-12-23","assets":[{"name":"PandoraOS-1.12.3-VRXPro.pandora"},` + exe + `]}`
	be := `{"tag_name":"v1.12.5-beta1","prerelease":true,"published_at":"2026-12-24","assets":[{"name":"PandoraOS-1.12.5-beta1-VRXPro.pandora"},` + exe + `]}`
	answer, late := make(chan bool), make(chan bool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/all" {
			<-answer
			fmt.Fprint(w, "["+be+","+st+"]")
			return
		}
		fmt.Fprint(w, st)
	}))
	defer srv.Close()
	t.Setenv("PATCHER_RELEASE_API", srv.URL+"/latest")
	t.Setenv("PATCHER_RELEASES_API", srv.URL+"/all")
	beta.Store(true)
	go func() { loadRelease(); close(late) }()
	time.Sleep(50 * time.Millisecond)
	if _, err := post(apiBeta, "/", `{"on":false}`); err != nil {
		t.Fatal(err)
	}
	close(answer)
	<-late
	v, _ := apiState(nil, nil)
	m := v.(map[string]any)
	if o := m["options"].(map[string][]Option)["sd"]; len(o) != 1 || o[0].Beta || m["patcherUpdate"] != nil {
		t.Error("a beta is offered with the switch off:", o, m["patcherUpdate"])
	}
	if _, _, err := pickRelease("sd", "v1.12.5-beta1"); err == nil {
		t.Error("... and would be downloaded")
	}
	if _, err := post(apiBeta, "/", `{"on":true}`); err != nil || len(options("sd")) != 2 {
		t.Error("on again:", err, options("sd"))
	}
}

// ---- 5: disk full, the image pulled away, the second window closed

func TestCaddxDownload(t *testing.T) {
	if alone(t) {
		return
	}
	clean(t)
	data := append([]byte("PK"), bytes.Repeat([]byte("x"), 1<<20)...)
	want := sha256hex(data)
	var ranges []string
	cut, page := 0, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ranges = append(ranges, r.Header.Get("Range"))
		if page {
			fmt.Fprint(w, "<html>quota exceeded</html>")
			return
		}
		if cut > 0 {
			cut--
			w.Header().Set("Content-Length", fmt.Sprint(len(data)))
			w.Write(data[:len(data)/2])
			return
		}
		http.ServeContent(w, r, "x", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	get := func() (string, error) { return downloadCaddx(want, []string{srv.URL}, func(a, b int64) {}) }

	free := full(t, 300<<10)
	p, err := get()
	if p != "" || err == nil || !isFull(err) || plainErr(err) != errFull || len(ranges) != 1 {
		t.Error("full:", p, err, ranges)
	}
	free()
	if haveCaddx(want) != "" || caddxKnown(want) != "" {
		t.Error("half a zip counts as good")
	}
	ranges = nil
	if p, err = get(); err != nil || sha256File(p) != want || ranges[0] == "" {
		t.Error("with room again it does not go on:", p, err, ranges)
	}
	os.Remove(p)
	caddxForget(want)
	cut, ranges = 1, nil
	if p, err = get(); err != nil || sha256File(p) != want || len(ranges) != 2 || ranges[1] == "" {
		t.Error("broken off:", p, err, ranges)
	}
	os.Remove(p)
	caddxForget(want)
	page, ranges = true, nil
	if p, err = get(); err == nil || p != "" || len(ranges) != 1 {
		t.Error("a page for a zip:", p, err, ranges)
	}
	// the half zip of an older patcher under the finished name
	page = false
	put(t, caddxPath(want), "PKhalf")
	if haveCaddx(want) != "" {
		t.Error("taken")
	}
	if p, err = get(); err != nil || sha256File(p) != want {
		t.Error("not replaced", err)
	}
}

func TestReleaseDownload(t *testing.T) {
	if alone(t) {
		return
	}
	clean(t)
	data := bytes.Repeat([]byte("abcd"), 1<<18)
	var ranges []string
	no := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ranges = append(ranges, r.Header.Get("Range"))
		if no > 0 {
			no--
			w.WriteHeader(503 - 74*(no%2)) // 503, 429
			return
		}
		http.ServeContent(w, r, "x", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	dst := filepath.Join(t.TempDir(), "x")
	get := func() error { return fetchFile(srv.URL, dst, sha256hex(data), int64(len(data)), func(a, b int64) {}) }
	// 11: "not now" keeps what is there
	half := len(data) / 2
	put(t, dst+".part", string(data[:half]))
	no = 2
	if err := get(); err != nil || len(ranges) != 3 || ranges[2] != fmt.Sprintf("bytes=%d-", half) {
		t.Error("503/429:", err, ranges)
	}
	// 12: no room is said at once
	os.Remove(dst)
	ranges = nil
	free := full(t, 300<<10)
	err := get()
	free()
	if plainErr(err) != errFull || len(ranges) != 1 || strings.Contains(plainErr(err).Error(), "Internet") {
		t.Error("full:", err, ranges)
	}
	if err := get(); err != nil || ranges[1] == "" {
		t.Error("then it goes on:", err, ranges)
	}
}

type memCard struct {
	size int64
	head []byte
	on   func(off int64)
}

func (k *memCard) Size() int64  { return k.size }
func (k *memCard) Close() error { return nil }
func (k *memCard) WriteAt(p []byte, off int64) (int, error) {
	if off < int64(len(k.head)) {
		copy(k.head[off:], p)
	}
	return len(p), nil
}
func (k *memCard) ReadAt(p []byte, off int64) (int, error) { return copy(p, k.head[off:]), nil }

func TestShortImage(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.img")
	img := bytes.Repeat([]byte("PandoraOS!"), 1<<20)[:10<<20-7]
	os.WriteFile(p, img, 0o644)
	k := &memCard{size: 4 << 30, head: make([]byte, 16<<20)}
	none := func(string, int64, int64) {}
	n, sum, err := writeImage(p, k, none)
	if err != nil || n != int64(len(img)) || verifyImage(k, n, sum, none) != nil || !bytes.Equal(k.head[:n], img) {
		t.Fatal("whole:", n, err)
	}
	first := true
	if n, _, err = writeImage(p, k, func(string, int64, int64) {
		if first {
			first = false
			os.Truncate(p, 5<<20)
		}
	}); err != errShort {
		t.Error("cut while writing:", n, err)
	}
}

func TestUploadWhileBusy(t *testing.T) {
	clean(t)
	keep := filepath.Join(cacheDir(), "eigene", "sd", "a.img")
	put(t, keep, "being written")
	mu.Lock()
	j, _ := startJob("sd", "x")
	mu.Unlock()
	for _, u := range []string{"what=sd&name=b.img", "what=sd&name=b.pandora", "what=air&name=b.img", "what=caddx&name=a.zip"} {
		if _, err := post(apiUpload, "/api/upload?"+u, "x"); err == nil || !strings.Contains(err.Error(), "läuft schon") {
			t.Error(u, err)
		}
	}
	if !exists(keep) || job != j || j.Finished {
		t.Error("the file being written is gone")
	}
	finishJob(j, nil)
	if v, err := post(apiUpload, "/api/upload?what=sd&name=b.img", "xy"); err != nil || v.(map[string]any)["size"] != int64(2) || sdSrc.size != 2 || busy() {
		t.Error("afterwards:", v, err)
	}
	// "what" names a folder that is emptied
	put(t, filepath.Join(cacheDir(), "victim"), "x")
	for _, w := range []string{"..", "../..", "", "gebaut", "sd/../.."} {
		if _, err := post(apiUpload, "/api/upload?what="+w+"&name=y.img", "x"); err == nil {
			t.Error("taken:", w)
		}
	}
	if !exists(filepath.Join(cacheDir(), "victim")) {
		t.Error("the cache was emptied")
	}
	// a broken recipe ends its job, and the next goes
	post(apiUpload, "/api/upload?what=sd&name=b.pandora", "no recipe")
	if j := waitDone(t); j.Error == "" || busy() {
		t.Error(j)
	}
}

func TestHelperGone(t *testing.T) {
	clean(t)
	ot, oq := helperTick, helperQuiet
	helperTick, helperQuiet = 10*time.Millisecond, 20
	defer func() {
		time.Sleep(100 * time.Millisecond) // the last watch has ended by then
		mu.Lock()
		helperTick, helperQuiet = ot, oq
		mu.Unlock()
	}()
	h := routes(1234)
	call := func(path, body string) string {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234"+path, strings.NewReader(body))
		r.Header.Set("X-Token", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String()
	}
	begin := func(id int64) *Job {
		mu.Lock()
		defer mu.Unlock()
		j, err := startJob("sd", "x")
		if err != nil {
			t.Fatal(err)
		}
		task, taskID = &sdTask{ID: id}, id
		return j
	}
	over := func(j *Job) bool { mu.Lock(); defer mu.Unlock(); return j.Finished }
	j := begin(5)
	var got sdTask
	if json.Unmarshal([]byte(call("/api/helper/task", "")), &got) != nil || got.ID != 5 {
		t.Fatal(got)
	}
	call("/api/helper/progress?id=5", `{"phase":"write","done":1,"total":9}`)
	for i := 0; i < 40; i++ { // twice as long as it may be silent, but it says it lives
		time.Sleep(10 * time.Millisecond)
		if s := call("/api/helper/progress?id=5&alive", `{}`); strings.Contains(s, "stop") {
			t.Fatal(s)
		}
	}
	if over(j) || j.Phase != "write" || j.Done != 1 {
		t.Fatalf("a living helper was given up, or its word overwrote the bar: %+v", j)
	}
	time.Sleep(400 * time.Millisecond)
	if !over(j) || !strings.Contains(j.Error, "zweite Fenster") {
		t.Fatalf("still waiting for a dead helper: %+v", j)
	}
	// it was only stuck: it is told to stop, also when another card has begun
	if s := call("/api/helper/progress?id=5", `{"phase":"write","done":2}`); !strings.Contains(s, "stop") {
		t.Error(s)
	}
	k := begin(6)
	if s := call("/api/helper/progress?id=5", `{"phase":"done","finished":true,"result":"ok"}`); !strings.Contains(s, "stop") || over(k) {
		t.Error("the old helper reports for the new card", s)
	}
	call("/api/helper/task", "")
	call("/api/helper/progress?id=6", `{"phase":"done","finished":true,"result":"ok"}`)
	if !over(k) || k.Error != "" {
		t.Error(k)
	}
}

// ---- 8, 14: the settings are a job with a bar, and leave nothing behind

func TestPresetJob(t *testing.T) {
	if alone(t) {
		return
	}
	clean(t)
	dir := t.TempDir()
	img := filepath.Join(dir, "vrx.img")
	put(t, img, strings.Repeat("i", 3<<20))
	p := &Preset{Base: "a: 1\n", Size: 4096, Ranges: [][2]int64{{1 << 20, 4096}}}
	if err := json.Unmarshal([]byte(`{"groups":[{"name":"g","items":[{"key":"k","default":"0","options":[{"value":"0"},{"value":"1"}]}]}]}`), &p.Catalog); err != nil {
		t.Fatal(err)
	}
	sdSrc = &Source{Path: img, Checked: img, size: 3 << 20, Preset: p}
	v, err := post(apiPreset, "/", `{"values":{"k":"1"}}`)
	if err != nil || v.(map[string]any)["job"] != true || v.(map[string]any)["changed"] != 1 {
		t.Fatal(v, err)
	}
	if j := waitDone(t); j.Error != "" || j.Kind != "preset" || j.Done != 3<<20 || j.Total != 3<<20 || j.Art != "bauen" {
		t.Fatalf("%+v", j)
	}
	b, _ := os.ReadFile(sdSrc.Path)
	if sdSrc.Path == img || len(b) != 3<<20 || !bytes.Contains(b[1<<20:1<<20+4096], []byte("\nk: 1\n")) {
		t.Error("not in the image")
	}
	good := sdSrc.Path
	free := full(t, 1<<20)
	post(apiPreset, "/", `{"values":{"k":"1"}}`)
	j := waitDone(t)
	free()
	if j.Error != errFull.Error() {
		t.Errorf("%+v", j)
	}
	l, _ := os.ReadDir(dir)
	for _, e := range l {
		if strings.HasSuffix(e.Name(), ".part") {
			t.Error("left behind:", e.Name())
		}
	}
	if sdSrc.Path != good {
		t.Error(sdSrc.Path)
	}
	// while a card is being written the image does not change under it
	mu.Lock()
	job = &Job{Kind: "sd"}
	mu.Unlock()
	for _, q := range []string{`{"values":{}}`, `{"values":{"k":"1"}}`} {
		if _, err := post(apiPreset, "/", q); err == nil || sdSrc.Path != good {
			t.Error(q, err)
		}
	}
}

// 9: a download inside the building is shown as one
func TestArt(t *testing.T) {
	for p, want := range map[string]string{"Lade die HiSilicon-Bibliotheken": "laden", "Prüfe das fertige Image …": "pruefen", "Baue das Image zusammen …": "bauen", "Setze die Caddx-Teile ein …": "bauen"} {
		if artOf(p) != want {
			t.Error(p, artOf(p))
		}
	}
}

// 15, for go test -race
func TestCaddxKnownRace(t *testing.T) {
	clean(t)
	data := []byte("PKx")
	want := sha256hex(data)
	put(t, caddxPath(want), "PKx")
	var end atomic.Bool
	go func() {
		for i := 0; i < 50; i++ {
			caddxForget(want)
			haveCaddx(want)
		}
		end.Store(true)
	}()
	for !end.Load() {
		apiState(nil, nil)
	}
}

// ---- a recipe's name stays in its folder

func TestRecipeName(t *testing.T) {
	clean(t)
	payload := []byte("@echo x\r\n")
	enc, _ := zstd.NewWriter(nil)
	for name, ok := range map[string]bool{"vrx1123.img": true, "../../../Startup/x.bat": false, `..\..\x.img`: false, "C:x.img": false, "": false, "x.bat": false, "a/b.img": false} {
		js, _ := json.Marshal(map[string]any{"format": 1, "kind": "vrx", "name": name, "out": map[string]any{"size": len(payload), "sha256": sha256hex(payload)}, "sources": map[string]any{}, "fills": []any{}})
		b := append([]byte("PNDR1\n"), binary.LittleEndian.AppendUint32(nil, uint32(len(js)))...)
		p := filepath.Join(t.TempDir(), "x.pandora")
		os.WriteFile(p, append(append(b, js...), enc.EncodeAll(payload, nil)...), 0o644)
		mu.Lock()
		j, _ := startJob("download", "x")
		mu.Unlock()
		buildJob(j, "sd", p, "file", "")
		if (j.Error == "") != ok {
			t.Error(name, j.Error)
		}
	}
	filepath.WalkDir(os.Getenv("TMPDIR"), func(p string, e fs.DirEntry, _ error) error {
		if strings.HasSuffix(p, ".bat") {
			t.Error("outside:", p)
		}
		return nil
	})
}

// ---- the version is the same everywhere in the program

func TestVersion(t *testing.T) {
	t.Setenv("PATCHER_SELFUPDATE_ANYOS", "1")
	b, err := os.ReadFile("winres/winres.json")
	if err != nil {
		t.Fatal(err)
	}
	num := regexp.MustCompile(`^\d+\.\d+(?:\.\d+)?`).FindString(version)
	for _, re := range []string{`"(?:File|Product)Version": "([^"]+)"`, `"(?:file_|product_)?version": "([^"]+)"`} {
		l := regexp.MustCompile(re).FindAllStringSubmatch(string(b), -1)
		for _, m := range l {
			if m[1] != version && m[1] != num+".0" {
				t.Errorf("winres.json says %s, main.go %s", m[1], version)
			}
		}
		if len(l) == 0 {
			t.Error("nothing found for", re)
		}
	}
	// The .syso the exe is linked with is made from winres.json by hand (go-winres).
	s, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	var u []byte
	for _, c := range version {
		u = append(u, byte(c), 0)
	}
	if !bytes.Contains(s, append(u, 0, 0)) {
		t.Error("rsrc_windows_amd64.syso is not made for", version)
	}
	// its own release, and none that is older, is never offered
	defer func() { rels = nil }()
	own := &Release{Tag: "v" + version, Assets: []Asset{{Name: patcherAsset}}}
	base := &Release{Tag: "v" + num + "-beta", Prerelease: true, Assets: own.Assets}
	for _, rels = range [][]*Release{{own}, {base}, {own, base}} {
		if r, _ := patcherUpdateFor(version); r != nil {
			t.Error(version, "is offered", r.Tag)
		}
	}
}

// Another file instead of the wanted one: nothing of it may stay, or the next try would go on with it.
func TestOtherFileLeavesNothing(t *testing.T) {
	defer func(p time.Duration) { fetchPause = p }(fetchPause)
	fetchPause = time.Millisecond
	data, page, loads := bytes.Repeat([]byte("good"), 50000), true, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if page {
			w.Write([]byte("<html>Sign in to this network"))
			return
		}
		loads++
		http.ServeContent(w, r, "x", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	dst := filepath.Join(t.TempDir(), "x")
	get := func() error { return fetchFile(srv.URL, dst, sha256hex(data), int64(len(data)), func(a, b int64) {}) }
	if err := get(); err == nil {
		t.Fatal("took the page")
	}
	if fi, err := os.Stat(dst + ".part"); err == nil && fi.Size() > 0 {
		t.Error("a piece of the page stayed:", fi.Size())
	}
	page = false
	if err := get(); err != nil || loads != 1 {
		t.Error(err, loads)
	}
}
