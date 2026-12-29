// test_nurpruefen.mjs - „Nur prüfen, nichts installieren“ (Ascent Goggles): Der Weg schickt nur die drei Dateien des Prüfprogramms,
// nie einen Befehl zum Installieren, und das Prüfprogramm enthält keinen Installierer. node tools/test_nurpruefen.mjs
import assert from 'node:assert/strict'; import fs from 'node:fs';
import { WebSerialLink } from '../web/fpvos/transports/web-serial.js'; import { encodeFrame, FrameParser, CMD } from '../web/fpvos/transports/ascent.js';
import { BOOTSTRAPS, CHECK_BOOTSTRAP, bootstrapFor } from '../web/fpvos/stages/ar9311-bootstrap.js'; import { checkGoggles } from '../web/fpvos/stages/ar9311-check.js';
import { ASCENT_GOGGLES } from '../web/fpvos/devices/ascent-goggles.js'; import { GOGGLES_SYSTEM } from '../web/fpvos/devices/goggles-system.js'; import { VRX_STOCK_ROOTS } from '../web/fpvos/stages/vrx-stock-restore.js'; import { Pruefbrille, BERICHT, BERICHT_SCHLECHT, BERICHT_ANDERE, BERICHT_BESETZT, BERICHT_OHNE_GPT, BERICHT_FREMD, BERICHT_UNLESBAR, BERICHT_OHNE_SYSTEM } from './pruefbrille.mjs';
const lies = async (u) => new Response(fs.readFileSync(new URL(u)));
async function lauf(art = {}, bootstrapFetch = lies) {
  const g = new Pruefbrille({ encodeFrame, FrameParser }, art), warte = async () => { while (!g.port) await new Promise((r) => setTimeout(r, 10)); return g.port; };
  Object.defineProperty(globalThis, 'navigator', { value: { serial: { getPorts: async () => (g.port ? [g.port] : []) } }, configurable: true });
  const link = new WebSerialLink(g.port, { onNeedPort: warte }); await link.open();
  const session = ASCENT_GOGGLES.transport.protocol.createSession(link, () => {}, ASCENT_GOGGLES.transport), info = await session.deviceInfo();
  let r; try { r = await checkGoggles(session, info, { bootstrapFetch }); } catch (e) { r = { geworfen: e }; }
  await link.close().catch(() => {});
  // Was auch passiert: nur diese Befehle, nur diese Dateien
  const darf = { caddx: [60, CMD.REMOTE_UPGRADE, CMD.FILE_START, CMD.FILE_DATA, 3], programm: [60, 203, 3] };
  for (const b of g.befehle) { assert(darf[b.an]?.includes(b.cmd), `Befehl ${b.cmd} an ${b.an}`); if (b.cmd === 3) assert.equal(b.text, b.an === 'caddx' ? 'normal' : 'reboot'); }
  assert(!g.befehle.some((b) => b.cmd === CMD.FILE_END), 'FILE_END');
  const erlaubt = ['/usrdata/fpvos-update', '/usrdata/fpvos-bootstrap.sh', '/factory/sirius-clean-system-flag']; assert(Object.keys(g.dateien).every((d) => erlaubt.includes(d)));
  return { g, r };
}
const datei = (b, n) => fs.readFileSync(new URL(n, b.base)); const pruef = datei(CHECK_BOOTSTRAP, 'fpvos-update-ar9311'), einbau = datei(BOOTSTRAPS[1], 'fpvos-update-ar9311');
{ // bestanden
  const { g, r } = await lauf(); assert.equal(r.error, null); assert(r.report.ok && r.back && r.started); assert.equal(r.report.rows.length, BERICHT.trim().split('\n').length - 1);
  assert(Buffer.from(g.dateien['/usrdata/fpvos-update']).equals(pruef)); assert.equal(Buffer.from(g.dateien['/factory/sirius-clean-system-flag']).toString(), 'web:/usrdata/fpvos-bootstrap.sh\n');
  assert.equal(Object.keys(g.dateien).at(-1), '/factory/sirius-clean-system-flag');
}
{ const { r } = await lauf({ bericht: BERICHT_SCHLECHT }); assert(!r.report.ok && r.back && !r.error); }
for (const b of [BERICHT_FREMD, BERICHT_UNLESBAR]) { const { r } = await lauf({ bericht: b }); assert(!r.error && r.back && !r.report.ok); assert.deepEqual(r.report.rows.filter((x) => !x.ok).map((x) => x.name).slice(0, 1), ['caddx-system']); }   // kein Rückweg: nicht bestanden
{ const { r } = await lauf({ bericht: BERICHT_OHNE_SYSTEM }); assert(!r.report && r.error && r.back === null); }   // „bestanden“, ohne Caddx' System angesehen zu haben
assert.equal(VRX_STOCK_ROOTS[GOGGLES_SYSTEM].version, '18.21.10');   // derselbe Wert wie auf dem Rückweg
for (const b of [BERICHT_ANDERE, BERICHT_BESETZT, BERICHT_OHNE_GPT]) { const { r } = await lauf({ bericht: b }); assert(r.report && !r.report.ok && r.back && !r.error); }
{ const { r } = await lauf({ bericht: 'model ok x\nresult bad\n' }); assert(!r.report && r.error && r.started); }          // widerspricht sich
{ const { r } = await lauf({ bericht: BERICHT.slice(0, 200) }); assert(!r.report && r.error); }                               // abgeschnitten
{ const { g, r } = await lauf({ programm: 'fpvOS updater' }); assert(r.error && !r.report); assert(!g.befehle.some((b) => b.an === 'programm' && b.cmd !== 60)); }   // der Installierer antwortet: nichts weiter
{ const { g, r } = await lauf({ firmware: 'Ascent_L_Gnd_18_21_17' }); assert(r.geworfen); assert(g.befehle.every((b) => b.cmd === 60)); }   // andere Caddx-Version
{ // ausgetauschtes Programm: gar nichts wird übertragen
  const { g, r } = await lauf({}, async (u) => (String(u).endsWith('ar9311') ? new Response(einbau) : lies(u))); assert(r.error && !r.started); assert(g.befehle.every((b) => b.cmd === 60));
}
{ // die beiden Programme bleiben getrennt
  assert(!BOOTSTRAPS.includes(CHECK_BOOTSTRAP) && BOOTSTRAPS.every((b) => b.sha256 !== CHECK_BOOTSTRAP.sha256 && b.base.href !== CHECK_BOOTSTRAP.base.href));
  const info = { name: 'Ascent_google', firmware: 'Ascent_L_Gnd_18_21_10', hardware: 'FPV-Ascent-Gnd-401-V1.1-1.0', serial: 'x', status: 0, detail: 'OK' }; assert.equal(bootstrapFor(info), BOOTSTRAPS[1]);
  for (const t of ['writing kernel', 'writing device tree', 'writing fpvOS root bundle', 'restoring saved regions']) { assert(einbau.includes(t), t); assert(!pruef.includes(t), `${t} im Prüfprogramm`); }
  assert(!/import [^;]*(FPVOS_TRANSFER|FPVOS_INSTALL|flasher\.js)/.test(fs.readFileSync(new URL('../web/fpvos/stages/ar9311-check.js', import.meta.url), 'utf8')));
}
const { CHECK_ONLY } = await import('../web/freigabe.js');
if (CHECK_ONLY.includes('cx10')) { // gesperrt: aus Caddx heraus und über ein laufendes PandoraOS; offen: der Rückweg; der Ascent VRX wie immer
  const { evaluateSelection, GOGGLES_LOCKED, flashFirmware } = await import('../web/fpvos/flasher.js'), { getProfile } = await import('../web/fpvos/devices/index.js');
  const caddx = { name: 'Ascent_google', firmware: 'Ascent_L_Gnd_18_21_10', hardware: 'FPV-Ascent-Gnd-401-V1.1-1.0', serial: 'x', status: 0, detail: 'OK', maxChunk: 65536 }, pandora = { name: 'fpvOS updater', hardware: 'Gnd401', serial: 'fpvos-ascent-f401', status: 0, detail: 'normal mode', firmware: 'x', maxChunk: 65536 };
  const bild = (profileId, kind) => ({ parsed: { profileId, kind, errors: [], warnings: [], sections: [] }, md5: '0'.repeat(32), bytes: new Uint8Array(1) }), geht = (id, info, b) => evaluateSelection({ info, profile: getProfile(id), image: b });
  for (const [id, info, usbInfo] of [['ascent-goggles', caddx, { usbVendorId: 0x1d6e, usbProductId: 0x0101 }], ['fpvos-f401', pandora, { usbVendorId: 0x1d6b, usbProductId: 0x0104 }]]) {
    const p = geht(id, info, bild('fpvos-f401', 0)); assert(!p.canFlash && p.issues.some((x) => x.text === GOGGLES_LOCKED), id);
    const tot = new Proxy({}, { get: () => { throw new Error('Gerät angefasst'); } }); await assert.rejects(flashFirmware(tot, getProfile(id), bild('fpvos-f401', 0), { info, usbInfo }), /validated image/);
  }
  assert(geht('fpvos-f401', pandora, bild('fpvos-f401', 1)).canFlash, 'Rückweg');
  const vrx = { name: 'Ascent_VRX', firmware: 'Ascent_G_Gnd_18_21_10', hardware: 'FPV-Ascent-Gnd-485-V1.0-1.0', serial: 'x', status: 0, detail: 'OK', maxChunk: 65536 }; assert(geht('ascent-vrx', vrx, bild('fpvos-ar9311', 0)).canFlash, 'Ascent VRX');
}
console.log('nur pruefen: gut'); process.exit(0);
