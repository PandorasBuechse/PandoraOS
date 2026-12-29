package blockclient

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type srv struct {
	addr, tok, img string
	in             io.Closer
	out            *bufio.Reader
	cmd            *exec.Cmd
}

func start(t testing.TB, bs int, size int64, mode string) *srv {
	t.Helper()
	s := &srv{img: filepath.Join(t.TempDir(), "karte")}
	s.cmd = exec.Command("java", "-cp", "../aus/klassen:../aus/test", "de.pandoraos.usb.ServerMain", s.img, fmt.Sprint(size), fmt.Sprint(bs), mode, fmt.Sprint(loseAt))
	s.cmd.Stderr = os.Stderr
	w, _ := s.cmd.StdinPipe()
	r, _ := s.cmd.StdoutPipe()
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	s.in, s.out = w, bufio.NewReader(r)
	l, err := s.out.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	fmt.Sscan(l, &s.addr, &s.tok)
	t.Cleanup(func() { w.Close(); s.cmd.Wait() })
	return s
}

func (s *srv) stop() string {
	s.in.Close()
	l, _ := s.out.ReadString('\n')
	return strings.TrimSpace(l)
}

func dial(t testing.TB, s *srv) *BlockClient {
	t.Helper()
	c, err := DialBlock(s.addr, s.tok)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

var loseAt = 0 // which write command "verschluckt" loses

const size8 = 8000000000 &^ 4095

// follow does random calls on the client and a plain file and compares.
func follow(t *testing.T, bs int, mode string, seed int64, steps int) (difference error, end string) {
	s := start(t, bs, size8, mode)
	c := dial(t, s)
	ref, err := os.Create(filepath.Join(t.TempDir(), "ref"))
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	ref.Truncate(size8)
	x := rand.New(rand.NewSource(seed))
	const area = 24 << 20
	next := int64(0)
	for i := 0; i < steps; i++ {
		n := x.Intn(3000)
		switch x.Intn(8) {
		case 0:
			n = x.Intn(9 << 20)
		case 1:
			n = (1 + x.Intn(64)) * bs
		case 2:
			n = 4 << 20
		}
		off := x.Int63n(area)
		switch x.Intn(4) {
		case 0, 1:
			off = next // one after the other, as an image is written
		case 2:
			off = off / int64(bs) * int64(bs)
		}
		if x.Intn(10) == 0 {
			off = size8 - int64(n) - x.Int63n(3)*int64(x.Intn(600))
			if off+int64(n) > size8 {
				off = size8 - int64(n)
			}
		}
		if off > area && off < size8-area {
			off = 0
		}
		off = min(off, size8-int64(n))
		next = off + int64(n)
		p := make([]byte, n)
		switch k := x.Intn(20); {
		case k < 11:
			x.Read(p)
			if m, err := c.WriteAt(p, off); err != nil || m != n {
				return fmt.Errorf("Schritt %d WriteAt %d %d: %d %w", i, off, n, m, err), s.stop()
			}
			ref.WriteAt(p, off)
		case k < 19:
			q := make([]byte, n)
			if m, err := c.ReadAt(p, off); err != nil || m != n {
				return fmt.Errorf("Schritt %d ReadAt %d %d: %d %w", i, off, n, m, err), s.stop()
			}
			ref.ReadAt(q, off)
			if !bytes.Equal(p, q) {
				return fmt.Errorf("Schritt %d: Daten verschieden bei %d+%d", i, off, n), s.stop()
			}
		default:
			c.SetDirect(x.Intn(2) == 0)
			if err := c.Sync(); err != nil {
				return err, s.stop()
			}
		}
	}
	if err := c.Close(); err != nil {
		return err, s.stop()
	}
	end = s.stop()
	img, err := os.Open(s.img)
	if err != nil {
		t.Fatal(err)
	}
	defer img.Close()
	for _, at := range []int64{0, size8 - 40<<20} {
		a, b := make([]byte, 40<<20), make([]byte, 40<<20)
		img.ReadAt(a, at)
		ref.ReadAt(b, at)
		if !bytes.Equal(a, b) {
			return fmt.Errorf("Karte am Ende verschieden ab %d", at), end
		}
	}
	return nil, end
}

func TestFolge(t *testing.T) {
	for _, bs := range []int{512, 4096} {
		for _, mode := range []string{"gut", "fehler"} {
			for seed := int64(1); seed <= 3; seed++ {
				t.Run(fmt.Sprint(bs, mode, seed), func(t *testing.T) {
					err, end := follow(t, bs, mode, seed, 400)
					t.Log(end)
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(end, "verstoesse=0") || mode == "fehler" && strings.Contains(end, "fehler=0") {
						t.Fatal(end)
					}
				})
			}
		}
	}
}

// Gegenprobe: an image written once through, one of its 256 write commands
// swallowed by the card (or one bit turned while reading) must always show.
func TestGegenprobe(t *testing.T) {
	img := make([]byte, 32<<20)
	rand.New(rand.NewSource(4)).Read(img)
	for _, loseAt = range []int{-1, 0, 1, 100, 200, 255} {
		mode := "verschluckt"
		if loseAt < 0 {
			mode = "gut"
		}
		s := start(t, 512, size8, mode)
		c := dial(t, s)
		if _, err := c.WriteAt(img, 0); err != nil {
			t.Fatal(err)
		}
		if err := c.Sync(); err != nil {
			t.Fatal(err)
		}
		c.SetDirect(true)
		got := make([]byte, len(img))
		if _, err := c.ReadAt(got, 0); err != nil {
			t.Fatal(err)
		}
		if same := bytes.Equal(img, got); same != (mode == "gut") {
			t.Fatal(mode, loseAt, "gleich:", same)
		}
		c.Close()
	}
	if err, _ := follow(t, 512, "gekippt", 1, 400); err == nil {
		t.Fatal("gekipptes Bit nicht bemerkt")
	}
}

func TestAnmeldung(t *testing.T) {
	s := start(t, 512, size8, "gut")
	if _, err := DialBlock(s.addr, strings.Repeat("00", 32)); err == nil {
		t.Fatal("falsches Token angenommen")
	}
	mute, err := net.Dial("tcp", s.addr) // says nothing: dropped after 3 s
	if err != nil {
		t.Fatal(err)
	}
	defer mute.Close()
	t0 := time.Now()
	c := dial(t, s)
	t.Log("nach stummem Klienten:", time.Since(t0))
	if _, err := DialBlock(s.addr, s.tok); err == nil {
		t.Fatal("zweiter Klient angenommen")
	}
	if c.Size() != size8 || c.BlockSize() != 512 || c.Name() != "PANDORA SD/MMC Pruefer" || !c.Writable() {
		t.Fatal(c.Size(), c.BlockSize(), c.Name())
	}
	c.SetDirect(true)
	if _, err := c.ReadAt(make([]byte, 5000), 100); err != nil || !c.DirectOK() {
		t.Fatal(err, c.DirectOK())
	}
	if _, err := c.WriteAt(make([]byte, 2), size8-1); err == nil {
		t.Fatal("hinter dem Ende")
	}
	if n, err := c.ReadAt(make([]byte, 10), size8-4); n != 4 || err != io.EOF {
		t.Fatal(n, err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReadAt(make([]byte, 1), 0); err == nil {
		t.Fatal("nach Close")
	}
}

func TestNurLesen(t *testing.T) {
	s := start(t, 512, size8, "lesen")
	c := dial(t, s)
	_, err := c.WriteAt(make([]byte, 512), 0)
	var be *BlockError
	if !errors.As(err, &be) || be.Code != BlockWriteProtected {
		t.Fatal(err)
	}
	// past the client's own check too
	if err := c.call(3, 0, 1, make([]byte, 512), nil); !errors.As(err, &be) || be.Code != BlockWriteProtected {
		t.Fatal(err)
	}
	for _, r := range [][2]int64{{0, 0}, {-1, 1}, {size8 / 512, 1}, {0, 8193}} {
		if err := c.call(2, r[0], int(r[1]), nil, nil); !errors.As(err, &be) || be.Code != BlockBadRequest {
			t.Fatal(r, err)
		}
	}
	if end := s.stop(); !strings.Contains(end, "schreibbefehle=0") {
		t.Fatal(end)
	}
}

func TestGezogen(t *testing.T) {
	s := start(t, 512, size8, "ziehen")
	c := dial(t, s)
	p := make([]byte, 4<<20)
	rand.New(rand.NewSource(1)).Read(p)
	_, err := c.WriteAt(p, 0)
	var be *BlockError
	if !errors.As(err, &be) || be.Code != BlockRemoved {
		t.Fatal(err)
	}
	t.Log(err)
	if _, err := c.WriteAt(p, 0); err == nil {
		t.Fatal("danach weiter geschrieben")
	}
	if err := c.Close(); err == nil {
		t.Fatal("Close ohne Fehler")
	}
}

// small writes: the last ones fail only at Sync
func TestSpaeterFehler(t *testing.T) {
	s := start(t, 512, size8, "ziehen")
	c := dial(t, s)
	p := make([]byte, 700)
	for off := int64(0); off < 2<<20; off += 700 {
		if _, err := c.WriteAt(p, off); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Sync(); err == nil {
		t.Fatal("Sync ohne Fehler")
	}
}

func BenchmarkSchreiben(b *testing.B) {
	s := start(b, 512, size8, "gut")
	c := dial(b, s)
	p := make([]byte, 4<<20)
	rand.New(rand.NewSource(1)).Read(p)
	b.SetBytes(int64(len(p)))
	for i := 0; i < b.N; i++ {
		if _, err := c.WriteAt(p, int64(i%100)*int64(len(p))); err != nil {
			b.Fatal(err)
		}
	}
}
