// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Writing the VRX Pro image to an SD card and checking it, like balenaEtcher:
// the .img.xz is decompressed as it goes, written in 4 MiB blocks, and read
// back and compared (SHA-256) when asked. The card's last MiB is cleared first,
// so no old backup partition table is left at its end.

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ulikunitz/xz"
)

const blk = 4 << 20

// Device is a whole disk opened for raw access.
type Device interface {
	io.ReaderAt
	io.WriterAt
	Size() int64
	Close() error
}

type Progress func(phase string, done, total int64)

type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// xzWhole: an .xz that ends too early says so in its own words. io.ErrUnexpectedEOF is
// also what io.ReadFull says about an image's last, shorter block.
type xzWhole struct{ r io.Reader }

var errCut = errors.New("Die Image-Datei ist unvollständig. Bitte neu herunterladen.")

func (x xzWhole) Read(p []byte) (int, error) {
	n, err := x.r.Read(p)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		err = errCut
	}
	return n, err
}

// openImage gives the image's bytes and the size of the file read (for progress).
func openImage(path string) (io.Reader, *countReader, int64, func(), error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, 0, nil, err
	}
	st, _ := f.Stat()
	cr := &countReader{r: bufio.NewReaderSize(f, 1<<20)}
	var r io.Reader = cr
	if strings.HasSuffix(strings.ToLower(path), ".xz") {
		x, err := xz.NewReader(cr)
		if err != nil {
			f.Close()
			return nil, nil, 0, nil, fmt.Errorf("keine gültige .xz-Datei: %w", err)
		}
		r = xzWhole{x}
	}
	return r, cr, st.Size(), func() { f.Close() }, nil
}

// writeImage writes the image to dev and returns its length and SHA-256.
func writeImage(path string, dev Device, prog Progress) (int64, [32]byte, error) {
	return writeImageBy(path, nil, dev, prog)
}

// writeImageBy: each block goes through change (if any) before it is written.
func writeImageBy(path string, change func(b []byte, off int64), dev Device, prog Progress) (int64, [32]byte, error) {
	var sum [32]byte
	r, cr, fileSize, done, err := openImage(path)
	if err != nil {
		return 0, sum, err
	}
	defer done()
	size := dev.Size()
	if size < 2<<30 {
		return 0, sum, fmt.Errorf("die Karte ist zu klein (%d MB, mindestens 2 GB)", size>>20)
	}
	// the old backup GPT at the card's end
	tail := make([]byte, 1<<20)
	if _, err := dev.WriteAt(tail, (size-int64(len(tail)))&^511); err != nil {
		return 0, sum, fmt.Errorf("Karte nicht beschreibbar: %w", err)
	}
	h := sha256.New()
	buf := make([]byte, blk)
	var off int64
	for {
		n, rerr := io.ReadFull(r, buf)
		if n > 0 {
			if off+int64(n) > size {
				return off, sum, errors.New("das Image ist größer als die Karte")
			}
			chunk := buf[:n]
			if change != nil {
				change(chunk, off)
			}
			h.Write(chunk)
			if pad := n % 512; pad != 0 { // the device takes whole sectors
				chunk = append(chunk, make([]byte, 512-pad)...)
			}
			if _, err := dev.WriteAt(chunk, off); err != nil {
				return off, sum, fmt.Errorf("Schreibfehler bei %d MB: %w", off>>20, err)
			}
			off += int64(n)
			prog("write", cr.n, fileSize)
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if errors.Is(rerr, errCut) {
			return off, sum, rerr
		}
		if rerr != nil {
			return off, sum, fmt.Errorf("Image beschädigt: %w", rerr)
		}
	}
	if cr.n != fileSize || strings.HasSuffix(strings.ToLower(path), ".img") && off != fileSize {
		return off, sum, errShort // the file became shorter while it was read
	}
	copy(sum[:], h.Sum(nil))
	return off, sum, nil
}

var errShort = errors.New("Die Image-Datei auf dem PC hat sich beim Schreiben verändert. Die Karte ist nicht fertig, bitte nochmal schreiben.")

// verifyImage reads n bytes back from dev and compares their SHA-256.
func verifyImage(dev Device, n int64, want [32]byte, prog Progress) error {
	h := sha256.New()
	buf := make([]byte, blk)
	var off int64
	for off < n {
		need := int64(len(buf))
		if n-off < need {
			need = n - off
		}
		read := (need + 511) &^ 511 // whole sectors
		m, err := dev.ReadAt(buf[:read], off)
		if int64(m) < need {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return fmt.Errorf("Lesefehler bei %d MB: %w", off>>20, err)
		}
		h.Write(buf[:need])
		off += need
		prog("verify", off, n)
	}
	var got [32]byte
	copy(got[:], h.Sum(nil))
	if got != want {
		return errors.New("die Karte enthält nicht, was geschrieben wurde: Karte defekt oder gefälscht? Bitte eine andere Karte nehmen")
	}
	return nil
}

// wipeEnds clears the card's first 32 MiB and its last MiB.
func wipeEnds(dev Device) error {
	size := dev.Size()
	if size < 64<<20 {
		return fmt.Errorf("die Karte ist zu klein (%d MB)", size>>20)
	}
	z := make([]byte, blk)
	for off := int64(0); off < 32<<20; off += blk {
		if _, err := dev.WriteAt(z, off); err != nil {
			return fmt.Errorf("Karte nicht beschreibbar: %w", err)
		}
	}
	if _, err := dev.WriteAt(z[:1<<20], (size-1<<20)&^511); err != nil {
		return fmt.Errorf("Karte nicht beschreibbar: %w", err)
	}
	return nil
}
