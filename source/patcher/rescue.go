// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Emergency files for an air unit that no longer starts (HiSilicon BurnTool
// over USB, see docs/RETTUNG-AIRUNIT.md): the unit's bootloader (loaded into
// RAM only, never burnt) and a working app volume, both out of the air image
// the patcher has just built from the Caddx firmware. PandoraOS no longer
// ships them as a download.

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const rescueXML = `<?xml version="1.0" encoding="GB2312" ?>
<Partition_Info>
<Part Sel="0" PartitionName="boot" FlashType="nand" FileSystem="none" Start="0" Length="512K" SelectFile="C:\PandoraRecovery\boot.bin"/>
<Part Sel="1" PartitionName="usrdata0" FlashType="nand" FileSystem="none" Start="48M" Length="32M" SelectFile="C:\PandoraRecovery\usrdata_working.ubi"/>
<Part Sel="1" PartitionName="usrdata1" FlashType="nand" FileSystem="none" Start="80M" Length="32M" SelectFile="C:\PandoraRecovery\usrdata_working.ubi"/>
</Partition_Info>
`

func rescueDir() string {
	if runtime.GOOS == "windows" {
		return `C:\PandoraRecovery`
	}
	return filepath.Join(cacheDir(), "PandoraRecovery")
}

// aswSections: the sections of a Caddx ASW air image, [id] -> bytes.
func aswSections(b []byte) (map[byte][]byte, error) {
	if len(b) < 0x80 || string(b[:4]) != "ASW\x00" {
		return nil, errors.New("kein Air-Image (ASW)")
	}
	type sec struct {
		id  byte
		off int
	}
	var s []sec
	for i := 0; i < 5; i++ {
		e := 0x14 + i*12
		s = append(s, sec{b[e], int(binary.LittleEndian.Uint32(b[e+8:]))})
	}
	out := map[byte][]byte{}
	for i, x := range s {
		end := len(b)
		if i+1 < len(s) {
			end = s[i+1].off
		}
		if x.off < 0x80 || end > len(b) || x.off > end {
			return nil, errors.New("Air-Image: Abschnitte beschädigt")
		}
		out[x.id] = b[x.off:end]
	}
	return out, nil
}

func apiRescue(w http.ResponseWriter, r *http.Request) (any, error) {
	mu.Lock()
	s := airSrc
	mu.Unlock()
	if s == nil {
		return nil, errors.New("zuerst die Air-Firmware laden (Neuestes Release)")
	}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	if v := checkAirImage(s.Name, b); !v.OK {
		return nil, errors.New("Brick-Schutz: aus diesem Image werden keine Rettungsdateien gemacht")
	}
	secs, err := aswSections(b)
	if err != nil {
		return nil, err
	}
	boot, fpv := secs[0], secs[5]
	if len(boot) == 0 || len(fpv) < 4 || string(fpv[:4]) != "UBI#" {
		return nil, errors.New("Air-Image: Bootloader oder fpv-Dateisystem fehlt")
	}
	dir := rescueDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("%s lässt sich nicht anlegen: %w", dir, err)
	}
	m1, m2 := md5.Sum(boot), md5.Sum(fpv)
	files := map[string][]byte{
		"boot.bin":             boot,
		"usrdata_working.ubi":  fpv,
		"pandora_recovery.xml": []byte(rescueXML),
		"LIESMICH.txt": []byte(fmt.Sprintf(`PandoraOS - Air Unit (Ascent Lite+) über USB wiederherstellen
=============================================================

Nur nötig, wenn die Air Unit gar nicht mehr startet. Anleitung:
https://github.com/PandorasBuechse/PandoraOS/blob/main/docs/RETTUNG-AIRUNIT.md

Dieser Ordner muss genau C:\PandoraRecovery heißen (die XML verweist darauf).

  boot.bin               Bootloader der Air Unit (aus der Caddx-Firmware). Wird nur
                         in den Arbeitsspeicher geladen, NICHT gebrannt.
                         MD5 %s
  usrdata_working.ubi    das fpv-Dateisystem von %s
                         MD5 %s
  pandora_recovery.xml   Partitionstabelle für BurnTool

Erstellt vom PandoraOS Patcher %s aus deiner Caddx-Firmware. Nicht weitergeben.
Nutzung auf eigene Gefahr. Niemals "Erase all" wählen.
`, hex.EncodeToString(m1[:]), s.Name, hex.EncodeToString(m2[:]), version)),
		// 1.11: the same in English
		"README.txt": []byte(fmt.Sprintf(`PandoraOS - restore the air unit (Ascent Lite+) over USB
========================================================

Only needed when the air unit does not start at all. Step-by-step guide
(in German, the steps and file names are the same):
https://github.com/PandorasBuechse/PandoraOS/blob/main/docs/RETTUNG-AIRUNIT.md

This folder must be named exactly C:\PandoraRecovery (the XML points to it).

  boot.bin               the air unit's boot loader (from the Caddx firmware). It is
                         only loaded into RAM, NOT burnt.
                         MD5 %s
  usrdata_working.ubi    the fpv file system of %s
                         MD5 %s
  pandora_recovery.xml   partition table for BurnTool

Made by the PandoraOS Patcher %s from your Caddx firmware. Do not pass it on.
Use at your own risk. Never choose "Erase all".
`, hex.EncodeToString(m1[:]), s.Name, hex.EncodeToString(m2[:]), version)),
	}
	for n, d := range files {
		if err := os.WriteFile(filepath.Join(dir, n), d, 0o644); err != nil {
			return nil, err
		}
	}
	return map[string]string{"dir": dir}, nil
}
