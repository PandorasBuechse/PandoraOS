// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

// 1.12.1-t1: the Explorer window for the new recordings' area, found by the folder
// it shows instead of its title, and written down. 1.12-t8 closed new Explorer
// windows by their title ("dvr (G:)"): on the user's PC the window stayed all the
// same - a tab in a window already open (Windows 11 opens folders as tabs), a title
// in another form, or a window it may not close. Now a PowerShell (Shell.Application,
// one entry per window and per tab) watches from the start of the card's job to 30 s
// after: a window or tab that was not there at the start and shows a folder on the
// card (its drive letters, or a drive labelled "dvr") is closed. Everything it sees
// and does goes into explorer-watch.log (the patcher's folder in AppData\Local),
// and the title watch (explorer_windows.go) writes there too.

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var watchLogMu sync.Mutex

func watchLogPath() string { return filepath.Join(cacheDir(), "explorer-watch.log") }

// watchLog: a line in explorer-watch.log (started afresh when it grew past 256 KB).
func watchLog(format string, a ...any) {
	watchLogMu.Lock()
	defer watchLogMu.Unlock()
	p := watchLogPath()
	if st, err := os.Stat(p); err == nil && st.Size() > 256<<10 {
		os.Remove(p)
	}
	os.MkdirAll(cacheDir(), 0o755)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s patcher: %s\r\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, a...))
}

// The watcher. ASCII only (PowerShell 5 reads a script without a BOM as ANSI).
const shellWatchPS = `param([int]$Disk, [string]$Stop, [string]$Log)
$ErrorActionPreference = 'SilentlyContinue'
function L([string]$m) { Add-Content -LiteralPath $Log -Value ((Get-Date).ToString('HH:mm:ss.fff') + ' shell: ' + $m) }
L ('start, card = disk ' + $Disk)
$sh = New-Object -ComObject Shell.Application
if (-not $sh) { L 'no Shell.Application - nothing watched'; exit }
function Items {
  $r = @()
  foreach ($w in @($sh.Windows())) {
    $p = ''
    try { $p = [string]$w.Document.Folder.Self.Path } catch {}
    $h = 0
    try { $h = [int64]$w.HWND } catch {}
    $r += [pscustomobject]@{ W = $w; H = $h; P = $p }
  }
  return $r
}
$seen = @{}
$pending = @{}
foreach ($i in (Items)) { $seen[[string]$i.H + '|' + $i.P] = 1; L ('open at the start: ' + $i.P + ' (window ' + $i.H + ')') }
$letters = @()
$lastLetters = [datetime]::MinValue
$stopAt = $null
$end = (Get-Date).AddMinutes(36)
while ((Get-Date) -lt $end) {
  Start-Sleep -Milliseconds 200
  if (-not $stopAt -and (Test-Path -LiteralPath $Stop)) { $stopAt = (Get-Date).AddSeconds(30); L 'the card is done - 30 s more' }
  if ($stopAt -and (Get-Date) -gt $stopAt) { break }
  if (((Get-Date) - $lastLetters).TotalSeconds -ge 1) {
    $lastLetters = Get-Date
    $now = @(Get-Partition -DiskNumber $Disk | Where-Object { $_.DriveLetter -and [int][char]$_.DriveLetter -ne 0 } | ForEach-Object { ([string]$_.DriveLetter).ToUpper() })
    if (($now -join ',') -ne ($letters -join ',')) { L ('the card has the letters ' + ($now -join ', ')) }
    $letters = $now
  }
  foreach ($i in (Items)) {
    $k = [string]$i.H + '|' + $i.P
    if ($seen.ContainsKey($k)) { continue }
    $onCard = $false
    $drive = $i.P -match '^([A-Za-z]):'
    if ($drive) {
      $d = $Matches[1].ToUpper()
      if ($letters -contains $d) { $onCard = $true }
      else {
        $v = Get-Volume -DriveLetter $d
        if ($v -and $v.FileSystemLabel -eq 'dvr') { $onCard = $true }
      }
    }
    if ($onCard) {
      $seen[$k] = 1
      try { $i.W.Quit(); L ('closed: ' + $i.P + ' (window ' + $i.H + ')') } catch { L ('could not close ' + $i.P + ': ' + $_) }
    } elseif ($drive) {
      # a drive the card's letters may not show yet: looked at again for 5 s
      if (-not $pending.ContainsKey($k)) { $pending[$k] = Get-Date }
      if (((Get-Date) - $pending[$k]).TotalSeconds -gt 5) { $seen[$k] = 1; L ('new, not on the card, left alone: ' + $i.P + ' (window ' + $i.H + ')') }
    } else {
      $seen[$k] = 1
      L ('new, not a drive, left alone: ' + $i.P + ' (window ' + $i.H + ')')
    }
  }
}
L 'end'
`

// shellWatchStart: the watcher for the card with this disk number; the returned
// function says the card is done (the watcher stops 30 s later).
func shellWatchStart(disk int) func() {
	dir := cacheDir()
	os.MkdirAll(dir, 0o755)
	stop := filepath.Join(dir, "explorer-watch.stop")
	os.Remove(stop)
	script := filepath.Join(dir, "explorer-watch.ps1")
	if err := os.WriteFile(script, []byte(shellWatchPS), 0o644); err != nil {
		watchLog("the Explorer watch could not be written: %v", err)
		return func() {}
	}
	if err := startHiddenPowershell(script, "-Disk", fmt.Sprint(disk), "-Stop", stop, "-Log", watchLogPath()); err != nil {
		watchLog("the Explorer watch did not start: %v", err)
		return func() {}
	}
	var once sync.Once
	return func() { once.Do(func() { os.WriteFile(stop, []byte("done"), 0o644) }) }
}
