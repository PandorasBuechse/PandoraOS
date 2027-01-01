// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// SteadyDigital, Draco VRX: fpvOS's installer refused the unit's flash before anything was written.
// known: its original already said that it is the chosen unit, then only the table is another one.
// It says why in one line of at most 59 characters. Only "wrong unit" means the other of the two;
// "Unrecognized ... partition layout/selection" is every other difference. The unit's own words stay in the text.
const OTHER = 'Der Speicher des angesteckten Geräts passt nicht zur Auswahl. Wahrscheinlich ist es das andere von beiden (SteadyDigital oder Draco VRX). Es wurde nichts verändert. Strom und USB abziehen, wieder anstecken und oben das richtige Gerät auswählen.';
const LAYOUT = {
  draco: 'Der Speicherplan des angesteckten Geräts ist anders als bei dem bekannten Draco VRX. Es wurde nichts verändert. Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware. Bitte diese Meldung im Discord schicken.',
  steadydigital: 'Der Speicherplan des angesteckten Geräts ist anders als bei dem bekannten SteadyDigital. Es wurde nichts verändert. Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware. Bitte diese Meldung im Discord schicken.',
};
export function layoutRefusal(board, message, known = false) {
  const text = /wrong unit/.test(message) && !known ? OTHER : /wrong unit|partition layout/.test(message) ? LAYOUT[board] : null;
  return text && `${text} Meldung des Geräts: ${message}`;
}
