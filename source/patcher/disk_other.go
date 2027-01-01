// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

// For trying the patcher on Linux: PATCHER_FAKE_DISK names a file that stands
// in for an SD card (sparse, e.g. truncate -s 4G card.bin), PATCHER_FAKE_VOL a
// folder that stands in for its recordings partition. PATCHER_FAKE_DISKS: a file
// with drives as Windows lists them (disk.go) instead; the letters are then folders
// in PATCHER_FAKE_VOL.

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func allDisks() ([]Disk, error) {
	if p := os.Getenv("PATCHER_FAKE_DISKS"); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		return disksFrom(b)
	}
	p := os.Getenv("PATCHER_FAKE_DISK")
	if p == "" {
		return nil, nil
	}
	st, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	name := os.Getenv("PATCHER_FAKE_NAME")
	if name == "" {
		name = "Test-SD-Karte (Datei)"
	}
	d := Disk{Number: 7, Name: name, Size: st.Size(), Bus: "SD", Serial: "TEST", Card: true}
	if os.Getenv("PATCHER_FAKE_VOL") != "" {
		d.Letters = []string{"T"}
	}
	return []Disk{d}, nil
}

func volumeRoot(letter string) string {
	if os.Getenv("PATCHER_FAKE_DISKS") != "" {
		return filepath.Join(os.Getenv("PATCHER_FAKE_VOL"), letter)
	}
	return os.Getenv("PATCHER_FAKE_VOL")
}

func prepareDisk(n int) error { return nil }

func formatDisk(n int) error { return nil } // the test card: only cleared

func formatDvr(n int, p dvrPart) error { return nil } // the test card: the table only
func refreshDisk(dev Device)           {}

func isFull(err error) bool {
	return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) || errors.Is(err, syscall.EFBIG)
}

type fileDisk struct {
	*os.File
	size int64
}

func (f fileDisk) Size() int64 { return f.size }

func openDisk(n int) (Device, error) {
	p := os.Getenv("PATCHER_FAKE_DISK")
	if p == "" {
		return nil, errors.New("keine Test-Karte")
	}
	f, err := os.OpenFile(p, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	st, _ := f.Stat()
	return fileDisk{f, st.Size()}, nil
}

func runElevated(args string) error {
	exe, _ := os.Executable()
	return exec.Command("sh", "-c", exe+" "+args).Start()
}

func documentsDir() string                                      { h, _ := os.UserHomeDir(); return h }
func downloadsDir() string                                      { h, _ := os.UserHomeDir(); return filepath.Join(h, "Downloads") }
func cacheDir() string                                          { return filepath.Join(os.TempDir(), "PandoraOS-Patcher") }
func startHiddenPowershell(script string, args ...string) error { return nil } // Windows only
func hideWindow(c *exec.Cmd)                                    {}
func openBrowser(url string)                                    {}
func openFolder(p string)                                       {}
