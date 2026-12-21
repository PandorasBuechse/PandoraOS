// PandoraOS Patcher page. The SD card goes through this program's backend
// (/api); the air unit is flashed right here over Web Serial with the fpvOS
// Flasher's modules (./fpvos, unchanged), after the backend's brick check.
import { WebSerialLink } from './fpvos/transports/web-serial.js';
import { LinkLostError } from './fpvos/transports/ascent.js';
import { CONNECT_FILTERS, USB_FILTERS, profileForUsb, profileForDevice, leftInUpdateMode } from './fpvos/devices/index.js';
import { prepareFirmware, evaluateSelection, flashFirmware } from './fpvos/flasher.js';
import { vrxStockRestore, unitStockRoot, VRX_STOCK_ROOTS } from './fpvos/stages/vrx-stock-restore.js';
import { T, translatePage, LANG } from './i18n.js';
import { GROUPS_EN, ITEMS_EN, FIX } from './catalog_en.js';

const $ = (id) => document.getElementById(id);
const TOKEN = location.hash.slice(1);
const GB = (n) => (n / 1e9).toFixed(n < 10e9 ? 1 : 0).replace('.', ',') + ' GB';
const MB = (n) => (n / 1e6).toFixed(0) + ' MB';

async function api(path, { method = 'GET', body, raw = false } = {}) {
  const opt = { method, headers: { 'X-Token': TOKEN } };
  if (body instanceof Blob) { opt.body = body; opt.method = 'POST'; }
  else if (body !== undefined) { opt.body = JSON.stringify(body); opt.method = 'POST'; opt.headers['Content-Type'] = 'application/json'; }
  const r = await fetch(path, opt);
  if (!r.ok) {
    let msg = `${r.status}`;
    try { msg = (await r.json()).error ?? msg; } catch { /* not json */ }
    throw new Error(msg);
  }
  return raw ? r : r.json();
}

function ask(title, html, yes = 'OK', no = 'Abbrechen') {
  const d = $('ask');
  $('ask-title').textContent = T(title);
  $('ask-text').innerHTML = T(html);
  $('ask-yes').textContent = T(yes);
  $('ask-no').textContent = T(no);
  $('ask-no').hidden = !no;
  d.showModal();
  return new Promise((res) => {
    $('ask-yes').onclick = () => { d.close(); res(true); };
    $('ask-no').onclick = () => { d.close(); res(false); };
    d.oncancel = () => res(false);
  });
}

// 1.3: the settings page - the catalogue the VRX recipe carries (PandoraOS
// 1.4+): each item with its options, their tags and a description. Returns
// the chosen values (every key, chosen or default) or null when cancelled.
let presetChosen = {};   // what was chosen last time, so the page comes back as left
const TAGS = { empfohlen: 'EMPFOHLEN', neutral: '', nicht_empfohlen: 'NICHT EMPFOHLEN', experimentell: 'EXPERIMENTELL' };
const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
// 1.11: the catalogue in the page's language (catalog_en.js), with the
// corrections for both; in English the VRX's language defaults to English.
function localCatalog(catalog) {
  const c = JSON.parse(JSON.stringify(catalog));
  for (const g of c.groups) {
    if (LANG === 'en') g.name = GROUPS_EN[g.name] ?? T(g.name);
    for (const it of g.items) {
      const en = LANG === 'en' ? ITEMS_EN[it.key] : null;
      if (LANG === 'en') {
        it.label = en?.label ?? T(it.label);
        it.description = en?.description ?? T(it.description);
      }
      for (const o of it.options || []) {
        const oe = en?.options?.[o.value];
        if (LANG === 'en') {
          if (oe?.label) o.label = oe.label;
          if (o.note) o.note = oe?.note ?? T(o.note);
        }
        const fx = FIX[it.key]?.[LANG]?.[o.value];
        if (fx) o.label = fx;
      }
      if (LANG === 'en' && it.key === 'ui_lang' && it.options?.some((o) => o.value === '1')) {
        it.default = '1';
        for (const o of it.options) o.tag = o.value === '1' ? 'empfohlen' : 'neutral';
      }
    }
  }
  return c;
}
function presetDialog(catalog0) {
  const catalog = localCatalog(catalog0);
  const d = $('preset');
  const body = $('preset-body');
  const items = [];
  let html = '';
  for (const g of catalog.groups) {
    html += `<div class="pgroup">${esc(g.name)}</div>`;
    for (const it of g.items) {
      items.push(it);
      const cur = presetChosen[it.key] ?? it.default;
      let ctl;
      if (it.type === 'text') {
        ctl = `<input type="text" data-key="${esc(it.key)}" maxlength="${it.maxlen || 32}" value="${esc(cur)}">`;
      } else {
        ctl = `<select data-key="${esc(it.key)}">` + it.options.map((o) =>
          `<option value="${esc(o.value)}"${o.value === cur ? ' selected' : ''}>${esc(o.label)}${TAGS[o.tag] ? ' – ' + T(TAGS[o.tag].toLowerCase()) : ''}${o.value === it.default ? T(' (Standard)') : ''}</option>`).join('') + '</select>';
      }
      const def = it.type === 'text' ? it.default : (it.options.find((o) => o.value === it.default)?.label ?? it.default);
      html += `<div class="pitem" id="pi-${esc(it.key)}"><div class="plabel">${esc(it.label)}<small>${T('Standard')}: ${esc(def)}</small></div><div>${ctl}<div class="pnote" id="pn-${esc(it.key)}"></div></div><div class="pdesc">${esc(it.description)}</div></div>`;
    }
  }
  body.innerHTML = html;
  const read = () => {
    const v = {};
    for (const el of body.querySelectorAll('[data-key]')) v[el.dataset.key] = el.value;
    return v;
  };
  // 1.4: a choice that sets other keys (the profile): those follow it and are
  // locked; a choice without "sets" (EIGENE) frees them again.
  const locked = {};
  const follow = () => {
    for (const k in locked) delete locked[k];
    for (const it of items) {
      const el = body.querySelector(`[data-key="${it.key}"]`);
      if (!el || !it.options) continue;
      const owned = new Set();
      for (const o of it.options) for (const k of Object.keys(o.sets || {})) owned.add(k);
      if (!owned.size) continue;
      const o = it.options.find((x) => x.value === el.value);
      for (const k of owned) {
        const t = body.querySelector(`[data-key="${k}"]`);
        if (!t) continue;
        if (o && o.sets && k in o.sets) { t.value = o.sets[k]; t.disabled = true; locked[k] = o.label; }
        else t.disabled = false;
      }
    }
  };
  const paint = () => {
    follow();
    const v = read();
    let n = 0;
    for (const it of items) {
      const el = $(`pi-${it.key}`);
      const changed = v[it.key] !== it.default;
      el.classList.toggle('changed', changed);
      if (changed) n++;
      const o = it.options?.find((x) => x.value === v[it.key]);
      const note = $(`pn-${it.key}`);
      note.className = `pnote ${o?.tag ?? ''}`;
      note.innerHTML = locked[it.key] ? `<span class="tag neutral">${T('vom Profil gesetzt')}</span> ${esc(locked[it.key])}`
        : o ? `${TAGS[o.tag] ? `<span class="tag ${o.tag}">${T(TAGS[o.tag])}</span>` : ''} ${esc(o.note ?? '')}` : '';
      el.classList.toggle('locked', !!locked[it.key]);
    }
    $('preset-sum').textContent = n ? T(`${n} Einstellung(en) geändert`) : T('Alles auf Standard (empfohlen)');
  };
  body.oninput = paint;
  paint();
  d.showModal();
  body.scrollTop = 0;
  return new Promise((res) => {
    $('preset-yes').onclick = () => { presetChosen = read(); d.close(); res(presetChosen); };
    $('preset-no').onclick = () => { d.close(); res(null); };
    $('preset-reset').onclick = () => { presetChosen = {}; for (const it of items) { const el = body.querySelector(`[data-key="${it.key}"]`); if (el) el.value = it.default; } paint(); };
    d.oncancel = () => res(null);
  });
}

function status(which, text, kind = '') {
  const s = $(`${which}-status`);
  s.className = `status ${kind}`;
  s.innerHTML = T(text);
}
function bar(which, frac) {
  const b = $(`${which}-bar`);
  b.hidden = frac == null;
  if (frac != null) b.firstElementChild.style.width = `${Math.max(0, Math.min(1, frac)) * 100}%`;
}

