// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build windows

package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// powershell runs a PowerShell command without a window and returns stdout.
func powershell(cmd string) ([]byte, error) {
	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
		"[Console]::OutputEncoding=[Text.Encoding]::UTF8; "+cmd)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := c.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return out, fmt.Errorf("%v: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
	}
	return out, err
}

// startHiddenPowershell: a PowerShell script started without a window, not waited for
// (1.12.1-t1: the Explorer watch, shellwatch.go).
func startHiddenPowershell(script string, args ...string) error {
	a := append([]string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", script}, args...)
	c := exec.Command("powershell.exe", a...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}

// What is asked of Windows; the test on a real PC runs the same text.
const listPS = `Get-Disk | Where-Object { ($_.BusType -in 'USB','SD','MMC') -and -not $_.IsBoot -and -not $_.IsSystem -and $_.Size -gt 0 } | ` +
	`ForEach-Object { $n=$_.Number; $p=@(Get-Partition -DiskNumber $n -ErrorAction SilentlyContinue | Where-Object { [string]$_.DriveLetter -match "^[A-Za-z]$" } | ForEach-Object { [pscustomobject]@{L=[string]$_.DriveLetter; O=[int64]$_.Offset; S=[int64]$_.Size} }); ` +
	`$m=[string](Get-CimInstance Win32_DiskDrive -Filter "Index=$n" -ErrorAction SilentlyContinue).MediaType; ` +
	`[pscustomobject]@{Number=$n; Name=$_.FriendlyName; Size=[int64]$_.Size; Bus=[string]$_.BusType; Serial=[string]$_.SerialNumber; Media=$m; Parts=$p} } | ConvertTo-Json -Depth 4`

// allDisks: USB, SD and MMC only, never the system or boot disk (disk.go sorts them).
func allDisks() ([]Disk, error) {
	out, err := powershell(listPS)
	if err != nil {
		return nil, err
	}
	return disksFrom(out)
}

func volumeRoot(letter string) string { return letter + `:\` }

// prepareDisk takes the card's partitions away, so Windows lets go of it.
func prepareDisk(n int) error {
	_, err := powershell(fmt.Sprintf(`$d=Get-Disk -Number %d; if ($d.PartitionStyle -ne 'RAW') { Clear-Disk -Number %d -RemoveData -RemoveOEM -Confirm:$false -ErrorAction Stop }; Update-Disk -Number %d`, n, n, n))
	return err
}

// formatDisk (1.5.1): the whole (cleared) card one exFAT partition "DVR",
// with a drive letter - by diskpart, which also handles a card Windows still
// thinks initialised after its first sectors were cleared.
func formatDisk(n int) error {
	f, err := os.CreateTemp("", "pandora-format-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	fmt.Fprintf(f, "rescan\r\nselect disk %d\r\nclean\r\nconvert mbr\r\ncreate partition primary\r\nformat fs=exfat quick label=DVR\r\nassign\r\nexit\r\n", n)
	f.Close()
	c := exec.Command("diskpart.exe", "/s", f.Name())
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// 1.12-t3: the new recordings partition (dvrpart.go) - Windows reads the
// table again, formats it exFAT "dvr" (unless it already holds recordings),
// and it gets a drive letter. Found by its offset, not its number.
func formatDvr(n int, p dvrPart) error {
	fresh := "$false"
	if p.Fresh {
		fresh = "$true"
	}
	out, err := powershell(fmt.Sprintf(`$n=%d; $off=%d; $fresh=%s
Update-Disk -Number $n -ErrorAction SilentlyContinue
$p=$null
for ($i=0; $i -lt 30 -and -not $p; $i++) {
  $p = Get-Partition -DiskNumber $n -ErrorAction SilentlyContinue | Where-Object { $_.Offset -eq $off }
  if (-not $p) { Start-Sleep -Milliseconds 500; Update-Disk -Number $n -ErrorAction SilentlyContinue }
}
if (-not $p) { throw 'die neue Partition taucht in Windows nicht auf' }
if ($fresh) { $p | Format-Volume -FileSystem exFAT -NewFileSystemLabel dvr -Confirm:$false -Force -ErrorAction Stop | Out-Null }
Set-Partition -DiskNumber $n -PartitionNumber $p.PartitionNumber -NoDefaultDriveLetter $false -ErrorAction SilentlyContinue
$p = Get-Partition -DiskNumber $n -PartitionNumber $p.PartitionNumber
# 1.12.4: some built-in card readers (Windows 10) ended up without a letter, and then no card showed up in them - look again, up to five times
for ($i=0; $i -lt 5 -and (-not $p.DriveLetter -or [int][char]$p.DriveLetter -eq 0); $i++) {
  if ($i) { Start-Sleep -Seconds 1; Update-Disk -Number $n -ErrorAction SilentlyContinue }
  Add-PartitionAccessPath -DiskNumber $n -PartitionNumber $p.PartitionNumber -AssignDriveLetter -ErrorAction SilentlyContinue -ErrorVariable why
  $q = Get-Partition -DiskNumber $n -ErrorAction SilentlyContinue | Where-Object { $_.Offset -eq $off }
  if ($q) { $p = $q }
}
if (-not $p.DriveLetter -or [int][char]$p.DriveLetter -eq 0) { 'no drive letter: ' + [string]$why }`, n, p.Offset, fresh))
	if s := strings.TrimSpace(string(out)); s != "" {
		log.Printf("dvr partition: %s", s)
	}
	return err
}

const ioctlDiskUpdateProperties = 0x70140

// refreshDisk: Windows reads the card's partition table again.
func refreshDisk(dev Device) {
	if d, ok := dev.(*winDisk); ok {
		var ret uint32
		windows.DeviceIoControl(d.h, ioctlDiskUpdateProperties, nil, 0, nil, 0, &ret, nil)
	}
}

type winDisk struct {
	h    windows.Handle
	size int64
}

const ioctlDiskGetLengthInfo = 0x7405c
const fsctlLockVolume = 0x90018
const fsctlDismountVolume = 0x90020

func openDisk(n int) (Device, error) {
	path, _ := windows.UTF16PtrFromString(fmt.Sprintf(`\\.\PhysicalDrive%d`, n))
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_WRITE_THROUGH, 0)
	if err != nil {
		return nil, fmt.Errorf("Karte lässt sich nicht öffnen (%v). Läuft der Patcher mit Admin-Rechten?", err)
	}
	var length int64
	var ret uint32
	if err := windows.DeviceIoControl(h, ioctlDiskGetLengthInfo, nil, 0, (*byte)(unsafe.Pointer(&length)), 8, &ret, nil); err != nil {
		windows.CloseHandle(h)
		return nil, fmt.Errorf("Kartengröße unbekannt: %v", err)
	}
	return &winDisk{h: h, size: length}, nil
}

func (d *winDisk) Size() int64  { return d.size }
func (d *winDisk) Close() error { return windows.CloseHandle(d.h) }

func (d *winDisk) seek(off int64) error {
	_, err := windows.Seek(d.h, off, 0)
	return err
}

func (d *winDisk) WriteAt(p []byte, off int64) (int, error) {
	if err := d.seek(off); err != nil {
		return 0, err
	}
	var done int
	for done < len(p) {
		var w uint32
		if err := windows.WriteFile(d.h, p[done:], &w, nil); err != nil {
			return done, err
		}
		if w == 0 {
			return done, fmt.Errorf("0 Bytes geschrieben")
		}
		done += int(w)
	}
	return done, nil
}

func (d *winDisk) ReadAt(p []byte, off int64) (int, error) {
	if err := d.seek(off); err != nil {
		return 0, err
	}
	var done int
	for done < len(p) {
		var r uint32
		if err := windows.ReadFile(d.h, p[done:], &r, nil); err != nil {
			return done, err
		}
		if r == 0 {
			break
		}
		done += int(r)
	}
	return done, nil
}

// runElevated starts this program again with admin rights (the UAC prompt).
func runElevated(args string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	params, _ := windows.UTF16PtrFromString(args)
	if err := windows.ShellExecute(0, verb, file, params, nil, windows.SW_SHOWMINNOACTIVE); err != nil {
		return fmt.Errorf("ohne Admin-Rechte kann die SD-Karte nicht beschrieben werden (%v)", err)
	}
	return nil
}

func documentsDir() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil {
		return p
	}
	h, _ := os.UserHomeDir()
	return h
}

func downloadsDir() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0); err == nil {
		return p
	}
	h, _ := os.UserHomeDir()
	return h + `\Downloads`
}

func cacheDir() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0); err == nil {
		return p + `\PandoraOS-Patcher`
	}
	return os.TempDir() + `\PandoraOS-Patcher`
}

// openBrowser: Edge or Chrome as an app window (Web Serial needs one of them),
// else the default browser.
func openBrowser(url string) {
	pf := []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")}
	for _, rel := range []string{`\Microsoft\Edge\Application\msedge.exe`, `\Google\Chrome\Application\chrome.exe`} {
		for _, base := range pf {
			if base == "" {
				continue
			}
			if _, err := os.Stat(base + rel); err == nil {
				if exec.Command(base+rel, "--app="+url, "--window-size=1280,900").Start() == nil {
					return
				}
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func openFolder(p string) { exec.Command("explorer.exe", p).Start() }

// hideWindow: no console window for a program started here.
func isFull(err error) bool {
	var e syscall.Errno
	return errors.As(err, &e) && (e == 112 || e == 39) // ERROR_DISK_FULL, ERROR_HANDLE_DISK_FULL
}

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
