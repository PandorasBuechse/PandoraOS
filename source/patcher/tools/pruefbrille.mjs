// Eine Ascent Goggles zum Testen von „Nur prüfen“: Web-Serial-Anschlüsse, dahinter Caddx' Dienst und das Prüfprogramm (vereinfacht).
// Schreibt jeden Befehl mit; läuft in node und im Browser. frames: transports/ascent.js
const SYSTEM = 'a789e4cd779dec605f7fcea9fbc4ea43c929b37c419c8f9fcc605856c07c17d9';   // Caddx 18.21.10 der Brille, wie GOGGLES_SYSTEM
export const BERICHT = `model ok Artosyn, Proxima Development Board
kernel ok 4.9.38
board ok BOARD_TYPE=Gnd
mtdparts ok as expected
identity ok accepted
gpt ok Caddx runs from userapp0
nand-kernel ok 0xb40000+0x600000, no bad blocks
nand-dtb ok 0x1140000+0x60000, no bad blocks
nand-userapp1 ok 0x26a0000+0x1500000, no bad blocks
ubi ok nothing uses the target area
caddx-system ok ${SYSTEM}
ready ok the installer would start
result ok
`;
// Steht etwas im Weg, sieht das Prüfprogramm Caddx' System nicht mehr an
const OHNE_SYSTEM = BERICHT.replace(`caddx-system ok ${SYSTEM}\n`, '');
// alles passt, aber der Rückweg nicht: ein anderes Caddx-System, oder es ist nicht lesbar
export const BERICHT_FREMD = BERICHT.replace(SYSTEM, 'b'.repeat(64));
export const BERICHT_UNLESBAR = BERICHT.replace(`caddx-system ok ${SYSTEM}\nready ok the installer would start\nresult ok`, 'caddx-system bad stock bank: UBI volume 0 has a missing block\nready bad a check above failed\nresult bad');
// ein Prüfprogramm, das Caddx' System nicht ansieht, aber „bestanden“ sagt
export const BERICHT_OHNE_SYSTEM = OHNE_SYSTEM;
export const BERICHT_SCHLECHT = `model ok Artosyn, Proxima Development Board
kernel ok 4.9.38
board ok BOARD_TYPE=Gnd
mtdparts bad mtdparts=spi32766.1:256k@0(spl0)
identity bad the installer would refuse this unit
ready bad Gnd401 root-only NAND backend
result bad
`;
// andere mtdparts: der Rest wird trotzdem angesehen
export const BERICHT_ANDERE = `model ok Artosyn, Proxima Development Board
kernel ok 4.9.38
board ok BOARD_TYPE=Gnd
mtdparts bad mtdparts=spi32766.1:256k@0(spl0)
identity bad the installer would refuse this unit
mtd ok spi32766.1 0x8000000, spl0 0x40000
gpt ok Caddx runs from userapp0
nand-kernel ok 0xb40000+0x600000, no bad blocks
nand-dtb ok 0x1140000+0x60000, no bad blocks
nand-userapp1 ok 0x26a0000+0x1500000, no bad blocks
ubi ok nothing uses the target area
ready bad Gnd401 root-only NAND backend
result bad
`;
// alles passt, aber etwas benutzt den Flash noch
export const BERICHT_BESETZT = OHNE_SYSTEM.replace('ready ok the installer would start\nresult ok', 'ready bad flash in use: /dev/mmcblk2p1 on /mnt/sdcard\nresult bad');
// schlechter Block im Kernelbereich: so meldet es das Prüfprogramm, und so meldete es das von 1.13-goggles2 (ready ok, obwohl etwas im Weg ist)
export const BERICHT_BLOCK = OHNE_SYSTEM.replace('nand-kernel ok 0xb40000+0x600000, no bad blocks', 'nand-kernel bad 0xb40000+0x600000, 1 bad blocks, first at 0x20000').replace('ready ok the installer would start\nresult ok', 'ready bad a check above failed\nresult bad');
export const BERICHT_BLOCK_ALT = BERICHT_BLOCK.replace('ready bad a check above failed', 'ready ok the installer would start');
// ohne lesbare GPT: nur ein Teil des Flash
export const BERICHT_OHNE_GPT = OHNE_SYSTEM.replace('gpt ok Caddx runs from userapp0', 'gpt bad invalid geometry, checksum or bank selection').replace('ubi ok nothing uses the target area\n', '').replace('ready ok the installer would start\nresult ok', 'ready bad invalid GPT geometry/CRC/generation/bank selection; no writes\nresult bad');
const txt = (s, n) => { const b = new Uint8Array(n); b.set(new TextEncoder().encode(s)); return b; };
const i32 = (...v) => { const b = new Uint8Array(4 * v.length), d = new DataView(b.buffer); v.forEach((x, i) => d.setInt32(4 * i, x, true)); return b; };
const cat = (...a) => { const b = new Uint8Array(a.reduce((n, x) => n + x.length, 0)); let o = 0; for (const x of a) { b.set(x, o); o += x.length; } return b; };
const str = (b) => new TextDecoder().decode(b).replace(/\0.*$/s, '');
export class Pruefbrille {
  constructor({ encodeFrame, FrameParser }, { bericht = BERICHT, firmware = 'Ascent_L_Gnd_18_21_10', programm = 'PandoraOS check', zurueck = true } = {}) {
    Object.assign(this, { encodeFrame, FrameParser, bericht, firmware, programm, zurueck }); this.befehle = []; this.dateien = {}; this.offen = null; this.an('caddx');
  }
  an(was) { this.was = was; this.port = was === 'aus' ? null : new Anschluss(this, was === 'caddx' ? [0x1d6e, 0x0101] : [0x1d6b, 0x0104]); }
  neu(was) { const p = this.port; this.was = 'aus'; this.port = null; setTimeout(() => { p.weg(); setTimeout(() => this.an(was), 50); }, 20); }
  info() {
    return this.was === 'caddx' ? cat(i32(65536), txt('sdk', 32), txt('Ascent_google', 64), i32(40), txt(this.firmware, 64), txt('GEHEIM4711', 32), txt('FPV-Ascent-Gnd-401-V1.1-1.0', 32), i32(0), txt('OK', 64))
      : cat(i32(65536), txt('check 1', 32), txt(this.programm, 64), i32(0), txt('x', 64), txt(this.programm === 'PandoraOS check' ? 'pandoraos-check-f401' : 'fpvos-ascent-f401', 32), txt('Gnd401', 32), i32(0), txt('clean RAM mode', 64));
  }
  antwort(f) {
    const p = f.payload, ok = cat(i32(0), txt('OK', 64)); this.befehle.push({ an: this.was, cmd: f.cmd, text: f.cmd === 3 ? str(p) : f.cmd === 0x73 ? str(p.subarray(72, 200)) : '' });
    if (f.cmd === 60) return this.info();
    if (f.cmd === 203) return cat(i32(0), new TextEncoder().encode(this.bericht));
    if (f.cmd === 0x73) { this.offen = { name: str(p.subarray(72, 200)), n: new DataView(p.buffer, p.byteOffset).getInt32(64, true), b: [] }; this.dateien[this.offen.name] = this.offen.b; return ok; }
    if (f.cmd === 0x74) { this.offen.b.push(...p); return cat(i32(p.length, this.offen.b.length, this.offen.n, 0), txt('OK', 64)); }
    if (f.cmd === 3) this.neu(this.was === 'caddx' ? 'programm' : this.zurueck ? 'caddx' : 'aus');
    return ok;
  }
}
class Anschluss {
  constructor(g, [v, p]) { this.g = g; this.i = { usbVendorId: v, usbProductId: p }; this.readable = this.writable = null; }
  getInfo() { return this.i; } addEventListener() {} removeEventListener() {} async setSignals() {} async forget() {}
  async open() {
    if (this.tot) throw new Error('Failed to open serial port.');
    const ein = new this.g.FrameParser(); this.readable = new ReadableStream({ start: (c) => { this.c = c; } });
    this.writable = new WritableStream({ write: (d) => { for (const f of ein.push(d)) { const a = this.g.antwort(f); setTimeout(() => { if (!this.tot) this.c?.enqueue(this.g.encodeFrame({ cmd: f.cmd, seq: f.seq, payload: a, type: 2 })); }, 1); } } });
  }
  weg() { this.tot = true; const c = this.c; this.readable = this.c = null; try { c?.error(new Error('The device has been lost.')); } catch { /* zu */ } }
  async close() { this.readable = this.writable = this.c = null; }
}