const logLines = [];
function log(msg, level = 'info') {
  msg = T(msg);
  logLines.push(`${new Date().toLocaleTimeString()} ${level === 'info' ? '' : level.toUpperCase() + ' '}${msg}`);
  $('log').textContent = logLines.slice(-400).join('\n');
  $('log').scrollTop = 1e9;
}

let S = {};          // the backend's state
let selfUpdating = false;
let busy = false;

async function refresh() {
  S = await api('/api/state');
  $('ver').textContent = S.version;
  avrxLock();
  const r = S.release;
  $('rel').innerHTML = T(r ? `Neuestes Release: <b>${r.name || r.tag}</b>` : S.releaseError ? `<span class="bad">GitHub: ${S.releaseError}</span> · eigene Dateien gehen trotzdem` : 'Lade Release von GitHub …');
  const none = S.releaseError ? 'nicht erreichbar' : r ? 'keine Datei für Patcher 1.1 im Release' : '…';
  $('sd-rel-name').textContent = T(r?.vrx ? `${r.vrx.name} · ${MB(r.vrx.size)}` : none);
  $('air-rel-name').textContent = T(r?.air ? `${r.air.name} (${r.tag})` : none);
  // 1.7: a newer patcher in the release (the backend says so only on Windows)
  const u = S.patcherUpdate;
  $('upd').hidden = !u || selfUpdating;
  if (u) $('upd').textContent = T(`Patcher ${u.tag.replace(/^v/, '')} verfügbar – aktualisieren`);
  return S;
}

async function waitJob(which, label) {
  for (;;) {
    await new Promise((r) => setTimeout(r, 400));
    const st = await refresh();
    const j = st.job;
    if (!j) continue;
    const frac = j.total ? j.done / j.total : null;
    let text = j.text || label;
    if (j.kind === 'download' && j.total) text = `${label}: ${MB(j.done)} von ${MB(j.total)}`;
    if (j.phase === 'caddx' && j.total > 0) text = `${j.text} ${MB(j.done)} von ${MB(j.total)}`;
    if (j.phase === 'build' && j.total) text = `${j.text} ${Math.round(frac * 100)} %`;
    if (j.kind === 'backup' && j.total) text = `${j.text}: ${MB(j.done)} von ${MB(j.total)}`;
    if (j.kind === 'sd' && j.total) text = `${j.text}: ${Math.round(frac * 100)} %`;
    if (!j.finished) { status(which, text); bar(which, frac); continue; }
    bar(which, null);
    if (j.need === 'caddx') { const e = new Error(j.error); e.caddx = j.page; throw e; }
    if (j.error) throw new Error(j.error);
    if (j.warn) await ask('Hinweis', `<p>${j.warn}</p>`, 'OK');
    return j;
  }
}

// The Caddx firmware zip: downloaded by the program from Caddx's link; if
// that fails, the user downloads it and picks it here.
async function askCaddx(which, page) {
  const ok = await ask('Original-Firmware von Caddx',
    `<p>PandoraOS enthält keine Dateien von Caddx. Der Patcher baut PandoraOS aus der <b>Original-Firmware von Caddx</b> zusammen und braucht dafür <b>Ascent_V18.21.10.zip</b>.</p>
     <p>Der automatische Download hat nicht geklappt. Bitte die ZIP selbst laden:</p>
     <p>1. <a href="${page}" target="_blank" rel="noopener">Caddx-Wiki › Ascent HD Firmware</a> öffnen, bei <b>V18.21.10</b> (nicht der neuesten Version!) auf „Click to Download“ klicken.<br>2. Hier „ZIP auswählen“ klicken und die geladene <b>Ascent_V18.21.10.zip</b> wählen (nicht entpacken).</p>`,
    'ZIP auswählen');
  if (!ok) throw new Error('Ohne die Caddx-Firmware kann der Patcher PandoraOS nicht zusammenbauen.');
  const f = await new Promise((res) => {
    const inp = $('caddx-file');
    inp.value = '';
    inp.onchange = () => res(inp.files[0] ?? null);
    inp.oncancel = () => res(null);
    inp.click();
  });
  if (!f) throw new Error('Keine Datei gewählt.');
  status(which, `Prüfe ${f.name} …`);
  await api(`/api/upload?what=caddx&name=${encodeURIComponent(f.name)}`, { body: f });
}

// run a job that builds an image; asks for the Caddx zip when needed
async function buildWith(which, start, label) {
  for (let i = 0; i < 3; i++) {
    await start();
    try { return await waitJob(which, label); } catch (e) {
      if (!e.caddx) throw e;
      await askCaddx(which, e.caddx);
    }
  }
  throw new Error('Die Caddx-Firmware fehlt.');
}

// ----------------------------------------------------------------- SD --

let sdFrom = 'release';
let disks = [];

async function loadDisks() {
  const sel = $('disk');
  try {
    disks = (await api('/api/disks')) ?? [];
  } catch (e) { disks = []; status('sd', `Karten konnten nicht gelesen werden: ${e.message}`, 'err'); }
  const keep = sel.value;
  sel.innerHTML = disks.length ? '' : T('<option value="">Keine SD-Karte gefunden – Karte einstecken und ↻ drücken</option>');
  for (const d of disks) {
    const o = document.createElement('option');
    o.value = String(d.number);
    o.textContent = T(`${d.name || 'Wechseldatenträger'} · ${GB(d.size)}${d.letters?.length ? ` · Laufwerk ${d.letters.join(', ')}:` : ''} (${d.bus}, Datenträger ${d.number})`);
    sel.append(o);
  }
  if ([...sel.options].some((o) => o.value === keep)) sel.value = keep;
}

function pickSd(from) {
  if (busy) return;
  sdFrom = from;
  $('sd-rel').classList.toggle('on', from === 'release');
  $('sd-own').classList.toggle('on', from === 'file');
}

async function uploadFile(which, file) {
  status(which, `Übernehme ${file.name} …`);
  bar(which, null);
  if (file.name.toLowerCase().endsWith('.pandora')) {
    let first = true;
    await buildWith(which, async () => {
      if (first) { first = false; await api(`/api/upload?what=${which}&name=${encodeURIComponent(file.name)}`, { body: file }); }
      else await api(`/api/upload?what=${which}&name=${encodeURIComponent(file.name)}`, { body: file });
    }, 'Baue');
  } else await api(`/api/upload?what=${which}&name=${encodeURIComponent(file.name)}`, { body: file });
  await refresh();
}

