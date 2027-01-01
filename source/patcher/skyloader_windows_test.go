// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// What can be looked at on a PC without the unit: the port's settings against those of fpvOS's
// Companion, how the port is found, and that nothing is sent when there is none.
func TestSkyWindowsPort(t *testing.T) {
	build := windows.NewLazySystemDLL("kernel32.dll").NewProc("BuildCommDCBW")
	def, _ := windows.UTF16PtrFromString("baud=115200 parity=N data=8 stop=1")
	var ours, theirs windows.DCB
	theirs.DCBlength = uint32(unsafe.Sizeof(theirs))
	if r, _, err := build.Call(uintptr(unsafe.Pointer(def)), uintptr(unsafe.Pointer(&theirs))); r == 0 {
		t.Fatal(err)
	}
	t.Logf("Companion's line on an empty DCB: %+v", theirs)
	comLine(&ours)
	if ours.BaudRate != theirs.BaudRate || ours.ByteSize != theirs.ByteSize || ours.Parity != theirs.Parity || ours.StopBits != theirs.StopBits {
		t.Errorf("ours %+v, the Companion's %+v", ours, theirs)
	}
	full, _ := windows.UTF16PtrFromString("115200,n,8,1")
	var plain windows.DCB
	if r, _, err := build.Call(uintptr(unsafe.Pointer(full)), uintptr(unsafe.Pointer(&plain))); r == 0 {
		t.Fatal(err)
	}
	t.Logf("Windows' usual line: %+v, ours: %+v", plain, ours)
	if on := uint32(3<<4 | 3<<12); ours.Flags&on != plain.Flags&on || ours.Flags&^(on|1) != 0 {
		t.Errorf("flags %x, Windows' usual ones %x", ours.Flags, plain.Flags)
	}
	devs, err := usbDevices()
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, d := range devs {
		if p := comPort(devs, strings.SplitN(d.ID, `\`, 3)[0]+`\`+strings.SplitN(strings.SplitN(d.ID, `\`, 3)[1], "&MI_", 2)[0]); p != "" {
			found++
			t.Log("a serial port on this PC:", p)
		}
		if strings.HasPrefix(d.ID, usbSDStock) {
			t.Skip("such a unit is plugged in: nothing is sent to it here")
		}
	}
	t.Log(len(devs), "USB devices,", found, "with a serial port")
	if err := (aioReal{}).restart(skyReboot); !errors.Is(err, errSkyDeaf) {
		t.Error("no unit:", err)
	}
	if err := comWrite("COM250", skyReboot); !errors.Is(err, errSkyPort) {
		t.Error("no such port:", err)
	}
	if id, s := aioLoaderDev(); id != "" || s != "" {
		t.Skip("a unit in loader mode is plugged in")
	}
}

// The driver installer is a fixed piece of fpvOS's helper; PATCHER_HELPER: that file, if it is there. Not started.
func TestSkyWindowsDriver(t *testing.T) {
	exe := os.Getenv("PATCHER_HELPER")
	if exe == "" {
		exe = filepath.Join(cacheDir(), "fpvOS-Flasher-Companion-0.1.3.exe")
	}
	if _, err := os.Stat(exe); err != nil {
		t.Skip("no helper here")
	}
	b, err := aioDriverFrom(exe)
	if err != nil || len(b) < 2 || string(b[:2]) != "MZ" {
		t.Fatal(len(b), err)
	}
	if err := winusb.Load(); err != nil {
		t.Error("winusb.dll:", err)
	}
	for _, p := range []*windows.LazyProc{wuInitialize, wuFree, wuInterface, wuPipe, wuAssociated, wuRead, wuWrite, wuOverlapped, wuAbort, procShellExecuteEx} {
		if err := p.Find(); err != nil {
			t.Error(err)
		}
	}
}
