// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build android || handy

package main

// The card behind a USB reader on an Android phone: the app (Java, BlockServer)
// talks to the reader and serves its blocks on 127.0.0.1, this is the other end.
// The protocol is in PROTOKOLL.md. Small writes are gathered into large blocks,
// so an error may only come with the next call, Sync or Close; after a failed
// write every further call fails.

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

const (
	blockTimeout = 120 * time.Second
	blockAhead   = 128 << 10 // small reads fetch this much
)

// BlockError is what the reader or the card said, Text in German.
type BlockError struct {
	Code int
	Text string
}

func (e *BlockError) Error() string { return e.Text }

const (
	BlockIO             = 1
	BlockRemoved        = 2
	BlockWriteProtected = 3
	BlockBadRequest     = 4
	BlockClosed         = 5
	BlockMedium         = 6
	BlockChanged        = 7
	BlockRefused        = 8
	BlockNoCard         = 9
	BlockNoPermission   = 10
)

// BlockClient has the patcher's Device interface.
type BlockClient struct {
	mu       sync.Mutex
	c        net.Conn
	bs       int64
	size     int64
	max      int // bytes in one request, a multiple of bs
	flags    uint32
	name     string
	direct   bool
	directOK bool
	broken   error // the connection or a write failed: nothing more is done

	pend    []byte // not yet written, starts at pendOff
	pendOff int64
	cache   []byte // read ahead, starts at cacheOff
	cacheAt int64
	edge    []byte
}

// DialBlock connects to the app's BlockServer.
func DialBlock(addr, tokenHex string) (*BlockClient, error) {
	tok, err := hex.DecodeString(tokenHex)
	if err != nil || len(tok) != 32 {
		return nil, errors.New("ungültiges Token für das Lesegerät")
	}
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	b := &BlockClient{c: c}
	if err := b.hello(tok); err != nil {
		c.Close()
		return nil, err
	}
	return b, nil
}

func (b *BlockClient) hello(tok []byte) error {
	b.c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := b.c.Write(append([]byte("PDB1"), tok...)); err != nil {
		return err
	}
	var ok [1]byte
	if _, err := io.ReadFull(b.c, ok[:]); err != nil || ok[0] != 0 {
		return errors.New("die App hat die Verbindung zum Lesegerät abgelehnt")
	}
	h := make([]byte, 22)
	if err := b.call(1, 0, 0, nil, h); err != nil {
		return err
	}
	b.bs = int64(binary.BigEndian.Uint32(h))
	n := binary.BigEndian.Uint64(h[4:])
	m := binary.BigEndian.Uint32(h[12:])
	b.flags = binary.BigEndian.Uint32(h[16:])
	if b.bs < 512 || b.bs > 65536 || b.bs&(b.bs-1) != 0 || n == 0 || n > uint64(1<<62/b.bs) || m == 0 || int64(m)*b.bs > 64<<20 {
		return errors.New("unverständliche Antwort vom Lesegerät")
	}
	b.size = int64(n) * b.bs
	b.max = int(int64(m) * b.bs)
	name := make([]byte, binary.BigEndian.Uint16(h[20:]))
	if _, err := io.ReadFull(b.c, name); err != nil {
		return err
	}
	b.name = string(name)
	return nil
}

func (b *BlockClient) Size() int64    { return b.size }
func (b *BlockClient) BlockSize() int { return int(b.bs) }
func (b *BlockClient) Name() string   { return b.name }
func (b *BlockClient) Writable() bool { return b.flags&1 != 0 }

// SetDirect makes reads ask the reader to bypass its cache (for verifying).
func (b *BlockClient) SetDirect(on bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.direct = on && b.flags&2 != 0
	b.directOK = b.direct
	b.cache = nil
}

// DirectOK: has every read since SetDirect(true) bypassed the reader's cache?
func (b *BlockClient) DirectOK() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.directOK
}

// call sends one request and reads the answer into in.
func (b *BlockClient) call(op byte, lba int64, blocks int, out, in []byte) error {
	if b.broken != nil {
		return b.broken
	}
	fail := func(err error) error {
		b.broken = errors.New("Verbindung zum Lesegerät abgebrochen: " + err.Error())
		b.c.Close()
		return b.broken
	}
	b.c.SetDeadline(time.Now().Add(blockTimeout))
	var h [13]byte
	h[0] = op
	binary.BigEndian.PutUint64(h[1:], uint64(lba))
	binary.BigEndian.PutUint32(h[9:], uint32(blocks))
	v := net.Buffers{h[:]}
	if len(out) > 0 {
		v = append(v, out)
	}
	if _, err := v.WriteTo(b.c); err != nil {
		return fail(err)
	}
	var st [4]byte
	if _, err := io.ReadFull(b.c, st[:1]); err != nil {
		return fail(err)
	}
	switch st[0] {
	case 0:
	case 1:
		if _, err := io.ReadFull(b.c, st[1:]); err != nil {
			return fail(err)
		}
		t := make([]byte, binary.BigEndian.Uint16(st[2:]))
		if _, err := io.ReadFull(b.c, t); err != nil {
			return fail(err)
		}
		return &BlockError{int(st[1]), string(t)}
	default:
		return fail(errors.New("unverständliche Antwort"))
	}
	if op == 6 {
		if _, err := io.ReadFull(b.c, st[:1]); err != nil {
			return fail(err)
		}
		b.directOK = b.directOK && st[0] == 1
	}
	if _, err := io.ReadFull(b.c, in); err != nil {
		return fail(err)
	}
	return nil
}

