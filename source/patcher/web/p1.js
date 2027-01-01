// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// 1.12.3: the BETAFPV P1 (HD VRX on the left, Air on the right) and the units installed like it. Which of them are a beta: freigabe.js.
// One button: the patcher sees what runs on the unit and does what that needs.
//   OpenIPC   -> back to BETAFPV's firmware (p1openipc.go), power off and on
//   BETAFPV   -> fpvOS's installer in the unit's memory (p1.go)
//   fpvOS, PandoraOS, that installer -> the PandoraOS .fwu over Web Serial with
//                the fpvOS Flasher's code (./fpvos, our changes: ./fpvos/README.txt)
// The .fwu is put together by the program (p1build.go) from our release and fpvOS's.
// Anything else is refused. BETAFPV's firmware stays on the unit's other bank.
import { CHECK_ONLY } from './freigabe.js';
import { WebSerialLink } from './fpvos/transports/web-serial.js';
import { LinkLostError, sleep } from './fpvos/transports/ascent.js';
import { getProfile, profileForDevice } from './fpvos/devices/index.js';
import { prepareFirmware, evaluateSelection, flashFirmware } from './fpvos/flasher.js';
import { T } from './i18n.js';
import { D as say } from './fpvos_de.js';
import { layoutRefusal } from './speicherplan.js';
import { writes, readable } from './abruf.js';

const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

export const P1_DEVICES = {
  // never: tried on no real unit yet - every installation begins with that warning and its tick (risk). Another device
  // (box-<key> in index.html, the key in app.js's LEFT or RIGHT) needs nothing more to get it.
  // ran: only for a beta, how far it has been tried; keep it honest
  p1v: { profile: 'fpvos-p1-gnd', board: 'p1-gnd', name: 'BETAFPV P1 HD VRX', unit: 'vrx', ran: 'PandoraOS lief auf dem P1 VRX bisher erst bei wenigen Testern.',
    stock: '2.0.8 oder 2.1.4', not: 'Nicht für die VR04-Brillen.', extra: '', camera: '' },
  // the P1 HD VRX's hardware with a screen; USB cannot tell the two apart, the patcher asks the unit (p1unit.go)
  vr04: { profile: 'fpvos-p1-gnd', board: 'vr04', name: 'BETAFPV VR04 HD', ran: 'PandoraOS lief bisher erst auf einer echten VR04 HD.', unit: 'goggles',
    stock: '2.0.6, 2.0.8 oder 2.1.3', not: 'Nur für die VR04 HD ohne Pro. Auf der VR04 HD Pro bleibt mit diesem Paket der Bildschirm schwarz.', extra: ' Den Akku der Brille vorher ganz laden.', camera: '', tick: 'Auf meiner Brille steht VR04 HD, ohne Pro.' },
  // another kernel, whose package BETAFPV's side cannot take at once: a bridge goes in first (p1build.go, p1Bridge)
  vr04p: { profile: 'fpvos-p1-gnd', board: 'vr04-pro', name: 'BETAFPV VR04 HD Pro', never: true, ran: 'PandoraOS lief noch nie auf einer echten VR04 HD Pro.', unit: 'goggles-pro', bridge: true,
    stock: '2.0.8 oder 2.1.3', not: 'Nicht für die VR04 HD ohne Pro, die steht extra in der Liste.', extra: ' Den Akku der Brille vorher ganz laden.', camera: '', tick: 'Auf meiner Brille steht VR04 HD Pro.' },
  p1a: { profile: 'fpvos-p1-air', board: 'p1-air', name: 'BETAFPV P1 Air Unit', ran: 'PandoraOS lief noch nie auf einer echten P1 Air Unit.',
    stock: '1.0.44 oder 2.1.2', not: 'Nicht für P1 AIO (auch nicht Matrix AIO), das steht oben extra in der Liste.', extra: ' Die Air Unit mit einem Lüfter kühlen, Antennen dran.',
    camera: '', cameras: true }, // two kinds of camera, not every package runs with both (p1cam.go)
  // aio: one flash chip, its own way from BETAFPV's firmware (p1aio.go)
  p1o: { profile: 'fpvos-p1-aio', board: 'p1-aio', name: 'BETAFPV P1 AIO', ran: 'PandoraOS lief noch nie auf einem echten P1 AIO.', aio: true,
    stock: '2.1.2', not: 'Nur für das P1 AIO (Matrix 1S AIO).', extra: ' Das AIO mit einem Lüfter kühlen, Antenne dran, Propeller ab.',
    camera: 'Gedacht ist PandoraOS für die Kamera SC231AI. Mit der NT99235 hat es noch niemand ausprobiert.' },
  // maker: not BETAFPV's; with their stock firmware USB does not tell these two apart (skyloader.go). As of 2026-12-25 on the virtual test bench only; keep it honest
  sky: { profile: 'fpvos-steadydigital', board: 'steadydigital', name: 'Skyzone SteadyDigital', never: true, maker: true, ran: 'PandoraOS lief noch nie auf einem echten SteadyDigital, nur auf einem nachgebauten im Computer.',
    not: 'Nicht für den Draco VRX, der steht extra in der Liste.', extra: '', camera: '' },
  draco: { profile: 'fpvos-draco', board: 'draco', name: 'HGLRC Draco VRX', never: true, maker: true, ran: 'PandoraOS lief noch nie auf einem echten Draco VRX, nur auf einem nachgebauten im Computer.',
    not: 'Nicht für den SteadyDigital, der steht extra in der Liste.', extra: '', camera: '' },
};

const START = 20000;          // a unit just plugged in: how long it must have been there before it is used
const WAIT = 3 * 60000;       // for a unit to be plugged in
const REPLUG = 15 * 60000;    // for the power cycle after OpenIPC
const KNOWN = 8000;           // for the serial port of a unit the browser already knows
const NAMES = { stock: 'Original-Firmware von BETAFPV', fpvos: 'fpvOS oder PandoraOS', other: 'OpenIPC', loader: 'Lademodus' };
const STAGES = { clean: 'Starte das Installationsprogramm auf dem Gerät', upload: 'Übertrage PandoraOS auf das Gerät', install: 'Schreibe PandoraOS, Strom nicht abziehen',
  restart: 'Das Gerät startet neu, danach wird die Installation geprüft', done: 'Fertig' };
const ARTS = { clean: 'laden', upload: 'laden', install: 'schreiben', restart: 'pruefen', done: 'pruefen' };
const LOST = 'Die USB-Verbindung zum Gerät ist weg. Es schreibt wahrscheinlich weiter: <b>Den Strom auf keinen Fall abziehen!</b> USB-Kabel prüfen und wieder anstecken.';
const TO_STOCK = 'Es wurde nichts installiert. Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware.';
const SAVED = 'Die Diagnose ist gespeichert. Bitte die Datei im Discord schicken.';
const PART = 'Ein Teil ließ sich nicht lesen, das steht in der Datei. Auch so hilft sie weiter.';
const SAME = 'An Firmware und Einstellungen wurde nichts verändert.'; // the diagnosis logs in and runs commands: no more is said than that
const READS = 'Der Patcher liest Zustand und Protokolle von PandoraOS über das USB-Kabel. An Firmware und Einstellungen wird nichts verändert. Funkadressen, Seriennummern und der Pilotenname kommen nicht in die Datei.';
const DOWNLOADED = 'Der Browser speichert die Diagnose im Download-Ordner. Fragt er nach, auf „Behalten“ klicken. Bitte die Datei im Discord schicken.';
const AGAIN = 'Das Gerät angesteckt lassen, eine Minute warten und unter „Weitere Möglichkeiten“ noch einmal auf „Diagnose speichern“ klicken.';
const AGAIN_NOT = 'Klappt es auch dann nicht: Strom und USB abziehen und wieder anstecken, dann startet die Original-Firmware.';
const PICK = 'Der Browser zeigt eine Liste: dort das Gerät anklicken und auf „Verbinden“ drücken.';

