// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The devices that need no beta switch, by the program's names for them (assetRe in beta.go). One line per
// device. This list is the only place: the page imports it, the program (beta.go) and tools/release_pruefen.py read it.
// BETAFPV P1 HD VRX and P1 VRX Nano: without the two slashes they need no switch, with them they stay a beta.
export const RELEASED = [
  'sd', // Caddx Ascent VRX Pro
  'air', // Caddx Ascent Lite and Lite+
  'p1-gnd', // BETAFPV P1 HD VRX and P1 VRX Nano
];

// Devices nothing is installed on, by the same names: no package offered or built; the way back to the maker's firmware stays.
// 'p1-aio': BETAFPV P1 AIO, until the package that falls back by itself has been tested on a real unit (1.12.8).
export const CHECK_ONLY = ['p1-aio'];
