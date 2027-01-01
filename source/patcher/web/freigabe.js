// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The devices that need no beta switch, by the program's names for them (assetRe in beta.go). One line per
// device. This list is the only place: the page imports it, the program (beta.go) and tools/release_pruefen.py read it.
// BETAFPV P1 HD VRX and P1 VRX Nano: without the two slashes they need no switch, with them they stay a beta.
export const RELEASED = [
  'sd', // Caddx Ascent VRX Pro
  'air', // Caddx Ascent Lite and Lite+
  'p1-gnd', // BETAFPV P1 HD VRX and P1 VRX Nano
  'vr04', // BETAFPV VR04 HD, not the Pro: 1.12.6 has run on one real pair
  'cx10', // Caddx Ascent Goggles (CX10): has run on two real pairs, the way back to Caddx on one
];
// Devices this version only checks: no package for them is offered, built or installed, the way back to the
// maker's firmware stays open. Read by the page, the program and tools/release_pruefen.py, like the list above.
// [] opens the installation again.
// 'p1-aio': BETAFPV P1 AIO - 1.12.5 Beta 2 activates PandoraOS for good before anyone
// has seen the way back work on a real unit (1.12.8); nothing is checked there either, only the way back is left.
export const CHECK_ONLY = ['p1-aio'];
