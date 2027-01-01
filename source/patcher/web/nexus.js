// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// Caddx Nexus X5 / X5S (the "Nexus 5XS AIO"), a beta: PandoraOS for its video part
// over USB. The flight controller on the same board is only ever asked which one it
// is (fcread.js), before the first installation. Everything goes through the fpvOS
// Flasher's code with a profile of its own (fpvos/devices/ascent-nexus.js):
//   install, update  -> our image, built and checked by the program (nexus.go)
//   back             -> the other bank if Caddx's firmware is still there, else Caddx's image
//   rescue           -> Caddx's image again, whatever runs, as long as the unit answers
// A new firmware starts on trial: only when the patcher finds the unit again does it
// stay. So after an installation the unit must have answered with its new version.
import { WebSerialLink } from './fpvos/transports/web-serial.js';
import { LinkLostError, TimeoutError } from './fpvos/transports/ascent.js';
import { getProfile, profileForDevice, leftInUpdateMode } from './fpvos/devices/index.js';
import { prepareFirmware, evaluateSelection, flashFirmware } from './fpvos/flasher.js';
import { FC_USB, readFC } from './fcread.js';
import { OPENIPC, nameFor, runsOpenIPC, unknownNexus } from './airguard.js';
import { T } from './i18n.js';
import { D as say } from './fpvos_de.js';

const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const KEY = 'nexus';
const NEWEST = [18, 21, 18];  // Caddx's firmware the image was made for; its updater takes nothing older than what it runs
const PICK = 'Der Browser zeigt eine Liste: dort das Gerät anklicken und auf „Verbinden“ drücken.';
const STAGES = { clean: 'Starte das Installationsprogramm auf dem Gerät', restart: 'Das Gerät startet neu, danach wird die Installation geprüft', done: 'Fertig' };
const ARTS = { clean: 'laden', upload: 'laden', install: 'schreiben', restart: 'pruefen', done: 'pruefen' };
const KEEP = 'Der Videosender schreibt vielleicht noch: 15 Minuten am Strom lassen und nichts abziehen, dann neu verbinden und nochmal versuchen. Klappt das nicht: Strom anlassen und im Discord melden.';
const WRITES = 'Der Videosender schreibt noch. 15 Minuten am Strom lassen und nichts abziehen, dann neu verbinden.';
const NOTHING = ' Es wurde nichts verändert.';
const isWriting = (info) => /^(installer starting|checking the image|selecting bank|writing |switching to bank|installed in bank)/.test(info?.detail ?? '');