async function sdGo() {
  if (busy) return;
  const d = disks.find((x) => String(x.number) === $('disk').value);
  if (!d) { status('sd', 'Bitte zuerst eine SD-Karte auswählen.', 'err'); return; }
  busy = true; render();
  try {
    // 1. the firmware
    if (sdFrom === 'release') {
      if (!S.release?.vrx) throw new Error(S.release ? 'Das neueste Release enthält noch keine Datei für den Patcher 1.1 (.pandora). Unter „Eigene Datei“ die .pandora-Datei wählen.' : 'Das Release ist nicht erreichbar. Unter „Eigene Datei“ ein Image wählen.');
      if (!(S.sd?.from === 'github' && S.sd?.tag === S.release.tag)) {
        await buildWith('sd', () => api('/api/use?what=sd', { method: 'POST' }), 'Lade VRX-Rezept');
      }
    } else if (S.sd?.from !== 'file') throw new Error('Bitte unter „Eigene Datei“ ein Image auswählen.');
    const img = S.sd.name;

    // 1b. (1.3) the settings, where the firmware takes them
    let preset = '';
    if (S.sd.catalog && $('preset-ask').checked) {
      const v = await presetDialog(S.sd.catalog);
      if (!v) { status('sd', 'Abgebrochen.'); return; }
      status('sd', 'Übernehme die Einstellungen ins Image …');
      const r = await api('/api/preset', { body: { values: v } });
      preset = r.changed ? `mit ${r.changed} geänderten Einstellung(en)` : 'mit den Standard-Einstellungen';
      status('sd', `Image ${preset}.`);
    } else if (S.sd.catalog) {
      // the checked image itself; in English the VRX starts in English (1.11)
      const en = LANG === 'en' && S.sd.catalog.groups?.some((g) => g.items.some((it) => it.key === 'ui_lang' && it.options?.some((o) => o.value === '1')));
      await api('/api/preset', { body: { values: en ? { ui_lang: '1' } : {} } });
    }

    // 2. sure?
    if (!await ask('SD-Karte überschreiben?',
      `<p><b>${d.name || 'Wechseldatenträger'} · ${GB(d.size)}</b>${d.letters?.length ? ` (Laufwerk ${d.letters.join(', ')}:)` : ''}</p>
       <p>Alles auf dieser Karte wird <b>gelöscht</b> und durch <b>${img}</b>${preset ? ` (${preset})` : ''} ersetzt.</p>`, 'Weiter')) { status('sd', 'Abgebrochen.'); return; }

    // 3. its files, if there are any
    let saved = '';
    if (d.letters?.length) {
      const save = await ask('Vorhandene Dateien sichern?',
        `<p>Auf der Karte sind Dateien (z. B. Aufnahmen, Logs, Flugberichte). Sollen sie vorher auf deinen PC kopiert werden?</p>
         <p class="sub">Ziel: Dokumente\\PandoraOS-Sicherung\\&lt;Datum&gt;</p>`, 'Ja, sichern', 'Nein, nicht sichern');
      if (save) {
        await api('/api/backup', { body: { disk: d.number, serial: d.serial, size: d.size } });
        const j = await waitJob('sd', 'Sichere Dateien');
        if (j.result) {
          saved = j.result;
          status('sd', `${j.text} in <span class="mono">${j.result}</span> <button class="btn ghost small" id="open-backup">Ordner öffnen</button>`, 'done');
          $('open-backup').onclick = () => api(`/api/open?path=${encodeURIComponent(j.result)}`, { method: 'POST' });
          await new Promise((r) => setTimeout(r, 1200));
        }
      }
    }

    // 4. write (Windows asks for admin rights)
    $('sd-hint').hidden = false;
    status('sd', 'Windows fragt gleich nach Admin-Rechten: mit <b>Ja</b> bestätigen.');
    await api('/api/sd/write', { body: { disk: d.number, serial: d.serial, size: d.size, verify: $('verify').checked } });
    const j = await waitJob('sd', 'Schreibe');
    status('sd', `✔ ${j.text}. Karte auswerfen, in den VRX Pro stecken und einschalten.`
      + (saved ? `<br>Gesicherte Dateien: <span class="mono">${saved}</span> <button class="btn ghost small" id="open-backup2">Ordner öffnen</button>` : ''), 'done');
    if (saved) $('open-backup2').onclick = () => api(`/api/open?path=${encodeURIComponent(saved)}`, { method: 'POST' });
  } catch (e) {
    status('sd', `✖ ${e.message}`, 'err');
  } finally {
    $('sd-hint').hidden = true;
    busy = false;
    render();
    loadDisks();
  }
}

// ---------------------------------------------------------------- AIR --

const A = { link: null, session: null, info: null, profile: null, image: null, verdict: null, from: 'release', portRequest: null };

function pickAir(from) {
  if (busy) return;
  A.from = from;
  $('air-rel').classList.toggle('on', from === 'release');
  $('air-own').classList.toggle('on', from === 'file');
  A.image = A.verdict = null;
  showChecks();
  if (from === 'release') loadAirFirmware();
  render();
}

function showChecks(err) {
  const ul = $('air-checks');
  if (err) { ul.innerHTML = T(`<li><b class="bad">✖</b> ${err}</li>`); return; }
  if (!A.verdict) { ul.innerHTML = T('<li>Noch keine Firmware geprüft.</li>'); return; }
  ul.innerHTML = T(A.verdict.checks.map((c) => `<li><b class="${c.ok ? 'ok' : 'bad'}">${c.ok ? '✔' : '✖'}</b><span><b style="width:auto">${c.name}:</b> ${c.text}</span></li>`).join('')
    + `<li><b class="${A.verdict.ok ? 'ok' : 'bad'}">${A.verdict.ok ? '✔' : '✖'}</b><span>${A.verdict.ok ? 'Image darf geflasht werden' : '<b>GESPERRT:</b> dieses Image wird nicht geflasht'} · MD5 <span class="mono">${A.verdict.md5}</span></span></li>`);
}

// The chosen air image: fetched (release) or taken (own file) by the backend,
// checked there, then opened here by the flasher's own parser.
async function loadAirFirmware() {
  try {
    if (A.from === 'release') {
      await refresh();
      if (!S.release?.air) { showChecks(S.releaseError ? 'Release nicht erreichbar: eigene Datei wählen.' : S.release ? 'Das neueste Release enthält noch keine Datei für den Patcher 1.1: unter „Eigene Datei“ die .pandora-Datei wählen.' : 'Release wird noch geladen …'); return; }
      if (!(S.air?.from === 'github' && S.air?.tag === S.release.tag)) {
        busy = true; render();
        await buildWith('air', () => api('/api/use?what=air', { method: 'POST' }), 'Lade Air-Rezept');
        busy = false;
      }
    } else if (S.air?.from !== 'file') return;
    A.verdict = await api('/api/air/check');
    showChecks();
    A.image = null;
    if (A.verdict.ok) {
      const r = await api('/api/air/file', { raw: true });
      const file = new File([await r.blob()], r.headers.get('X-File-Name') || 'Ascent_H_Sky_18_21_10.img');
      A.image = await prepareFirmware(file, { profile: A.profile });
      log(`Firmware ${file.name}: ${A.image.parsed.versionText ?? ''} md5 ${A.image.md5}`);
    }
    status('air', !A.verdict.ok ? '✖ Brick-Schutz: dieses Image wird nicht geflasht.'
      : A.profile ? 'Firmware geprüft. „Air Unit patchen“ drücken.' : 'Firmware geprüft. Jetzt die Air Unit verbinden.', A.verdict.ok ? '' : 'err');
  } catch (e) {
    busy = false;
    showChecks(e.message);
    status('air', `✖ ${e.message}`, 'err');
  }
  render();
}

function askForPort() {
  $('reselect').hidden = false;
  status('air', 'Die Air Unit startet neu. Chrome/Edge braucht sie noch einmal: <b>„Air Unit erneut auswählen“</b> klicken und sie in der Liste wählen.');
  log('Die Air Unit hat neu gestartet: erneut auswählen', 'warn');
  return new Promise((resolve) => { A.portRequest = resolve; });
}

async function reselect() {
  try {
    const port = await navigator.serial.requestPort({ filters: A.link?.filters ?? USB_FILTERS });
    $('reselect').hidden = true;
    A.portRequest?.(port);
    A.portRequest = null;
  } catch { /* chooser closed */ }
}