// readBlocks: off and len(p) are whole blocks.
func (b *BlockClient) readBlocks(p []byte, off int64) (int, error) {
	op := byte(2)
	if b.direct {
		op = 6
	}
	done := 0
	for done < len(p) {
		n := min(len(p)-done, b.max)
		if err := b.call(op, (off+int64(done))/b.bs, n/int(b.bs), nil, p[done:done+n]); err != nil {
			return done, err
		}
		done += n
	}
	return done, nil
}

func (b *BlockClient) writeBlocks(p []byte, off int64) error {
	for len(p) > 0 {
		n := min(len(p), b.max)
		if err := b.call(3, off/b.bs, n/int(b.bs), p[:n], nil); err != nil {
			b.broken = err
			return err
		}
		p, off = p[n:], off+int64(n)
	}
	return nil
}

// writeAny writes at any offset: blocks only partly covered are read first.
func (b *BlockClient) writeAny(p []byte, off int64) error {
	for len(p) > 0 {
		in := int(off % b.bs)
		if in == 0 && int64(len(p)) >= b.bs {
			n := len(p) &^ (int(b.bs) - 1)
			if err := b.writeBlocks(p[:n], off); err != nil {
				return err
			}
			p, off = p[n:], off+int64(n)
			continue
		}
		if b.edge == nil {
			b.edge = make([]byte, b.bs)
		}
		if _, err := b.readBlocks(b.edge, off-int64(in)); err != nil {
			b.broken = err
			return err
		}
		n := copy(b.edge[in:], p)
		if err := b.writeBlocks(b.edge, off-int64(in)); err != nil {
			return err
		}
		p, off = p[n:], off+int64(n)
	}
	return nil
}

func (b *BlockClient) flush() error {
	if b.broken != nil {
		return b.broken
	}
	if len(b.pend) == 0 {
		return nil
	}
	err := b.writeAny(b.pend, b.pendOff)
	b.pend = b.pend[:0]
	return err
}

func (b *BlockClient) WriteAt(p []byte, off int64) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.broken != nil {
		return 0, b.broken
	}
	if off < 0 || off > b.size || int64(len(p)) > b.size-off {
		return 0, &BlockError{BlockBadRequest, "Zugriff außerhalb der Karte."}
	}
	if !b.Writable() {
		return 0, &BlockError{BlockWriteProtected, "Die Karte ist nur zum Lesen geöffnet."}
	}
	b.cache = nil
	if len(b.pend) > 0 && off != b.pendOff+int64(len(b.pend)) {
		if err := b.flush(); err != nil {
			return 0, err
		}
	}
	done := 0
	for done < len(p) {
		at := off + int64(done)
		if len(b.pend) == 0 && at%b.bs == 0 && len(p)-done >= b.max { // large already: straight through
			if err := b.writeBlocks(p[done:done+b.max], at); err != nil {
				return done, err
			}
			done += b.max
			continue
		}
		if len(b.pend) == 0 {
			b.pendOff = at
			if b.pend == nil {
				b.pend = make([]byte, 0, b.max)
			}
		}
		// up to a multiple of max, so that what follows is aligned
		room := b.max - int(b.pendOff%int64(b.max)) - len(b.pend)
		n := min(room, len(p)-done)
		b.pend = append(b.pend, p[done:done+n]...)
		done += n
		if n == room {
			if err := b.flush(); err != nil {
				return done - n, err
			}
		}
	}
	return done, nil
}

func (b *BlockClient) ReadAt(p []byte, off int64) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if off < 0 {
		return 0, &BlockError{BlockBadRequest, "Zugriff außerhalb der Karte."}
	}
	if err := b.flush(); err != nil {
		return 0, err
	}
	var eof error
	if off >= b.size {
		return 0, io.EOF
	}
	if int64(len(p)) > b.size-off {
		p, eof = p[:b.size-off], io.EOF
	}
	done := 0
	for done < len(p) {
		at := off + int64(done)
		if k := at - b.cacheAt; k >= 0 && k < int64(len(b.cache)) {
			done += copy(p[done:], b.cache[k:])
			continue
		}
		if at%b.bs == 0 && len(p)-done >= blockAhead {
			n := (len(p) - done) &^ (int(b.bs) - 1)
			m, err := b.readBlocks(p[done:done+n], at)
			done += m
			if err != nil {
				return done, err
			}
			continue
		}
		from := at - at%b.bs
		c := make([]byte, min(int64(max(blockAhead, int(b.bs))), b.size-from))
		if b.direct { // no more than asked for
			c = c[:min(int64(len(c)), (at-from+int64(len(p)-done)+b.bs-1)&^(b.bs-1))]
		}
		b.cache = nil
		if _, err := b.readBlocks(c, from); err != nil {
			return done, err
		}
		b.cache, b.cacheAt = c, from
	}
	if b.direct {
		b.cache = nil
	}
	return done, eof
}

// Sync writes what is gathered and has the reader empty its cache.
func (b *BlockClient) Sync() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.flush(); err != nil {
		return err
	}
	b.cache = nil
	if err := b.call(4, 0, 0, nil, nil); err != nil {
		b.broken = err
		return err
	}
	return nil
}

// Close writes the rest; its error matters.
func (b *BlockClient) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.c == nil {
		return nil
	}
	err := b.flush()
	if err == nil {
		err = b.call(5, 0, 0, nil, nil)
	}
	b.c.Close()
	b.c = nil
	if b.broken == nil {
		b.broken = &BlockError{BlockClosed, "Die Karte ist schon geschlossen."}
	}
	return err
}
