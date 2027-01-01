// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// A made-up Uncrashed map in the layout of a real export: the race's start
// faces +Y (right); a gate 10 m ahead, a neon 25 m ahead and 10 m to the left.
func writeFakeMap(t *testing.T, dir, base string) {
	q := func(deg float64) map[string]float64 {
		a := deg * math.Pi / 360
		return map[string]float64{"X": 0, "Y": 0, "Z": math.Sin(a), "W": math.Cos(a)}
	}
	tr := func(x, y, z, yaw float64) map[string]any {
		return map[string]any{"Rotation": q(yaw), "Translation": map[string]float64{"X": x, "Y": y, "Z": z},
			"Scale3D": map[string]float64{"X": 1, "Y": 1, "Z": 1}}
	}
	m := map[string]any{
		"S_AssetsTransform": []any{},
		"Race": map[string]any{
			"StartTransform": tr(1000, 500, 100, 90),
			"Laps":           2,
			"RaceName":       "Hangar Sprint",
			"CheckPoints": []any{
				map[string]any{"Type": "DefaultGate", "Transform": tr(1000, 1500, 100, 90)},
				map[string]any{"Type": "SideNeon", "Transform": tr(0, 3000, 150, 180)},
			},
			"Spoints": []any{tr(0, 0, 0, 0)},
		},
	}
	b, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(dir, base+".json"), b, 0o644)
	os.WriteFile(filepath.Join(dir, base+".info"), []byte(`{"BaseMapRow": "BaseBoard","Name": "Nohra Hangar","CreatorSteamID": "76561198000000000","Track": true}`), 0o644)
	os.WriteFile(filepath.Join(dir, base+".png"), []byte("\x89PNG fake"), 0o644)
}

func TestUncrashedRead(t *testing.T) {
	dir := t.TempDir()
	writeFakeMap(t, dir, "NohraHangar")
	tr, race, n, err := readUncrashed(filepath.Join(dir, "NohraHangar.json"))
	if err != nil {
		t.Fatal(err)
	}
	if race != "Hangar Sprint" || n != 2 || tr.Laps != 2 {
		t.Fatal("race", race, n, tr.Laps)
	}
	g0, g1 := tr.Gates[0], tr.Gates[1]
	if g0.X != 10 || g0.Y != 0 || g0.Yaw != 0 || g0.Kind != "gate" {
		t.Fatalf("gate 0 %+v", g0)
	}
	if g1.X != 25 || g1.Y != -10 || g1.Yaw != 270 || g1.Kind != "flag" {
		t.Fatalf("gate 1 %+v", g1)
	}
}

func TestUncrashedScanCopy(t *testing.T) {
	root, vol := t.TempDir(), t.TempDir()
	ws := filepath.Join(root, "workshop", "content", uncrashedAppID, "3141592")
	os.MkdirAll(ws, 0o755)
	writeFakeMap(t, ws, "NohraHangar")
	t.Setenv("PATCHER_UNCRASHED_DIR", root)
	maps := scanUncrashed()
	if len(maps) != 1 || maps[0].Workshop != "3141592" || !maps[0].Thumb || maps[0].Race != "Hangar Sprint" {
		t.Fatalf("%+v", maps)
	}
	if s := trackSlug("Nohra Hangar - Größe"); s != "nohra-hangar-groesse" {
		t.Fatal(s)
	}
	_ = vol
}