async function connect() {
  if (busy) return;
  if (A.link) { await A.link.close().catch(() => {}); disconnected(); return; }
  if (V.link) { status('air', '✖ Erst den Ascent VRX unten trennen: Air Unit und VRX nicht gleichzeitig verbinden.', 'err'); return; }
  if (!('serial' in navigator)) { status('air', '✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
  let port;
  try { port = await navigator.serial.requestPort({ filters: CONNECT_FILTERS }); } catch { return; }
  const usbProfile = profileForUsb(port.getInfo());
  if (!usbProfile) { status('air', '✖ Das ist keine Air Unit, die der Patcher kennt.', 'err'); return; }
  const link = new WebSerialLink(port, {
    acceptPort: (info) => profileForUsb(info) === usbProfile,
    serial: usbProfile.transport.serial, filters: usbProfile.meta.usb, log,
    onNeedPort: askForPort, onPortBack: () => { $('reselect').hidden = true; A.portRequest = null; },
  });
  status('air', 'Verbinde …');
  try { await link.open(); } catch (e) {
    status('air', `✖ Port lässt sich nicht öffnen (${e.message}). Andere Programme schließen, die die Air Unit benutzen (Caddx-Tool, fpvOS Flasher in einem anderen Tab).`, 'err');
    return;
  }
  A.link = link;
  A.session = usbProfile.transport.protocol.createSession(link, log, usbProfile.transport);
  try {
    A.info = await A.session.deviceInfo({ timeoutMs: usbProfile.transport.timeouts.connect ?? 6000 });
    const stranded = leftInUpdateMode(A.info, port.getInfo());
    A.profile = stranded ? null : profileForDevice(A.info, port.getInfo());
    log(`verbunden: ${A.info.firmware || A.info.name} (hw ${A.info.hardware}, sn ${A.info.serial})`);
    if (stranded) status('air', '✖ Die Air Unit hängt noch im Update-Modus eines früheren Versuchs: USB und Strom abziehen, wieder anstecken, neu verbinden.', 'err');
    else if (!A.profile) status('air', '✖ Dieses Gerät wird nicht unterstützt.', 'err');
    else if (A.profile.meta.id !== 'ascent-air') status('air', VRX_IDS.includes(A.profile.meta.id) ? (avrxLocked() ? '✖ Das ist ein Ascent VRX (ohne Pro): der ist momentan noch im Test.' : '✖ Das ist ein Ascent VRX: unten unter „Ascent VRX“ flashen.') : `✖ Das ist ${A.profile.meta.name}, keine Air Unit. Die SD-Karte des VRX Pro links schreiben.`, 'err');
    else status('air', 'Air Unit verbunden.');
  } catch (e) {
    log(`keine Antwort: ${e.message}`, 'error');
    status('air', '✖ Die Air Unit antwortet nicht. Ein paar Sekunden warten, bis sie gestartet ist, dann neu verbinden. Andere USB-Geräte (Flugcontroller) abziehen.', 'err');
    await link.close().catch(() => {});
    A.link = A.session = A.info = A.profile = null;
  }
  link.closed.then(() => { if (A.link === link && !busy) disconnected(); });
  if (A.image) A.image = await prepareFirmware(A.image.file, { profile: A.profile }).catch(() => A.image);
  render();
}

function disconnected() {
  A.link = A.session = A.info = A.profile = null;
  log('Air Unit getrennt');
  render();
}

function airPlan() {
  return evaluateSelection({ info: A.info, profile: A.profile, image: A.image });
}

async function airGo() {
  if (busy || !A.image || !A.verdict?.ok || !A.session) return;
  const plan = airPlan();
  if (!plan.canFlash) { status('air', '✖ ' + (plan.issues.filter((i) => i.level === 'error').map((i) => i.text).join(' ') || 'Nicht flashbar.'), 'err'); return; }
  const model = A.profile.meta.describe(A.info).model;
  if (!await ask('Air Unit patchen?', `<p>${A.image.parsed.remoteName ?? A.image.name} auf deine <b>${model}</b> flashen.</p>
    <p>Air Unit während des Vorgangs <b>nicht abziehen</b>. Sie startet am Ende neu.</p>`, 'Patchen')) return;
  busy = true; render();
  const t0 = Date.now();
  try {
    const after = await flashFirmware(A.session, A.profile, A.image, {
      info: A.info, usbInfo: A.link.port.getInfo(), unlock: plan.unlockSelected,
      progress: ({ stage, frac, text }) => { status('air', `${text ?? stage}`); bar('air', frac ?? null); }, log,
    });
    const secs = Math.round((Date.now() - t0) / 1000);
    status('air', `✔ Fertig in ${secs} s. ${after ? `Die Air Unit meldet jetzt ${after.firmware || after.name}.` : 'Die Air Unit startet neu.'} Im VRX unter INFO › Air-App sollte die neue Version stehen.`, 'done');
    log(`fertig in ${secs} s`);
    if (after) { A.info = after; A.profile = profileForDevice(after, A.link.port.getInfo()); }
  } catch (e) {
    status('air', `✖ ${e.message} Falls die Air Unit nicht mehr reagiert: USB und Strom abziehen, wieder anstecken, neu verbinden und erneut patchen.`, 'err');
    log(`Fehler: ${e.message}`, 'error');
  } finally {
    bar('air', null);
    $('reselect').hidden = true;
    busy = false;
    if (!A.link?.writer) disconnected();
    render();
  }
}

async function toStock() {
  if (busy || !A.session || !A.profile) return;
  const r = A.profile.meta.stockReturn;
  const kind = typeof r === 'function' ? r(A.info ?? {}) : r;
  if (!A.profile.meta.describe(A.info).fpvos) {
    await ask('Zurück auf Caddx', '<p>Diese Air Unit läuft schon mit der Caddx-Firmware.</p>', 'OK', '');
    return;
  }
  if (kind !== 'bank' && kind !== 'bank-if-kept') {
    // 1.5.1: no Caddx firmware left on the unit - the patcher takes it from the Caddx zip and flashes it
    if (!await ask('Zurück auf Caddx-Firmware?', '<p>Auf dieser Air Unit liegt keine Caddx-Firmware mehr bereit (ein PandoraOS-Update hat sie überschrieben).</p><p>Der Patcher nimmt die Original-Firmware <b>Ascent_H_Sky_18_21_10.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx), prüft sie und flasht sie.</p>', 'Laden und flashen')) return;
    try {
      busy = true; render();
      await buildWith('air', () => api('/api/caddx/air', { method: 'POST' }), 'Lade die Caddx-Firmware');
      busy = false;
      A.from = 'file';
      $('air-rel').classList.remove('on'); $('air-own').classList.add('on');
      $('air-own-name').textContent = T('Ascent_H_Sky_18_21_10.img (Caddx-Original)');
      await refresh();
      await loadAirFirmware();
      if (A.image && A.verdict?.ok) await airGo();
    } catch (e) { status('air', `✖ ${e.message}`, 'err'); }
    finally { busy = false; render(); }
    return;
  }
  if (!await ask('Zurück auf Caddx-Firmware?', '<p>Die Air Unit startet die Caddx-Originalfirmware, die auf ihrem zweiten Speicher liegt.</p><p>PandoraOS bleibt installiert, startet aber erst wieder, wenn du es hier erneut patchst.</p>', 'Umschalten')) return;
  busy = true; render();
  try {
    const res = await A.profile.transport.protocol.deviceMode(A.session, 'stock');
    if (res.status !== 0) throw new Error(`Die Air Unit lehnt ab: ${res.detail || res.status}`);
    status('air', '✔ Die Air Unit startet jetzt die Caddx-Firmware.', 'done');
  } catch (e) {
    if (e instanceof LinkLostError) status('air', '✔ Die Air Unit startet neu in die Caddx-Firmware.', 'done');
    else status('air', `✖ ${e.message}`, 'err');
  } finally {
    busy = false;
    await A.link?.close().catch(() => {});
    disconnected();
  }
}

async function rescue() {
  if (busy) return;
  if (!await ask('Notfall-Rettungsdateien erstellen?',
    `<p>Nur für eine Air Unit, die <b>gar nicht mehr startet</b>. Der Patcher legt den Ordner <b>C:\\PandoraRecovery</b> an: den Bootloader der Air Unit und ein funktionierendes fpv-Dateisystem, beides aus der Caddx-Firmware und dem aktuellen PandoraOS Air gebaut.</p>
     <p>Wie es weitergeht, steht in <a href="https://github.com/PandorasBuechse/PandoraOS/blob/main/docs/RETTUNG-AIRUNIT.md" target="_blank" rel="noopener">docs/RETTUNG-AIRUNIT.md</a>.</p>`, 'Erstellen')) return;
  try {
    if (!(S.air?.path || S.air?.name)) await loadAirFirmware();
    const r = await api('/api/rescue', { method: 'POST' });
    status('air', `✔ Rettungsdateien in <span class="mono">${r.dir}</span> <button class="btn ghost small" id="open-rescue">Ordner öffnen</button>`, 'done');
    $('open-rescue').onclick = () => api(`/api/open?path=${encodeURIComponent(r.dir)}`, { method: 'POST' });
  } catch (e) { status('air', `✖ ${e.message}`, 'err'); }
}

async function retryRelease() {
  $('rel').textContent = T('Lade Release von GitHub …');
  try { S = await api('/api/release', { method: 'POST' }); } catch { /* shown by refresh */ }
  await refresh();
}

// ---------------------------------------------------------------------- UI --

function render() {
  const connected = !!A.info && !!A.profile;
  $('unit').innerHTML = T(connected
    ? `<b>${A.profile.meta.describe(A.info).model}</b> · ${A.profile.meta.describe(A.info).firmware ?? ''} <span class="sub">(sn ${A.info.serial ?? '?'})</span>`
    : A.info ? `${A.info.firmware || A.info.name}` : 'Nicht verbunden.');
  $('connect').textContent = T(A.link ? 'Trennen' : 'Verbinden');
  $('connect').disabled = busy;
  let can = connected && !!A.image && !!A.verdict?.ok && A.profile.meta.id === 'ascent-air';
  if (can) can = airPlan().canFlash;
  $('air-go').disabled = busy || !can;
  $('stock').disabled = busy || !connected || A.profile.meta.id !== 'ascent-air';
  $('sd-go').disabled = busy;
  for (const id of ['sd-rel', 'sd-own', 'air-rel', 'air-own', 'disk', 'disk-refresh', 'verify', 'preset-ask', 'rescue', 'logs-go', 'backup-go', 'set-save', 'set-restore', 'sd-format']) $(id).disabled = busy;
  if (typeof renderVrx === 'function' && $('vrx-go')) renderVrx();
}

$('sd-rel').onclick = () => { pickSd('release'); if (S.releaseError) retryRelease(); };
$('sd-own').onclick = () => { if (!busy) $('sd-file').click(); };
$('sd-file').onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = '';
  if (!f) return;
  busy = true; render();
  try { await uploadFile('sd', f); busy = false; pickSd('file'); $('sd-own-name').textContent = f.name; status('sd', `Eigene Datei: ${f.name}`); }
  catch (err) { status('sd', `✖ ${err.message}`, 'err'); }
  busy = false; render();
};
$('disk-refresh').onclick = loadDisks;
$('sd-go').onclick = sdGo;

$('air-rel').onclick = async () => { if (S.releaseError) await retryRelease(); pickAir('release'); };
$('air-own').onclick = () => { if (!busy) $('air-file').click(); };
$('air-file').onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = '';
  if (!f) return;
  busy = true; render();
  try { await uploadFile('air', f); $('air-own-name').textContent = f.name; busy = false; A.from = 'file'; pickAir('file'); await loadAirFirmware(); }
  catch (err) { status('air', `✖ ${err.message}`, 'err'); }
  busy = false; render();
};
$('connect').onclick = connect;
// 1.7: the patcher updates itself - on the user's word, and not while something runs.
$('upd').onclick = async () => {
  const u = S.patcherUpdate;
  if (!u || busy) return;
  const ok = await ask('Neuer Patcher',
    `<p>Im neuesten Release gibt es den <b>Patcher ${u.tag.replace(/^v/, '')}</b> (diese Version: ${S.version}).</p>
     <p>Der Patcher lädt ihn (${MB(u.size)}), prüft die Prüfsumme, ersetzt sich selbst und startet die neue Version in einem neuen Fenster. Dieses Fenster schließt sich dann.</p>`,
    'Aktualisieren');
  if (!ok) return;
  busy = selfUpdating = true; render();
  $('upd').hidden = true;
  try {
    await api('/api/selfupdate', { method: 'POST' });
    for (;;) {
      await new Promise((r) => setTimeout(r, 400));
      let st;
      try { st = await api('/api/state'); } catch { $('rel').innerHTML = T('✔ Neuer Patcher gestartet – dieses Fenster schließt sich.'); busy = false; setTimeout(() => window.close(), 1500); return; }
      const j = st.job;
      if (!j || j.kind !== 'selfupdate') continue;
      if (j.total && !j.finished) { $('rel').textContent = T(`Lade Patcher: ${MB(j.done)} von ${MB(j.total)}`); continue; }
      $('rel').innerHTML = T(j.text || '');
      if (j.finished) { if (j.error) throw new Error(j.error); busy = false; setTimeout(() => window.close(), 2500); return; }
    }
  } catch (e) {
    $('rel').innerHTML = `<span class="bad">${T(e.message)}</span>`;
    busy = selfUpdating = false; render();
    await refresh().catch(() => {});
  }
};
$('reselect').onclick = reselect;
$('air-go').onclick = airGo;
$('stock').onclick = toStock;
$('rescue').onclick = rescue;
navigator.serial?.addEventListener('disconnect', () => { if (A.link && !busy) A.link.close().catch(() => {}); });
window.addEventListener('beforeunload', (e) => { if (busy) { e.preventDefault(); e.returnValue = ''; } });


