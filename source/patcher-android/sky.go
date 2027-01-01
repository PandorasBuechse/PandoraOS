// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"regexp"
	"strings"
)

// The Skyzone SteadyDigital and the HGLRC Draco VRX. NEVER TRIED ON A REAL ONE, only on the
// virtual test bench. Both are the same on USB with their maker's firmware (1d6b:0210): there the
// page asks which one it is, and fpvOS's installer (skyloader.go) refuses the other one's flash.
// With fpvOS or PandoraOS the USB name says it.
var skyBoards = map[string]bool{"steadydigital": true, "draco": true}

var errSkyOther = errors.New("Das angesteckte Gerät ist ein anderes als das ausgewählte.")

// skyDetect: p1Detect for these two. n devices, the last one's USB id and the name after it.
func skyDetect(n int, id, name, board string) p1State {
	stop := func(err error) p1State { return p1State{State: "stop", Text: err.Error()} }
	switch {
	case n == 0:
		return p1State{State: "none"}
	case n > 1:
		return stop(errors.New("Es stecken mehrere Geräte am PC. Nur dieses eine angesteckt lassen und nochmal versuchen."))
	case id == usbSDStock:
		return p1State{State: "stock"} // never sure
	case id == usbLoader: // could be any unit of this family
		return stop(errors.New("Das Gerät ist schon im Lademodus, da ist nicht zu erkennen, welches es ist. Gerät stromlos machen, wieder anstecken, ganz starten lassen und nochmal versuchen."))
	case id == usbFpvos && name == "FPVOS-"+strings.ToUpper(board):
		return p1State{State: "fpvos", Sure: true}
	case id == usbBridgeRom || id == usbBridge:
		return p1State{State: "fpvos"} // it says itself which it is, once connected
	}
	return stop(errSkyOther)
}

func init() {
	assetRe["steadydigital"] = regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-SteadyDigital\.pandora-p1$`)
	assetRe["draco"] = regexp.MustCompile(`^PandoraOS-(\d[\w.-]*)-Draco\.pandora-p1$`)
}
