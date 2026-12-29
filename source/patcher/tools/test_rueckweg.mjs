// test_rueckweg.mjs - Rueckweg des Ascent VRX zu Caddx: Der Kernel im Paket endet immer an einem Vielfachen von 256 Byte
// (sonst lehnt der Updater auf dem VRX ihn ab), sonst aendert sich nichts. Kuenstliches Caddx-Abbild, keine Herstellerdaten.
// node tools/test_rueckweg.mjs [AUSGABEORDNER fuer die Pakete]
import assert from 'node:assert/strict'; import fs from 'node:fs'; import { createHash } from 'node:crypto';
import { vrxStockRestore, padKernel } from '../web/fpvos/stages/vrx-stock-restore.js'; import { crc32 } from '../web/fpvos/checksum.js';
const sha = (b) => createHash('sha256').update(b).digest('hex'), summe = (b) => b.reduce((s, x) => (s + x) >>> 0, 0);
export function lzo(b) { const l = [0]; let n = b.length - 18; while (n > 255) { l.push(0); n -= 255; } return Uint8Array.from([...l, n, ...b, 0x11, 0, 0]); }   // nur Woertliches
function kernel(daten, auf) {   // OTRA + uImage, aufgefuellt auf ein Vielfaches von auf
  const n = Math.ceil((128 + daten) / auf) * auf, k = new Uint8Array(n), v = new DataView(k.buffer);
  for (let i = 0; i < daten; i++) k[128 + i] = i * 7 + 1;
  v.setUint32(64, 0x27051956); v.setUint32(76, daten); v.setUint32(80, 0x200a0000); v.setUint32(84, 0x200a0000); k.set([5, 22, 2, 5], 92); k.set(new TextEncoder().encode('Sirius'), 96);
  v.setUint32(88, crc32(k.subarray(128, 128 + daten)) >>> 0); v.setUint32(68, crc32(k.subarray(64, 128)) >>> 0);
  k.set(new TextEncoder().encode('OTRA')); v.setUint32(12, 0x200a0000, true); v.setUint32(16, n - 64, true); v.setUint32(32, summe(k.subarray(64)), true); return k;
}
function wurzel() {   // ein UBI-Block mit einem SquashFS-Kopf
  const p = new Uint8Array(0x20000).fill(255), v = new DataView(p.buffer), kopf = (o, s) => { p.fill(0, o, o + 64); p.set(new TextEncoder().encode(s), o); p[o + 4] = 1; }, zu = (o) => v.setUint32(o + 60, (crc32(p.subarray(o, o + 60)) ^ 0xffffffff) >>> 0);
  kopf(0, 'UBI#'); v.setUint32(16, 2048); v.setUint32(20, 4096); zu(0); kopf(2048, 'UBI!'); zu(2048);
  p.fill(0, 4096, 4096 + 200); p.set(new TextEncoder().encode('hsqs'), 4096); v.setBigUint64(4096 + 40, 200n, true); return p;
}
function dtb() {   // das kleinste, das der Updater als Caddx' Geraetebaum gelten laesst
  const w = new TextEncoder().encode('artosyn,proxima-9311\0'), s = 12 + 8 + 24 + 8, b = new Uint8Array(56 + s + 11), v = new DataView(b.buffer);
  [0xd00dfeed, b.length, 56, 56 + s, 40, 17, 16, 0, 11, s].forEach((x, i) => v.setUint32(4 * i, x));
  [1, 0, 3, w.length, 0].forEach((x, i) => v.setUint32(56 + 4 * i, x)); b.set(w, 76); v.setUint32(100, 2); v.setUint32(104, 9); b.set(new TextEncoder().encode('compatible\0'), 56 + s); return b;
}
export function abbild(teile) {   // {name: Bytes} -> (bytes, parsed), wie devices/ascent-vrx.js es liest
  const G = { kernel: 0x600000, dtb: 0x60000, userapp0: 0x1500000 }, sections = [], segments = [], st = []; let at = 0, o = 0;
  for (const [name, b] of Object.entries(teile)) { const z = lzo(b); sections.push({ name, flashOffset: at, length: G[name] }); segments.push({ flashOffset: at, rawLength: b.length, offset: o, length: z.length }); st.push(z); o += z.length; at += G[name]; }
  return [new Uint8Array(Buffer.concat(st)), { sections, segments, versionText: '17.5.8', errors: [] }];
}
let faelle = 0;
for (const [daten, auf] of [[4000, 32], [4100, 32], [5001, 32], [5120 - 128, 32], [5120 - 129, 256], [4999, 256], [5249, 16]]) {
  const k = kernel(daten, auf), vor = k.slice(), [bytes, parsed] = abbild({ kernel: k, dtb: dtb(), userapp0: wurzel() }), r = await vrxStockRestore(bytes, parsed), b = r.bundle, v = new DataView(b.buffer);
  const teil = b.subarray(512, 512 + 0x600000), ende = 64 + v.getUint32(512 + 16, true), alt = k.length;
  assert.equal(b.length, 512 + 0x660000); assert.equal(ende, Math.ceil(alt / 256) * 256); assert.ok(ende - 128 - daten < 256);
  assert.equal(new TextDecoder().decode(b.subarray(96 + 36, 96 + 100)), sha(teil)); assert.equal(v.getUint32(512 + 32, true), summe(teil.subarray(64, ende)));
  const erwartet = new Uint8Array(0x600000).fill(255); erwartet.set(vor); erwartet.fill(0, alt, ende); new DataView(erwartet.buffer).setUint32(16, ende - 64, true);
  assert.equal(sha(teil), sha(erwartet)); if (alt % 256 === 0) assert.equal(sha(teil.subarray(0, alt)), sha(vor)); assert.deepEqual(k, vor); faelle++;
  if (process.argv[2]) fs.writeFileSync(`${process.argv[2]}/${alt % 256 ? 'krumm' : 'glatt'}-${alt}.fwu`, b);
}
for (const k of [new Uint8Array(4096), kernel(4000, 32).subarray(0, 4128)]) assert.equal(padKernel(k), k);   // kein OTRA; kein Platz dahinter
console.log(`Rueckweg: ${faelle} Kernel in Ordnung`);