// ------------------------------------------------- ASCENT VRX (1.8-avrx1) --
// The standard Ascent VRX (AR9311). The fpvOS Flasher's own code does the work
// (unchanged, ./fpvos): from Caddx's stock 17.5.3, 17.5.8 or 18.21.10 it loads
// its RAM updater and installs the bundle; a VRX already on fpvOS/PandoraOS
// takes the bundle through its own recovery service. Back to stock: Caddx's VRX
// image of the stock version the VRX ran before, made into a kernel/DTB
// restoration bundle and checked against the stock system the VRX keeps.
const V = { link: null, session: null, info: null, profile: null, image: null, portRequest: null, note: null };

// 1.8-avrx4: the Ascent VRX (ohne Pro) is in test - for everyone but the
// testers' patcher its card is greyed out with a note, and nothing in it works.
function avrxLocked() { return S.avrxOpen !== true; }
function avrxLock() {
  const locked = avrxLocked();
  $('avrx').classList.toggle('locked', locked);
  $('avrx-lock').hidden = !locked;
  $('tester-badge').hidden = S.tester !== true;
  if (locked) for (const b of $('avrx').querySelectorAll('button,input')) b.disabled = true;
}
const VRX_IDS = ['ascent-vrx', 'fpvos-ar9311'];

function vrxChecks(err) {
  const ul = $('vrx-checks');
  if (err) { ul.innerHTML = T(`<li><b class="bad">✖</b> ${esc(err)}</li>`); return; }
  if (!V.image) { ul.innerHTML = T('<li>Noch keine Firmware geprüft.</li>'); return; }
  const p = V.image.parsed ?? {};
  const rows = [];
  const ok = !p.errors?.length && p.profileId === 'fpvos-ar9311';
  rows.push([ok, 'Format', ok ? `fpvOS-Paket für den Ascent VRX (Gnd485), ${p.kind === 1 ? 'Rückweg zu Caddx' : 'zum Installieren'}` : (p.errors?.[0] ?? 'kein Paket für den Ascent VRX')]);
  if (ok) rows.push([true, 'Prüfsummen', 'alle drei Teile (Kernel, Gerätebaum, System) stimmen']);
  if (ok && p.kind === 0) {
    const pandora = /^PandoraOS /.test(p.versionText ?? '');
    rows.push([true, 'Version', `${esc(p.versionText ?? '?')}${pandora ? '' : ' <b class="bad">(kein PandoraOS-Paket)</b>'}`]);
  }
  if (V.note) rows.push([true, 'Rückweg', esc(V.note)]);
  ul.innerHTML = T(rows.map(([g, n, t]) => `<li><b class="${g ? 'ok' : 'bad'}">${g ? '✔' : '✖'}</b><span><b style="width:auto">${n}:</b> ${t}</span></li>`).join(''));
}

async function vrxOpenFile(file) {
  V.note = null;
  try {
    V.image = await prepareFirmware(file, { profile: V.profile });
    const p = V.image.parsed ?? {};
    log(`VRX: ${file.name}: ${V.image.bytes?.length ?? file.size} Bytes, ${p.boardName ?? 'kein Image'} ${p.versionText ?? ''}${V.image.md5 ? `, md5 ${V.image.md5}` : ''}`);
    if (p.profileId !== 'fpvos-ar9311' || p.kind !== 0) throw new Error('Das ist kein PandoraOS-Paket für den Ascent VRX (.pandora oder .fwu).');
    $('vrx-own-name').textContent = file.name;
    vrxChecks();
    status('vrx', V.profile ? 'Firmware geprüft. „PandoraOS installieren“ drücken.' : 'Firmware geprüft. Jetzt den VRX verbinden.');
  } catch (e) {
    V.image = null;
    vrxChecks(e.message);
    status('vrx', `✖ ${e.message}`, 'err');
  }
  render();
}

