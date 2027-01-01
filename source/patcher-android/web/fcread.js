// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// Which flight controller is it? Only asks (Betaflight's MSP), never sets anything:
// the five requests below are all this file can send. The Nexus X5 and X5S differ
// in the gyro alone, and the video part does not know it.
import { WebSerialLink } from './fpvos/transports/web-serial.js';

export const FC_USB = [{ usbVendorId: 0x0483, usbProductId: 0x5740 }]; // an STM32's serial port
const ASK = Object.freeze({ api: 1, variant: 2, version: 3, board: 4, sensors: 0x300a });

// The numbers of the sensors change with Betaflight's version. From its source, every
// release of these lines up to December 2026: [gyro, accelerometer].
const SENSORS = {
  '4.5': { X5: [17, 18], X5S: [15, 16] },
  '2025.12': { X5: [15, 14], X5S: [13, 12] },
  '2026.6': { X5: [15, 14], X5S: [13, 12] },
  '2026.12': { X5: [15, 14], X5S: [13, 12] },
};
export const GYRO = { X5: 'BMI270', X5S: 'ICM42688P' };

export function crc8(b) { // DVB-S2, as MSP v2
  let c = 0;
  for (const x of b) { c ^= x; for (let i = 0; i < 8; i++) c = c & 0x80 ? (c << 1 ^ 0xd5) & 0xff : c << 1 & 0xff; }
  return c;
}
export function request(id) {
  const b = [0, id & 0xff, id >> 8, 0, 0];
  return Uint8Array.from([0x24, 0x58, 0x3c, ...b, crc8(b)]); // $X<
}

// The replies out of a stream of bytes: [{ id, ok, data }] and what is left over.
export function replies(buf) {
  const out = [];
  let i = 0;
  for (; i < buf.length; i++) {
    if (buf[i] !== 0x24) continue;
    if (buf.length - i < 9) break;
    if (buf[i + 1] !== 0x58 || buf[i + 2] !== 0x3e && buf[i + 2] !== 0x21) continue;
    const n = buf[i + 6] | buf[i + 7] << 8;
    if (n > 4096) continue;
    if (buf.length - i < 9 + n) break;
    if (crc8(buf.subarray(i + 3, i + 8 + n)) !== buf[i + 8 + n]) continue;
    out.push({ id: buf[i + 4] | buf[i + 5] << 8, ok: buf[i + 2] === 0x3e, data: buf.slice(i + 8, i + 8 + n) });
    i += 8 + n;
  }
  return [out, buf.slice(i)];
}

const text = (b) => String.fromCharCode(...b).replace(/[^\x20-\x7e]/g, '');
// Strings with their length in front, one after the other.
function strings(b, o, n) {
  const l = [];
  for (; n > 0 && o < b.length; n--) { l.push(text(b.slice(o + 1, o + 1 + b[o]))); o += 1 + b[o]; }
  return l;
}

// What the answers say: { model, gyro, version, board } or an error in plain words.
export function whichNexus(a) {
  const no = (t) => { throw Object.assign(new Error(t), { fc: true }); };
  if (text(a.variant ?? []) !== 'BTFL') no('Auf der Flugsteuerung läuft kein Betaflight.');
  const v = a.version ?? [];
  if (v.length < 3) no('Die Flugsteuerung nennt ihre Betaflight-Version nicht.');
  const year = v[0] >= 25 ? 2000 + v[0] : v[0];
  const said = v.length > 3 ? strings(v, 3, 1)[0] : '';
  const version = said || `${year}.${v[1]}.${v[2]}`;
  const known = SENSORS[`${year}.${v[1]}`];
  if (!known || !/^\d+\.\d+\.\d+$/.test(version)) no(`Betaflight ${version} kennt der Patcher noch nicht.`);
  const b = a.board ?? [];
  const board = [text(b.slice(0, 4)), ...strings(b, 8, 3)].filter(Boolean).join(' · ');
  if (!/CADDX|CDDX|CADX|G47/i.test(board)) no(`Das ist nicht die Flugsteuerung eines Nexus, sondern: ${board || '?'}.`);
  const s = a.sensors ?? [];
  // The accelerometer may be off in Betaflight (1 = none), as on many whoops: then the gyro alone says it.
  const model = Object.keys(known).find((k) => known[k][0] === s[0] && (known[k][1] === s[1] || s[1] === 1));
  if (!model) no(`Der Kreisel passt weder zum X5 noch zum X5S (Nummern ${s[0] ?? '?'} und ${s[1] ?? '?'}).`);
  return { model, gyro: GYRO[model], version, board };
}

export async function readFC(port, log = () => {}) {
  const link = new WebSerialLink(port, { filters: FC_USB, log });
  await link.open();
  try {
    let left = new Uint8Array(0), wake = null;
    const got = {};
    link.onBytes = (b) => {
      const all = new Uint8Array(left.length + b.length);
      all.set(left); all.set(b, left.length);
      const [l, rest] = replies(all);
      left = rest;
      for (const r of l) got[r.id] = r;
      wake?.();
    };
    const out = {};
    for (const k in ASK) {
      for (let i = 0; i < 4 && !got[ASK[k]]; i++) {
        await link.write(request(ASK[k]));
        await new Promise((res) => { const t = setTimeout(res, 700); wake = () => { if (got[ASK[k]]) { clearTimeout(t); res(); } }; });
      }
      const r = got[ASK[k]];
      if (!r) throw Object.assign(new Error('Die Flugsteuerung antwortet nicht. Betaflight Configurator schließen, neu einstecken und nochmal versuchen.'), { fc: true });
      if (r.ok) out[k] = r.data;
    }
    log(`FC: ${Object.entries(out).map(([k, d]) => `${k} ${[...d].map((x) => x.toString(16).padStart(2, '0')).join('')}`).join(', ')}`);
    return whichNexus(out);
  } finally { await link.close().catch(() => {}); }
}