// fpvOS from 2026.12 on (its updater names the unit's device tree) installs only packages with a squashfs and refuses the
// others before it writes anything: such a package goes in from BETAFPV's firmware on the other bank.
export const backFirst = (d, info, image) => !d.maker && !d.aio && !d.bridge && !!info?.tree && !!image?.parsed.sections?.some((s) => s.name === 'rootfs.cpio.gz');

// ctx: what the page shares - api, waitJob, ask, status, show (progress.js), log, render, busy(), setBusy(),
// other(key), locked(), released, elsewhere(profile id), stable() (the switch is off: the finished release's tag), chosen() and fillVersions() (the versions on offer), offline()
export function makeP1(key, root, ctx) {
  const D = P1_DEVICES[key];
  const LOCKED = CHECK_ONLY.includes(D.board) ? 'Das P1 AIO lässt sich mit dieser Version nicht installieren. Das kommt wieder, wenn der sichere Rückweg auf einem echten Gerät getestet ist. Zurück auf die BETAFPV-Firmware geht weiter.' : ''; // nothing is installed on it (freigabe.js); the way back stays
  const RISK = `${D.ran} Trotz sorgfältiger Vorbereitung kann das Gerät danach nicht mehr starten (Brick). Du machst das auf eigenes Risiko.`;
  const pre = () => (U.own ? /-(beta|test|t)\d/.test(U.image?.parsed.versionText ?? '') : !!ctx.chosen()?.beta);
  const warning = () => (!ctx.released ? `<div class="beta"><b>⚠ BETA: Das Gerät kann dabei kaputtgehen!</b><span>${RISK}</span></div>`
    : pre() ? '<div class="beta"><b>⚠ Vorabversion</b><span>Diese Version ist noch nicht fertig getestet. Zurück geht es unten bei „Weitere Möglichkeiten“ mit „Zurück auf BETAFPV-Firmware“.</span></div>' : '');
  const profile = getProfile(D.profile);
  // own: the user's own file, else the version chosen; image: the package to install, built: which version it is; link .. profile: the unit, while a run lasts;
  // portRequest: takes the port the user picks; stop: ends the wait that is on; switched: OpenIPC went in this run
  const U = { link: null, session: null, info: null, profile: null, image: null, own: '', built: '', err: '', step: null, portRequest: null, stop: null, stopped: false, switched: false, ram: false }; // ram: fpvOS's installer was loaded into the unit's memory, nothing installed since
  const id = (n) => $(`${key}-${n}`);
  const status = (text, kind) => ctx.status(key, text, kind);
  const BACK = D.maker ? 'Zurück auf die Original-Firmware' : 'Zurück auf BETAFPV-Firmware';
  const INTRO = D.maker ? 'Installiert PandoraOS per USB-Kabel in den internen Speicher. Die Original-Firmware bleibt auf dem Gerät und lässt sich hier zurückholen.'
    : 'Installiert PandoraOS per USB-Kabel in den internen Speicher. Die Original-Firmware von BETAFPV bleibt auf dem Gerät und lässt sich hier zurückholen.';
  const NAME = { ...NAMES, ...(D.maker && { stock: 'Original-Firmware des Herstellers' }) };
  const LIVE = ['p1-gnd', 'vr04', 'p1-air'].includes(D.board); // the diagnosis reads the running PandoraOS (p1diag.go)
  const HOW = D.maker ? 'Nur dieses eine Gerät an den PC stecken, ganz starten lassen, dann auf den Knopf klicken. Der Patcher erkennt selbst, ob die Original-Firmware, fpvOS oder PandoraOS darauf läuft, und macht alle nötigen Schritte.'
    : 'Nur dieses eine Gerät an den PC stecken, ganz starten lassen, dann auf den Knopf klicken. Der Patcher erkennt selbst, ob BETAFPV, OpenIPC, fpvOS oder PandoraOS darauf läuft, und macht alle nötigen Schritte.';
  root.innerHTML = T(`
    ${LOCKED ? `<div class="beta"><b>⚠ Installieren gesperrt</b><span>${LOCKED}</span></div>` : ''}
    <p class="sub">${INTRO} ${D.not}</p>
    <div class="hint">⚠ Das Gerät die ganze Zeit an <b>externem Strom</b> lassen (nicht nur USB) und nicht abziehen.${D.extra}</div>
    <p class="sub" style="margin-top:14px">${HOW}</p>
    <div class="row"><span class="lbl">Firmware</span><select id="${key}-ver" title="Version"></select><div class="sub" id="${key}-fw" style="margin:6px 0 0"></div></div>
    <button class="btn big" id="${key}-go" disabled>PandoraOS installieren</button>
    <div class="sub" id="${key}-step" style="margin:12px 0 0" hidden></div>
    <div class="status" id="${key}-status">Bereit.</div>
    <div class="sub" id="${key}-saved" style="margin:8px 0 0" hidden><span class="mono" id="${key}-path"></span> <button class="btn ghost small" id="${key}-folder">Ordner öffnen</button></div>
    <div class="bar" id="${key}-bar" hidden><i></i></div>
    <div class="line" style="margin-top:10px"><button class="btn" id="${key}-reselect" hidden>Gerät auswählen</button>
      <button class="btn ghost small" id="${key}-stop" hidden>Abbrechen</button></div>
    <details><summary>Weitere Möglichkeiten</summary>
      <div class="line" style="margin:10px 0;flex-wrap:wrap"><button class="btn ghost small" id="${key}-own">Eigene PandoraOS-Datei wählen</button>
      <button class="btn ghost small" id="${key}-stock">${BACK}</button>${D.maker || LIVE ? `
      <button class="btn ghost small" id="${key}-diag">Diagnose speichern</button>` : ''}</div>${D.aio ? `
      <p class="sub">Startet PandoraOS dreimal hintereinander nicht, geht das AIO von selbst in den Lademodus. Dann auf „Zurück auf BETAFPV-Firmware“ klicken: Der Patcher holt das AIO auch von dort zurück.</p>` : ''}
      <input type="file" id="${key}-file" accept=".pandora-p1,.fwu" hidden><ul class="checks" id="${key}-checks"></ul></details>`);

  const usable = () => !ctx.locked() && !ctx.busy();
  const ready = () => !!U.info && U.profile?.meta.id === D.profile;
  const plan = () => evaluateSelection({ info: U.info, profile: U.profile, image: U.image });

  // ------------------------------------------------------------ firmware --
  // The switch is off and the finished release has nothing for this unit: said, and no pre-release taken instead.
  const lacking = () => `Im neuesten fertigen Release (${esc(ctx.stable().replace(/^v/, ''))}) ist PandoraOS für dieses Gerät noch nicht dabei. Vorabversionen zeigt unter „Weitere Optionen“ der Schalter „Beta-Versionen“.`;
  const want = () => { const o = ctx.chosen(); return o ? o.tag || `file:${o.file}` : ''; };
  function firmware(err = U.err) {
    U.err = err;
    ctx.fillVersions(id('ver'), D.board, U.own);
    id('fw').innerHTML = T(U.image && (U.own || U.built === want()) ? `<b>${esc(U.image.parsed.versionText)}</b> · geprüft`
      : ctx.chosen() ? 'Wird beim Installieren geladen und auf deinem PC zusammengebaut.'
        : ctx.offline() ? 'GitHub ist nicht erreichbar.' : ctx.stable() ? lacking() : ctx.stable() === '' ? 'Lade Release von GitHub …' : 'Noch keine Datei gewählt.');
    const ul = id('checks');
    if (err) { ul.innerHTML = T(`<li><b class="bad">✖</b> ${esc(err)}</li>`); return; }
    if (!U.image) { ul.innerHTML = T('<li>Noch keine Firmware geprüft.</li>'); return; }
    const rows = [['Format', `Paket für ${D.name}`], ['Prüfsummen', 'alle drei Teile (Kernel, Gerätebaum, System) stimmen'], ['Version', esc(U.image.parsed.versionText)]];
    ul.innerHTML = T(rows.map(([n, t]) => `<li><b class="ok">✔</b><span><b style="width:auto">${n}:</b> ${t}</span></li>`).join(''));
  }

  async function check(file) {
    const image = await prepareFirmware(file, { profile });
    const p = image.parsed;
    if (p.profileId !== D.profile) throw new Error(`Das ist keine Datei für ${D.name}.`);
    if (p.errors.length) throw new Error(`Die Datei ist beschädigt: ${p.errors[0]}`);
    // the ground units share one board number: the tree inside names the unit
    if (D.unit && p.unit?.id !== D.unit) throw new Error(`Diese Datei ist für ${p.unit?.name ?? 'ein anderes Gerät'}, nicht für ${D.name}.`);
    if (!/^PandoraOS /.test(p.versionText ?? '') || p.bridge) throw new Error('Das ist kein PandoraOS-Paket.');
    ctx.log(`${D.name}: ${file.name}: ${image.bytes.length} Bytes, ${p.versionText}, md5 ${image.md5}`);
    image.file = file.name;
    return image;
  }

  // The package the program has just put together.
  async function take(name) {
    ctx.show(key, { art: 'pruefen', text: 'Prüfe die fertige Firmware', step: U.step });
    const r = await ctx.api(`/api/p1/firmware?board=${D.board}`, { raw: true });
    const image = await check(new File([await r.blob()], name || r.headers.get('X-File-Name') || 'PandoraOS.fwu'));
    image.cameras = r.headers.get('X-Cameras')?.split(',') ?? null; // none named: the SC231AI only
    return image;
  }

  // The package that goes in first when the installer on the unit does not know the real one's format yet.
  async function takeBridge() {
    const r = await ctx.api(`/api/p1/firmware?board=${D.board}&bridge=1`, { raw: true });
    const image = await prepareFirmware(new File([await r.blob()], 'bruecke.fwu'), { profile }), p = image.parsed;
    if (p.profileId !== D.profile || p.errors.length || p.unit?.id !== D.unit || !p.bridge) throw new Error('Der Zwischenschritt für die VR04 HD Pro ist beschädigt. Es wurde nichts verändert.');
    return image;
  }

  // The version chosen: our part from GitHub, the rest from fpvOS, put together here.
  async function load() {
    if (U.own && U.image || U.image && U.built === want()) return;
    U.image = null;
    const o = ctx.chosen();
    if (!o) throw new Error(ctx.offline() ? 'GitHub ist nicht erreichbar. Internetverbindung prüfen und den Patcher neu starten, oder unten bei „Weitere Möglichkeiten“ eine eigene PandoraOS-Datei wählen.'
      : ctx.stable() ? lacking() : ctx.stable() === '' ? 'Die Liste von GitHub ist noch nicht da. Kurz warten und nochmal versuchen.' : 'Für dieses Gerät gibt es auf GitHub gerade keine Version. Unten bei „Weitere Möglichkeiten“ lässt sich eine eigene PandoraOS-Datei wählen.');
    const k = want();
    await ctx.api('/api/p1/build', { body: { board: D.board, tag: o.tag, file: o.file } });
    await ctx.waitJob(key, 'Lade PandoraOS für das P1', U.step);
    U.image = await take();
    U.built = k;
    firmware('');
  }

  async function openFile(file) {
    if (LOCKED) { status(`✖ ${LOCKED}`, 'err'); return; }
    ctx.setBusy(true); ctx.render();
    try {
      let image;
      if (file.name.toLowerCase().endsWith('.pandora-p1')) {
        await ctx.api(`/api/upload?what=p1&board=${D.board}&name=${encodeURIComponent(file.name)}`, { body: file });
        await ctx.waitJob(key, 'Prüfe die PandoraOS-Datei');
        image = await take();
      } else {
        image = await check(file);
        if (D.cameras) image.cameras = (await ctx.api(`/api/p1/cameras?board=${D.board}`, { body: file })).cameras ?? null;
      }
      U.image = image; U.own = file.name; U.built = '';
      firmware('');
      ctx.status(key, 'Eigene Datei geprüft. „PandoraOS installieren“ drücken.');
    } catch (x) {
      const e = readable(x);
      U.image = null; U.own = U.built = '';
      firmware(e.message);
      status(`✖ ${esc(e.message)}`, 'err');
    }
    ctx.setBusy(false); ctx.render();
  }

  // --------------------------------------------------------------- a run --
  const cancelled = () => Object.assign(new Error(U.switched
    ? `Abgebrochen. ${D.aio ? 'PandoraOS ist schon aktiviert und startet beim nächsten Einschalten.' : 'OpenIPC ist schon entfernt.'} Zum Weitermachen nochmal auf „PandoraOS installieren“ klicken.` : 'Abgebrochen. Auf dem Gerät wurde nichts installiert.'), { cancel: true });
  const alive = () => { if (U.stopped) throw cancelled(); };
  const step = (text) => { id('step').hidden = !text; id('step').innerHTML = T(text ?? ''); };
  // Something runs that nobody can say the length of.
  const doing = (art, text) => ctx.show(key, { art, text, step: U.step });
  const detect = () => ctx.api('/api/p1/detect', { body: { board: D.board } });

  // What is plugged in. A unit that only turns up now gets time to start.
  async function look() {
    doing('pruefen', 'Sehe nach, was auf dem Gerät läuft');
    let d = await detect();
    for (let i = 0; i < 5 && d.state === 'stock' && !d.sure && !d.twin; i++) { await sleep(1000); d = await detect(); }
    if (d.state !== 'none') return d;
    return hold(D.maker ? 'Kein Gerät am USB gefunden. <b>USB-Datenkabel und Strom anstecken</b>, es geht dann von allein weiter.' : 'Kein P1 am USB gefunden. <b>USB-Datenkabel und Strom anstecken</b>, es geht dann von allein weiter.', WAIT, (s) => s !== 'none');
  }

  // Waits until the unit has shown a state good() takes for START on end.
  async function hold(text, limit, good) {
    const end = Date.now() + limit;
    let last = '', since = 0, away = false, shown = '';
    U.stopped = false; id('stop').hidden = false;
    try {
      for (;;) {
        alive();
        const d = await detect();
        if (d.state !== last) { last = d.state; since = Date.now(); }
        away ||= last === 'none';
        const ok = good(last, away);
        const say = ok ? 'Gerät gefunden. Warte, bis es ganz gestartet ist' : typeof text === 'function' ? text(last, away) : text;
        if (say !== shown) { shown = say; if (ok) doing('pruefen', say); else status(say); }
        if (ok && Date.now() - since >= START) return d;
        if (Date.now() > end) throw Object.assign(new Error('Das Gerät ist nicht aufgetaucht. USB-Datenkabel und Strom prüfen und nochmal versuchen.'), { late: true });
        await sleep(1000);
      }
    } finally { id('stop').hidden = true; }
  }

  function gone() { U.link = U.session = U.info = U.profile = null; }
  async function close() {
    if (U.link) { await U.link.close().catch(() => {}); gone(); }
  }

  // The user's click: a browser hands out a serial port only for one.
  function askPort(text) {
    status(text);
    id('reselect').hidden = false;
    return new Promise((res, rej) => { U.portRequest = res; U.stop = rej; });
  }
  function portDone() { id('reselect').hidden = id('stop').hidden = true; U.portRequest = U.stop = null; }

  const ours = (p) => { const i = p.getInfo(); return profile.meta.usb.some((u) => u.usbVendorId === i.usbVendorId && u.usbProductId === i.usbProductId); };

  // The unit's serial port, and the unit behind it asked who it is.
  async function connect(wait) {
    if (wait) doing('pruefen', 'Warte auf den USB-Anschluss des Geräts');
    for (let end = Date.now() + (wait ? KNOWN : 0); ; await sleep(500)) { // allowed before: no click needed
      const l = (await navigator.serial.getPorts()).filter(ours);
      if (l.length === 1) {
        try { return await open(l[0]); } catch (e) { if (e.wrong) throw e; ctx.log(`${D.name}: ${e.message}`, 'warn'); }
        break;
      }
      if (Date.now() >= end) break;
    }
    let port = null;
    if (navigator.userActivation?.isActive) {
      status(PICK);
      port = await navigator.serial.requestPort({ filters: profile.meta.usb }).catch(() => null);
    }
    if (!port) {
      id('stop').hidden = false;
      try { port = await askPort(`Jetzt bist du dran: auf <b>„Gerät auswählen“</b> klicken. ${PICK} Den Strom nicht abziehen.`); } finally { portDone(); }
    }
    return open(port);
  }

  async function open(port) {
    const transport = profile.transport;
    const link = new WebSerialLink(port, {
      acceptPort: (info) => ours({ getInfo: () => info }), serial: transport.serial, filters: profile.meta.usb, log: ctx.log,
      onNeedPort: () => askPort(U.writing ? `${LOST} Dann auf <b>„Gerät auswählen“</b> klicken. ${PICK}`
        : `Das Gerät hat neu gestartet, der Browser braucht es noch einmal: auf <b>„Gerät auswählen“</b> klicken. ${PICK} Den Strom nicht abziehen.`),
      onPortBack: portDone,
    });
    doing('pruefen', 'Verbinde mit dem Gerät');
    try {
      for (let i = 0; ; i++) { // its driver may still be going in
        try { await link.open(); break; } catch (e) { if (i === 4) throw e; await sleep(2000); }
      }
      U.link = link;
      U.session = transport.protocol.createSession(link, ctx.log, transport);
      U.info = await U.session.deviceInfo({ timeoutMs: transport.timeouts.connect });
      U.profile = profileForDevice(U.info, port.getInfo());
    } catch (e) {
      ctx.log(`${D.name}: ${e.message}`, 'error');
      await link.close().catch(() => {});
      gone();
      throw new Error('Das Gerät antwortet nicht. Andere Programme und Browser-Tabs schließen, die es benutzen, eine Minute warten und nochmal versuchen.');
    }
    ctx.log(`verbunden: ${U.info.firmware || U.info.name} (hw ${U.info.hardware}, sn ${U.info.serial})`);
    if (ready()) return;
    const text = U.profile ? `Angeschlossen ist ${U.profile.meta.name}, nicht ${D.name}. ${ctx.elsewhere(U.profile.meta.id)}` : 'Dieses Gerät wird nicht unterstützt.';
    await close();
    throw Object.assign(new Error(`${text} Es wurde nichts verändert.`), { wrong: true });
  }

  async function prepare() {
    U.ram = !!D.maker;
    await ctx.api(D.maker ? '/api/p1/sky' : '/api/p1/prepare', { body: { board: D.board } });
    await ctx.waitJob(key, 'Hole das Hilfsprogramm von fpvOS', U.step);
  }

  // SteadyDigital, Draco VRX: is the original in the flash the chosen unit's? Only reads, stops when that is not sure (skystock.go).
  // Every way that writes needs it first, whatever USB says: may() stops the others.
  async function original() {
    if (!D.maker) return;
    U.known = false;
    doing('pruefen', 'Prüfe, welches Gerät es ist');
    U.known = (await ctx.api('/api/p1/sky-original', { body: { board: D.board } })).sure === true;
    if (U.link && await ctx.linkGone(U.link)) throw new Error('Das Gerät ist nicht mehr verbunden. Es wurde nichts verändert. Neu verbinden und nochmal versuchen.');
  }

  function may() {
    writes();
    if (D.maker && !U.known) throw new Error('Es ist nicht sicher, welches Gerät angeschlossen ist. Es wurde nichts verändert.');
  }

  // Which ground unit is it? Stops when it says it is another one; the goggles are asked about when they do not say.
  async function unit() {
    if (!D.unit) return;
    doing('pruefen', 'Prüfe, welches Gerät es ist');
    let r;
    try { r = await ctx.api('/api/p1/unit', { body: { board: D.board } }); } catch (e) { throw new Error(`${e.message} Es wurde nichts verändert.`); }
    if (r.sure || !D.tick) return;
    if (!await askTick('Welche Brille ist es?', `<p>Das Gerät verrät nicht, ob es eine VR04 HD, eine VR04 HD Pro oder ein P1 HD VRX ist. Mit dem falschen Paket bleibt der Bildschirm schwarz. Zurück geht es dann unten mit „Zurück auf BETAFPV-Firmware“.</p>`,
      D.tick, 'Trotzdem installieren')) throw cancelled();
    if (await ctx.linkGone(U.link)) throw new Error('Das Gerät ist nicht mehr verbunden. Es wurde nichts verändert. Neu verbinden und nochmal versuchen.');
  }

  // BETAFPV's file could not be downloaded: the user fetches it and picks it here.
  async function askStock(job) {
    const stop = () => { throw new Error('Abgebrochen. Es wurde nichts verändert.'); };
    if (!await ctx.ask('Original-Firmware von BETAFPV', `<p>Der automatische Download hat nicht geklappt. Bitte die Datei selbst laden:</p>
      <p>1. <a href="${job.page}" target="_blank" rel="noopener">support.betafpv.com</a> öffnen und diese Datei laden: <b>${esc(job.result)}</b><br>2. Hier auf „Datei auswählen“ klicken und sie wählen.</p>`, 'Datei auswählen')) stop();
    const f = await new Promise((res) => {
      const inp = Object.assign(document.createElement('input'), { type: 'file', accept: '.img' });
      inp.onchange = () => res(inp.files[0] ?? null);
      inp.oncancel = () => res(null);
      inp.click();
    });
    if (!f) stop();
    await ctx.api(`/api/upload?what=betafpv&board=${D.board}&name=${encodeURIComponent(f.name)}`, { body: f });
  }

  async function openipc(go) {
    await ctx.api('/api/p1/openipc', { body: { board: D.board, go, ...(D.cameras && { cameras: runsWith() }) } });
    return JSON.parse((await ctx.waitJob(key, 'Prüfe das Gerät, ohne etwas zu verändern', U.step)).result);
  }

  // ------------------------------------------------ the air unit's camera --
  const CAMERAS = { sc231ai: 'SC231AI', nt99235: 'NT99235' };
  const WAY_BACK = 'Zurück geht es unten bei „Weitere Möglichkeiten“ mit „Zurück auf BETAFPV-Firmware“.';
  const runsWith = () => U.image?.cameras ?? ['sc231ai'];

  // What the running fpvOS or PandoraOS says, once good() takes the answer or the time is up.
  async function askCamera(limit, good) {
    let last = '';
    for (const end = Date.now() + limit; ;) {
      const r = await ctx.api('/api/p1/camera', { body: { board: D.board } }).catch(() => null);
      if (r?.there) {
        const done = good(r);
        if (done !== null) last = r.camera;
        if (done) return last;
      }
      if (Date.now() > end) return last;
      await sleep(1000);
    }
  }

  // Before anything is written: the camera's name if the unit says it. One the package does not run with ends it here.
  async function camera(d, st) {
    if (!D.cameras) return '';
    let cam = st?.camera;
    if (d.state === 'fpvos') {
      doing('pruefen', 'Sehe nach, welche Kamera verbaut ist');
      cam = await askCamera(10000, () => true);
    }
    // BETAFPV's firmware: only if it matters, Windows may ask for it. Whatever goes wrong there: the question below.
    if (d.state === 'stock' && runsWith().length === 1) {
      doing('pruefen', 'Sehe über das USB-Kabel nach, welche Kamera verbaut ist. Dabei wird auf dem Gerät nichts verändert. Fragt Windows nach der Erlaubnis für die USB-Verbindung: mit „Ja“ bestätigen (blinkt vielleicht nur unten in der Taskleiste). Mit „Nein“ musst du selbst auf der Kamera nachsehen.');
      cam = (await ctx.api('/api/p1/camera', { body: { board: D.board, stock: true } }).catch(() => null))?.camera;
    }
    if (CAMERAS[cam]) {
      if (!runsWith().includes(cam)) throw new Error('Diese Air Unit hat die Kamera NT99235 (Platine M25007). Dieses PandoraOS-Paket kann nur die SC231AI, es gäbe kein Bild und keine Verbindung. Es wurde nichts verändert.');
      return cam;
    }
    if (runsWith().length > 1) return '';
    status('Warte auf deine Antwort');
    if (!await askTick('Welche Kamera hat deine Air Unit?', `<div class="beta"><b>⚠ Dieses Paket geht nur mit der Kamera SC231AI!</b><span>Der Patcher kann nicht erkennen, welche Kamera verbaut ist. Bitte den Aufdruck auf der kleinen Platine hinten an der Kamera ansehen, über dem Stecker des schwarzen Kabels:</span></div>
      <ul><li><b>SMX-231</b>: Das ist die SC231AI, sie geht.</li><li><b>M25007</b>: Das ist die NT99235, sie geht nicht. Bitte abbrechen, es gäbe kein Bild und keine Verbindung.</li><li>Lässt sich der Aufdruck nicht ohne Gewalt ansehen: bitte abbrechen und dieses Paket nicht installieren.</li></ul>`,
    'Ich habe nachgesehen: Hinten an der Kamera steht SMX-231.', 'Weiter')) throw cancelled();
    return '';
  }

  // After installing: a package that names its cameras also writes down which one it found. t0: an answer
  // of a system that has been running since before then is the old one's.
  async function cameraFound(t0, done) {
    doing('pruefen', 'PandoraOS ist installiert. Warte bis zu einer Minute, ob das Gerät die Kamera erkennt. Strom nicht abziehen');
    const cam = await askCamera(65000, (r) => (r.camera && r.up < (Date.now() - t0) / 1000 ? r.camera !== 'none' : null)); // without one it goes on looking
    ctx.log(`${D.name}: Kamera: ${cam || '?'}`);
    if (cam === 'none') status(`⚠ PandoraOS ist installiert, aber das Gerät erkennt keine Kamera. Strom und USB abziehen, das Kamerakabel prüfen und beides wieder anstecken. Bleibt das Bild weg, bitte unter „Weitere Möglichkeiten“ auf „Diagnose speichern“ klicken und die Datei im Discord schicken. ${WAY_BACK}`, 'err');
    else if (!cam) status(`${done} Ob es die Kamera erkennt, ließ sich nicht ablesen.`, 'done');
    else if (runsWith().includes(cam)) status(`${done} Kamera ${CAMERAS[cam]} erkannt.`, 'done');
    else status(`⚠ PandoraOS ist installiert, aber dieses Paket kann die Kamera NT99235 nicht. Es gibt kein Bild und keine Verbindung. ${WAY_BACK}`, 'err');
  }

  const DRIVER = 'Beim ersten Mal fragt Windows nach einem USB-Treiber: mit <b>Ja</b> bestätigen.';
  const LOOK = 'SteadyDigital und Draco VRX sehen mit ihrer Original-Firmware am USB gleich aus. Bitte auf dem Gerät nachsehen, welches es ist.';
  const VIA_RAM = 'Zuerst kommt das Installationsprogramm von fpvOS in den Arbeitsspeicher, das dauert etwa fünf Minuten.';
  const LOOKED = `Ich habe nachgesehen: Es ist ein <b>${D.name}</b>.`;

  // A question whose "yes" needs its tick first.
  async function askTick(title, html, tick, yes) {
    const b = $('ask-yes');
    const asked = ctx.ask(title, `${html}<p><label><input type="checkbox" id="${key}-ok"> ${tick}</label></p>`, yes);
    b.disabled = true;
    id('ok').onchange = (e) => { b.disabled = !e.target.checked; };
    const ok = await asked;
    b.disabled = false;
    return ok;
  }

  // Never on a real unit: said by itself and ticked, before the patcher does anything for it.
  const risk = () => askTick(`Achtung: ${D.name}`, `<div class="beta"><b>⚠ Noch nie auf einem echten Gerät ausprobiert!</b><span>${RISK}</span></div>
      <ul><li>Fällt im falschen Moment der Strom aus, startet das Gerät <b>vielleicht nie mehr</b>.</li>
      <li>Das Gerät an ein Netzteil anschließen, der Strom vom USB-Kabel reicht nicht. Weder Strom noch USB-Kabel abziehen, bis der Patcher fertig ist.</li>
      <li>Ein kaputtes Gerät ersetzt dir niemand.</li></ul>`,
  'Ich habe das gelesen. Das Gerät kann für immer kaputtgehen, und ich mache es auf eigenes Risiko.', 'Weiter');

  // The one question of a run, before anything is written. st: OpenIPC's own check.
  // cam: the camera, if known.
  function confirm(d, st, cam) {
    const facts = (what) => `<p>Gerät: <b>${D.name}</b><br>Erkannt: <b>${what}</b><br>${cam ? `Kamera: <b>${CAMERAS[cam]}</b><br>` : ''}Wird installiert: <b>${esc(U.image.parsed.versionText)}</b></p>`;
    const list = (...l) => `<ul>${l.filter(Boolean).map((t) => `<li>${t}</li>`).join('')}</ul>`;
    const power = 'An externem Strom lassen und nicht abziehen, bis „installiert“ dasteht.';
    const driver = DRIVER;
    const both = D.cameras && !cam && runsWith().length > 1 ? 'Dieses Paket kann beide Kameras, SC231AI (Platine SMX-231) und NT99235 (Platine M25007).' : '';
    const title = `PandoraOS auf ${D.name}?`, BETA = warning(), yes = BETA ? 'Trotzdem installieren' : 'PandoraOS installieren';
    if (st?.switched) {
      return ctx.ask(title, `${BETA}${facts('OpenIPC, schon auf BETAFPV umgestellt')}${list('Der Patcher sagt gleich, wann du Strom und USB kurz abziehen sollst. Sonst an externem Strom lassen.', both, driver)}`, yes);
    }
    if (st) {
      return askTick(title, `<div class="beta"><b>⚠ OpenIPC ist danach weg!</b><span>Auch alle Einstellungen und die Bindung von OpenIPC gehen verloren. Zurück geht es nur, indem du OpenIPC neu installierst.</span></div>
        ${BETA}${facts('OpenIPC')}${list(st.file
    ? `${esc(st.why)} Der Patcher lädt sie bei BETAFPV (<b>${esc(st.file)}</b>), schreibt sie auf den anderen Speicher und prüft sie. Erst dann wird umgestellt. Das dauert ein paar Minuten.`
    : `Auf dem anderen Speicher liegt die BETAFPV-Firmware <b>${esc(st.stock)}</b>, sie wird wieder aktiv.`, both,
  'Eine SD-Karte vorher herausnehmen. Das Gerät an externem Strom lassen und nicht abziehen, bis der Patcher es sagt.', driver)}`,
      'Ich habe verstanden: OpenIPC wird entfernt, und das Gerät kann kaputtgehen.', 'OpenIPC entfernen und PandoraOS installieren');
    }
    const unsure = d.sure ? '' : `Nur weitermachen, wenn wirklich ein <b>${D.name}</b> angesteckt ist. USB verrät es bei diesem Gerät nicht.`;
    if (d.state === 'stock' && D.maker) {
      return askTick(title, `${BETA}${facts(NAME.stock)}${list(LOOK, `${VIA_RAM} Der interne Speicher wird erst beim Installieren verändert.`, driver, power)}`,
      LOOKED, yes);
    }
    if (d.state === 'stock') {
      const sure = (html) => (d.twin ? askTick(title, html, `Ich habe nachgesehen: Es ist ein <b>${D.name}</b>.`, yes) : ctx.ask(title, html, yes));
      return sure(`${BETA}${facts(NAMES.stock)}${list(`Nur mit BETAFPV-Version <b>${D.stock}</b>. Bei einer anderen: <b>abbrechen</b> und erst im Discord melden.`, D.not, both, unsure, 'Der interne Speicher wird erst beim Installieren verändert.', driver, power)}`);
    }
    return ctx.ask(title, `${BETA}${facts(NAMES.fpvos)}${list(D.not, both, power)}<p>${PICK}</p>`, yes);
  }

  // ---------------------------------------------------------- the P1 AIO --
  function confirmAio() {
    return askTick(`PandoraOS auf ${D.name}?`, `${warning()}<p>Gerät: <b>${D.name}</b><br>Erkannt: <b>${NAMES.stock}</b><br>Wird installiert: <b>${esc(U.image.parsed.versionText)}</b></p>
      <ul><li>Nur mit BETAFPV-Version <b>2.1.2</b>, der Patcher prüft das.</li><li>${D.camera}</li>
      <li>Zuerst wird der ganze Speicher des AIO auf dem PC gesichert. Die BETAFPV-Firmware wird nicht überschrieben.</li>
      <li>PandoraOS startet einmal zum Test. Erst wenn das klappt, wird es aktiviert.</li>
      <li>Windows fragt beim ersten Mal zweimal nach: für die USB-Verbindung und für einen USB-Treiber. Beide Male mit <b>Ja</b> bestätigen.</li>
      <li>Das Ganze dauert ungefähr eine Viertelstunde. Den Strom nur abziehen, wenn der Patcher es sagt.</li></ul>`,
    'Ich habe verstanden, dass das AIO dabei kaputtgehen kann.', 'Trotzdem installieren');
  }

  // The patcher knows the factory's password (p1aio.go). Only a unit that refuses it gets here.
  // Kept for this run only; the patcher stores it nowhere.
  async function askPassword(wrong) {
    status('Warte auf deine Antwort');
    const asked = ctx.ask('Kennwort des P1 AIO', `<p>${wrong ? '<b class="bad">Das Kennwort war falsch.</b>' : 'Das AIO nimmt das Werkskennwort von BETAFPV nicht an. Wahrscheinlich wurde es geändert. Bitte dein eigenes eingeben.'}</p>
      <p><label>Root-Kennwort der BETAFPV-Firmware: <input type="password" id="${key}-pw" autocomplete="off" spellcheck="false"></label><br>Der Patcher braucht es für die Verbindung und speichert es nicht.</p>`, 'Weiter');
    const pw = id('pw');
    if (!await asked) throw cancelled();
    if (!pw.value) throw new Error('Ohne das Root-Kennwort geht es nicht weiter. Zum Weitermachen nochmal auf „PandoraOS installieren“ klicken.');
    return pw.value;
  }

  // run.password: the user's own once the unit has asked for it, before that '' for the factory's.
  async function aioStep(what, run) {
    for (;;) {
      try {
        await ctx.api(`/api/p1/aio/${what}`, { body: { password: run.password } });
        return await ctx.waitJob(key, 'Verbinde mit dem Gerät', U.step);
      } catch (e) {
        if (!e.password) throw e;
        run.password = await askPassword(run.password !== '');
      }
    }
  }

  const OFF_ON = 'Jetzt <b>Strom und USB beide abziehen</b>, 10 Sekunden warten und wieder anstecken. Danach geht es von allein weiter.';
  async function offOn(done, want, wrong) {
    const now = await hold(`✔ ${done} ${OFF_ON}`, REPLUG, (s, away) => away && s !== 'none');
    if (now.state !== want) throw new Error(now.state === 'stop' ? now.text : wrong);
  }

  async function runAio(next) {
    const run = { password: '' };
    next();
    await aioStep('install', run);
    next();
    await offOn('Der Testlauf hat geklappt.', 'stock', 'Nach dem Testlauf läuft nicht die BETAFPV-Firmware. Den Strom anlassen und im Discord melden, bevor du weitermachst.');
    next();
    await aioStep('select', run);
    U.switched = true;
    next();
    await offOn('PandoraOS ist aktiviert.', 'fpvos', 'PandoraOS ist nicht gestartet. Läuft die BETAFPV-Firmware, einfach nochmal auf „PandoraOS installieren“ klicken. Ist das Gerät im Lademodus, unten auf „Zurück auf BETAFPV-Firmware“ klicken.');
    next();
    await connect(true);
    if (U.info.firmware !== U.image.parsed.sha256) throw new Error('PandoraOS läuft, meldet aber eine andere Fassung als die installierte. Bitte im Discord melden.');
    status('✔ PandoraOS ist installiert und läuft.', 'done');
    ctx.api('/api/tidy', { method: 'POST' }).catch(() => {});
  }

  async function run() {
    if (!usable()) return;
    if (LOCKED) { status(`✖ ${LOCKED}`, 'err'); return; }
    if (ctx.other(key)) { status('✖ Erst das verbundene Gerät trennen.', 'err'); return; }
    if (!('serial' in navigator)) { status('✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
    U.switched = U.stopped = U.known = false; id('saved').hidden = true;
    ctx.setBusy(true); ctx.render();
    try {
      status('Warte auf deine Antwort'); // an earlier result is not this one's
      if (D.never && !await risk()) throw cancelled();
      step('Zuerst die Firmware, das Gerät bleibt unberührt');
      await load();
      step(null);
      let d = await look();
      if (d.state === 'stop') throw new Error(`${d.text} Es wurde nichts verändert.`);
      if (D.aio && d.state === 'other') throw new Error('Auf dem AIO läuft weder BETAFPV noch PandoraOS, vermutlich OpenIPC. Bitte zuerst mit dem Werkzeug von OpenIPC auf BETAFPV zurückwechseln. Es wurde nichts verändert.');
      if (d.state === 'loader') throw new Error('Das AIO ist im Lademodus. Strom und USB abziehen und wieder anstecken. Kommt es wieder in den Lademodus, unten bei „Weitere Möglichkeiten“ auf „Zurück auf BETAFPV-Firmware“ klicken.');
      if (D.tick && d.state === 'other') throw new Error('Auf der Brille läuft weder BETAFPV noch fpvOS oder PandoraOS, vermutlich OpenIPC. Bitte zuerst auf BETAFPV zurückwechseln. Es wurde nichts verändert.');
      const st = d.state === 'other' ? await openipc(false) : null;
      step(`Erkannt: <b>${NAME[d.state]}</b>`);
      const cam = await camera(d, st);
      status('Warte auf deine Antwort');
      const aio = D.aio && d.state === 'stock';
      if (!await (aio ? confirmAio() : confirm(d, st, cam))) throw cancelled();
      const steps = aio ? ['PandoraOS schreiben und testen', 'Strom aus und wieder an', 'PandoraOS aktivieren', 'Strom aus und wieder an', 'Gerät auswählen'] : [...(d.state === 'other' ? ['OpenIPC entfernen', 'Strom aus und wieder an'] : []), ...(d.state === 'fpvos' ? [] : ['Gerät vorbereiten']), 'Gerät auswählen', 'PandoraOS installieren'];
      let n = 0;
      const next = () => { U.step = { n: n + 1, of: steps.length, name: T(steps[n]) }; step(`Erkannt: <b>${NAME[d.state]}</b> · Schritt ${n + 1}/${steps.length}: <b>${steps[n++]}</b>`); };
      if (aio) { await runAio(next); return; }
      if (st) {
        next();
        if (!st.switched) {
          try { await openipc(true); } catch (e) {
            if (!e.betafpv) throw e;
            await askStock(e.betafpv);
            await openipc(true);
          }
        }
        U.switched = true;
        next();
        const now = await hold((s, away) => (away && s === 'other'
          ? 'Es läuft noch OpenIPC. <b>Strom und USB beide abziehen</b>, 10 Sekunden warten und wieder anstecken. Bleibt es dabei, bitte im Discord melden.'
          : '✔ OpenIPC ist entfernt. Jetzt <b>Strom und USB abziehen</b>, 10 Sekunden warten und wieder anstecken. Danach geht es von allein weiter.'), REPLUG,
        (s, away) => s === 'stock' || away && (s === 'fpvos' || s === 'stop'));
        if (now.state === 'stop') throw new Error(now.text);
        if (now.state !== 'stock') throw new Error('Nach dem Neustart läuft nicht die BETAFPV-Firmware. Den Strom anlassen und im Discord melden, bevor du weitermachst.');
      }
      if (d.state !== 'fpvos') { next(); await prepare(); await original(); }
      next();
      await connect(d.state !== 'fpvos');
      if (d.state === 'fpvos') await original(); // after the choice of the port, which needs the fresh click
      await unit();
      if (backFirst(D, U.info, U.image)) { // an installer that no longer takes the package's format
        steps.splice(n, 0, BACK, 'Gerät vorbereiten', 'Gerät auswählen');
        next();
        await viaStock(next);
      }
      if (D.bridge && !U.info.tree) { // an installer older than the package
        const image = await takeBridge();
        steps.splice(n, 0, 'Zwischenschritt installieren');
        next();
        await flash(image);
      }
      next();
      await flash();
    } catch (e) {
      if (e.cancel) status(e.message);
      else { status(`✖ ${esc(e.message)}`, 'err'); ctx.log(`${D.name}: ${e.message}`, 'error'); }
    } finally { await end(); }
  }

  // fpvOS 2026.12 on the unit: over BETAFPV's firmware on the other bank, whose way in takes the package. Both
  // banks stay whole until the last installer writes, so a run cut short is simply started again.
  async function viaStock(next) {
    status('Warte auf deine Antwort');
    if (!await ctx.ask(`PandoraOS auf ${D.name}?`, `<p>Auf dem Gerät läuft ein neueres fpvOS, das PandoraOS nicht direkt annimmt. Der Patcher schaltet es deshalb zuerst auf die BETAFPV-Firmware um und installiert PandoraOS von dort. Das macht er alles selbst, fpvOS wird dabei ersetzt.</p>
      <ul><li>Beim ersten Mal fragt Windows nach einem USB-Treiber: mit <b>Ja</b> bestätigen.</li><li>An externem Strom lassen und nicht abziehen, bis „installiert“ dasteht.</li></ul>`, 'Weiter')) throw cancelled();
    if (await ctx.linkGone(U.link)) throw new Error('Das Gerät ist nicht mehr verbunden. Es wurde nichts verändert. Neu verbinden und nochmal versuchen.');
    await switchBack();
    await close();
    const now = await hold('Schalte auf die BETAFPV-Firmware um, Strom nicht abziehen', WAIT, (s, away) => s === 'stock' || away && (s === 'fpvos' || s === 'stop')).catch((e) => {
      throw e.late ? new Error('Nach dem Umschalten ist das Gerät nicht wieder am USB aufgetaucht. PandoraOS ist noch nicht installiert, die BETAFPV-Firmware bleibt drauf. Jetzt USB und Strom abziehen, 10 Sekunden warten, beides wieder anstecken und nochmal auf „PandoraOS installieren“ klicken.') : e;
    });
    if (now.state === 'stop') throw new Error(now.text);
    if (now.state !== 'stock') throw new Error('Nach dem Neustart läuft nicht die BETAFPV-Firmware. Den Strom anlassen und im Discord melden, bevor du weitermachst.');
    next();
    await prepare();
    next();
    await connect(true);
    await unit();
  }

  // The updater on the unit chooses the other bank, with the maker's firmware, and restarts.
  async function switchBack() {
    may();
    doing('schreiben', D.maker ? 'Schalte auf die Original-Firmware um, Strom nicht abziehen' : 'Schalte auf die BETAFPV-Firmware um, Strom nicht abziehen');
    let r;
    try { r = await U.profile.transport.protocol.deviceMode(U.session, 'stock'); } catch (e) {
      if (e instanceof LinkLostError) throw new Error('Die USB-Verbindung ist abgerissen, bevor das Gerät geantwortet hat. Ob es umgeschaltet hat, ist nicht sicher: Strom anlassen, eine Minute warten und nachsehen, welche Firmware startet.');
      throw e;
    }
    if (r.status !== 0) throw new Error(`Das Gerät lehnt ab: ${say(r.detail) || r.status}`);
  }

  async function end() {
    U.step = null;
    portDone();
    step(null);
    await close();
    ctx.setBusy(false); ctx.render();
  }

  async function flash(bridge) {
    may();
    const image = bridge ?? U.image;
    const p = evaluateSelection({ info: U.info, profile: U.profile, image });
    if (!p.canFlash) throw new Error(`${p.issues.filter((i) => i.level === 'error').map((i) => say(i.text)).join(' ') || 'Nicht flashbar.'} Es wurde nichts verändert.`);
    const t0 = Date.now();
    let seen = null;
    const watch = (stage, frac) => { // the cable is out while it writes: say so at once, not after 10 s
      U.writing = stage === 'install' || stage === 'upload' && frac > 0.799;
      const c = U.link?.closed;
      if (!c || c === seen) return;
      seen = c;
      c.then(() => { if (seen === c && U.writing) status(LOST); });
    };
    try {
      await flashFirmware(U.session, U.profile, image, {
        info: U.info, usbInfo: U.link.port.getInfo(), unlock: false, log: ctx.log,
        progress: ({ stage, frac, text }) => {
          if (bridge && stage === 'done') return; // the package itself follows
          watch(stage, frac);
          if (id('reselect').hidden) ctx.show(key, { art: ARTS[stage] ?? 'laden', frac, step: U.step, text: `${STAGES[stage] ?? esc(say(text ?? stage))}${frac == null ? '' : `: ${Math.round(frac * 100)} %`}` });
        },
      });
    } catch (e) {
      const why = D.maker && layoutRefusal(D.board, e.message, U.known);
      if (why) {
        let more = '';
        if (key === 'draco' && (U.known || /partition layout/.test(e.message))) {
          try { more = ` ${await diagnose(e.message)}`; } catch (x) {
            ctx.log(`${D.name}: ${x.message}`, 'warn');
            if (x.again) throw new Error(`${x.message} ${AGAIN} ${why}`); // before the advice to unplug it
          }
        }
        throw new Error(why + more);
      }
      U.ram = false; // part of it may be written
      throw new Error(`Das Installieren ist abgebrochen. Den Strom nicht abziehen, solange das Gerät noch arbeitet. Eine Minute warten, dann nochmal auf „PandoraOS installieren“ klicken. Startet es nicht mehr: nichts weiter versuchen und im Discord melden. Meldung: ${say(e.message)}`);
    } finally { U.writing = false; seen = null; }
    if (bridge) { U.info = await U.session.deviceInfo({ timeoutMs: 15000 }); return; } // the unit waits for the rest, still connected
    U.ram = false;
    const done = `✔ PandoraOS ist installiert (${Math.round((Date.now() - t0) / 1000)} s). Das Gerät startet jetzt damit.`;
    status(done, 'done');
    ctx.api('/api/tidy', { method: 'POST' }).catch(() => {}); // old images go, the two newest stay
    if (D.cameras && image.cameras) await cameraFound(t0, done);
  }

  // Loaded into the unit's memory only for the diagnosis: the same check by eye as before installing.
  const confirmDiag = (d) => {
    if (LIVE) return ctx.ask('Diagnose speichern', `<p>${READS}</p>`, 'Weiter');
    const text = '<p>Der Patcher liest nur, wie der Speicher aufgeteilt ist. Es wird nichts verändert.</p>';
    if (d.state !== 'stock') return ctx.ask('Diagnose speichern', text, 'Weiter');
    return askTick('Diagnose speichern', `${text}<ul><li>${LOOK}</li><li>${VIA_RAM}</li><li>${DRIVER}</li></ul>`, LOOKED, 'Weiter');
  };

  // Draco VRX, SteadyDigital: why the installer refuses the unit (dracodiag.go). Only reads, on every way. The program
  // writes the file, for the user to send; the browser only if that fails. Returns the sentence that says where it is.
  // LIVE: state and logs of the running PandoraOS instead, without a word written on the unit either.
  async function diagnose(said) {
    doing('pruefen', LIVE ? 'Lese Zustand und Protokolle. Das kann einige Minuten dauern' : 'Lese den Speicherplan, es wird nichts verändert');
    let r;
    try { r = await (LIVE ? ctx.api('/api/p1/diag', { body: { board: D.board } }) : ctx.api('/api/p1/draco-diag', { body: { said, board: D.board } })); } catch (e) { throw Object.assign(e, { again: /^Die Diagnose hat nicht geklappt/.test(e.message) }); }
    const part = r.part ? ` ${PART}` : '';
    if (r.path) {
      id('path').textContent = r.path;
      id('saved').hidden = false;
      return SAVED + part;
    }
    const url = URL.createObjectURL(new Blob([r.text], { type: 'text/plain' }));
    Object.assign(document.createElement('a'), { href: url, download: r.name }).click();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
    return DOWNLOADED + part;
  }

  async function runDiag() {
    if (!usable()) return;
    if (ctx.other(key)) { status('✖ Erst das verbundene Gerät trennen.', 'err'); return; }
    U.switched = U.stopped = U.known = false; id('saved').hidden = true;
    ctx.setBusy(true); ctx.render();
    let loaded = false; // now or by an earlier click: without power the original firmware is back
    try {
      const d = await look();
      if (d.state === 'stop') throw new Error(`${d.text} Es wurde nichts verändert.`);
      if (LIVE && d.state !== 'fpvos') throw new Error('Auf dem Gerät läuft kein PandoraOS, nur damit geht diese Diagnose. An Firmware und Einstellungen wurde nichts verändert.');
      if (!await confirmDiag(d)) throw cancelled();
      if (d.state === 'stock') await prepare(); // fpvOS's installer, into the unit's memory only
      loaded = U.ram;
      const saved = await diagnose('');
      status(`✔ ${saved}${loaded ? ` ${TO_STOCK}` : ''}`, 'done');
    } catch (e) {
      if (LIVE) e.message = e.message.replace('Es wurde nichts verändert.', SAME);
      if (e.cancel) status(e.message);
      else { status(`✖ ${esc(e.message)}${e.again ? ` ${AGAIN}` : ''}${loaded ? ` ${e.again ? AGAIN_NOT : TO_STOCK}` : ''}`, 'err'); ctx.log(`${D.name}: ${e.message}`, 'error'); }
    } finally { await end(); }
  }

  async function toStock() {
    if (!usable()) return;
    if (ctx.other(key)) { status('✖ Erst das verbundene Gerät trennen.', 'err'); return; }
    if (!('serial' in navigator)) { status('✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
    U.switched = U.stopped = U.known = false; id('saved').hidden = true;
    ctx.setBusy(true); ctx.render();
    try {
      const d = await look();
      if (d.state === 'stop') throw new Error(`${d.text} Es wurde nichts verändert.`);
      if (d.state === 'other') throw new Error('Auf dem Gerät läuft weder fpvOS noch PandoraOS, nur damit geht dieser Knopf. Es wurde nichts verändert.');
      if (D.aio && d.state === 'stock') { status('✔ Auf dem AIO läuft schon die BETAFPV-Firmware, es gibt nichts umzuschalten.', 'done'); return; }
      if (D.maker && d.state === 'stock') { status('✔ Auf dem Gerät läuft schon die Original-Firmware, es gibt nichts umzuschalten.', 'done'); return; }
      if (d.state === 'loader') {
        if (!await ctx.ask('Zurück auf BETAFPV-Firmware?', `<p>Das AIO ist im Lademodus. Der Patcher löscht jetzt den Startdatensatz von PandoraOS, danach startet wieder die BETAFPV-Firmware. Vorher prüft er, dass deren eigener Startdatensatz in Ordnung ist.</p>
          <p>Beim ersten Mal fragt Windows nach einem USB-Treiber: mit <b>Ja</b> bestätigen.</p>`, 'Umschalten')) throw cancelled();
        await ctx.api('/api/p1/aio/rescue', { body: {} });
        const none = (await ctx.waitJob(key, 'Verbinde mit dem Lademodus')).result === 'none';
        status(none ? '✔ Auf dem AIO ist nur die BETAFPV-Firmware aktiv, es gab nichts zu löschen. Strom und USB abziehen und wieder anstecken.'
          : '✔ Erledigt. Strom und USB abziehen und wieder anstecken, dann startet die BETAFPV-Firmware.', 'done');
        return;
      }
      const on = d.state === 'stock';
      if (!await ctx.ask(`${BACK}?`, on
        ? '<p>Auf dem Gerät läuft gerade schon die Original-Firmware von BETAFPV. Weitermachen ist nur nötig, wenn PandoraOS nicht mehr richtig startet und das Gerät von selbst auf BETAFPV zurückgefallen ist: Der Patcher stellt es dann fest auf BETAFPV um.</p>'
        : `<p>Das Gerät startet die Original-Firmware, die auf seinem zweiten Speicher liegt. PandoraOS bleibt installiert, startet aber erst wieder, wenn du es hier neu installierst.</p>${D.maker ? '<p>⚠ Das Gerät an ein Netzteil anschließen und nichts abziehen. Fällt genau beim Umschalten der Strom aus, startet es vielleicht nie mehr.</p>' : ''}<p>${PICK}</p>`, 'Umschalten')) throw cancelled();
      if (on) await prepare();
      await connect(on);
      await original();
      await switchBack();
      status(D.maker ? '✔ Das Gerät startet jetzt die Original-Firmware.' : '✔ Das Gerät startet jetzt die BETAFPV-Firmware.', 'done');
    } catch (e) {
      if (e.cancel) status(e.message);
      else status(`✖ ${esc(e.message)}`, 'err');
    } finally { await end(); }
  }

  const busyNow = () => { if (usable()) return false; if (!ctx.locked()) ctx.log('Erst wenn der Vorgang fertig ist.', 'warn'); return true; };
  id('own').onclick = () => { if (!busyNow()) id('file').click(); };
  id('file').onchange = async (e) => { const f = e.target.files[0]; e.target.value = ''; if (f && usable()) await openFile(f); };
  id('reselect').onclick = async () => {
    const port = await navigator.serial.requestPort({ filters: profile.meta.usb }).catch(() => null);
    if (!port || !U.portRequest) return; // the list closed without a choice: the button stays
    const take = U.portRequest;
    portDone();
    take(port);
  };
  id('stop').onclick = () => { U.stopped = true; U.stop?.(cancelled()); };
  // another version chosen: the own file is off the table
  id('ver').onchange = (e) => { if (e.target.value === 'own') return; U.own = ''; ctx.pick(D.board, e.target.value); firmware(''); };
  id('go').onclick = run;
  id('stock').onclick = toStock;
  if (id('diag')) id('diag').onclick = runDiag;
  id('folder').onclick = () => ctx.api('/api/p1/diag-folder', { method: 'POST' }).catch(() => {});
  firmware();

  return {
    close, linked: () => !!U.link,
    render() {
      if (!ctx.busy()) { if (!U.own && U.built && U.built !== want()) { U.image = null; U.built = ''; } if (id('ver')) firmware(); }
      const off = ctx.locked() || ctx.busy();
      id('stock').disabled = off;
      if (id('diag')) id('diag').disabled = off;
      id('own').disabled = id('go').disabled = id('ver').disabled = off || !!LOCKED;
      id('stop').disabled = id('reselect').disabled = false;
    },
  };
}
