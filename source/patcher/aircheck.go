// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Brick protection for the Ascent Lite+ air image (Ascent_H_Sky_18_21_10.img).
//
// Twice an air image built without "mkfs.ubifs -F" left a Lite+ with a red
// LED that would not bind: the UBIFS in the image must carry the Space Fixup
// flag. This checks a file before it may be flashed:
//   - the file name and size the Lite+ takes,
//   - the size the vendor header says (0x74) and its payload CRC32 (0x70),
//   - the UBI volume: every eraseblock header readable, and the UBIFS
//     superblock (volume 0, LEB 0) with UBIFS_FLG_SPACE_FIXUP set.
// Any failure blocks the flash; there is no override.

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	airUbiOffset   = 7910305 // where the fpv UBI volume starts in it
	ubiPEB         = 131072
	ubifsFlgFixup  = 0x04
	ubifsNodeMagic = 0x06101831
)

// sizes of the PandoraOS Air images known to work on a Lite+
var airImageSizes = map[int]bool{
	17216417: true, // Air 1.1.x up to 1.1.6 (first build)
	16954273: true, // Air 1.1.6 from the recipe (zlib 1.3, unchanged SDK libraries)
}

var airNameRe = regexp.MustCompile(`^Ascent_H_Sky_\d+_\d+_\d+\.img$`)

type Check struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Text string `json:"text"`
}

type AirVerdict struct {
	OK     bool    `json:"ok"`
	MD5    string  `json:"md5"`
	Size   int     `json:"size"`
	Checks []Check `json:"checks"`
	App    string  `json:"app"` // airApp
}

// checkAirImage: for the Lite and Lite+. The Nexus's image has the same form and would pass,
// but it is another board's.
func checkAirImage(name string, b []byte) AirVerdict {
	v := checkAir(name, b)
	if app := nexusApp(b); app != "" {
		v.Checks = append(v.Checks, Check{"Modell", false, "Dieses Image ist für den Caddx Nexus X5 / X5S. Dafür oben das richtige Gerät auswählen."})
		return finish(v)
	} else if strings.HasPrefix(airApp(b), "PandoraOS Air ") && binary.LittleEndian.Uint32(b[16:]) == 17 {
		// Air from 1.14 on: Caddx's 18.21.17 as it is, and nothing that a power cut could leave dead
		free := b[0x15] == 0 && b[0x21] == 0
		v.Checks = append(v.Checks, Check{"Bootlader", free, map[bool]string{true: "wird nicht angefasst", false: "würde überschrieben"}[free]},
			Check{"Kernel und System", sha256hex(b[0x80:airUbiOffset]) == nexusSystemSHA, "müssen genau die von Caddx sein"})
		return finish(v)
	}
	return v
}

