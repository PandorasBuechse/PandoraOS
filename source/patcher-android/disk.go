// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// Which drives are offered for writing. Windows says of a USB drive whether it is
// a hard disk (Win32_DiskDrive.MediaType): those are never offered, only named.
// A card in a reader is "Removable Media", and so is a USB stick - what is not
// clearly an SD card is offered, but never chosen for the user, and with a tick
// before it is written when there is doubt.

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

type rawDisk struct {
	Number int
	Name   string
	Size   int64
	Bus    string
	Serial string
	Media  string
	Parts  json.RawMessage
}

const diskMost = 1 << 40 // nothing of 1 TB (as Windows counts) or more, as ever

var (
	hardName   = regexp.MustCompile(`(?i)\b(ssd|hdd|nvme|hard ?dis[ck]|festplatte|portable|passport|elements|expansion|backup\+?)\b`)
	readerName = regexp.MustCompile(`(?i)\b(sd|sdhc|sdxc|sd/mmc|micro ?sd|t-?flash|tf|mmc|card ?reader|multi-?card|multi-?reader|cardreader)\b|card reader|microsd`)
)

// disksFrom reads what PowerShell (or a test) lists.
func disksFrom(out []byte) ([]Disk, error) {
	var raw []rawDisk
	if err := asList(out, &raw); err != nil {
		return nil, err
	}
	ds := []Disk{}
	for _, r := range raw {
		d := Disk{Number: r.Number, Name: strings.TrimSpace(r.Name), Size: r.Size, Bus: r.Bus, Serial: strings.TrimSpace(r.Serial)}
		var parts []struct {
			L    string
			O, S int64
		}
		if err := asList(r.Parts, &parts); err != nil {
			return nil, err
		}
		for _, p := range parts {
			if p.L == "" {
				continue
			}
			d.Letters = append(d.Letters, p.L)
			// PandoraOS's own system partitions, which Windows can never read
			for _, v := range vrxProLayout[1:] {
				if p.O == int64(v.first)*sector && p.S == int64(v.last-v.first+1)*sector {
					d.sys = append(d.sys, p.L)
				}
			}
		}
		slot := strings.EqualFold(r.Bus, "SD") || strings.EqualFold(r.Bus, "MMC")
		media := strings.ToLower(r.Media)
		hard := strings.Contains(media, "hard disk")
		switch {
		case r.Size >= diskMost || hard && !slot:
			d.Hard = true
		case slot:
			d.Doubt = hard // a memory chip soldered into the PC looks like this
		default:
			d.Doubt = !strings.Contains(media, "removable") || r.Size > 270e9 || hardName.MatchString(d.Name)
		}
		d.Card = !d.Hard && !d.Doubt && (slot || readerName.MatchString(d.Name))
		ds = append(ds, d)
	}
	return ds, nil
}

// asList: ConvertTo-Json gives an object for one item and an array for more.
func asList(out []byte, v any) error {
	s := strings.TrimSpace(string(out))
	if s == "" || s == "null" {
		s = "[]"
	}
	if !strings.HasPrefix(s, "[") {
		s = "[" + s + "]"
	}
	return json.Unmarshal([]byte(s), v)
}

// listDisks: those that may be written.
func listDisks() ([]Disk, error) {
	l, err := allDisks()
	var ds []Disk
	for _, d := range l {
		if !d.Hard {
			ds = append(ds, d)
		}
	}
	return ds, err
}

func findDisk(n int, serial string, size int64) (*Disk, error) {
	ds, err := listDisks()
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		if d.Number == n && d.Serial == serial && d.Size == size {
			return &d, nil
		}
	}
	return nil, errors.New("die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen")
}

// otherDisk: has another drive taken this one's number? Only a clear yes counts:
// right after its partitions went, Windows may not list the card for a moment.
func otherDisk(n int, serial string) bool {
	l, _ := allDisks()
	for _, d := range l {
		if d.Number == n {
			return d.Serial != serial // the size is asked of the open drive itself
		}
	}
	return false
}
