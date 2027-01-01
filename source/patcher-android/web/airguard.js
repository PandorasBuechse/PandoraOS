// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// What may not be flashed over: asked of Caddx's air units before anything is sent.
import { CMD, LinkLostError, TimeoutError, deviceModeOf } from './fpvos/transports/ascent.js';

export const OPENIPC = 'Auf dieser Air Unit läuft OpenIPC. Der Patcher schreibt darauf nichts, sonst könnte er die Caddx-Firmware überschreiben, die noch auf dem zweiten Speicher liegt. Bitte zuerst nach der Anleitung von OpenIPC auf die Caddx-Firmware zurückgehen, dann neu verbinden. Es wurde nichts verändert.';

const says = (info) => [info.sdk, info.name, info.firmware, info.serial, info.hardware, info.detail].some((v) => /openipc/i.test(v ?? ''));

// OpenIPC on a Lite+ can answer Caddx's PC tool, with Caddx's USB id and names (its "pctool
// mode"). It says OpenIPC in its firmware name, and its host name is the serial number, but the
// owner can set both. So one question more, which no unit acts on: a command that Caddx's
// updater does not know. That one answers with command 0 ("unkonwn cmd"; 18.21.10, 18.21.17 and
// 18.21.18 measured), OpenIPC's with the command itself and "FAIL: unsupported". No answer at
// all is not OpenIPC. fpvOS's and our updater say their mode and are not asked.
export async function runsOpenIPC(session, info) {
  if (says(info)) return true;
  if (deviceModeOf(info) || !/^(OK)?$/.test(info.detail ?? '')) return false;
  try {
    await session.request(CMD.STOCK_ROOT, new Uint8Array(0), { timeoutMs: 3000, retryMs: 1500 });
    return true; // knows a command that Caddx's updater does not have
  } catch (e) {
    if (e instanceof LinkLostError) throw e;
    if (e instanceof TimeoutError) return false;
    return !/does not know/.test(e.message);
  }
}

// The number of Caddx's firmware a unit is on, PandoraOS or not: [18, 21, 17]. null: it does not say.
export const caddxOf = (info) => /_(\d+)_(\d+)_(\d+)$/.exec(info?.firmware ?? '')?.slice(1).map(Number) ?? null;
export const above = (a, b) => { const i = a.findIndex((n, k) => n !== b[k]); return i >= 0 && a[i] > b[i]; };
// Caddx's firmware our newest image is made with, and the newest one known. For the air unit both
// are the same file (nexus.go: one SHA-256), and it says 18.21.17 with either.
export const BASE = [18, 21, 17], KNOWN = [18, 21, 18];
const same = (have, want) => !!have && !!want && !above(have, KNOWN) && above(have, BASE) && !above(BASE, want);
// Caddx's updater decides by the number in the file name alone, not by the one in the image
// (measured). Should a unit say 18.21.18 after all, our image goes to it by that name. With any
// higher number nobody knows whether our kernel goes with its boot loader, so it stays as it is.
export function nameFor(info, image) {
  const have = deviceModeOf(info) ? null : caddxOf(info);
  if (!same(have, image.parsed?.version)) return;
  image.parsed.reportsAs = `Ascent_H_Sky_${image.parsed.version.join('_')}`; // what it says afterwards (stages/ascent.js)
  image.parsed.remoteName = `Ascent_H_Sky_${have.join('_')}.img`;
}
export const unknownCaddx = (info) => (info && !deviceModeOf(info) && above(caddxOf(info) ?? KNOWN, KNOWN)
  ? `Auf dieser Air Unit läuft die Caddx-Firmware ${caddxOf(info).join('.')}. Die ist neuer als alle, die PandoraOS kennt. Es wurde nichts geschrieben, sie läuft normal weiter. Ob PandoraOS mit ihrem Bootlader startet, hat noch niemand geprüft. Bitte diese Nummer im Discord melden, dann kommt eine passende Version.` : '');

// Caddx's updater takes no image with a lower version than the firmware it runs (status -6,
// after the whole upload, nothing written). Says so before; '' when there is nothing in the way.
export function tooOld(info, profile, image) {
  const have = info && profile && !deviceModeOf(info) ? /_(\d+)_(\d+)_(\d+)$/.exec(info.firmware ?? '')?.slice(1).map(Number) : null;
  if (unknownCaddx(info)) return unknownCaddx(info);
  const want = image?.parsed?.version;
  if (!have || !want || same(have, want)) return '';
  const i = have.findIndex((n, k) => n !== want[k]);
  if (i < 0 || have[i] < want[i]) return '';
  return `Auf dieser Air Unit läuft die Caddx-Firmware ${have.join('.')}. Sie nimmt keine ältere Firmware an, und die ausgewählte baut auf ${want.join('.')} auf. Es wurde nichts geschrieben. Dafür PandoraOS Air 1.14 oder neuer auswählen.`;
}

// The Nexus boards Caddx's updater and ours have been checked with, by their hardware name. Any
// other one gets no PandoraOS. It is still recognized (ascent-nexus.js): one that has PandoraOS
// from an older patcher must find its way back to Caddx, and rescue must work.
const NEXUS_BOARDS = ['V1.3-1.0', 'V1.3-1.1'].map((v) => `FPV-Ascent-Sky-X5A-${v}`);
export const unknownNexus = (info) => (info && !NEXUS_BOARDS.includes(info.hardware)
  ? `Diese Ausführung des Nexus kennt der Patcher nicht: ${info.hardware || '?'}. PandoraOS wird darauf nicht installiert, es wurde nichts geschrieben. Bitte unten auf der Seite „Protokoll“ öffnen, den Text kopieren und im Discord schicken. Zurück auf die Caddx-Firmware geht weiterhin.` : '');

// Caddx: a unit on 16.1.33 must go to 16.4.4 first, or it may not start any more. Which
// step needs it Caddx does not say, so the patcher leaves such a unit alone.
const OLDEST = [16, 4, 4];
export function tooLow(info) {
  const have = info && !deviceModeOf(info) ? /_(\d+)_(\d+)_(\d+)$/.exec(info.firmware ?? '')?.slice(1).map(Number) : null;
  const i = have ? have.findIndex((n, k) => n !== OLDEST[k]) : -1;
  if (i < 0 || have[i] > OLDEST[i]) return '';
  return `Auf dieser Air Unit läuft die Caddx-Firmware ${have.join('.')}. Sie ist zu alt, um direkt zu wechseln. Es wurde nichts geschrieben. Bitte zuerst mit dem PC Tool von Caddx auf 16.4.4 oder neuer aktualisieren, dann neu verbinden.`;
}
export const REFUSED = 'Die Air Unit hat die Firmware abgelehnt, weil auf ihr eine neuere Caddx-Firmware läuft (Status -6). Es wurde nichts geschrieben. USB und Strom abziehen und wieder anstecken, dann startet sie wie vorher.';
export const isRefused = (info, e) => !deviceModeOf(info) && /^The unit reports update failure \(status -6\)/.test(e.message);