func checkAir(name string, b []byte) AirVerdict {
	v := AirVerdict{Size: len(b)}
	sum := md5.Sum(b)
	v.MD5 = hex.EncodeToString(sum[:])
	add := func(n string, ok bool, f string, a ...any) {
		v.Checks = append(v.Checks, Check{n, ok, fmt.Sprintf(f, a...)})
	}

	base := filepath.Base(name)
	add("Dateiname", airNameRe.MatchString(base), "%s", base)
	if len(b) < 0x80 {
		add("Größe", false, "%d Bytes: Datei zu kurz", len(b))
		add("Kopf", false, "Datei zu kurz")
		return finish(v)
	}
	// 1.3: the size by the header's own section table, not a list of
	// sizes seen before - a PandoraOS image grows with its app volume. The
	// fpv section (the UBI at airUbiOffset) must fill whole flash blocks
	// (PEBs) and fit the flash space the header allots it; the sizes of
	// earlier images are still said, as a hint.
	{
		alloc, found := 0, false
		for i := 0; i < 5; i++ {
			e := b[0x14+12*i:]
			if int(binary.LittleEndian.Uint32(e[8:])) == airUbiOffset {
				alloc, found = int(binary.LittleEndian.Uint32(e[4:])), true
			}
		}
		ubi := len(b) - airUbiOffset
		ok := found && ubi > 0 && ubi%ubiPEB == 0 && ubi <= alloc
		note := ""
		if airImageSizes[len(b)] {
			note = ", wie ein bekanntes Image"
		}
		if !found {
			add("Größe", false, "%d Bytes: die fpv-Sektion fehlt in der Kopftabelle", len(b))
		} else {
			add("Größe", ok, "%d Bytes: UBI %d Blöcke à 128 KiB, Platz im Flash für %d%s", len(b), ubi/ubiPEB, alloc/ubiPEB, note)
		}
	}
	stored := int(binary.LittleEndian.Uint32(b[0x74:]))
	add("Größe im Kopf", stored == len(b), "Kopf sagt %d Bytes", stored)
	want := binary.LittleEndian.Uint32(b[0x70:])
	got := crc32.ChecksumIEEE(b[0x80:])
	add("Prüfsumme (CRC32)", want == got, "im Kopf %08x, berechnet %08x", want, got)

	if len(b) <= airUbiOffset {
		add("UBI-Dateisystem", false, "fehlt")
		return finish(v)
	}
	u := b[airUbiOffset:]
	pebs, bad, sbFound := 0, 0, false
	var flags uint32
	for off := 0; off+ubiPEB <= len(u); off += ubiPEB {
		peb := u[off : off+ubiPEB]
		if string(peb[:4]) != "UBI#" {
			if !allFF(peb[:64]) {
				bad++
			}
			continue
		}
		pebs++
		vo := int(binary.BigEndian.Uint32(peb[16:]))
		do := int(binary.BigEndian.Uint32(peb[20:]))
		if vo <= 0 || vo+64 > ubiPEB || do <= 0 || do+64 > ubiPEB {
			bad++
			continue
		}
		vh := peb[vo : vo+64]
		if string(vh[:4]) != "UBI!" {
			continue // erased eraseblock (EC header only)
		}
		vol := binary.BigEndian.Uint32(vh[8:])
		lnum := binary.BigEndian.Uint32(vh[12:])
		if vol == 0 && lnum == 0 {
			d := peb[do:]
			if binary.LittleEndian.Uint32(d[0:]) == ubifsNodeMagic && d[20] == 6 { // UBIFS_SB_NODE
				sbFound = true
				flags = binary.LittleEndian.Uint32(d[28:])
			}
		}
	}
	add("UBI-Dateisystem", pebs > 0 && bad == 0, "%d Blöcke gelesen, %d unlesbar", pebs, bad)
	add("UBIFS-Superblock", sbFound, "%s", map[bool]string{true: "gefunden", false: "nicht gefunden"}[sbFound])
	add("Space Fixup (Brick-Schutz)", sbFound && flags&ubifsFlgFixup != 0,
		"Flags 0x%x – %s", flags, map[bool]string{true: "gesetzt, Image ist sicher gebaut",
			false: "FEHLT: so gebaut startet die Air Unit nicht (rote LED)"}[sbFound && flags&ubifsFlgFixup != 0])
	return finish(v)
}

func finish(v AirVerdict) AirVerdict {
	v.OK = true
	for _, c := range v.Checks {
		if !c.OK {
			v.OK = false
		}
	}
	return v
}

func allFF(b []byte) bool {
	for _, x := range b {
		if x != 0xff {
			return false
		}
	}
	return true
}

// airApp: what the unit will say it runs once this image is on it: PandoraOS's
// own version ("PandoraOS Air 1.13"), airStock for Caddx's image, "" if the image
// does not tell. The firmware's name is the same for all of them.
const airStock = "caddx"

const airStockSHA = "78d9e73ce8ffe3b42991b12cdecca0b7b1140c3f8cbbba484deeedae51301907"

func airApp(b []byte) string {
	if len(b) <= airUbiOffset {
		return ""
	}
	raw := append([]byte(nil), b...) // Caddx's, with or without the marks to write boot loader and environment
	raw[0x15], raw[0x21] = 1, 1
	if h := sha256hex(raw); h == airStockSHA || h == nexusStockSHA {
		return airStock
	}
	t, err := readUBIFS(b[airUbiOffset:])
	if err != nil {
		return ""
	}
	// only fpvOS's own updater says the version; with Caddx's in the image the unit answers like Caddx's firmware
	if !bytes.Contains(t["fpv/ar_fpvhs_upgrade"], []byte("fpv/air/VERSION")) {
		return ""
	}
	v, _, _ := strings.Cut(string(t["fpv/air/VERSION"]), "\n")
	if v = strings.TrimSpace(v); len(v) > 31 { // the updater's field
		v = strings.TrimSpace(v[:31])
	}
	return v
}
