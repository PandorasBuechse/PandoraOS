package main

import (
	"crypto/ed25519"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
	"time"
)

type hsMade struct {
	seed                  byte // whose VRX
	pilot, fw, air, start string
	seq                   uint32
	best                  int
	header, summary       string // instead of the right ones
	events                []byte
	nEvents               int
}

// file: a flight file as motion/flight_file.cpp makes it.
func (m hsMade) file() []byte {
	key := ed25519.NewKeyFromSeed([]byte(strings.Repeat(string(rune('a'+m.seed)), 32)))
	if m.best == 0 {
		m.best = 300
	}
	if m.fw == "" {
		m.fw, m.air = "1.12.4", "pandora-1.12"
	}
	if m.start == "" {
		m.start = `"2026-12-24T15:04:05Z"`
	}
	if m.header == "" {
		m.header = fmt.Sprintf(`{"v":1,"scoring":2,"fw":"%s","air":"%s","pilot":"%s","start":%s,"key":"%x","prev":"","seq":%d,"src":{"fc":3,"cam":0}}`,
			m.fw, m.air, hsEscape(m.pilot), m.start, key.Public(), m.seq)
	}
	if m.summary == "" {
		m.summary = fmt.Sprintf(`{"best":%d,"best_at":1667,"total":%d,"combo_max":1,"kinds":1,"tricks":[[1667,0,%d,1,0]],"crash":0,"armed_ms":9651}`, m.best, m.best, m.best)
	}
	if m.events == nil {
		m.events = append([]byte{'A', 0, 0, 0, 0}, []byte("S\x10\x00\x00\x00aabbccdd"+"S\x10\x00\x00\x00aabbccdd"+"D\x10\x00\x00\x00")...)
		m.nEvents = 4
	}
	b := []byte("PFLIGHT1")
	part := func(n int, x []byte) { b = append(binary.LittleEndian.AppendUint32(b, uint32(n)), x...) }
	part(len(m.header), []byte(m.header))
	part(m.nEvents, m.events)
	part(len(m.summary), []byte(m.summary))
	return append(b, ed25519.Sign(key, b)...)
}

// hsIdle: until no search and no sending is under way. The last question of look starts one
// more search; left running, it would read the next test's drives and write into its state.
func hsIdle(t *testing.T) {
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		hs.Lock()
		on := hs.scanning || hs.sending
		hs.Unlock()
		if !on {
			return
		}
	}
	t.Fatal("no end")
}
