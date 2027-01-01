// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Patcher 1.12-t3: the VRX Pro's recordings partition, made right after the
// image is written, so the card can be used on the PC at once (race tracks,
// settings) instead of only after its first start in the VRX.
//
// The image carries p1-p3 (~1.1 GB); the VRX's own S35dvrpart gives the rest
// of the card to a fourth partition on its first boot. This does the same, in
// the same place, so the VRX finds it there and keeps it:
//   - the backup GPT moves to the true end of the card (sfdisk --relocate
//     gpt-bak-std), the last usable sector with it;
//   - p4 takes the largest free region, from its 1 MiB aligned start to the
//     last usable sector (sfdisk -F), with the Microsoft basic data type;
//   - it is formatted exFAT, label "dvr" (mkfs.exfat -L dvr) - but only when
//     neither of its boot sectors already says exFAT: a card written again
//     keeps the recordings it had (S35dvrpart's prepare() has the same rule).
// Only on a card that has exactly the VRX Pro image's p1-p3 and no p4. If
// any of it fails, the card is still good: the VRX does it at its first start.

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"unicode/utf16"
)

const sector = 512

// The VRX Pro image's partitions (start, end, name), as written.
var vrxProLayout = []struct {
	first, last uint64
	name        string
}{{32768, 163839, "bootfat"}, {163840, 1431551, "rootfs"}, {2000896, 2131967, "boot"}}

// EBD0A0A2-B9E5-4433-87C0-68B6B72699C7, as GPT stores it (mixed endian).
var basicDataType = []byte{0xA2, 0xA0, 0xD0, 0xEB, 0xE5, 0xB9, 0x33, 0x44, 0x87, 0xC0, 0x68, 0xB6, 0xB7, 0x26, 0x99, 0xC7}

const (
	gptAttrNoDriveLetter = uint64(1) << 63 // Windows: no drive letter of its own (no "format this disk?" while it is new)
	dvrMinSectors        = 2097152         // 1 GiB, as S35dvrpart's MIN_SECTORS
)

type dvrPart struct {
	Offset, Size int64 // bytes
	Fresh        bool  // no exFAT in it yet: to be formatted
}

var errNotVrxPro = errors.New("keine VRX-Pro-Karte von PandoraOS")
var errHasDvr = errors.New("der Aufnahme-Bereich ist schon da")