// ctx: what the page shares, as for the P1 (p1.js), and mark, unmark, marked (is something perhaps half written?)
export function makeNexus(root, ctx) {
  const profile = getProfile('ascent-nexus');
  const U = { link: null, session: null, info: null, fc: null, fcNo: '', portRequest: null, writing: false };
  const id = (n) => $(`${KEY}-${n}`);
  const status = (text, kind) => ctx.status(KEY, text, kind);
  const doing = (art, text) => ctx.show(KEY, { art, text });
  root.innerHTML = T(`
    <p class="sub">Installiert PandoraOS per USB-Kabel auf dem Videosender des Nexus X5 oder X5S. Die Flugsteuerung wird nur gelesen, nie beschrieben. Betaflight und deine Einstellungen dort bleiben, wie sie sind.</p>
    <div class="hint">⚠ <b>Propeller abnehmen</b>, Antenne anstecken und den Nexus kühlen, zum Beispiel mit einem Lüfter.</div>
    <div class="beta" id="nexus-keep" hidden><b>⚠ Den Nexus nicht vom Strom nehmen!</b><span>Von diesem PC aus wurde eine Installation begonnen, und bisher ist nicht sicher, ob sie fertig geworden ist. Der Hinweis verschwindet, sobald eine Installation geklappt hat.</span></div>
    <div class="row"><span class="lbl">Firmware</span><select id="nexus-ver" title="Version"></select><div class="sub" id="nexus-fw" style="margin:6px 0 0"></div></div>
    <div class="row"><span class="lbl">Flugsteuerung</span><div class="line"><div class="unit" id="nexus-fc" style="flex:1"></div><button class="btn ghost small" id="nexus-fcgo">X5 oder X5S erkennen</button></div></div>
    <div class="row"><span class="lbl">Videosender</span><div class="line"><div class="unit" id="nexus-unit" style="flex:1"></div><button class="btn ghost small" id="nexus-connect">Verbinden</button></div></div>
    <button class="btn big" id="nexus-go" disabled>PandoraOS installieren</button>
    <div class="status" id="nexus-status">Bereit.</div>
    <div class="bar" id="nexus-bar" hidden><i></i></div>
    <div class="line" style="margin-top:10px"><button class="btn" id="nexus-reselect" hidden>Gerät auswählen</button></div>
    <details><summary>Weitere Möglichkeiten</summary>
      <div class="line" style="margin:10px 0;flex-wrap:wrap"><button class="btn ghost small" id="nexus-stock">Zurück auf Caddx-Firmware</button>
      <button class="btn ghost small" id="nexus-rescue">Retten: Caddx-Firmware neu aufspielen</button></div>
      <p class="sub">Retten geht, solange sich der Videosender noch über USB verbinden lässt.</p>
      <input type="file" id="nexus-file" accept=".zip" hidden><ul class="checks" id="nexus-checks"><li>Noch keine Firmware geprüft.</li></ul></details>`);

  const usable = () => !ctx.locked() && !ctx.busy();
  const runs = () => !!U.info && profile.meta.describe(U.info).fpvos;
  const serial = () => {
    if ('serial' in navigator) return true;
    status('✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err');
    return false;
  };
  const refused = () => (unknownNexus(U.info) ? `✖ ${esc(unknownNexus(U.info))}` : '');
  const wait = (label) => ctx.waitJob(KEY, label);

  // ----------------------------------------------------- flight controller --
  async function fc() {
    if (!usable() || !serial()) return;
    let port;
    status(PICK);
    try { port = await navigator.serial.requestPort({ filters: FC_USB }); } catch { status('Keine Flugsteuerung gewählt. Steht sie nicht in der Liste: USB-Kabel prüfen, neu einstecken und im Zweifel im Discord melden.'); return; }
    ctx.setBusy(true); ctx.render();
    U.fc = null; U.fcNo = '';
    try {
      doing('pruefen', 'Lese die Flugsteuerung, ohne etwas zu verändern');
      U.fc = await readFC(port, ctx.log);
      if (refused()) status(refused(), 'err');
      else status(`Erkannt: <b>Nexus ${U.fc.model}</b>. Jetzt den Videosender verbinden.`, 'done');
    } catch (e) {
      ctx.log(`FC: ${e.message}`, 'warn');
      U.fcNo = e.fc ? e.message : 'Die Flugsteuerung antwortet nicht. Betaflight Configurator schließen, neu einstecken und nochmal versuchen.';
      status(`✖ ${esc(U.fcNo)}${e.fc ? ' So wird nichts installiert. Bitte im Discord melden.' : ''}`, 'err');
    }
    ctx.setBusy(false); ctx.render();
  }

  // ------------------------------------------------------------ video part --
  async function close() {
    const l = U.link;
    U.link = U.session = U.info = null;
    await l?.close().catch(() => {});
  }
  function askPort() {
    id('reselect').hidden = false;
    status(`Das Gerät hat neu gestartet, der Browser braucht es noch einmal: auf <b>„Gerät auswählen“</b> klicken. ${PICK} Den Strom nicht abziehen.`);
    return new Promise((res) => { U.portRequest = res; });
  }
  function portDone() { id('reselect').hidden = true; U.portRequest = null; }
  const ours = (i) => profile.meta.usb.some((u) => u.usbVendorId === i.usbVendorId && u.usbProductId === i.usbProductId);

  async function connect() {
    if (!usable()) return;
    if (U.link) { await close(); status('Bereit.'); ctx.render(); return; }
    if (ctx.other(KEY)) { status('✖ Erst das verbundene Gerät trennen.', 'err'); return; }
    if (!serial()) return;
    let port;
    status(PICK);
    try { port = await navigator.serial.requestPort({ filters: profile.meta.usb }); } catch { status('Bereit.'); return; }
    ctx.setBusy(true); ctx.render();
    try { await open(port); if (refused()) status(refused(), 'err'); else status('Videosender verbunden.', 'done'); } catch (e) {
      await close();
      status(`✖ ${esc(e.message)}`, 'err');
    }
    ctx.setBusy(false); ctx.render();
  }

  async function open(port) {
    const t = profile.transport;
    const link = new WebSerialLink(port, { acceptPort: ours, serial: t.serial, filters: profile.meta.usb, log: ctx.log, onNeedPort: askPort, onPortBack: portDone });
    doing('pruefen', 'Verbinde mit dem Gerät');
    try { await link.open(); } catch (e) { ctx.log(e.message, 'warn'); throw new Error('Der Anschluss lässt sich nicht öffnen. Andere Programme schließen, die das Gerät benutzen, und nochmal versuchen.'); }
    U.link = link;
    U.session = t.protocol.createSession(link, ctx.log, t);
    let info;
    try { info = await U.session.deviceInfo({ timeoutMs: t.timeouts.connect ?? 6000 }); } catch (e) {
      ctx.log(`Nexus: ${e.message}`, 'error');
      throw new Error('Das Gerät antwortet nicht. Ein paar Sekunden warten, bis es gestartet ist, dann neu verbinden.' + (ctx.marked(KEY) ? ` ${KEEP}` : ''));
    }
    ctx.log(`verbunden: ${info.name} ${info.firmware} (hw ${info.hardware}, sn ${info.serial}, ${info.sdk || '-'}, ${info.detail})`);
    if (leftInUpdateMode(info, port.getInfo())) {
      throw new Error(ctx.marked(KEY) ? KEEP : 'Das Gerät ist noch im Update-Modus eines früheren Versuchs. USB und Strom abziehen, wieder anstecken, dann neu verbinden.');
    }
    if (await runsOpenIPC(U.session, info)) throw new Error(OPENIPC);
    const p = profileForDevice(info, port.getInfo());
    if (p !== profile) throw new Error(`${p ? `Angeschlossen ist ${p.meta.name}, nicht ${profile.meta.name}. Oben das richtige Gerät auswählen.` : 'Dieses Gerät wird nicht unterstützt.'}${NOTHING}`);
    const v = info.firmware.match(/(\d+)_(\d+)_(\d+)$/).slice(1).map(Number);
    if (v[0] !== NEWEST[0] || v[1] !== NEWEST[1] || v[2] < 17 || v[2] > NEWEST[2]) {
      throw new Error(`Auf dem Gerät läuft Caddx ${v.join('.')}. Der Patcher kennt für den Nexus nur 18.21.17 und 18.21.18. Es wurde nichts verändert.`);
    }
    if (isWriting(info)) { await ctx.mark(KEY, true).catch(() => {}); throw new Error(WRITES); }
    U.info = info;
    await ctx.unmark(KEY); await ctx.unmark('nexus-sends'); // started normally from its flash
    watch();
  }
  // Tells when the connection ends. render() calls it too: after an operation it is a new one, or it ended meanwhile.
  function watch() {
    const link = U.link, c = link?.closed;
    if (!c || U.watched === c) return;
    U.watched = c;
    c.then(() => {
      if (U.watched === c) U.watched = null;
      if (U.link !== link || link.closed !== c || ctx.busy()) return;
      close();
      if (!/\b(?:err|done)\b/.test(id('status').className)) status('Das Gerät ist nicht mehr verbunden.'); // a result or an error stays
      ctx.render();
    });
  }

  // ------------------------------------------------------------- the image --
  async function askZip(page) {
    if (!await ctx.ask('Original-Firmware von Caddx', `<p>Der automatische Download hat nicht geklappt. Bitte die ZIP selbst laden:</p>
      <p>1. Im <a href="${page}" target="_blank" rel="noopener">Caddx-Wiki › Ascent HD Firmware</a> bei <b>V18.21.18</b> auf „Click to Download“ klicken.<br>2. Hier „ZIP auswählen“ klicken und die geladene ZIP wählen (nicht entpacken).</p>`, 'ZIP auswählen')) throw new Error('Ohne die Caddx-Firmware kann der Patcher PandoraOS nicht zusammenbauen.');
    const f = await new Promise((res) => {
      const i = id('file');
      i.value = '';
      i.onchange = () => res(i.files[0] ?? null);
      i.oncancel = () => res(null);
      i.click();
    });
    if (!f) throw new Error('Keine Datei gewählt.');
    doing('pruefen', `Prüfe ${esc(f.name)} …`);
    await ctx.api(`/api/upload?what=nexus&name=${encodeURIComponent(f.name)}`, { body: f });
  }

  // body: { tag, file } or { stock: true }. The program builds and checks, then hands it over.
  async function image(body) {
    for (let i = 0; ; i++) {
      await ctx.api('/api/nexus/build', { body });
      try { await wait('Lade PandoraOS für den Nexus'); break; } catch (e) {
        if (!e.nexus || i > 2) throw e;
        await askZip(e.nexus);
      }
    }
    doing('pruefen', 'Prüfe die fertige Firmware');
    const v = await ctx.api('/api/nexus/check');
    id('checks').innerHTML = T(v.checks.map((c) => `<li><b class="${c.ok ? 'ok' : 'bad'}">${c.ok ? '✔' : '✖'}</b><span><b style="width:auto">${c.name}:</b> ${c.text}</span></li>`).join(''));
    if (!v.ok || !v.app) throw new Error('Brick-Schutz: dieses Image wird nicht geflasht');
    const r = await ctx.api('/api/nexus/firmware', { raw: true });
    const img = await prepareFirmware(new File([await r.blob()], r.headers.get('X-File-Name')), { profile });
    if (img.md5 !== v.md5) throw new Error(`Die Datei ist beschädigt.${NOTHING}`);
    if (img.parsed.sections.some((s) => s.upgrade && (s.name === 'boot' || s.name === 'env'))) throw new Error('Brick-Schutz: dieses Image wird nicht geflasht');
    img.parsed.profileId = profile.meta.id; // the program has checked that it is the Nexus's
    img.app = v.app;
    return img;
  }

  const appName = (a) => (a === 'caddx' ? 'Caddx-Firmware' : a);
  const says = (info) => (profile.meta.describe(info).fpvos ? (info.sdk ?? '').trim() : 'caddx');

  async function flash(img) {
    if (img.app !== 'caddx' && refused()) throw new Error(esc(unknownNexus(U.info)));
    const plan = evaluateSelection({ info: U.info, profile, image: img });
    if (!plan.canFlash) throw new Error(`${plan.issues.filter((i) => i.level === 'error').map((i) => say(i.text)).join(' ') || 'Nicht flashbar.'}${NOTHING}`);
    const t0 = Date.now(), held = ctx.marked(KEY);
    let noted = null, after = null;
    const note = (u) => ctx.mark(u, true);
    await note('nexus-sends'); // cannot be noted: nothing is started
    U.writing = false;
    nameFor(U.info, img);
    try {
      after = await flashFirmware(U.session, profile, img, {
        info: U.info, usbInfo: U.link.port.getInfo(), unlock: false, log: ctx.log,
        progress: ({ stage, frac, text }) => {
          if (stage === 'install' || frac > 0.6) noted ??= note(KEY).catch((e) => ctx.log(e.message, 'warn'));
          if (stage === 'install' || frac > 0.799) U.writing = true;
          if (!id('reselect').hidden) return;
          const what = esc(appName(img.app));
          const t = stage === 'upload' ? `Übertrage auf den Videosender: ${what}` : stage === 'install' ? `Schreibe auf den Videosender, Strom nicht abziehen: ${what}` : STAGES[stage] ?? esc(say(text ?? stage));
          ctx.show(KEY, { art: ARTS[stage] ?? 'laden', frac, text: `${t}${frac == null ? '' : `: ${Math.round(frac * 100)} %`}` });
        },
      });
    } catch (e) {
      await noted;
      if (!U.writing && !held) await ctx.unmark(KEY);
      throw new Error(`${say(e.message).replace(/([^.!?。])$/, "$1.")} ${U.writing || held ? KEEP : 'Installiert wurde noch nichts. USB und Strom abziehen, wieder anstecken, neu verbinden und nochmal versuchen.'}`);
    } finally { U.writing = false; portDone(); }
    await noted;
    ctx.api('/api/tidy', { method: 'POST' }).catch(() => {});
    const want = img.app, secs = Math.round((Date.now() - t0) / 1000);
    ctx.log(after ? `Nexus: ${after.sdk || '-'}, ${after.detail}` : 'Nexus: -');
    if (!after) throw new Error(`Nicht bestätigt: Der Videosender hat sich nach dem Schreiben nicht wieder gemeldet. Bitte jetzt neu verbinden, sonst startet beim nächsten Mal wieder die alte Firmware.`);
    if (isWriting(after)) throw new Error(WRITES);
    U.info = after;
    await ctx.unmark(KEY); await ctx.unmark('nexus-sends');
    if (says(after) !== want) throw new Error(`Nicht installiert. Erwartet: <b>${esc(appName(want))}</b>, gemeldet: <b>${esc(appName(says(after)) || '?')}</b>. Bitte nochmal versuchen.`);
    status(`✔ Fertig in ${secs} s. Der Videosender meldet jetzt <b>${esc(appName(want))}</b>.`, 'done');
  }

  // A run on the connected unit: f does it, everything that goes wrong ends here.
  async function run(f) {
    if (!usable() || !U.link || !U.info) return;
    const link = U.link;
    ctx.setBusy(true); ctx.render();
    try {
      await f(async () => { if (U.link !== link || await ctx.linkGone(link)) throw new Error(`Das Gerät ist nicht mehr verbunden.${NOTHING}`); });
    } catch (e) {
      if (e.cancel) status(e.message);
      else { status(`✖ ${e.message}`, 'err'); ctx.log(`Nexus: ${e.message}`, 'error'); }
    } finally {
      portDone();
      ctx.setBusy(false);
      if (!U.link?.writer) await close();
      ctx.render();
    }
  }
  const cancel = () => { throw Object.assign(new Error(`Abgebrochen.${NOTHING}`), { cancel: true }); };
  const RISK = '<div class="beta"><b>⚠ BETA: Das Gerät kann dabei kaputtgehen!</b><span>Auf einem echten Nexus X5S hat PandoraOS bisher keine Funkverbindung bekommen. Trotz sorgfältiger Vorbereitung kann der Videosender danach nicht mehr starten (Brick). Du machst das auf eigenes Risiko.</span></div>';
  const RULES = '<ul><li>Der Bootlader und die Flugsteuerung bleiben unberührt.</li><li>Startet die neue Firmware nicht richtig, kommt nach dem nächsten Einschalten die alte zurück. Erst wenn der Patcher den Videosender danach wiederfindet, bleibt die neue.</li><li>Strom und USB nicht abziehen, bis „Fertig“ dasteht.</li></ul>';

  const install = () => run(async (still) => {
    if (refused()) throw new Error(esc(unknownNexus(U.info)));
    if (!runs() && !U.fc) throw new Error('Erst bei „Flugsteuerung“ auf „X5 oder X5S erkennen“ klicken.');
    const o = ctx.chosen();
    if (!o) throw new Error(ctx.offline() ? 'GitHub ist nicht erreichbar. Internetverbindung prüfen und den Patcher neu starten.' : 'PandoraOS für den Nexus ist noch nicht verfügbar. Sobald es eine Beta gibt, erscheint sie hier von allein.');
    const img = await image({ tag: o.tag, file: o.file });
    if (img.app === 'caddx') throw new Error('Brick-Schutz: dieses Image wird nicht geflasht');
    await still();
    status('Warte auf deine Antwort');
    if (!await ctx.ask('PandoraOS auf den Nexus?', `${RISK}<p>Gerät: <b>Caddx Nexus ${U.fc ? U.fc.model : 'X5 / X5S'}</b><br>Jetzt darauf: <b>${esc(appName(says(U.info)) || '?')}</b><br>Wird installiert: <b>${esc(img.app)}</b></p>${RULES}`, 'Trotzdem installieren')) cancel();
    await still();
    await flash(img);
  });

  // Caddx's image, whatever runs on the unit now.
  async function caddx(still, title, text) {
    status('Warte auf deine Antwort');
    if (!await ctx.ask(title, `<p>${text}</p>${RULES}`, 'Laden und flashen')) cancel();
    await still();
    const img = await image({ stock: true });
    await still();
    await flash(img);
  }
  const rescue = () => run((still) => caddx(still, 'Caddx-Firmware neu aufspielen?', 'Der Patcher lädt die Original-Firmware des Nexus von Caddx, prüft sie und schreibt sie neu auf den Videosender.'));

  const back = () => run(async (still) => {
    if (!runs()) { status('Auf dem Videosender läuft schon die Caddx-Firmware.', 'done'); return; }
    status('Warte auf deine Antwort');
    if (!await ctx.ask('Zurück auf Caddx-Firmware?', '<p>Liegt die Caddx-Firmware noch auf dem zweiten Speicher des Videosenders, wird nur umgeschaltet. Sonst lädt der Patcher sie von Caddx, und du wirst vor dem Schreiben noch einmal gefragt.</p>', 'Umschalten')) cancel();
    await still();
    doing('schreiben', 'Schalte auf die Caddx-Firmware um, Strom nicht abziehen');
    let r;
    try { r = await profile.transport.protocol.deviceMode(U.session, 'stock'); } catch (e) {
      if (e instanceof LinkLostError || e instanceof TimeoutError) await close(); // no answer: connect again
      if (e instanceof LinkLostError) throw new Error('Die USB-Verbindung ist abgerissen, bevor das Gerät geantwortet hat. Ob es umgeschaltet hat, ist nicht sicher: Strom anlassen, eine Minute warten und nachsehen, welche Firmware startet.');
      throw new Error(say(e.message));
    }
    if (r.status === 0) { status('✔ Der Videosender startet jetzt die Caddx-Firmware.', 'done'); await close(); return; }
    ctx.log(`Nexus: ${r.detail}`);
    await caddx(still, 'Zurück auf Caddx-Firmware?', 'Auf dem Videosender liegt keine Caddx-Firmware mehr bereit. Der Patcher lädt die Original-Firmware des Nexus von Caddx, prüft sie und schreibt sie.');
  });

  id('fcgo').onclick = fc;
  id('connect').onclick = connect;
  id('go').onclick = install;
  id('stock').onclick = back;
  id('rescue').onclick = rescue;
  id('ver').onchange = (e) => { ctx.pick('nexus', e.target.value); ctx.render(); };
  id('reselect').onclick = async () => {
    const port = await navigator.serial.requestPort({ filters: profile.meta.usb }).catch(() => null);
    if (!port || !U.portRequest) return;
    const take = U.portRequest;
    portDone();
    take(port);
  };

  return {
    close, linked: () => !!U.link,
    render() {
      if (!ctx.busy()) watch();
      ctx.fillVersions(id('ver'), 'nexus');
      id('fw').innerHTML = T(ctx.chosen() ? 'Wird beim Installieren geladen und auf deinem PC zusammengebaut.' : ctx.offline() ? 'GitHub ist nicht erreichbar.' : 'Noch nicht verfügbar.');
      id('fc').innerHTML = T(U.fc ? `<b>Nexus ${U.fc.model}</b> · ${U.fc.gyro}, Betaflight ${esc(U.fc.version)}` : U.fcNo ? `<b class="bad">✖</b> ${esc(U.fcNo)}` : runs() ? 'Nicht nötig, PandoraOS läuft schon.' : 'Noch nicht geprüft.');
      id('unit').innerHTML = T(U.info ? `<b>Caddx Nexus X5 / X5S</b> · ${esc(appName(says(U.info)) || 'Probestart')} <span class="sub">(sn ${esc(U.info.serial || '?')})</span>` : 'Nicht verbunden.');
      id('connect').textContent = T(U.link ? 'Trennen' : 'Verbinden');
      id('keep').hidden = !ctx.marked(KEY);
      const off = ctx.locked() || ctx.busy();
      for (const n of ['ver', 'connect', 'fcgo']) id(n).disabled = off;
      id('go').disabled = off || !U.info || !!refused() || !ctx.chosen() || !runs() && !U.fc;
      id('stock').disabled = id('rescue').disabled = off || !U.info;
      id('reselect').disabled = false;
    },
  };
}
