// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

// The VRX's stream: fragmented MP4, ftyp+moov once, then one moof+mdat per picture
// (web/webstream.cpp, mux_item). It is cut at the pictures and handed on byte for
// byte: nothing is decoded, nothing encoded again.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

var errStrom = errors.New("not an fMP4 stream")

const (
	maxKopf = 64 << 10 // ftyp, moov, moof
	maxBild = 4 << 20  // mdat: a picture at 5 Mbit/s has about 20 KB, a keyframe a few hundred
)

// readBox: one whole MP4 box, header included.
func readBox(r io.Reader) (typ string, box []byte, err error) {
	var h [8]byte
	if _, err = io.ReadFull(r, h[:]); err != nil {
		return "", nil, err
	}
	n, typ := int(binary.BigEndian.Uint32(h[:4])), string(h[4:])
	limit := maxKopf
	if typ == "mdat" {
		limit = maxBild
	}
	if n < 8 || n > limit {
		return "", nil, errStrom
	}
	box = make([]byte, n)
	copy(box, h[:])
	_, err = io.ReadFull(r, box[8:])
	return typ, box, err
}

// readFMP4 reads until the stream ends and reports the head and each picture.
func readFMP4(r io.Reader, e Empfaenger) error {
	var head, moof []byte
	started := false
	for {
		typ, box, err := readBox(r)
		if err != nil {
			return err
		}
		switch typ {
		case "ftyp":
			head = box
		case "moov":
			head = append(head, box...)
			e.Kopf(head, codecOf(box))
			started = true
		case "moof":
			moof = box
		case "mdat":
			if !started || moof == nil {
				return errStrom
			}
			e.Bild(append(moof, box...), isKey(moof, box))
			moof = nil
		case "free":
			// The VRX holds the picture back, the WiFi is too weak for any; one every 2 s.
			if p, ok := e.(Pausierer); ok && bytes.HasPrefix(box[8:], []byte("PD-PAUSE")) {
				p.Pause()
			}
		}
	}
}

// codecOf: "avc1.4d402a" from the avcC box, what the browser wants to know beforehand.
func codecOf(moov []byte) string {
	i := bytes.Index(moov, []byte("avcC"))
	if i < 0 || i+8 > len(moov) {
		return "avc1.4d402a"
	}
	return fmt.Sprintf("avc1.%02x%02x%02x", moov[i+5], moov[i+6], moov[i+7])
}

// isKey: the trun's first-sample-flags say so (not "non-sync"); without them, an IDR slice.
func isKey(moof, mdat []byte) bool {
	if i := bytes.Index(moof, []byte("trun")); i >= 0 && i+20 <= len(moof) {
		flags := binary.BigEndian.Uint32(moof[i+4:]) & 0xffffff
		if flags&4 != 0 {
			p := i + 12
			if flags&1 != 0 {
				p += 4
			}
			return p+4 <= len(moof) && binary.BigEndian.Uint32(moof[p:])&0x10000 == 0
		}
	}
	for b := mdat[8:]; len(b) > 4; {
		n := int(binary.BigEndian.Uint32(b))
		if b[4]&31 == 5 {
			return true
		}
		if n <= 0 || n > len(b)-4 {
			break
		}
		b = b[4+n:]
	}
	return false
}