// addDvrPartition writes p4 into the card's GPT (both copies) and returns
// where it is. Windows still has to see it and format it (formatDvr).
func addDvrPartition(dev Device) (dvrPart, error) {
	n := uint64(dev.Size() / sector)
	head := make([]byte, 34*sector)
	if _, err := dev.ReadAt(head, 0); err != nil {
		return dvrPart{}, err
	}
	if head[510] != 0x55 || head[511] != 0xAA {
		return dvrPart{}, errNotVrxPro
	}
	h := head[sector : 2*sector]
	if !bytes.Equal(h[:8], []byte("EFI PART")) {
		return dvrPart{}, errNotVrxPro
	}
	hs := binary.LittleEndian.Uint32(h[12:])
	if hs < 92 || hs > sector || binary.LittleEndian.Uint64(h[24:]) != 1 {
		return dvrPart{}, errNotVrxPro
	}
	hc := append([]byte(nil), h[:hs]...)
	binary.LittleEndian.PutUint32(hc[16:], 0)
	if crc32.ChecksumIEEE(hc) != binary.LittleEndian.Uint32(h[16:]) {
		return dvrPart{}, errors.New("die Partitionstabelle der Karte ist beschädigt")
	}
	entLBA := binary.LittleEndian.Uint64(h[72:])
	nEnt := binary.LittleEndian.Uint32(h[80:])
	entSz := binary.LittleEndian.Uint32(h[84:])
	if entLBA != 2 || entSz != 128 || nEnt == 0 || nEnt > 128 {
		return dvrPart{}, errNotVrxPro
	}
	ents := head[2*sector : 2*sector+int(nEnt*entSz)]
	if crc32.ChecksumIEEE(ents) != binary.LittleEndian.Uint32(h[88:]) {
		return dvrPart{}, errors.New("die Partitionstabelle der Karte ist beschädigt")
	}
	entry := func(i int) []byte { return ents[i*int(entSz) : (i+1)*int(entSz)] }
	isEmpty := func(e []byte) bool { return bytes.Equal(e[:16], make([]byte, 16)) }
	// exactly the image's p1-p3, nothing after them
	for i, want := range vrxProLayout {
		e := entry(i)
		name := utf16Name(e[56:128])
		if isEmpty(e) || binary.LittleEndian.Uint64(e[32:]) != want.first || binary.LittleEndian.Uint64(e[40:]) != want.last || name != want.name {
			return dvrPart{}, errNotVrxPro
		}
	}
	for i := len(vrxProLayout); i < int(nEnt); i++ {
		if !isEmpty(entry(i)) {
			return dvrPart{}, errHasDvr
		}
	}
	// the backup GPT at the end of the card, and the free space before it
	if n < 4<<21 { // 4 GiB
		return dvrPart{}, errors.New("die Karte ist zu klein für einen Aufnahme-Bereich")
	}
	lastUsable := n - 34
	var end uint64
	for _, p := range vrxProLayout {
		if p.last > end {
			end = p.last
		}
	}
	start := (end + 1 + 2047) / 2048 * 2048
	if start > lastUsable || lastUsable-start+1 < dvrMinSectors {
		return dvrPart{}, errors.New("auf der Karte ist kein Platz für einen Aufnahme-Bereich")
	}
	// Already exFAT there (the card had recordings before it was written
	// again)? Then it is kept, not formatted.
	fresh := true
	for _, s := range []uint64{0, 12} {
		b := make([]byte, sector)
		if _, err := dev.ReadAt(b, int64((start+s)*sector)); err == nil && bytes.Equal(b[3:11], []byte("EXFAT   ")) {
			fresh = false
		}
	}
	// p4
	e := entry(3)
	for i := range e {
		e[i] = 0
	}
	copy(e[0:16], basicDataType)
	if _, err := rand.Read(e[16:32]); err != nil {
		return dvrPart{}, err
	}
	e[16+7] = e[16+7]&0x0F | 0x40 // version 4 (bytes 6-7 are little endian in GPT)
	e[16+8] = e[16+8]&0x3F | 0x80
	binary.LittleEndian.PutUint64(e[32:], start)
	binary.LittleEndian.PutUint64(e[40:], lastUsable)
	binary.LittleEndian.PutUint64(e[48:], gptAttrNoDriveLetter)
	for i, c := range utf16.Encode([]rune("dvr")) {
		binary.LittleEndian.PutUint16(e[56+2*i:], c)
	}
	entCRC := crc32.ChecksumIEEE(ents)
	oldAlt := binary.LittleEndian.Uint64(h[32:])
	// the primary header
	binary.LittleEndian.PutUint64(h[32:], n-1) // the backup header's place
	binary.LittleEndian.PutUint64(h[48:], lastUsable)
	binary.LittleEndian.PutUint32(h[88:], entCRC)
	setHeaderCRC(h, hs)
	// the backup: the entries, then its header, at the end of the card
	bh := append([]byte(nil), h...)
	binary.LittleEndian.PutUint64(bh[24:], n-1)
	binary.LittleEndian.PutUint64(bh[32:], 1)
	binary.LittleEndian.PutUint64(bh[72:], n-33)
	setHeaderCRC(bh, hs)
	// the protective MBR covers the card
	size := n - 1
	if size > 0xFFFFFFFF {
		size = 0xFFFFFFFF
	}
	binary.LittleEndian.PutUint32(head[446+12:], uint32(size))

	backEnts := make([]byte, 32*sector)
	copy(backEnts, ents)
	if _, err := dev.WriteAt(backEnts, int64((n-33)*sector)); err != nil {
		return dvrPart{}, err
	}
	if _, err := dev.WriteAt(bh, int64((n-1)*sector)); err != nil {
		return dvrPart{}, err
	}
	if _, err := dev.WriteAt(head, 0); err != nil { // PMBR, primary header and entries
		return dvrPart{}, err
	}
	// the image's old backup header, now inside p4: away with it, so nothing
	// takes it for a second partition table
	if oldAlt != n-1 && oldAlt >= start && oldAlt <= lastUsable && fresh {
		dev.WriteAt(make([]byte, sector), int64(oldAlt*sector))
	}
	return dvrPart{Offset: int64(start * sector), Size: int64((lastUsable - start + 1) * sector), Fresh: fresh}, nil
}

func setHeaderCRC(h []byte, hs uint32) {
	binary.LittleEndian.PutUint32(h[16:], 0)
	binary.LittleEndian.PutUint32(h[16:], crc32.ChecksumIEEE(h[:hs]))
}

func utf16Name(b []byte) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}