function vrxAskForPort() {
  $('vrx-reselect').hidden = false;
  status('vrx', 'Der VRX startet sein Update-Programm. Chrome/Edge braucht ihn noch einmal: <b>„VRX erneut auswählen“</b> klicken und den <b>neuen</b> Eintrag in der Liste wählen.');
  log('VRX: neu gestartet, erneut auswählen', 'warn');
  return new Promise((resolve) => { V.portRequest = resolve; });
}

async function vrxReselect() {
  try {
    const port = await navigator.serial.requestPort({ filters: V.link?.filters ?? USB_FILTERS });
    $('vrx-reselect').hidden = true;
    V.portRequest?.(port);
    V.portRequest = null;
  } catch { /* chooser closed */ }
}

function vrxDisconnected() {
  V.link = V.session = V.info = V.profile = null;
  log('VRX getrennt');
  render();
}

async function vrxConnect() {
  if (avrxLocked()) return;
  if (busy) return;
  if (V.link) { await V.link.close().catch(() => {}); vrxDisconnected(); return; }
  if (A.link) { status('vrx', '✖ Erst die Air Unit oben trennen: Air Unit und VRX nicht gleichzeitig verbinden.', 'err'); return; }
  if (!('serial' in navigator)) { status('vrx', '✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
  let port;
  try { port = await navigator.serial.requestPort({ filters: CONNECT_FILTERS }); } catch { return; }
  const usbProfile = profileForUsb(port.getInfo());
  if (!usbProfile) { status('vrx', '✖ Das ist kein Gerät, das der Patcher kennt.', 'err'); return; }
  const link = new WebSerialLink(port, {
    acceptPort: (info) => profileForUsb(info) !== null,
    serial: usbProfile.transport.serial, filters: USB_FILTERS, log,
    onNeedPort: vrxAskForPort, onPortBack: () => { $('vrx-reselect').hidden = true; V.portRequest = null; },
  });
  status('vrx', 'Verbinde …');
  try { await link.open(); } catch (e) {
    status('vrx', `✖ Port lässt sich nicht öffnen (${e.message}). Andere Programme schließen, die den VRX benutzen (Caddx-Tool, fpvOS Flasher in einem anderen Tab).`, 'err');
    return;
  }
  V.link = link;
  V.session = usbProfile.transport.protocol.createSession(link, log, usbProfile.transport);
  try {
    V.info = await V.session.deviceInfo({ timeoutMs: usbProfile.transport.timeouts.connect ?? 6000 });
    const stranded = leftInUpdateMode(V.info, port.getInfo());
    V.profile = stranded ? null : profileForDevice(V.info, port.getInfo());
    log(`VRX verbunden: ${V.info.firmware || V.info.name} (hw ${V.info.hardware}, sn ${V.info.serial})`);
    if (stranded) status('vrx', '✖ Der VRX hängt noch im Update-Modus eines früheren Versuchs: Strom abziehen, wieder anstecken, neu verbinden.', 'err');
    else if (!V.profile) status('vrx', '✖ Dieses Gerät wird nicht unterstützt.', 'err');
    else if (V.profile.meta.id === 'ascent-air') status('vrx', '✖ Das ist eine Air Unit: oben unter „Air Unit“ patchen.', 'err');
    else if (!VRX_IDS.includes(V.profile.meta.id)) status('vrx', `✖ Das ist ${V.profile.meta.name}, kein Ascent VRX.`, 'err');
    else status('vrx', V.profile.meta.id === 'ascent-vrx' ? 'Ascent VRX mit Caddx-Firmware verbunden.' : 'Ascent VRX mit PandoraOS/fpvOS verbunden.');
  } catch (e) {
    log(`VRX: keine Antwort: ${e.message}`, 'error');
    status('vrx', '✖ Der VRX antwortet nicht. Warten, bis er ganz gestartet ist, dann neu verbinden.', 'err');
    await link.close().catch(() => {});
    V.link = V.session = V.info = V.profile = null;
  }
  link.closed.then(() => { if (V.link === link && !busy) vrxDisconnected(); });
  if (V.image?.file) V.image = await prepareFirmware(V.image.file, { profile: V.profile }).catch(() => V.image);
  render();
}

function vrxReady() { return !!V.info && !!V.profile && VRX_IDS.includes(V.profile.meta.id); }
function vrxPlan(image = V.image) { return evaluateSelection({ info: V.info, profile: V.profile, image }); }

async function vrxFlash(image, title, text, button, done) {
  const plan = vrxPlan(image);
  if (!plan.canFlash) {
    status('vrx', '✖ ' + (plan.issues.filter((i) => i.level === 'error').map((i) => i.text).join(' ') || 'Nicht flashbar.'), 'err');
    return;
  }
  if (!await ask(title, text, button)) return;
  busy = true; render();
  const t0 = Date.now();
  try {
    const after = await flashFirmware(V.session, V.profile, image, {
      info: V.info, usbInfo: V.link.port.getInfo(), unlock: false,
      progress: ({ stage, frac, text: t }) => { status('vrx', `${t ?? stage}`); bar('vrx', frac ?? null); }, log,
    });
    const secs = Math.round((Date.now() - t0) / 1000);
    status('vrx', `✔ ${done} (${secs} s). ${after ? `Der VRX meldet jetzt ${after.firmware || after.name}.` : 'Der VRX startet neu.'}`, 'done');
    log(`VRX: fertig in ${secs} s`);
    if (after) { V.info = after; V.profile = profileForDevice(after, V.link.port.getInfo()); }
  } catch (e) {
    status('vrx', `✖ ${e.message} Den VRX nicht vom Strom nehmen, wenn er noch arbeitet. Sonst: Strom ab, wieder an, neu verbinden und erneut versuchen.`, 'err');
    log(`VRX Fehler: ${e.message}`, 'error');
  } finally {
    bar('vrx', null);
    $('vrx-reselect').hidden = true;
    busy = false;
    if (!V.link?.writer) vrxDisconnected();
    render();
  }
}

async function vrxGo() {
  if (avrxLocked()) return;
  if (busy || !V.image || !vrxReady()) return;
  const plan = vrxPlan();
  const warn = plan.issues.filter((i) => i.level === 'warn').map((i) => `<li>${esc(i.text)}</li>`).join('');
  const fromStock = V.profile.meta.id === 'ascent-vrx';
  await vrxFlash(V.image, 'PandoraOS auf den Ascent VRX?',
    `<p><b>${esc(V.image.parsed.versionText)}</b> auf deinen <b>Ascent VRX</b> installieren.</p>
     <p>⚠ <b>Testversion.</b> Den VRX an externem Strom lassen und nicht abziehen, bis „Fertig“ dasteht.${fromStock ? ' Nach dem ersten Schritt startet der VRX sein Update-Programm neu: dann <b>„VRX erneut auswählen“</b> klicken und den neuen Eintrag wählen.' : ''}</p>
     ${warn ? `<details><summary>Hinweise des Flashers (englisch)</summary><ul>${warn}</ul></details>` : ''}`,
    'Installieren', 'PandoraOS ist installiert');
}

// A Caddx VRX image -> the restoration bundle, as the fpvOS Flasher's page does it.
async function vrxRestoreImage(file) {
  const opened = await prepareFirmware(file, { profile: V.profile });
  if (opened.parsed.profileId !== 'ascent-vrx') throw new Error('Das ist keine Caddx-Firmware für den Ascent VRX (Ascent_G_Gnd_….img).');
  if (opened.parsed.errors.length) throw new Error(opened.parsed.errors[0]);
  let unit;
  try { unit = await unitStockRoot(V.session); } catch (e) {
    throw new Error(/does not know/.test(e.message) ? 'Dieser VRX kann nicht sagen, welche Caddx-Version zu ihm gehört.' : `Das Caddx-System auf dem VRX ließ sich nicht lesen: ${e.message}`);
  }
  const r = await vrxStockRestore(opened.bytes, opened.parsed);
  const keeps = VRX_STOCK_ROOTS[unit];
  log(`VRX: auf dem VRX liegt Caddx ${keeps ? `${keeps.version} (gebaut ${keeps.built})` : `unbekannt (${unit.slice(0, 12)})`}; ${opened.name} enthält ${r.version}`);
  if (r.fingerprint !== unit) {
    const e = new Error(!keeps
      ? `Auf dem VRX liegt eine Caddx-Version, die der Patcher nicht kennt, nicht ${r.version}.`
      : `Auf dem VRX liegt Caddx ${keeps.version} (gebaut ${keeps.built}), nicht ${r.version}: dafür braucht es Ascent_G_Gnd_${keeps.version.replaceAll('.', '_')}.img von Caddx.`);
    e.wrongVersion = true;
    throw e;
  }
  V.note = `Caddx ${r.version}: Kernel und Gerätebaum aus ${opened.name}`;
  return prepareFirmware(new File([r.bundle], `caddx-stock-${r.version}.fwu`));
}

async function vrxPickCaddxFile() {
  return new Promise((res) => {
    const inp = $('vrx-caddx-file');
    inp.value = '';
    inp.onchange = () => res(inp.files[0] ?? null);
    inp.oncancel = () => res(null);
    inp.click();
  });
}

async function vrxToStock() {
  if (busy || !vrxReady()) return;
  if (V.profile.meta.id === 'ascent-vrx') {
    await ask('Zurück auf Caddx', '<p>Dieser VRX läuft schon mit der Caddx-Firmware.</p>', 'OK', '');
    return;
  }
  if (!await ask('Zurück auf Caddx-Firmware?', `<p>Die Caddx-Firmware liegt noch auf dem VRX. Zurückgeschrieben werden nur ihr Kernel und ihr Gerätebaum, aus der Original-Firmware von Caddx.</p>
    <p>Der Patcher nimmt dafür <b>Ascent_G_Gnd_18_21_10.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx). Lief der VRX vorher mit einer anderen Caddx-Version, fragt er nach dieser Datei.</p>`, 'Weiter')) return;
  let image = null;
  try {
    busy = true; render();
    await buildWith('vrx', () => api('/api/caddx/vrx', { method: 'POST' }), 'Lade die Caddx-Firmware');
    const r = await api('/api/vrx/caddx-file', { raw: true });
    const file = new File([await r.blob()], r.headers.get('X-File-Name') || 'Ascent_G_Gnd_18_21_10.img');
    image = await vrxRestoreImage(file);
  } catch (e) {
    if (!e.wrongVersion && !e.caddx) { busy = false; status('vrx', `✖ ${e.message}`, 'err'); render(); return; }
    busy = false; render();
    if (!await ask('Andere Caddx-Version nötig', `<p>${esc(e.message)}</p><p>Die passende Datei vom Caddx-Wiki laden und hier wählen.</p>`, 'Datei wählen')) { status('vrx', `✖ ${e.message}`, 'err'); return; }
    const f = await vrxPickCaddxFile();
    if (!f) { status('vrx', '✖ Keine Datei gewählt.', 'err'); return; }
    try { busy = true; render(); image = await vrxRestoreImage(f); } catch (e2) { busy = false; status('vrx', `✖ ${e2.message}`, 'err'); render(); return; }
  }
  busy = false;
  vrxChecks();
  await vrxFlash(image, 'Zurück auf Caddx-Firmware?', `<p>${esc(V.note ?? '')} auf den VRX schreiben. Danach startet der VRX die Caddx-Firmware.</p><p>Den VRX an externem Strom lassen und nicht abziehen.</p>`, 'Zurückschreiben', 'Der VRX ist zurück auf der Caddx-Firmware');
}

function renderVrx() {
  if (avrxLocked()) { avrxLock(); return; }
  const ready = vrxReady();
  $('vrx-unit').innerHTML = T(ready
    ? `<b>${V.profile.meta.describe(V.info).model}</b> · ${V.profile.meta.describe(V.info).firmware ?? ''} <span class="sub">(sn ${V.info.serial ?? '?'})</span>`
    : V.info ? `${V.info.firmware || V.info.name}` : 'Nicht verbunden.');
  $('vrx-connect').textContent = T(V.link ? 'Trennen' : 'Verbinden');
  $('vrx-connect').disabled = busy;
  let can = ready && !!V.image && V.image.parsed?.profileId === 'fpvos-ar9311' && V.image.parsed?.kind === 0;
  if (can) can = vrxPlan().canFlash;
  $('vrx-go').disabled = busy || !can;
  $('vrx-stock').disabled = busy || !ready;
  $('vrx-own').disabled = busy;
}

$('vrx-own').onclick = () => { if (!busy) $('vrx-file').click(); };
$('vrx-file').onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = '';
  if (!f) return;
  if (!f.name.toLowerCase().endsWith('.pandora')) { await vrxOpenFile(f); return; }
  // the recipe: the patcher puts the bundle together from Caddx's VRX firmware and fpvOS's release, then checks it
  busy = true; render();
  try {
    status('vrx', `Übernehme ${f.name} …`);
    await buildWith('vrx', () => api(`/api/upload?what=avrx&name=${encodeURIComponent(f.name)}`, { body: f }), 'Baue');
    const r = await api('/api/vrx/file', { raw: true });
    const built = new File([await r.blob()], r.headers.get('X-File-Name') || 'PandoraOS-AscentVRX.fwu');
    busy = false;
    await vrxOpenFile(built);
    $('vrx-own-name').textContent = `${f.name} → ${built.name}`;
  } catch (err) { status('vrx', `✖ ${err.message}`, 'err'); }
  busy = false; render();
};
$('vrx-connect').onclick = vrxConnect;
$('vrx-reselect').onclick = vrxReselect;
$('vrx-go').onclick = vrxGo;
$('vrx-stock').onclick = vrxToStock;
navigator.serial?.addEventListener('disconnect', () => { if (V.link && !busy) V.link.close().catch(() => {}); });

(async function init() {
  if (!TOKEN) { document.body.innerHTML = T('<p style="padding:40px">Bitte den Patcher über PandoraOS-Patcher.exe starten.</p>'); return; }
  translatePage();
  // 1.11: English or German; the program keeps the choice for its next start.
  for (const b of document.querySelectorAll('#langsw button')) {
    b.classList.toggle('on', b.dataset.l === LANG);
    b.onclick = async () => {
      if (b.dataset.l === LANG) return;
      if (busy) { log(T('Erst wenn der Vorgang fertig ist.'), 'warn'); return; }
      try { await api('/api/lang', { body: { lang: b.dataset.l } }); } catch { /* the page still switches */ }
      location.href = `${location.pathname}?lang=${b.dataset.l}${location.hash}`;
    };
  }
  render();
  await refresh().catch((e) => status('sd', `✖ ${e.message}`, 'err'));
  loadDisks();
  // the release arrives a moment after start: then fetch and check the air image
  for (let i = 0; i < 40 && !S.release && !S.releaseError; i++) { await new Promise((r) => setTimeout(r, 500)); await refresh(); }
  if (A.from === 'release') loadAirFirmware();
})();

// ---------------------------------------------------------- tools panel ----
function selDisk() {
  const d = disks.find((x) => String(x.number) === $('disk').value);
  if (!d) status('tools', 'Bitte oben unter „SD-Karte“ eine Karte auswählen.', 'err');
  return d;
}
async function toolsCopy(path, label) {
  if (busy) return;
  const d = selDisk(); if (!d) return;
  busy = true; render();
  try {
    await api(path, { body: { disk: d.number, serial: d.serial, size: d.size } });
    const j = await waitJob('tools', label);
    if (j.result) {
      status('tools', `✔ ${j.text} in <span class="mono">${j.result}</span> <button class="btn ghost small" id="open-tools">Ordner öffnen</button>`, 'done');
      $('open-tools').onclick = () => api(`/api/open?path=${encodeURIComponent(j.result)}`, { method: 'POST' });
    } else status('tools', j.text || 'Keine passenden Dateien auf der Karte.');
  } catch (e) { status('tools', e.message, 'err'); }
  finally { busy = false; render(); }
}
async function settingsList() {
  try {
    const r = await api('/api/settings/list');
    const sel = $('set-list');
    sel.innerHTML = '<option value="">' + T('Gesicherte Einstellungen …') + '</option>' + (r.files || []).map((f) => `<option value="${f}">${f}</option>`).join('');
  } catch {}
}
async function settingsSave() {
  if (busy) return;
  const d = selDisk(); if (!d) return;
  try {
    const r = await api('/api/settings/save', { body: { disk: d.number, serial: d.serial, size: d.size } });
    status('tools', `✔ Einstellungen gesichert: <span class="mono">${r.path}</span> <button class="btn ghost small" id="open-set">Ordner öffnen</button>`, 'done');
    $('open-set').onclick = () => api(`/api/open?path=${encodeURIComponent(r.dir)}`, { method: 'POST' });
    await settingsList();
  } catch (e) { status('tools', e.message, 'err'); }
}
async function settingsRestore() {
  if (busy) return;
  const d = selDisk(); if (!d) return;
  const name = $('set-list').value;
  if (!name) { status('tools', 'Bitte zuerst eine gesicherte Einstellungsdatei wählen.', 'err'); return; }
  if (!await ask('Einstellungen auf die Karte spielen?', `<p><b>${name}</b> wird als PandoraOS/settings.yaml auf die Karte kopiert. Der VRX übernimmt sie beim nächsten Start (PandoraOS 1.4 oder neuer).</p>`, 'Weiter')) return;
  try {
    const r = await api('/api/settings/restore', { body: { disk: d.number, serial: d.serial, size: d.size, name } });
    status('tools', `✔ Zurückgespielt nach <span class="mono">${r.path}</span>. Karte auswerfen und in den VRX stecken.`, 'done');
  } catch (e) { status('tools', e.message, 'err'); }
}
$('logs-go').onclick = () => toolsCopy('/api/logs', 'Hole Logs und Flugberichte');
$('backup-go').onclick = () => toolsCopy('/api/backup', 'Sichere Dateien');
$('set-save').onclick = settingsSave;
$('set-restore').onclick = settingsRestore;
// 1.5.1: the whole card one exFAT partition for recordings - the VRX then boots the Caddx firmware and records onto it
async function sdFormat() {
  if (busy) return;
  const d = selDisk(); if (!d) return;
  if (!await ask('Karte für den Original-VRX formatieren?',
    `<p><b>${d.name || 'Wechseldatenträger'} · ${GB(d.size)}</b>${d.letters?.length ? ` (Laufwerk ${d.letters.join(', ')}:)` : ''}</p>
     <p>Alles auf dieser Karte wird <b>gelöscht</b>, auch PandoraOS. Danach ist sie eine leere Aufnahme-Karte (exFAT, volle Größe), und der VRX startet mit ihr die Caddx-Firmware.</p>
     <p>Logs und Aufnahmen vorher mit „Logs &amp; Flugberichte holen“ oder „Karte komplett sichern“ sichern. Zurück zu PandoraOS: die Karte oben wieder patchen.</p>`, 'Formatieren')) return;
  busy = true; render();
  try {
    status('tools', 'Windows fragt gleich nach Admin-Rechten: mit <b>Ja</b> bestätigen.');
    await api('/api/sd/write', { body: { disk: d.number, serial: d.serial, size: d.size, format: true } });
    const j = await waitJob('tools', 'Formatiere');
    status('tools', `✔ ${j.text}. Karte auswerfen und in den VRX stecken.`, 'done');
  } catch (e) { status('tools', `✖ ${e.message}`, 'err'); }
  finally { busy = false; render(); loadDisks(); }
}
$('sd-format').onclick = sdFormat;
settingsList();


// ------------------------------------------------- 1.12: race tracks ----
// Uncrashed maps found on this PC, each with its name, its race and its
// preview; one click writes it as a PandoraOS track onto the card.
const esc2 = (x) => String(x ?? '').replace(/[&<>"']/g, (c) => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[c]));
async function trkThumb(id, el) {
  try {
    const r = await api(`/api/uncrashed/thumb?id=${encodeURIComponent(id)}`, { raw: true });
    const url = URL.createObjectURL(await r.blob());
    el.style.backgroundImage = `url("${url}")`;
    el.textContent = '';
  } catch { el.textContent = T('kein Vorschaubild'); }
}
async function trkScan(dir) {
  status('trk', T('Suche Uncrashed-Strecken …'));
  try {
    const r = await api('/api/uncrashed/list', { body: dir ? { dir } : {} });
    const list = $('trk-list');
    list.innerHTML = '';
    if (!r.maps.length) {
      status('trk', T('Keine Uncrashed-Strecken gefunden. Liegen sie woanders, den Ordner oben angeben.'));
      return;
    }
    // the maps with a race first; the others (freestyle maps: no checkpoints) after them, dimmed
    const maps = r.maps.filter((m) => !m.problem).concat(r.maps.filter((m) => m.problem));
    for (const m of maps) {
      const tile = document.createElement('div');
      tile.className = 'trk-tile' + (m.problem ? ' off' : '');
      const whose = m.workshop ? (m.own ? T('von dir, im Workshop') : `Workshop ${esc2(m.workshop)}`) : (m.own ? T('von dir') : T('eigene Datei'));
      tile.innerHTML = `<div class="pic">${T('lädt …')}</div><div class="txt"><b>${esc2(m.name)}</b>`
        + (m.race ? `<span class="race">${esc2(m.race)}</span>` : '')
        + `<span class="meta">${m.problem ? '' : T(`${m.gates} Tore · ${m.laps} Runden · `)}${whose}</span>`
        + (m.problem ? `<span class="warn">${m.problem === 'weniger als 2 Checkpoints' ? T('Kein Rennen in dieser Map (keine Checkpoints).') : esc2(T(m.problem))}</span>` : '')
        + (!m.problem && !m.own && m.workshop ? `<span class="warn">${T('Strecke eines anderen Piloten: nur für dich, nicht weitergeben.')}</span>` : '')
        + `<a href="#" class="dir">${T('Ordner öffnen')}</a>`
        + `</div>` + (m.problem ? '' : `<div class="tinfo" hidden></div><button class="btn small">${T('Auf die SD-Karte')}</button>`);
      list.appendChild(tile);
      if (m.thumb) trkThumb(m.id, tile.querySelector('.pic')); else tile.querySelector('.pic').textContent = T('kein Vorschaubild');
      tile.querySelector('.dir').onclick = (ev) => { ev.preventDefault(); api('/api/uncrashed/open', { body: { id: m.id } }).catch(() => {}); };
      if (m.problem) continue;
      // what happened shows on the tile itself, where the button was pressed
      const info = tile.querySelector('.tinfo');
      const btn = tile.querySelector('button');
      const say = (html, kind) => { info.hidden = false; info.className = `tinfo ${kind || ''}`; info.innerHTML = html; };
      btn.onclick = async () => {
        const d = disks.find((x) => String(x.number) === $('disk').value);
        if (!d) { say(`✖ ${T('Bitte oben unter „SD-Karte“ eine Karte auswählen.')}`, 'err'); return; }
        btn.disabled = true;
        say(T('Wird auf die Karte kopiert …'));
        try {
          const c = await api('/api/uncrashed/copy', { body: { id: m.id, disk: d.number, serial: d.serial, size: d.size } });
          say(`✔ ${T('Auf der Karte:')} <span class="mono">${esc2(c.file)}</span>${c.preview ? ` ${T('mit Vorschaubild')}` : ''}.<br>${T('Am VRX: Tricks & Rennen › Rennstrecken.')}`, 'done');
          tile.classList.add('copied');
          btn.textContent = T('Nochmal auf die Karte');
        } catch (e) {
          say(`✖ ${T(e.message)}`, 'err');
        }
        btn.disabled = false;
      };
    }
    const n = r.maps.filter((m) => !m.problem).length;
    status('trk', `${r.maps.length} ${T('Map(s) gefunden, davon mit Rennen:')} ${n}`);
  } catch (e) { status('trk', `✖ ${e.message}`, 'err'); }
}
$('trk-scan').onclick = () => trkScan('');
$('trk-add').onclick = () => { const v = $('trk-dir').value.trim(); if (v) trkScan(v); };
$('trk-card').onclick = async () => {
  const d = disks.find((x) => String(x.number) === $('disk').value);
  if (!d) { status('trk', T('Bitte oben unter „SD-Karte“ eine Karte auswählen.'), 'err'); return; }
  try {
    const r = await api('/api/tracks/card', { body: { disk: d.number, serial: d.serial, size: d.size } });
    status('trk', r.tracks.length ? `${T('Auf der Karte:')} ${r.tracks.map(esc2).join(', ')}` : T('Noch keine Strecken auf der Karte.'));
  } catch (e) { status('trk', `✖ ${e.message}`, 'err'); }
};
