//go:build !windows

package main

// For trying the patcher on Linux: PATCHER_FAKE_DISK names a file that stands
// in for an SD card (sparse, e.g. truncate -s 4G card.bin), PATCHER_FAKE_VOL a
// folder that stands in for its recordings partition.

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

func listDisks() ([]Disk, error) {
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
	d := Disk{Number: 7, Name: name, Size: st.Size(), Bus: "SD", Serial: "TEST"}
	if os.Getenv("PATCHER_FAKE_VOL") != "" {
		d.Letters = []string{"T"}
	}
	return []Disk{d}, nil
}

func volumeRoot(letter string) string { return os.Getenv("PATCHER_FAKE_VOL") }

func prepareDisk(n int) error { return nil }

func formatDisk(n int) error { return nil } // the test card: only cleared

func formatDvr(n int, p dvrPart) error { return nil } // the test card: the table only
func refreshDisk(dev Device)           {}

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
func cacheDir() string                                          { return filepath.Join(os.TempDir(), "PandoraOS-Patcher") }
func startHiddenPowershell(script string, args ...string) error { return nil } // Windows only
func openBrowser(url string)                                    {}
func openFolder(p string)                                       {}
