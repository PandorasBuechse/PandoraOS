// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// PandoraOS Patcher page. The SD card goes through this program's backend
// (/api); the air unit is flashed right here over Web Serial with the fpvOS
// Flasher's modules (./fpvos, unchanged), after the backend's brick check.
import { WebSerialLink } from './fpvos/transports/web-serial.js';
import { LinkLostError } from './fpvos/transports/ascent.js';
import { getProfile, CONNECT_FILTERS, USB_FILTERS, profileForUsb, profileForDevice, leftInUpdateMode } from './fpvos/devices/index.js';
import { prepareFirmware, evaluateSelection } from './fpvos/flasher.js';
import { flashFirmware } from './flash.js';
import { vrxStockRestore, unitStockRoot, VRX_STOCK_ROOTS } from './fpvos/stages/vrx-stock-restore.js';
import { T, TX, byGerman, texts, translatePage, LANG, L } from './i18n.js';
import { D } from './fpvos_de.js';
import { GROUPS_EN, ITEMS_EN, FIX } from './catalog_en.js';
import { makeP1, P1_DEVICES } from './p1.js';
import { makeNexus } from './nexus.js';
import { RELEASED } from './freigabe.js';
import { OPENIPC, REFUSED, BASE, above, nameFor, caddxOf, runsOpenIPC, tooLow, tooOld, unknownCaddx, isRefused } from './airguard.js';
import { highscores } from './highscore.js';
import { progress, ended, decorate } from './progress.js';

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

// true: yes, false: the other button, null: Esc, or closed in any other way.
// The dangerous ones start on "no", so that Enter does not confirm them.
function ask(title, html, yes = 'OK', no = 'Abbrechen', { careful = false, go = false } = {}) {
  const d = $('ask');
  $('ask-title').textContent = T(title);
  $('ask-text').innerHTML = T(html);
  $('ask-yes').textContent = T(yes);
  $('ask-no').textContent = T(no);
  $('ask-no').hidden = !no;
  d.showModal();
  if (careful) $('ask-no').focus();
  if (go) $('ask-yes').focus(); // Enter is the safe answer here, not the first button
  return new Promise((res) => {
    $('ask-yes').onclick = () => { d.close(); res(true); };
    $('ask-no').onclick = () => { d.close(); res(false); };
    closed(d, res);
  });
}
// Esc, twice Esc (no "cancel" event then) or anything else that closes a dialog. The
// "close" of the one before arrives late, when the next may be open already.
function closed(d, res) {
  d.oncancel = () => res(null);
  d.onclose = () => { if (!d.open) res(null); };
}
// ... with a tick that must be set first
function askTick(title, html, tick, yes, no) {
  const asked = ask(title, `${html}<p><label><input type="checkbox" id="ask-tick"> ${tick}</label></p>`, yes, no, { careful: true });
  const t = $('ask-tick'), y = $('ask-yes');
  y.disabled = true;
  t.onchange = () => { y.disabled = !t.checked; };
  return asked.finally(() => { y.disabled = false; });
}

// 1.3: the settings page - the catalogue the VRX recipe carries (PandoraOS
// 1.4+): each item with its options, their tags and a description. Returns
// the chosen values (every key, chosen or default) or null when cancelled.
const verText = (v) => v.replace(/^v/, '').replace(/-beta(\d+)$/, ' Beta $1'); // 1.12.6-beta1 is shown as 1.12.6 Beta 1
let presetChosen = {};   // what was chosen last time where it is not the default, so the page comes back as left, for another version too
const TAGS = { empfohlen: 'EMPFOHLEN', neutral: '', nicht_empfohlen: 'NICHT EMPFOHLEN', experimentell: 'EXPERIMENTELL' };
const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
// 1.11: the catalogue in the page's language (catalog_en.js), with the
// corrections for both. An image before 1.12.4 starts in German unless told, so
// on the English page its language defaults to English; from 1.12.4 the VRX asks
// at its first start (the option "").
const germanUnlessTold = (it) => it.key === 'ui_lang' && it.default === '0' && it.options?.some((o) => o.value === '1');
function localCatalog(catalog) {
  const c = JSON.parse(JSON.stringify(catalog));
  for (const g of c.groups) {
    if (LANG !== 'de') g.name = L.GROUPS?.[g.name] ?? GROUPS_EN[g.name] ?? T(g.name);
    for (const it of g.items) {
      // the page's language, else English, field by field. First by the German words: the same value can
      // mean something else in an older image (the profiles before 1.12.6 Beta 1), whose texts go by the key
      const say = (get, german) => get(L.ITEMS?.[it.key]) ?? get(ITEMS_EN[it.key]) ?? T(german);
      if (LANG !== 'de') {
        it.label = say((x) => x?.label, it.label);
        it.description = byGerman(it.description) ?? say((x) => x?.description, it.description);
      }
      for (const o of it.options || []) {
        if (LANG !== 'de') {
          o.label = say((x) => x?.options?.[o.value]?.label, null) ?? o.label;
          if (o.note) o.note = byGerman(o.note) ?? say((x) => x?.options?.[o.value]?.note, o.note);
        }
        const fx = FIX[it.key]?.[o.value];
        if (fx) o.label = TX(fx);
      }
      if (LANG !== 'de' && germanUnlessTold(it)) {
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
      const last = presetChosen[it.key];
      const cur = last === undefined || it.options && !it.options.some((o) => o.value === last) ? it.default : last;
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
    $('preset-yes').onclick = () => {
      const v = read();
      presetChosen = Object.fromEntries(items.filter((it) => v[it.key] !== it.default).map((it) => [it.key, v[it.key]]));
      d.close(); res(v);
    };
    $('preset-no').onclick = () => { d.close(); res(null); };
    $('preset-reset').onclick = () => { presetChosen = {}; for (const it of items) { const el = body.querySelector(`[data-key="${it.key}"]`); if (el) el.value = it.default; } paint(); };
    closed(d, res);
  });
}

// A line of text. Whatever ran in that box is over with it, unless `keep`.
function status(which, text, kind = '') {
  ended(which, kind === 'err' ? 'fail' : kind);
  const s = $(`${which}-status`);
  s.className = `status ${kind}`;
  s.innerHTML = T(text);
}
// Something that runs: all of it goes through progress.js.
function show(which, p) { progress(which, { ...p, text: T(p.text) }); }

const logLines = [];
function log(msg, level = 'info') {
  msg = T(msg);
  logLines.push(`${new Date().toLocaleTimeString()} ${level === 'info' ? '' : level.toUpperCase() + ' '}${msg}`);
  $('log').textContent = logLines.slice(-400).join('\n');
  $('log').scrollTop = 1e9;
}

let S = {};          // the backend's state
let selfUpdating = false;

// Is a firmware perhaps half written to this kind of unit? Kept by the program, over
// reloads and restarts, until the unit has proven the result (writing.go).
const marked = (unit) => !!S.writing?.[unit];
async function mark(unit, on) {
  (S.writing ??= {})[unit] = on || marked(unit);
  await api('/api/writing', { body: { unit, on } });
  S.writing[unit] = on;
}
const unmark = (unit) => (marked(unit) ? mark(unit, false).catch((e) => log(e.message, 'warn')) : null);
let busy = false;
window.patcherBusy = () => busy; // the phone stays awake then (handy-serial.js)

async function refresh() {
  S = await api('/api/state');
  $('ver').textContent = verText(S.version);
  betaLock();
  const r = S.release;
  $('rel').innerHTML = T(r ? `Neuestes Release: <b>${r.name || r.tag}</b>` : S.releaseError ? `<span class="bad">GitHub: ${S.releaseError}</span> · eigene Dateien gehen trotzdem` : 'Lade Release von GitHub …');
  const none = S.releaseError ? 'nicht erreichbar' : r ? 'keine Datei für Patcher 1.1 im Release' : '…';
  const vo = chosen('sd'), ao = chosen('air');
  $('sd-rel-name').textContent = T(vo ? `${vo.file} · ${MB(vo.size)}` : none);
  $('air-rel-name').textContent = T(ao ? `${ao.file} (${ao.tag})` : none);
  // 1.7: a newer patcher in the release (the backend says so only on Windows)
  const u = S.patcherUpdate;
  $('upd').hidden = !u || selfUpdating;
  if (u) $('upd').textContent = T(`Patcher ${verText(u.tag)} verfügbar – aktualisieren`);
  return S;
}

// What kind of work a job is doing right now, for the bar.
function jobArt(j) {
  if (j.art) return j.art;
  if (/^Prüfe/.test(j.text) || j.phase === 'verify') return 'pruefen';
  if (j.phase === 'build') return 'bauen';
  return j.kind === 'sd' ? 'schreiben' : 'laden';
}
async function waitJob(which, label, step) {
  for (;;) {
    await new Promise((r) => setTimeout(r, 400));
    const st = await refresh();
    const j = st.job;
    if (!j) continue;
    const frac = j.total ? j.done / j.total : null;
    let text = j.text || label;
    if (j.total) {
      const mb = `${MB(j.done)} von ${MB(j.total)}`, pc = `${Math.round(frac * 100)} %`;
      if (j.kind === 'download') text = `${label}: ${mb}`;
      if (j.phase === 'caddx') text = `${j.text} ${mb}`;
      if (j.phase === 'build') text = `${j.text} ${j.art === 'laden' ? mb : pc}`;
      if (j.kind === 'backup' || j.kind === 'preset') text = `${j.text}: ${mb}`;
      if (j.kind === 'p1build' || j.kind === 'nexus') text = `${j.text}${j.text.endsWith('…') ? '' : ':'} ${j.art === 'laden' ? mb : pc}`;
      if (j.kind === 'p1' || j.kind === 'sd') text = `${j.text}: ${pc}`;
    }
    if (!j.finished) { show(which, { art: jobArt(j), frac, text, step }); continue; }
    if (j.error || j.need || !(which in P1)) ended(which, j.error || j.need ? 'fail' : ''); // a P1 goes on with its next step
    if (j.need === 'betafpv') { const e = new Error(j.error); e.betafpv = j; throw e; }
    if (j.need === 'password') { const e = new Error(j.error); e.password = true; throw e; }
    if (j.need === 'nexus') { const e = new Error(j.error); e.nexus = j.page; throw e; } // Caddx's 18.21.17: for the Nexus, and for Air from 1.14 on
    if (j.need === 'caddx') { const e = new Error(j.error); e.caddx = j.page; throw e; }
    if (j.error) throw new Error(j.error);
    if (j.warn) await ask('Hinweis', `<p>${j.warn}</p>`, 'OK');
    return j;
  }
}

// The Caddx firmware zip: downloaded by the program from Caddx's link; if
// that fails, the user downloads it and picks it here.
async function askCaddx(which, page, neu) {
  const ok = await ask('Original-Firmware von Caddx', neu ? `<p>Der automatische Download hat nicht geklappt. Bitte die ZIP selbst laden:</p>
     <p>1. Im <a href="${page}" target="_blank" rel="noopener">Caddx-Wiki › Ascent HD Firmware</a> bei <b>V18.21.18</b> auf „Click to Download“ klicken.<br>2. Hier „ZIP auswählen“ klicken und die geladene ZIP wählen (nicht entpacken).</p>`
    : `<p>Der Patcher baut PandoraOS aus der <b>Original-Firmware von Caddx</b> zusammen und braucht dafür <b>Ascent_V18.21.10.zip</b>.</p>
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
  await api(`/api/upload?what=${neu ? 'caddx17' : 'caddx'}&name=${encodeURIComponent(f.name)}`, { body: f });
}

// run a job that builds an image; asks for the Caddx zip when needed
async function buildWith(which, start, label) {
  for (let i = 0; i < 3; i++) {
    await start();
    try { return await waitJob(which, label); } catch (e) {
      if (!e.caddx && !e.nexus) throw e;
      await (e.nexus ? askCaddx(which, e.nexus, true) : askCaddx(which, e.caddx));
    }
  }
  throw new Error('Die Caddx-Firmware fehlt.');
}

// ----------------------------------------------------------------- SD --

let sdFrom = 'release';
let disks = [];
let disk = null; // the one chosen: not its number alone, Windows gives that to the next card too
const sameDisk = (a, b) => !!a && !!b && a.number === b.number && a.serial === b.serial && a.size === b.size;
const diskName = (d) => `${esc(d.name || 'Wechseldatenträger')} · ${GB(d.size)}`;
const chosenDisk = () => disks.find((x) => String(x.number) === $('disk').value);

async function loadDisks() {
  if (window.HANDY) return; // the phone's page for cards is handy.html
  const sel = $('disk');
  let all = [];
  try {
    all = (await api('/api/disks')) ?? [];
  } catch (e) { status('sd', `Karten konnten nicht gelesen werden: ${e.message}`, 'err'); }
  disks = all.filter((d) => !d.hard);
  const hard = all.filter((d) => d.hard);
  sel.innerHTML = T(!disks.length ? '<option value="">Keine SD-Karte gefunden – Karte einstecken und ↻ drücken</option>' : '<option value="">Bitte die SD-Karte auswählen</option>');
  for (const d of disks) {
    const o = document.createElement('option');
    o.value = String(d.number);
    o.textContent = T(`${d.name || 'Wechseldatenträger'} · ${GB(d.size)}${d.letters?.length ? ` · Laufwerk ${d.letters.join(', ')}:` : ''} (${d.bus}, Datenträger ${d.number})`);
    sel.append(o);
  }
  // only one drive, and clearly a card: that one. Otherwise the user says which.
  disk = disks.find((d) => sameDisk(d, disk)) ?? (disks.length === 1 && disks[0].card ? disks[0] : null);
  sel.value = disk ? String(disk.number) : '';
  $('disk-hard').hidden = !hard.length;
  $('disk-hard').textContent = hard.length ? T(`Nicht angeboten, weil Festplatte oder zu groß: ${hard.map((d) => `${d.name || '?'} (${GB(d.size)})`).join(', ')}`) : '';
}
$('disk').onchange = () => { disk = chosenDisk() ?? null; };
// What the user has to say yes to before a drive is overwritten. Not clearly a card: with a tick.
function askDisk(d, title, html, yes) {
  if (!d.doubt) return ask(title, html, yes);
  return askTick(title, `<div class="beta"><b>⚠ Ist das wirklich die SD-Karte?</b><span>${T(`Dieses Laufwerk könnte auch eine Festplatte, SSD oder ein großer USB-Stick sein: ${diskName(d)}. Alles darauf wird gelöscht.`)}</span></div>${html}`,
    T(`Ja, ${diskName(d)} ist die Karte, die überschrieben werden soll.`), yes);
}

function pickSd(from) {
  if (busy) return;
  sdFrom = from;
  $('sd-rel').classList.toggle('on', from === 'release');
  $('sd-own').classList.toggle('on', from === 'file');
}

async function uploadFile(which, file) {
  status(which, `Übernehme ${file.name} …`);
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
  let d = chosenDisk();
  if (!d) { status('sd', 'Bitte zuerst eine SD-Karte auswählen.', 'err'); return; }
  busy = true; render();
  try {
    // 1. the firmware
    if (sdFrom === 'release') {
      const v = chosen('sd');
      if (!v) throw new Error(S.release ? 'Das neueste Release enthält noch keine Datei für den Patcher 1.1 (.pandora). Unter „Eigene Datei“ die .pandora-Datei wählen.' : 'Das Release ist nicht erreichbar. Unter „Eigene Datei“ ein Image wählen.');
      if (!(S.sd?.from === 'github' && S.sd?.tag === v.tag)) {
        await buildWith('sd', () => api(`/api/use?what=sd&tag=${encodeURIComponent(v.tag)}`, { method: 'POST' }), 'Lade VRX-Rezept');
      }
    } else if (S.sd?.from !== 'file') throw new Error('Bitte unter „Eigene Datei“ ein Image auswählen.');
    const img = esc(S.sd.name), ver = S.sd.from === 'github' && S.sd.tag ? `PandoraOS ${esc(fwVer(chosen('sd')))}` : '';

    // 1b. (1.3) the settings, where the firmware takes them
    let preset = '';
    if (S.sd.catalog && $('preset-ask').checked) {
      const v = await presetDialog(S.sd.catalog);
      if (!v) { status('sd', 'Abgebrochen. Es wurde nichts verändert.'); return; }
      status('sd', 'Übernehme die Einstellungen ins Image …');
      const r = await setPreset(v);
      preset = r.changed ? `mit ${r.changed} geänderten Einstellung(en)` : 'mit den Standard-Einstellungen';
      status('sd', `Image ${preset}.`);
    } else if (S.sd.catalog) {
      // the checked image itself: from 1.12.4 the VRX asks for its language; an older one starts in English from the English page (1.11)
      const en = LANG !== 'de' && S.sd.catalog.groups?.some((g) => g.items.some(germanUnlessTold));
      await setPreset(en ? { ui_lang: '1' } : {});
    }

    // 2. sure?
    if (!await askDisk(d, 'SD-Karte überschreiben?',
      `${sdFrom === 'release' ? preNote('sd') : ''}<p><b>${diskName(d)}</b>${d.letters?.length ? ` (Laufwerk ${d.letters.join(', ')}:)` : ''}</p>
       <p>Alles auf dieser Karte wird <b>gelöscht</b> und durch <b>${ver || img}</b>${preset ? ` (${preset})` : ''} ersetzt.</p>`, 'Weiter')) { status('sd', 'Abgebrochen. Es wurde nichts verändert.'); return; }

    // 3. its files, if there are any. Looked at anew: another card may be in the same reader by now
    let saved = '';
    status('sd', 'Lese die Karte neu ein …');
    await loadDisks();
    d = disks.find((x) => sameDisk(x, d));
    if (!d) throw new Error('die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen');
    if (d.letters?.length) {
      const save = await ask('Vorhandene Dateien sichern?',
        `<p>Auf der Karte sind Dateien (z. B. Aufnahmen, Logs, Flugberichte). Sollen sie vorher auf deinen PC kopiert werden?</p>
         <p class="sub">Ziel: Dokumente\\PandoraOS-Sicherung\\&lt;Datum&gt;</p>`, 'Ja, sichern', 'Nein, nicht sichern', { go: true });
      if (save === null) { status('sd', 'Abgebrochen. Es wurde nichts verändert.'); return; }
      if (save) {
        await api('/api/backup', { body: { disk: d.number, serial: d.serial, size: d.size } });
        const j = await waitJob('sd', 'Sichere Dateien');
        if (j.missed && !await ask('Nicht alles gesichert', missedText(j)
          + (j.result ? `<p>Der Rest liegt in <span class="mono">${esc(j.result)}</span>.</p>` : '')
          + '<p><b>Beim Überschreiben gehen die fehlenden Dateien verloren.</b> Trotzdem weitermachen?</p>', 'Trotzdem überschreiben', 'Abbrechen', { careful: true })) {
          status('sd', 'Abgebrochen. Die Karte wurde nicht verändert.');
          return;
        }
        if (j.result) {
          saved = j.result;
          status('sd', `${j.text} in <span class="mono">${j.result}</span> <button class="btn ghost small" id="open-backup">Ordner öffnen</button>`, 'done');
          $('open-backup').onclick = () => api(`/api/open?path=${encodeURIComponent(j.result)}`, { method: 'POST' });
          await new Promise((r) => setTimeout(r, 1200));
        }
      }
    } else if (!await ask('Karte nicht lesbar', '<p>Windows kann auf dieser Karte nichts lesen. Falls Aufnahmen darauf sind, lassen sie sich hier nicht sichern und gehen beim Überschreiben verloren.</p><p>Bei einer neuen, noch leeren Karte ist das in Ordnung.</p>', 'Trotzdem überschreiben', 'Abbrechen', { careful: true })) {
      status('sd', 'Abgebrochen. Die Karte wurde nicht verändert.');
      return;
    }

    // 4. write (Windows asks for admin rights)
    $('sd-hint').hidden = false;
    status('sd', 'Windows fragt gleich nach Admin-Rechten: mit <b>Ja</b> bestätigen.');
    await api('/api/sd/write', { body: { disk: d.number, serial: d.serial, size: d.size, verify: $('verify').checked, sure: true } });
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

// The settings into the image: a copy of it, with the bar.
async function setPreset(values) {
  const r = await api('/api/preset', { body: { values } });
  if (r.job) await waitJob('sd', 'Übernehme die Einstellungen ins Image');
  return r;
}
// What a backup could not read, by name.
function missedText(j) {
  const more = j.missed - j.missedNames.length;
  return `<p>${T(`Diese Dateien oder Ordner ließen sich nicht lesen und fehlen in der Sicherung (${j.missed}):`)}</p><ul class="mono">${j.missedNames.map((n) => `<li>${esc(n)}</li>`).join('')}</ul>${more > 0 ? `<p>${T(`und ${more} weitere`)}</p>` : ''}`;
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
let auto = null; // the air firmware being fetched without anybody having asked: the beta switch may end that
const wantsAir = () => betaOff() && $('vrx-model').value === 'pro'; // whoever is here for another device does not wait for it
function autoLoad() {
  if (busy) { status('air', 'Für den Ascent Lite / Lite+ hier „Version von GitHub“ anklicken, dann wird die Firmware geholt.'); return; }
  auto = loadAirFirmware().finally(() => { auto = null; render(); });
  render();
}

async function loadAirFirmware() {
  if (busy) return; // from the first moment on: nothing else starts meanwhile, and nothing else is unlocked at the end
  busy = true; render();
  try {
    if (A.from === 'release') {
      await refresh();
      const v = chosen('air');
      if (!v) { showChecks(S.releaseError ? 'Release nicht erreichbar: eigene Datei wählen.' : S.release ? 'Das neueste Release enthält noch keine Datei für den Patcher 1.1: unter „Eigene Datei“ die .pandora-Datei wählen.' : 'Release wird noch geladen …'); return; }
      if (!(S.air?.from === 'github' && S.air?.tag === v.tag)) {
        await buildWith('air', () => api(`/api/use?what=air&tag=${encodeURIComponent(v.tag)}`, { method: 'POST' }), 'Lade Air-Rezept');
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
      : airOld() ? `✖ ${airOld()}` : A.profile ? 'Firmware geprüft. „Air Unit patchen“ drücken.' : 'Firmware geprüft. Jetzt die Air Unit verbinden.', A.verdict.ok && !airOld() ? '' : 'err');
  } catch (e) {
    showChecks(e.message);
    status('air', `✖ ${D(e.message)}`, 'err');
  } finally { busy = false; render(); }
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
  if (busy && !auto) return;
  if (A.link) { await A.link.close().catch(() => {}); disconnected(); return; }
  if (otherLinked('air')) { status('air', '✖ Erst das verbundene Gerät trennen.', 'err'); return; }
  if (!('serial' in navigator)) { status('air', '✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
  let port;
  // OpenIPC on an air unit is a network adapter as a rule: the browser's list stays empty
  // then, and only Windows can say why.
  api('/api/air/openipc').then((r) => { if (r.openipc && !port) status('air', `✖ ${OPENIPC}`, 'err'); }, () => {});
  try { port = await navigator.serial.requestPort({ filters: CONNECT_FILTERS }); } catch { return; }
  if (auto) { // whoever has the unit at hand does not wait for a firmware that may not go on it
    await api('/api/stop', { method: 'POST' }).catch(() => {});
    while (auto) await auto;
  }
  if (busy) return;
  const usbProfile = profileForUsb(port.getInfo());
  if (!usbProfile) { status('air', '✖ Das ist keine Air Unit, die der Patcher kennt.', 'err'); return; }
  const link = new WebSerialLink(port, {
    acceptPort: (info) => profileForUsb(info) === usbProfile,
    serial: usbProfile.transport.serial, filters: usbProfile.meta.usb, log,
    onNeedPort: askForPort, onPortBack: () => { $('reselect').hidden = true; A.portRequest = null; },
  });
  status('air', 'Verbinde …');
  try { await link.open(); } catch (e) {
    status('air', `✖ Port lässt sich nicht öffnen (${D(e.message)}). Andere Programme schließen, die die Air Unit benutzen (Caddx-Tool, fpvOS Flasher in einem anderen Tab).`, 'err');
    return;
  }
  A.link = link;
  A.session = usbProfile.transport.protocol.createSession(link, log, usbProfile.transport);
  try {
    A.info = await A.session.deviceInfo({ timeoutMs: usbProfile.transport.timeouts.connect ?? 6000 });
    const stranded = leftInUpdateMode(A.info, port.getInfo());
    A.profile = stranded ? null : profileForDevice(A.info, port.getInfo());
    log(`verbunden: ${A.info.firmware || A.info.name} (hw ${A.info.hardware}, sn ${A.info.serial})`);
    const openipc = !stranded && port.getInfo().usbVendorId === 0x1d76 && await runsOpenIPC(A.session, A.info);
    if (openipc) A.profile = null; // so nothing can be flashed or switched
    if (airRuns(A.info, A.profile)) { await unmark('air'); await unmark('air-sends'); }
    const writes = A.profile?.meta.id === 'ascent-air' && airWrites(A.info); // it says so itself
    if (writes) await mark('air', true).catch((e) => log(e.message, 'warn'));
    await airNew();
    if (stranded) status('air', marked('air') ? `✖ Die Air Unit ist noch im Update-Modus. ${AIR_KEEP}`
      : marked('air-sends') ? '✖ Die Air Unit ist noch im Update-Modus. Installiert wurde noch nichts: USB und Strom abziehen, wieder anstecken, dann neu verbinden und erneut patchen.'
      : '✖ Die Air Unit ist noch im Update-Modus eines früheren Versuchs. Schreibt gerade ein anderes Programm darauf, erst 15 Minuten warten. Dann USB und Strom abziehen, wieder anstecken, neu verbinden.', 'err');
    else if (openipc) status('air', `✖ ${OPENIPC}`, 'err');
    else if (!A.profile) status('air', '✖ Dieses Gerät wird nicht unterstützt.', 'err');
    else if (N.need && !N.auto) status('air', N.o ? N_TICK : 'Air Unit verbunden.');
    else if (A.profile.meta.id !== 'ascent-air') status('air', VRX_IDS.includes(A.profile.meta.id) ? (betaOff() ? `✖ Das ist ein Ascent VRX (ohne Pro). ${BETA_HINT}` : '✖ Das ist ein Ascent VRX: links den Ascent VRX auswählen.') : `✖ Das ist ${A.profile.meta.name}, nicht der Ascent Lite / Lite+. ${elsewhere(A.profile.meta.id)}`, 'err');
    else if (writes) status('air', AIR_WRITES, 'err');
    else if (A.verdict && !A.verdict.ok) status('air', '✖ Brick-Schutz: dieses Image wird nicht geflasht.', 'err');
    else if (airOld()) status('air', `✖ ${airOld()}`, 'err');
    else status('air', 'Air Unit verbunden.');
  } catch (e) {
    log(`keine Antwort: ${e.message}`, 'error');
    status('air', '✖ Die Air Unit antwortet nicht. Ein paar Sekunden warten, bis sie gestartet ist, dann neu verbinden. Andere USB-Geräte (Flugcontroller) abziehen.' + (marked('air') ? ` ${AIR_KEEP}` : ''), 'err');
    await link.close().catch(() => {});
    A.link = A.session = A.info = A.profile = null;
  }
  link.closed.then(() => { if (A.link === link && !busy) disconnected(); });
  if (A.image) A.image = await prepareFirmware(A.image.file, { profile: A.profile }).catch(() => A.image);
  render();
  // the download stopped above, or another version now
  if (betaOff() && A.from === 'release' && !A.image && (!N.need || N.auto) && chosen('air') && !busy) autoLoad();
}

// ------------------- an air unit with Caddx's newer software (18.21.17) ----
// It takes nothing made for 18.21.10, and the stable version may still be that. Then the page
// takes the one that goes on it by itself, with the beta switch off too, after one tick. The
// same for a Nexus at the Ascent's button. The VRX on the left has nothing to do with it.
// auto: it is the finished version already chosen, so there is nothing to tick.
const N = { need: '', o: null, ok: false, auto: false }; // need: 'air', 'nexus' or nothing to say; o: the version for it
const N_TICK = 'Air Unit verbunden. Darüber das Häkchen setzen.';
const nVer = (o) => /^PandoraOS-(?:Air|Nexus)-(\d+\.\d+(?:\.\d+)?)/.exec(o.file)?.[1] ?? '';
const nFits = (what) => (S.options?.[what] ?? []).filter((o) => what === 'nexus' || above(nVer(o).split('.').slice(0, 2).map(Number), [1, 13]));
async function airNew() {
  Object.assign(N, { need: '', o: null, ok: false, auto: false });
  const id = A.profile?.meta.id, v = caddxOf(A.info), ours = !!A.profile && A_DESC(A.info).fpvos;
  const what = id === 'ascent-nexus' ? 'nexus' : 'air';
  const air = id === 'ascent-air' && !airWrites(A.info) && !tooLow(A.info) && !unknownCaddx(A.info) && !!v && above(v, [18, 21, 10]);
  if (what === 'nexus' ? !betaOff() : !air) {
    if (id === 'ascent-air' && S.airNew && !airWrites(A.info)) { // an older unit after a newer one: back to the stable list
      await api('/api/air/new', { body: { on: false } });
      delete picked.air;
      await refresh();
      if (A.from === 'release' && S.air?.tag !== chosen('air')?.tag) { A.image = A.verdict = null; showChecks(); }
    }
    return;
  }
  if (what === 'air') {
    const fits = A.image && A.verdict?.ok && !above(BASE, A.image.parsed.version);
    const now = A.from === 'release' ? chosen('air') : null;
    if (!ours && now && !now.beta && nFits('air').includes(now) && (fits || betaOff())) {
      if (!fits) { A.image = A.verdict = null; showChecks(); }
      Object.assign(N, { need: 'air', o: now, ok: true, auto: true });
      return;
    }
    if (fits && (A.verdict.app !== 'caddx' || A.from === 'release')) return;
    if (ours && (A.from === 'file' || picked.air || !betaOff())) return; // PandoraOS on it takes older ones too: the user's choice
  }
  if (!nFits(what).length) {
    try { await api('/api/air/new', { body: { on: true } }); await refresh(); } catch (e) { log(e.message, 'warn'); }
  }
  const l = nFits(what);
  N.o = (betaOff() && l.find((o) => !o.beta)) || l[0] || null;
  N.need = what;
  if (ours && what === 'air' && N.o) { // had it before: nothing to ask, only not the older one
    N.need = '';
    picked.air = optKey(N.o);
    A.image = A.verdict = null;
  }
}
function airNewBox() {
  const o = N.o;
  const on = !!A.info && !!N.need && !(N.auto && (A.from !== 'release' || !chosen('air') || optKey(chosen('air')) !== optKey(o)));
  $('air-new').hidden = !on;
  if (!on) return;
  const name = o ? `Air ${nVer(o)}${o.beta ? ' (Beta)' : ''}` : '';
  $('air-new-t').textContent = T(N.need === 'nexus' ? 'Das ist ein Caddx Nexus X5 / X5S.' : 'Deine Air Unit hat die neue Caddx-Software.');
  $('air-new-x').innerHTML = T(!o ? 'Dafür braucht es PandoraOS Air 1.14 oder neuer. Die Liste von GitHub lässt sich gerade nicht laden: Internet prüfen und neu verbinden.'
    : N.need === 'nexus' ? `Für ihn nehme ich <b>${name}</b>.` : `Dafür nehme ich <b>${name}</b>. Der VRX bleibt dabei, wie er ist.`);
  $('air-new-l').hidden = !o || N.auto;
  $('air-new-w').textContent = T(N.need === 'nexus' ? 'Verstanden, weiter zum Nexus' : 'Verstanden, diese Version nehmen');
  $('air-new-ok').checked = N.ok;
  $('air-new-ok').disabled = busy;
}
$('air-new-ok').onchange = async (e) => {
  if (busy || !N.o) { e.target.checked = N.ok; return; }
  N.ok = e.target.checked;
  if (N.need === 'nexus') {
    picked.nexus = optKey(N.o);
    betaLock();
    $('air-model').value = 'nexus';
    await changeModel('right');
    status('nexus', 'Erst bei „Flugsteuerung“ auf „X5 oder X5S erkennen“ klicken.');
    return;
  }
  if (N.ok) { picked.air = optKey(N.o); pickAir('release'); return; }
  delete picked.air;
  A.image = A.verdict = null;
  showChecks(); status('air', N_TICK); render();
};


function disconnected() {
  N.need = '';
  A.link = A.session = A.info = A.profile = null;
  log('Air Unit getrennt');
  render();
}

const AIR_KEEP = 'Sie schreibt vielleicht noch: 15 Minuten am Strom lassen und nichts abziehen, dann neu verbinden und erneut patchen. Klappt das nicht: Strom anlassen und im Discord melden.';
const AIR_WRITES = '✖ Die Air Unit schreibt noch. 15 Minuten am Strom lassen und nichts abziehen, dann neu verbinden. Klappt das nicht: Strom anlassen und im Discord melden.';
const UNIT_GONE = 'Das Gerät ist nicht mehr verbunden. Es wurde nichts verändert. Neu verbinden und nochmal versuchen.';
// Started normally from its flash: nothing is half written then. Caddx's updater says OK,
// fpvOS's its mode - or what it is writing right now, under its normal name (lite.c).
const airRuns = (info, profile) => profile?.meta.id === 'ascent-air' && info.name !== 'Ascent' && /^(OK|normal mode|bridge mode)?$/.test(info.detail ?? '');
const airWrites = (info) => /^(installer starting|checking the image|selecting bank|writing |switching to bank|installed in bank)/.test(info?.detail ?? '');
// The version a unit says it runs. Every firmware for it has the same name, so that tells nothing.
const airSays = (info) => (A_DESC(info).fpvos ? (info.sdk ?? '').trim() : 'caddx');
const A_DESC = (info) => getProfile('ascent-air').meta.describe(info);
const airName = (app) => (app === 'caddx' ? 'Caddx-Firmware' : app);

// What a flash came to, by what the unit says afterwards. "Done" only if that is the new version.
function airResult(before, after, want, secs) {
  if (!after) return [want ? `✖ Nicht bestätigt: Die Air Unit hat sich nach dem Schreiben nicht wieder gemeldet. Neu verbinden: Steht oben nicht <b>${esc(airName(want))}</b>, nochmal patchen.`
    : '✖ Nicht bestätigt: Die Air Unit hat sich nach dem Schreiben nicht wieder gemeldet. Neu verbinden: Steht oben nicht die neue Version, nochmal patchen.', 'err'];
  if (airWrites(after)) return [AIR_WRITES, 'err'];
  const has = airSays(after);
  if (want ? has === want : has && has !== airSays(before)) return [`✔ Fertig in ${secs} s. Die Air Unit meldet jetzt <b>${esc(airName(has))}</b>.${has === 'caddx' ? '' : ' Im VRX unter INFOS//WLAN › Air-App sollte die neue Version stehen.'}`, 'done'];
  if (!want) return ['✖ Nicht bestätigt: Diese Datei verrät ihre Version nicht, und die Air Unit meldet dieselbe wie vorher. Im VRX unter INFOS//WLAN › Air-App nachsehen und im Zweifel nochmal patchen.', 'err'];
  return [`✖ Nicht installiert: Die Air Unit läuft noch mit <b>${esc(airName(has) || '?')}</b>, nicht mit <b>${esc(airName(want))}</b>. Strom oder USB waren wohl zu früh weg. Bitte nochmal patchen.`, 'err'];
}

function airPlan() {
  return evaluateSelection({ info: A.info, profile: A.profile, image: A.image });
}
const airOld = () => (A.profile?.meta.id === 'ascent-air' ? tooLow(A.info) || (A.verdict?.ok ? tooOld(A.info, A.profile, A.image) : '') : '');
// Images up to Air 1.13 (and Caddx's own as they come) write the boot loader too.
const airWritesBoot = () => !!A.image?.parsed?.sections?.some((s) => s.name === 'boot' && s.upgrade);

async function airGo() {
  if (busy || !A.image || !A.verdict?.ok || !A.session) return;
  const plan = airPlan();
  if (!plan.canFlash) { status('air', '✖ ' + (plan.issues.filter((i) => i.level === 'error').map((i) => D(i.text)).join(' ') || 'Nicht flashbar.'), 'err'); return; }
  if (airOld()) { status('air', `✖ ${airOld()}`, 'err'); return; }
  const model = A.profile.meta.describe(A.info).model, link = A.link;
  if (!await ask('Air Unit patchen?', `${A.from === 'release' ? preNote('air') : ''}${airWritesBoot() ? '<div class="beta"><b>⚠ Strom auf keinen Fall unterbrechen!</b><span>Diese Firmware schreibt auch den Bootlader neu. Fällt dabei der Strom aus, startet die Air Unit nicht mehr. Ab PandoraOS Air 1.14 bleibt der Bootlader unberührt.</span></div>' : ''}${airWritesBoot() && above(caddxOf(A.info) ?? [0], [18, 21, 10]) ? '<div class="beta"><b>⚠ Älterer Bootlader</b><span>Diese Version ersetzt außerdem den Bootlader durch einen älteren. Lief auf der Air Unit vorher Caddx 18.21.17 oder neuer, hat das noch niemand ausprobiert, und sie startet danach vielleicht nicht mehr. Dann lieber bei Air 1.14 bleiben oder auf die Caddx-Firmware zurückgehen: Beides lässt den Bootlader unberührt.</span></div>' : ''}<p><b>${esc(airName(A.verdict.app) || A.image.name)}</b> auf deine <b>${model}</b> flashen.</p>
    <p class="sub mono">${esc(A.image.parsed.remoteName ?? A.image.name)}</p>
    <p>Air Unit während des Vorgangs <b>nicht abziehen</b>. Sie startet am Ende neu.</p>`, 'Patchen')) return;
  if (A.link !== link) { status('air', `✖ ${UNIT_GONE}`, 'err'); return; } // unplugged while the question stood there
  busy = true; render();
  const t0 = Date.now(), before = A.info, held = marked('air');
  let writing = false; // all of it sent: the unit starts writing by itself
  // Two notes: until all of it is sent, nothing can be half written, and cutting the power is the way out.
  // The second one is made well before the end, so that it is on the disk when the writing starts.
  let noted = null;
  const note = (unit) => mark(unit, true).catch((e) => log(e.message, 'warn'));
  await note('air-sends');
  nameFor(before, A.image);
  try {
    const after = await flashFirmware(A.session, A.profile, A.image, {
      info: A.info, usbInfo: A.link.port.getInfo(), unlock: plan.unlockSelected,
      progress: ({ stage, frac, text }) => { if (stage === 'install' || frac > 0.6) noted ??= note('air'); if (stage === 'install' || frac > 0.799) writing = true; if ($('reselect').hidden) show('air', { art: stageArt(stage, text), frac, text: `${D(text ?? stage)}` }); }, log,
    });
    await noted;
    const secs = Math.round((Date.now() - t0) / 1000);
    api('/api/tidy', { method: 'POST' }).catch(() => {}); // old images go, the two newest stay
    if (after && !airWrites(after)) { await unmark('air'); await unmark('air-sends'); } // it has started from its flash
    status('air', ...airResult(before, after, A.verdict.app, secs));
    log(`${after ? `Air Unit meldet ${airSays(after) || '?'}` : 'Air Unit meldet sich nicht'}, erwartet ${A.verdict.app || '?'}, ${secs} s`);
    if (after) { N.need = ''; A.info = after; A.profile = profileForDevice(after, A.link.port.getInfo()); }
  } catch (e) {
    await noted;
    const refused = isRefused(before, e) && !held;
    if (!writing && !held || refused) await unmark('air');
    if (refused) status('air', `✖ ${REFUSED}`, 'err');
    else status('air', `✖ ${D(e.message)} ${writing || held ? AIR_KEEP : 'Installiert wurde noch nichts. Neu verbinden und erneut patchen. Reagiert die Air Unit nicht mehr: USB und Strom abziehen, wieder anstecken, neu verbinden.'}`, 'err');
    log(`Fehler: ${e.message}`, 'error');
  } finally {
    ended('air');
    $('reselect').hidden = true;
    busy = false;
    if (!A.link?.writer) disconnected();
    render();
  }
}

async function toStock() {
  if (busy || !A.session || !A.profile) return;
  const r = A.profile.meta.stockReturn, link = A.link;
  const kind = typeof r === 'function' ? r(A.info ?? {}) : r;
  if (!A.profile.meta.describe(A.info).fpvos) {
    await ask('Zurück auf Caddx', '<p>Diese Air Unit läuft schon mit der Caddx-Firmware.</p>', 'OK', '');
    return;
  }
  if (kind !== 'bank' && kind !== 'bank-if-kept') {
    // 1.5.1: no Caddx firmware left on the unit - the patcher takes it from the Caddx zip and flashes it
    // the one its boot loader goes with: a unit on Air 1.14 has 18.21.17's kernel, earlier ones 18.21.10's
    const neu = /_18_21_17$/.test(A.info.firmware ?? ''), name = neu ? 'Ascent_H_Sky_18_21_17.img' : 'Ascent_H_Sky_18_21_10.img';
    if (!await ask('Zurück auf Caddx-Firmware?', '<p>Auf dieser Air Unit liegt keine Caddx-Firmware mehr bereit (ein PandoraOS-Update hat sie überschrieben).</p>'
      + (neu ? '<p>Der Patcher nimmt die Original-Firmware <b>Ascent_H_Sky_18_21_17.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx), prüft sie und flasht sie.</p>'
        : '<p>Der Patcher nimmt die Original-Firmware <b>Ascent_H_Sky_18_21_10.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx), prüft sie und flasht sie.</p>'), 'Laden und flashen')) return;
    try {
      busy = true; render();
      await buildWith('air', () => api(`/api/caddx/air${neu ? '?v=18.21.17' : ''}`, { method: 'POST' }), 'Lade die Caddx-Firmware');
      busy = false;
      A.from = 'file';
      $('air-rel').classList.remove('on'); $('air-own').classList.add('on');
      $('air-own-name').textContent = T(`${name} (Caddx-Original)`);
      await refresh();
      await loadAirFirmware();
      if (A.link !== link) throw new Error(UNIT_GONE);
      if (A.image && A.verdict?.ok) await airGo();
    } catch (e) { status('air', `✖ ${D(e.message)}`, 'err'); }
    finally { busy = false; render(); }
    return;
  }
  if (!await ask('Zurück auf Caddx-Firmware?', '<p>Die Air Unit startet die Caddx-Originalfirmware, die auf ihrem zweiten Speicher liegt.</p><p>PandoraOS bleibt installiert, startet aber erst wieder, wenn du es hier erneut patchst.</p>', 'Umschalten')) return;
  if (A.link !== link) { status('air', `✖ ${UNIT_GONE}`, 'err'); return; }
  busy = true; render();
  try {
    const res = await A.profile.transport.protocol.deviceMode(A.session, 'stock');
    if (res.status !== 0) throw new Error(`Die Air Unit lehnt ab: ${D(res.detail) || res.status}`);
    status('air', '✔ Die Air Unit startet jetzt die Caddx-Firmware.', 'done');
  } catch (e) {
    if (e instanceof LinkLostError) status('air', '✖ Die USB-Verbindung ist abgerissen, bevor das Gerät geantwortet hat. Ob es umgeschaltet hat, ist nicht sicher: Strom anlassen, eine Minute warten und nachsehen, welche Firmware startet.', 'err');
    else status('air', `✖ ${D(e.message)}`, 'err');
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
  } catch (e) { status('air', `✖ ${D(e.message)}`, 'err'); }
}

async function retryRelease() {
  $('rel').textContent = T('Lade Release von GitHub …');
  try { S = await api('/api/release', { method: 'POST' }); } catch { /* shown by refresh */ }
  await refresh();
}

// ---------------------------------------------------------------------- UI --

let hsWindow = null; // the window for highscores on a card: gone while the page is at work
function render() {
  hsWindow?.update();
  const connected = !!A.info && !!A.profile;
  showModels();
  $('unit').innerHTML = T(connected
    ? `<b>${A.profile.meta.describe(A.info).model}</b> · ${(airWrites(A.info) ? A.info.sdk : A.profile.meta.describe(A.info).firmware) ?? ''} <span class="sub">(sn ${A.info.serial ?? '?'})</span>`
    : A.info ? `${A.info.firmware || A.info.name}` : 'Nicht verbunden.');
  $('connect').textContent = T(A.link ? 'Trennen' : 'Verbinden');
  $('connect').disabled = busy && !auto;
  let can = connected && !!A.image && !!A.verdict?.ok && A.profile.meta.id === 'ascent-air';
  if (can) can = airPlan().canFlash && !airOld() && !(N.need && !N.ok && A.from === 'release');
  airNewBox();
  const writes = connected && airWrites(A.info);
  $('air-go').disabled = busy || !can || writes;
  $('stock').disabled = busy || !connected || writes || A.profile.meta.id !== 'ascent-air';
  $('sd-go').disabled = busy;
  for (const id of ['sd-rel', 'sd-own', 'air-rel', 'air-own', 'disk', 'disk-refresh', 'verify', 'preset-ask', 'rescue', 'logs-go', 'backup-go', 'set-save', 'set-restore', 'sd-format']) $(id).disabled = busy;
  for (const id of ['sd-ver', 'air-ver']) $(id).disabled = busy;
  $('beta-on').disabled = $('lang').disabled = busy && !auto;
  betaSw?.setDisabled(busy && !auto);
  $('vrx-model').disabled = busy && !auto; // choosing a P1 ends that download
  $('air-model').disabled = busy;
  if (typeof renderVrx === 'function' && $('vrx-go')) renderVrx();
  for (const k in P1) P1[k].render();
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
    `<p>Im neuesten Release gibt es den <b>Patcher ${verText(u.tag)}</b> (diese Version: ${verText(S.version)}).</p>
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
navigator.serial?.addEventListener('disconnect', (e) => { if (A.link && e.target === A.link.port && !busy) A.link.close().catch(() => {}); });
window.addEventListener('beforeunload', (e) => { if (busy) { e.preventDefault(); e.returnValue = ''; } });


// ------------------------------------------------- ASCENT VRX (1.8-avrx1) --
// The standard Ascent VRX (AR9311). The fpvOS Flasher's own code does the work
// (./fpvos, our changes: ./fpvos/README.txt): from Caddx's stock 17.5.3, 17.5.8 or 18.21.10 it loads
// its RAM updater and installs the bundle; a VRX already on fpvOS/PandoraOS
// takes the bundle through its own recovery service. Back to stock: Caddx's VRX
// image of the stock version the VRX ran before, made into a kernel/DTB
// restoration bundle and checked against the stock system the VRX keeps.
// 1.12.4: the bundle comes like the P1's (p1build.go): the version chosen, or a file of the user's own.
const V = { link: null, session: null, info: null, profile: null, image: null, own: '', built: '', portRequest: null, note: null };

// ------------------------------------------------------ 1.12.4: beta ----
// One patcher for everyone. Off (the default): the released devices and versions
// only (freigabe.js). On: the devices still in test, and GitHub's pre-releases.
const BETA_HINT = 'PandoraOS für dieses Gerät ist noch Beta: unter „Weitere Optionen“ die „Beta-Versionen“ einschalten.';
function betaOff() { return S.beta !== true; }
// k: a device's value in one of the two lists at the top
const isReleased = (k) => RELEASED.includes({ pro: 'sd', ascent: 'air' }[k] ?? P1_DEVICES[k]?.board ?? k);
let wasOff = null;
let betaSw = null; // neon.js; without it the plain tick box stays
function betaLock() {
  const off = betaOff();
  const changed = wasOff !== off;
  wasOff = off;
  $('beta-badge').hidden = off;
  $('beta-hint').hidden = !off || !S.version; // not before it is known
  $('beta-on').checked = !off;
  $('p1-note').hidden = off && !isReleased('p1v');
  betaSw?.set(!off);
  for (const [sel, std] of [['vrx-model', 'pro'], ['air-model', 'ascent']]) for (const o of $(sel).options) { // all but the released one
    const v = o.value;
    if (v === std) continue;
    if (isReleased(v)) o.textContent = o.textContent.replace(/\s*·\s*B[EÊ]TA$/, '');
    const no = off && !isReleased(v) && !(v === 'nexus' && S.airNew);
    o.hidden = o.disabled = no;
    if (no && $(sel).value === v) $(sel).value = std;
  }
  for (const o of document.querySelectorAll('option.soon')) o.hidden = off; // named, never to be chosen: no firmware for them yet
  if (!off) $('p1-hint').hidden = true;
  for (const [sel, what] of [['sd-ver', 'sd'], ['air-ver', 'air']]) {
    $(sel).hidden = off && !(what === 'air' && S.airNew);
    fillVersions($(sel), what);
  }
  for (const id of ['sd-rel', 'air-rel']) $(id).firstChild.nodeValue = T(off && !(id === 'air-rel' && S.airNew) ? 'Neuestes Release' : 'Version von GitHub');
  showModels();
  if (changed) render(); // it ran before the program had said whether the switch is on
}

// The versions on offer, newest first (beta.go). The newest is chosen until the user takes another.
const picked = {};
const optKey = (o) => o.tag || `file:${o.file}`;
function chosen(what) {
  const l = S.options?.[what] ?? [];
  return l.find((o) => optKey(o) === picked[what]) ?? l[0] ?? null;
}
// fwVer: the version of the package itself. A release may carry the packages of the one before it (1.12.7
// those of 1.12.6): then the list says both, so nobody takes it for an update of the device.
const fwVer = (o) => verText(/^PandoraOS-(?:Air-)?(\d+(?:\.\d+)*(?:-[a-z]+\d+)?)(?:-|\.pandora$)/.exec(o.file)?.[1] ?? o.tag);
const verName = (o) => (o.local ? o.file : fwVer(o) === verText(o.tag) ? verText(o.tag) : `${fwVer(o)} (${o.tag})`);
function fillVersions(sel, what, own) {
  const l = S.options?.[what] ?? [];
  const html = T((own ? `<option value="own" selected>Eigene Datei: ${esc(own)}</option>` : '')
    + (l.map((o) => `<option value="${esc(optKey(o))}">${esc(verName(o))} · ${o.local ? 'neben dem Patcher gefunden' : o.beta ? 'Beta (Vorabversion)' : 'stabil'}</option>`).join('')
      || (own ? '' : '<option value="">keine Version gefunden</option>')));
  if (sel.dataset.html !== html) { sel.dataset.html = html; sel.innerHTML = html; }
  sel.value = own ? 'own' : chosen(what) ? optKey(chosen(what)) : '';
}
const preNote = (what) => (chosen(what)?.beta ? '<div class="beta"><b>⚠ Vorabversion</b><span>Diese Version ist noch nicht fertig getestet. Zurück geht es jederzeit: oben die stabile Version wählen und nochmal patchen.</span></div>' : '');

// The one way to switch. Returns what the switch shows afterwards.
async function setBeta(on, model) {
  if (busy && !auto) { $('beta-on').checked = !betaOff(); return !betaOff(); }
  if (on && !await ask('Beta-Versionen anzeigen?', `<div class="beta"><b>⚠ Noch nicht fertig!</b><span>Beta-Versionen können Fehler haben und ein Gerät im schlimmsten Fall unbrauchbar machen (Brick). Du machst das auf eigenes Risiko.</span></div>
    <p>${isReleased('p1v') ? 'Danach erscheinen Geräte, die noch getestet werden (BETAFPV VR04 HD / HD Pro, P1 Air Unit, P1 AIO, Ascent VRX ohne Pro, Skyzone SteadyDigital, HGLRC Draco VRX, Caddx Nexus X5 / X5S), und Vorabversionen von PandoraOS. Die stabile Version bleibt immer wählbar, und der Schalter lässt sich jederzeit wieder ausschalten.'
      : 'Danach erscheinen Geräte, die noch getestet werden (BETAFPV P1 HD VRX, VR04 HD / HD Pro, P1 Air Unit, P1 AIO, Ascent VRX ohne Pro, Skyzone SteadyDigital, HGLRC Draco VRX, Caddx Nexus X5 / X5S), und Vorabversionen von PandoraOS. Die stabile Version bleibt immer wählbar, und der Schalter lässt sich jederzeit wieder ausschalten.'}</p>`, 'Einschalten')) {
    $('beta-on').checked = !betaOff();
    return !betaOff();
  }
  status('more', on ? 'Suche nach Beta-Versionen …' : 'Schalte die Beta-Versionen aus …'); // at once: ending the download below can take seconds
  try { await api('/api/stop', { method: 'POST' }); } catch { /* the switch says what is wrong */ }
  while (auto) await auto;
  for (const k in P1) await P1[k].close();
  if (V.link) { await V.link.close().catch(() => {}); vrxDisconnected(); }
  busy = true; render();
  const before = chosen('air')?.tag;
  try {
    status('more', on ? 'Suche nach Beta-Versionen …' : 'Schalte die Beta-Versionen aus …');
    await api('/api/beta', { body: { on } });
    for (const k in picked) delete picked[k];
    await refresh();
    status('more', S.releaseError ? `<span class="bad">GitHub: ${esc(S.releaseError)}</span>` : on ? 'Beta-Versionen werden angezeigt.' : 'Nur fertige Versionen werden angezeigt.', S.releaseError ? 'err' : 'done');
  } catch (e) { status('more', `✖ ${esc(e.message)}`, 'err'); }
  busy = false;
  // an air image of the version chosen before must not stay ready to flash
  if (A.from === 'release' && A.image && chosen('air')?.tag !== before) {
    A.image = A.verdict = null; showChecks();
    status('air', 'Die Auswahl hat sich geändert. „Version von GitHub“ anklicken, dann wird die Firmware geholt.');
  }
  if (A.info && !A.image) await airNew();
  if (N.need && !N.auto) status('air', N.o ? N_TICK : 'Air Unit verbunden.');
  else if (wantsAir() && !window.HANDY && A.from === 'release' && !A.image) autoLoad(); // as at every start without beta
  else if (!(betaOff() && window.HANDY) && A.from === 'release' && !A.image) { showChecks(); status('air', 'Für den Ascent Lite / Lite+ hier „Version von GitHub“ anklicken, dann wird die Firmware geholt.'); }
  if (!betaOff() && model) {
    const right = model in RIGHT;
    const sel = right ? 'air-model' : 'vrx-model';
    $(sel).value = model;
    await changeModel(right ? 'right' : 'left');
    $(sel).scrollIntoView({ block: 'center' });
  }
  render();
  return !betaOff();
}
$('beta-on').onchange = (e) => setBeta(e.target.checked);
// Up in the header: leads to the switch, which is far down the page.
$('beta-hint').onclick = () => {
  const m = $('more');
  m.scrollIntoView({ block: 'center', behavior: matchMedia('(prefers-reduced-motion:reduce)').matches ? 'auto' : 'smooth' });
  m.classList.remove('found'); void m.offsetWidth; m.classList.add('found');
};
// The box and the drones (neon.js): only for the eye. Whatever fails there, the tick box and the plain bar do the work.
try {
  const words = texts(Neon.TXT);
  decorate((el) => Neon.progress(el, { text: false, texts: words }));
  betaSw = Neon.betaSwitch($('beta-neon'), { on: !betaOff(), texts: words, onChange: async (v) => (await setBeta(v)) === v });
  $('beta-slot').hidden = true;
} catch (e) { decorate(null); betaSw = null; $('beta-neon').textContent = ''; console.error('neon:', e); }
let hintModel = null;
$('p1-hint-on').onclick = () => setBeta(true, hintModel);
// A P1 at the PC while the switch is off: say where it is.
setInterval(async () => {
  if (!S.version || !betaOff() || busy && !auto || document.hidden) return;
  try {
    const r = await api('/api/p1/plugged');
    hintModel = { 'p1-gnd': 'p1v', 'p1-air': 'p1a', 'p1-aio': 'p1o' }[r.board] ?? null;
    $('p1-hint').hidden = !r.p1 || isReleased(hintModel ?? 'p1v') || !betaOff(); // null: USB does not say which P1
  } catch { /* the next time */ }
}, 4000);

$('sd-ver').onchange = async (e) => { picked.sd = e.target.value; pickSd('release'); await refresh(); };
$('air-ver').onchange = async (e) => { picked.air = e.target.value; await refresh(); pickAir('release'); };

// What a step of the fpvOS Flasher does, for the bar.
const stageArt = (stage, text) => (/verif|check|restart|reboot|done/i.test(`${stage} ${text}`) ? 'pruefen' : /writ|install|flash/i.test(`${stage} ${text}`) ? 'schreiben' : 'laden');

// ----------------------------------------------- 1.12.3: which device ----
// Left the VRX, right the air unit; the VRX Pro and the Ascent Lite+ unless
// chosen otherwise. A device that is not released (freigabe.js) says so in big letters.
const LEFT = { pro: 'box-pro', avrx: 'avrx', p1v: 'box-p1v', vr04: 'box-vr04', vr04p: 'box-vr04p', sky: 'box-sky', draco: 'box-draco' };
const RIGHT = { ascent: 'box-ascent', p1a: 'box-p1a', p1o: 'box-p1o', nexus: 'box-nexus' };
const P1 = {};
function showModels() {
  for (const [side, sel, boxes] of [['left', 'vrx-model', LEFT], ['right', 'air-model', RIGHT]]) {
    const v = $(sel).value;
    for (const k in boxes) $(boxes[k]).hidden = k !== v;
    $(`${side}-beta`).hidden = isReleased(v);
  }
  // the card is chosen in the VRX Pro's box; the tools below need it for any VRX
  const pro = $('vrx-model').value === 'pro';
  const row = $('disk-row');
  if (pro && row.parentElement.id !== 'box-pro') $('verify').closest('.row').before(row);
  if (!pro && row.parentElement.id !== 'tools') $('tools').querySelector('.sub').after(row);
}
function otherLinked(me) {
  return (me !== 'air' && !!A.link) || (me !== 'vrx' && !!V.link) || Object.keys(P1).some((k) => k !== me && P1[k].linked());
}
async function changeModel(side) {
  showModels();
  if (side === 'left') {
    if (auto && !wantsAir()) { // the P1 needs nothing of Caddx's
      await api('/api/stop', { method: 'POST' }).catch(() => {});
      while (auto) await auto;
      if (A.from === 'release' && !A.image) { showChecks(); status('air', 'Für den Ascent Lite / Lite+ hier „Version von GitHub“ anklicken, dann wird die Firmware geholt.'); }
    }
    if (V.link) { await V.link.close().catch(() => {}); vrxDisconnected(); }
    for (const k in LEFT) await P1[k]?.close();
  } else {
    if (A.link) { await A.link.close().catch(() => {}); disconnected(); }
    for (const k in RIGHT) await P1[k]?.close();
  }
  render();
}
// Another device than the one chosen: where to find it. id: the profile's.
const elsewhere = (id) => (betaOff() && !Object.keys(P1_DEVICES).some((k) => P1_DEVICES[k].profile === id && isReleased(k)) ? BETA_HINT : 'Oben das richtige Gerät auswählen.');
const VRX_IDS = ['ascent-vrx', 'fpvos-ar9311'];

function vrxChecks(err) {
  const ul = $('vrx-checks');
  if (err) { ul.innerHTML = T(`<li><b class="bad">✖</b> ${esc(err)}</li>`); return; }
  if (!V.image) { ul.innerHTML = T('<li>Noch keine Firmware geprüft.</li>'); return; }
  const p = V.image.parsed ?? {};
  const rows = [];
  const ok = !p.errors?.length && p.profileId === 'fpvos-ar9311';
  rows.push([ok, 'Format', ok ? `fpvOS-Paket für den Ascent VRX (Gnd485), ${p.kind === 1 ? 'Rückweg zu Caddx' : 'zum Installieren'}` : (D(p.errors?.[0]) ?? 'kein Paket für den Ascent VRX')]);
  if (ok) rows.push([true, 'Prüfsummen', 'alle drei Teile (Kernel, Gerätebaum, System) stimmen']);
  if (ok && p.kind === 0) {
    const pandora = /^PandoraOS /.test(p.versionText ?? '');
    rows.push([true, 'Version', `${esc(p.versionText ?? '?')}${pandora ? '' : ' <b class="bad">(kein PandoraOS-Paket)</b>'}`]);
  }
  if (V.note) rows.push([true, 'Rückweg', esc(V.note)]);
  ul.innerHTML = T(rows.map(([g, n, t]) => `<li><b class="${g ? 'ok' : 'bad'}">${g ? '✔' : '✖'}</b><span><b style="width:auto">${n}:</b> ${t}</span></li>`).join(''));
}

async function vrxCheck(file) {
    const image = await prepareFirmware(file, { profile: V.profile });
    const p = image.parsed ?? {};
    log(`VRX: ${file.name}: ${image.bytes?.length ?? file.size} Bytes, ${p.boardName ?? 'kein Image'} ${p.versionText ?? ''}${image.md5 ? `, md5 ${image.md5}` : ''}`);
    if (p.profileId !== 'fpvos-ar9311' || p.kind !== 0 || !/^PandoraOS /.test(p.versionText ?? '')) throw new Error('Das ist kein PandoraOS-Paket für den Ascent VRX (ohne Pro).');
    if (p.errors?.length) throw new Error(`Die Datei ist beschädigt: ${p.errors[0]}`);
    if (p.versionText.includes('1.8-avrx')) throw new Error('Diese alte Testversion startet auf dem Ascent VRX nicht. Bitte die aktuelle Version nehmen.');
    return image;
}

const vrxWant = () => { const o = chosen('avrx'); return o ? optKey(o) : ''; };
const vrxHas = () => !!V.image && (!!V.own || V.built === vrxWant()); // the image is what is chosen above
async function vrxTake() {
  show('vrx', { art: 'pruefen', text: 'Prüfe die fertige Firmware' });
  const r = await api('/api/p1/firmware?board=avrx', { raw: true });
  return vrxCheck(new File([await r.blob()], r.headers.get('X-File-Name') || 'PandoraOS-AscentVRX.fwu'));
}
// The version chosen: our part from GitHub, the rest from fpvOS, put together by the program.
async function vrxLoad() {
  if (vrxHas()) return;
  V.image = V.note = null;
  const o = chosen('avrx');
  if (!o) throw new Error(S.releaseError ? 'GitHub ist nicht erreichbar. Internetverbindung prüfen und den Patcher neu starten, oder unten bei „Weitere Möglichkeiten“ eine eigene PandoraOS-Datei wählen.'
    : 'PandoraOS für den Ascent VRX (ohne Pro) ist noch nicht verfügbar. Sobald es eine Beta gibt, erscheint sie hier von allein.');
  const k = vrxWant();
  await api('/api/p1/build', { body: { board: 'avrx', tag: o.tag, file: o.file } });
  await waitJob('vrx', 'Lade PandoraOS für den Ascent VRX');
  V.image = await vrxTake();
  V.built = k;
  vrxChecks();
}

async function vrxOpenFile(f) {
  busy = true; render();
  try {
    let image;
    if (f.name.toLowerCase().endsWith('.pandora-p1')) {
      await api(`/api/upload?what=p1&board=avrx&name=${encodeURIComponent(f.name)}`, { body: f });
      await waitJob('vrx', 'Prüfe die PandoraOS-Datei');
      image = await vrxTake();
    } else image = await vrxCheck(f);
    V.image = image; V.own = f.name; V.built = ''; V.note = null;
    vrxChecks();
    status('vrx', 'Eigene Datei geprüft. „PandoraOS installieren“ drücken.');
  } catch (e) {
    V.image = null; V.own = V.built = '';
    vrxChecks(D(e.message));
    status('vrx', `✖ ${D(e.message)}`, 'err');
  }
  busy = false; render();
}

const VRX_LOST = 'Die USB-Verbindung zum VRX ist weg. Er schreibt wahrscheinlich weiter: <b>Den Strom auf keinen Fall abziehen!</b> USB-Kabel prüfen und wieder anstecken.';
function vrxAskForPort() {
  $('vrx-reselect').hidden = false;
  status('vrx', V.phase === 'writing' ? `${VRX_LOST} Dann <b>„VRX erneut auswählen“</b> klicken und ihn in der Liste wählen.`
    : V.phase === 'restart' ? 'Der VRX startet neu. Den Strom anlassen. Chrome/Edge braucht ihn noch einmal: <b>„VRX erneut auswählen“</b> klicken und ihn in der Liste wählen.'
      : 'Der VRX startet sein Update-Programm. Den Strom anlassen. Chrome/Edge braucht ihn noch einmal: <b>„VRX erneut auswählen“</b> klicken und den <b>neuen</b> Eintrag in der Liste wählen.');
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
  if (betaOff() || busy) return;
  if (V.link) { await V.link.close().catch(() => {}); vrxDisconnected(); return; }
  if (otherLinked('vrx')) { status('vrx', '✖ Erst das verbundene Gerät trennen.', 'err'); return; }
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
    status('vrx', `✖ Port lässt sich nicht öffnen (${D(e.message)}). Andere Programme schließen, die den VRX benutzen (Caddx-Tool, fpvOS Flasher in einem anderen Tab).` + (marked('avrx') ? ' Den Strom anlassen.' : ''), 'err');
    return;
  }
  V.link = link;
  V.session = usbProfile.transport.protocol.createSession(link, log, usbProfile.transport);
  try {
    V.info = await V.session.deviceInfo({ timeoutMs: usbProfile.transport.timeouts.connect ?? 6000 });
    const stranded = leftInUpdateMode(V.info, port.getInfo());
    V.profile = stranded ? null : profileForDevice(V.info, port.getInfo());
    log(`VRX verbunden: ${V.info.firmware || V.info.name} (hw ${V.info.hardware}, sn ${V.info.serial})`);
    const bad = (!V.profile || VRX_IDS.includes(V.profile.meta.id)) && vrxSays(V.info.detail); // it knows by itself that something is half written
    if (bad) await mark('avrx', true).catch((e) => log(e.message, 'warn'));
    if (bad) status('vrx', `✖ ${bad}`, 'err');
    else if (stranded) status('vrx', '✖ Der VRX ist im Update-Modus von Caddx. Den Strom anlassen. Schreibt gerade ein anderes Programm darauf, das zu Ende bringen. Sonst bitte im Discord melden.', 'err');
    else if (V.profile?.meta.id === 'fpvos-vrx-pro' || /VRX[_ ]?Pro/i.test(`${V.info.name} ${V.info.hardware}`)) status('vrx', '✖ Das ist ein Ascent VRX <b>Pro</b>. Der bekommt PandoraOS über die SD-Karte: oben „Caddx Ascent VRX Pro“ auswählen.', 'err');
    else if (!V.profile) status('vrx', '✖ Dieses Gerät wird nicht unterstützt.', 'err');
    else if (V.profile.meta.id === 'ascent-air') status('vrx', '✖ Das ist eine Air Unit: rechts unter „Air Unit“ patchen.', 'err');
    else if (!VRX_IDS.includes(V.profile.meta.id)) status('vrx', `✖ Das ist ${V.profile.meta.name}, kein Ascent VRX.`, 'err');
    else status('vrx', V.profile.meta.id === 'ascent-vrx' ? 'Ascent VRX mit Caddx-Firmware verbunden.' : 'Ascent VRX mit PandoraOS/fpvOS verbunden.');
  } catch (e) {
    log(`VRX: keine Antwort: ${e.message}`, 'error');
    status('vrx', '✖ Der VRX antwortet nicht. Den Strom anlassen, warten, bis er ganz gestartet ist, dann neu verbinden.', 'err');
    await link.close().catch(() => {});
    V.link = V.session = V.info = V.profile = null;
  }
  link.closed.then(() => { if (V.link === link && !busy) vrxDisconnected(); });
  render();
}

function vrxReady() { return !!V.info && !!V.profile && VRX_IDS.includes(V.profile.meta.id); }
function vrxPlan(image = V.image) { return evaluateSelection({ info: V.info, profile: V.profile, image }); }

// Is it still the unit that was checked? The USB id does not tell: a P1 on fpvOS has the same.
async function vrxSame() {
  if (!V.session || !vrxReady()) throw new Error(UNIT_GONE);
  const now = await V.session.deviceInfo({ timeoutMs: 6000 });
  if (profileForDevice(now, V.link.port.getInfo())?.meta !== V.profile.meta || now.serial !== V.info.serial || now.hardware !== V.info.hardware) throw new Error('Am Kabel hängt nicht mehr derselbe VRX. Auf „Trennen“ klicken, neu verbinden und nochmal versuchen.');
}

const VRX_KEEP = 'Den VRX nicht vom Strom nehmen: Kernel oder Gerätebaum können halb geschrieben sein. Am Strom lassen, neu verbinden und gleich noch einmal versuchen. Klappt es wieder nicht oder lässt er sich nicht verbinden: Strom anlassen und im Discord melden.';
// What the VRX itself says about a half-written kernel or device tree (fpvos-update, receiver.c).
function vrxSays(m) {
  if (/restoration failed|KEEP POWER|installation failed \(-2\)|reboot blocked/i.test(m ?? '')) return 'Den VRX nicht vom Strom nehmen, sonst startet er nicht mehr! Er konnte Kernel oder Gerätebaum nicht zu Ende schreiben, und ein neuer Versuch hilft hier nicht. Strom anlassen und im Discord melden.';
  if (/Update operation active|installer starting|backing up affected|writing (fpvOS root|device tree|kernel)|restoring saved regions/i.test(m ?? '')) return 'Der VRX schreibt noch. Den Strom anlassen, fünf Minuten warten, dann neu verbinden und noch einmal versuchen.';
  return '';
}

// Its kernel and device tree exist only once: losing power while they are written is the end of it.
const powerNote = (text) => `<div class="beta"><b>⚠ Der Strom darf nicht ausfallen!</b><span>${text} Vollen Akku oder Netzteil benutzen und vorher prüfen, dass Stecker und USB-Kabel fest sitzen.</span></div>`;

// From the last byte sent until the unit says all is written: big and red, for the VRX goes on without asking.
const vrxCritical = () => { $('vrx-crit').hidden = V.phase !== 'writing'; };

async function vrxFlash(image, title, text, button, done) {
  const plan = vrxPlan(image);
  if (!plan.canFlash) {
    status('vrx', '✖ ' + (plan.issues.filter((i) => i.level === 'error').map((i) => D(i.text)).join(' ') || 'Nicht flashbar.'), 'err');
    render();
    return;
  }
  const asked = ask(title, `${text}<p><label><input type="checkbox" id="vrx-ok"> Verstanden: Der VRX hängt an externem Strom, und ich ziehe nichts ab, bis der Patcher fertig ist.</label></p>`, button);
  const yes = $('ask-yes');
  yes.disabled = true;
  $('vrx-ok').onchange = (e) => { yes.disabled = !e.target.checked; };
  const ok = await asked;
  yes.disabled = false;
  if (!ok) { status('vrx', marked('avrx') ? 'Abgebrochen. Den Strom anlassen.' : 'Abgebrochen. Auf dem Gerät wurde nichts installiert.'); render(); return; }
  busy = true; render();
  const held = marked('avrx'); // from an earlier attempt, perhaps before a restart of the patcher
  try { await vrxSame(); await mark('avrx', true); } catch (e) { // the question may have stood there for long
    busy = false;
    if (!held) await unmark('avrx');
    status('vrx', `✖ ${D(e.message)}${held ? ' Den Strom anlassen.' : ''}`, 'err');
    if (!V.link?.writer) vrxDisconnected();
    render();
    return;
  }
  const t0 = Date.now();
  render(); // the note about the power
  let writing = false; // from here on a power cut can be the end of it
  let seen = null;
  V.phase = '';
  const watch = () => { // the cable is out while it writes: say so at once, not after 10 s
    const c = V.link?.closed;
    if (!c || c === seen) return;
    seen = c;
    c.then(() => { if (busy && seen === c && V.phase === 'writing') status('vrx', VRX_LOST); });
  };
  try {
    const after = await flashFirmware(V.session, V.profile, image, {
      info: V.info, usbInfo: V.link.port.getInfo(), unlock: false,
      progress: ({ stage, frac, text: t }) => { if (stage === 'install' || frac > 0.799) writing = true; /* all of it sent: the VRX starts writing by itself */ V.phase = stage === 'restart' || stage === 'done' ? 'restart' : writing ? 'writing' : ''; vrxCritical(); watch(); if ($('vrx-reselect').hidden) show('vrx', { art: stageArt(stage, t), frac, text: D(stage === 'install' ? 'Writing the firmware to flash' : t ?? stage) }); }, log,
    });
    const secs = Math.round((Date.now() - t0) / 1000);
    api('/api/tidy', { method: 'POST' }).catch(() => {}); // old images go, the two newest stay
    if (!after) throw new Error('The device did not come back.');
    await unmark('avrx'); // it has started, and says it runs what was sent
    status('vrx', `✔ ${done} (${secs} s). Der VRX meldet jetzt ${/^[0-9a-f]{64}$/.test(after.firmware) ? esc(image.parsed.versionText ?? after.name) : after.firmware || after.name}.`, 'done');
    log(`VRX: fertig in ${secs} s`);
    if (after) { V.info = after; V.profile = profileForDevice(after, V.link.port.getInfo()); }
  } catch (e) {
    const says = vrxSays(e.message);
    if (!says && !writing && !held) await unmark('avrx'); // nothing has reached its flash, for certain
    status('vrx', `✖ ${D(e.message)} ${says || (writing || held ? VRX_KEEP : 'Installiert wurde noch nichts. Den Strom anlassen, neu verbinden und noch einmal versuchen. Meldet sich der VRX nicht mehr, bitte im Discord melden.')}`, 'err');
    log(`VRX Fehler: ${e.message}`, 'error');
  } finally {
    V.phase = ''; seen = null;
    vrxCritical();
    ended('vrx');
    $('vrx-reselect').hidden = true;
    busy = false;
    if (!V.link?.writer) vrxDisconnected();
    render();
  }
}

async function vrxGo() {
  if (betaOff() || busy) return;
  if (!vrxReady()) { // the port first: the browser hands it out only right after the click
    if (V.link) await vrxConnect();
    await vrxConnect();
    if (!vrxReady()) return;
  }
  const bad = vrxSays(V.info.detail);
  if (bad) { status('vrx', `✖ ${bad}`, 'err'); return; } // nothing to try here: it says so itself
  busy = true; render();
  try {
    await vrxLoad();
    show('vrx', { art: 'pruefen', text: 'Prüfe, ob der richtige VRX angeschlossen ist' });
    await vrxSame();
  } catch (e) {
    vrxChecks(D(e.message));
    status('vrx', `✖ ${D(e.message)}`, 'err');
    busy = false; render();
    return;
  }
  ended('vrx'); status('vrx', 'Warte auf deine Antwort');
  busy = false; render();
  const plan = vrxPlan();
  const warn = plan.issues.filter((i) => i.level === 'warn').map((i) => `<li>${esc(i.text)}</li>`).join('');
  const fromStock = V.profile.meta.id === 'ascent-vrx';
  await vrxFlash(V.image, 'PandoraOS auf den Ascent VRX?',
    `<div class="beta"><b>⚠ BETA: Das Gerät kann dabei kaputtgehen!</b><span>PandoraOS lief bisher noch auf keinem echten Ascent VRX ohne Pro. Trotz sorgfältiger Vorbereitung kann er danach nicht mehr starten (Brick). Du machst das auf eigenes Risiko.</span></div>
     ${powerNote('Kernel und Gerätebaum gibt es auf diesem VRX nur einmal. Fällt der Strom gegen Ende der Installation aus (etwa im letzten Fünftel), startet er nicht mehr. Retten lässt er sich dann nur noch über die serielle Schnittstelle im Gerät.')}
     <p><b>${esc(V.image.parsed.versionText)}</b> auf deinen <b>Ascent VRX (ohne Pro)</b> installieren.</p>
     <p>⚠ An externem Strom lassen und nicht abziehen, bis „installiert“ dasteht.${fromStock ? ' Nach dem ersten Schritt startet der VRX sein Update-Programm neu: dann <b>„VRX erneut auswählen“</b> klicken und den neuen Eintrag wählen.' : ''}</p>
     ${warn ? `<details><summary>Hinweise des Flashers (englisch)</summary><ul>${warn}</ul></details>` : ''}`,
    'Installieren', 'PandoraOS ist installiert');
}

// A Caddx VRX image -> the restoration bundle, as the fpvOS Flasher's page does it.
async function vrxRestoreImage(file) {
  if (!V.session || !vrxReady()) throw new Error(UNIT_GONE);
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
  const bad = vrxSays(V.info.detail);
  if (bad) { status('vrx', `✖ ${bad}`, 'err'); return; }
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
    if (!e.wrongVersion && !e.caddx) { busy = false; status('vrx', `✖ ${D(e.message)}`, 'err'); render(); return; }
    busy = false; render();
    if (!await ask('Andere Caddx-Version nötig', `<p>${esc(e.message)}</p><p>Die passende Datei vom Caddx-Wiki laden und hier wählen.</p>`, 'Datei wählen')) { status('vrx', `✖ ${D(e.message)}`, 'err'); return; }
    const f = await vrxPickCaddxFile();
    if (!f) { status('vrx', '✖ Keine Datei gewählt.', 'err'); return; }
    try { busy = true; render(); image = await vrxRestoreImage(f); } catch (e2) { busy = false; status('vrx', `✖ ${D(e2.message)}`, 'err'); render(); return; }
  }
  busy = false;
  vrxChecks();
  await vrxFlash(image, 'Zurück auf Caddx-Firmware?', `${powerNote('Kernel und Gerätebaum gibt es auf diesem VRX nur einmal. Fällt der Strom auf dem Rückweg aus, egal wann, startet er höchstwahrscheinlich nicht mehr. Retten lässt er sich dann nur noch über die serielle Schnittstelle im Gerät. Auch der Rückweg lief bisher noch auf keinem echten Ascent VRX ohne Pro.')}
    <p>${esc(V.note ?? '')}</p><p>Das wird auf den VRX geschrieben. Danach startet er die Caddx-Firmware.</p><p>Den VRX an externem Strom lassen und nicht abziehen.</p>`, 'Zurückschreiben', 'Der VRX ist zurück auf der Caddx-Firmware');
}

function renderVrx() {
  if (betaOff()) return;
  const ready = vrxReady();
  $('vrx-keep').hidden = !marked('avrx');
  $('vrx-unit').innerHTML = T(ready
    ? `<b>${V.profile.meta.describe(V.info).model}</b> · ${V.profile.meta.describe(V.info).firmware ?? ''} <span class="sub">(sn ${V.info.serial ?? '?'})</span>`
    : V.info ? `${V.info.firmware || V.info.name}` : 'Nicht verbunden.');
  $('vrx-connect').textContent = T(V.link ? 'Trennen' : 'Verbinden');
  $('vrx-connect').disabled = busy;
  $('vrx-go').disabled = $('vrx-ver').disabled = busy;
  if (!busy && !V.own && V.image && V.built !== vrxWant()) { V.image = null; V.built = ''; vrxChecks(); }
  fillVersions($('vrx-ver'), 'avrx', V.own);
  $('vrx-fw').innerHTML = T(vrxHas() && V.image.parsed?.versionText ? `<b>${esc(V.image.parsed.versionText)}</b> · geprüft`
    : chosen('avrx') ? 'Wird beim Installieren geladen und auf deinem PC zusammengebaut.'
      : S.releaseError ? 'GitHub ist nicht erreichbar.' : 'Noch nicht verfügbar.');
  $('vrx-stock').disabled = busy || !ready;
  $('vrx-own').disabled = busy;
}

$('vrx-own').onclick = () => { if (!busy) $('vrx-file').click(); };
$('vrx-file').onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = '';
  if (f) await vrxOpenFile(f);
};
$('vrx-ver').onchange = (e) => { if (e.target.value === 'own') return; V.own = ''; V.image = null; picked.avrx = e.target.value; vrxChecks(); render(); };
$('vrx-connect').onclick = vrxConnect;
$('vrx-reselect').onclick = vrxReselect;
$('vrx-go').onclick = vrxGo;
$('vrx-stock').onclick = vrxToStock;
navigator.serial?.addEventListener('disconnect', (e) => { if (V.link && e.target === V.link.port && !busy) V.link.close().catch(() => {}); });

for (const k of Object.keys(P1_DEVICES)) {
  P1[k] = makeP1(k, $(`box-${k}`), { released: isReleased(k), elsewhere, stable: () => (betaOff() ? S.release?.tag ?? '' : null), api, waitJob, ask, status, log, render, busy: () => busy, setBusy: (b) => { busy = b; },
    other: otherLinked, locked: () => betaOff() && !isReleased(k), show, chosen: () => chosen(P1_DEVICES[k].board), fillVersions, pick: (what, v) => { picked[what] = v; }, offline: () => S.releaseError });
}
P1.nexus = makeNexus($('box-nexus'), { api, waitJob, ask, status, log, render, busy: () => busy, setBusy: (b) => { busy = b; }, mark, unmark, marked,
  other: otherLinked, locked: () => betaOff() && !S.airNew, show, chosen: () => chosen('nexus'), fillVersions, pick: (what, v) => { picked[what] = v; }, offline: () => S.releaseError });
$('vrx-model').onchange = () => changeModel('left');
$('air-model').onchange = () => changeModel('right');

(async function init() {
  if (!TOKEN) { document.body.innerHTML = T('<p style="padding:40px">Bitte den Patcher über PandoraOS-Patcher.exe starten.</p>'); document.documentElement.classList.add('ready'); return; }
  translatePage();
  // the page's language; the program keeps the choice for its next start
  $('lang').value = LANG; // its list is in index.html, so that it is there from the start (bereit.js)
  $('lang').onchange = async (e) => {
    const to = e.target.value;
    if (busy && !auto) { e.target.value = LANG; return; } // locked then anyway (render)
    if (auto) await api('/api/stop', { method: 'POST' }).catch(() => {}); // fetched again on the new page
    try { await api('/api/lang', { body: { lang: to } }); } catch { /* the page still switches */ }
    location.href = `${location.pathname}?lang=${to}${location.hash}`;
  };
  render();
  document.documentElement.classList.add('ready'); // index.html hides the page until it is in its language
  await refresh().catch((e) => status('sd', `✖ ${e.message}`, 'err'));
  await resumeCard();
  if (marked('avrx') && !betaOff()) { $('vrx-model').value = 'avrx'; await changeModel('left'); }
  if (marked('nexus') && betaOff()) { S.airNew = await api('/api/air/new', { body: { on: true } }).then(() => true, () => false); betaLock(); } // begun without the switch
  if (marked('nexus') && (!betaOff() || S.airNew)) { $('air-model').value = 'nexus'; await changeModel('right'); } // their warning must not hide behind the VRX Pro
  loadDisks();
  if ($('hs')) hsWindow = highscores({ api, quiet: () => busy && !auto });
  // the release arrives a moment after start: then fetch and check the air image
  for (let i = 0; i < 40 && !S.release && !S.releaseError; i++) { await new Promise((r) => setTimeout(r, 500)); await refresh(); }
  // whoever tries a beta with another device must not wait for 366 MB of Caddx firmware first
  if (!wantsAir() || window.HANDY) status('air', betaOff() && window.HANDY ? 'Zuerst oben auf „Neuestes Release“ tippen, dann wird die Firmware geholt.' : 'Für den Ascent Lite / Lite+ hier „Version von GitHub“ anklicken, dann wird die Firmware geholt.');
  else if (A.from === 'release') autoLoad();
})();

// The page was loaded again while the program is still at work on a card: say so, keep
// the buttons locked, and tell the end of it.
async function resumeCard() {
  const k = S.job && !S.job.finished ? S.job.kind : '';
  if (k !== 'sd' && k !== 'backup') return;
  busy = true; render();
  try {
    const j = await waitJob('sd', k === 'sd' ? 'Schreibe' : 'Sichere Dateien');
    if (j.missed) { // not all of it: never a "done"
      status('sd', j.result ? `⚠ ${j.text} in <span class="mono">${esc(j.result)}</span>` : '✖ Auf der Karte ließ sich nichts lesen.', 'err');
      const p = document.createElement('div');
      p.className = 'missed'; p.innerHTML = missedText(j); $('sd-status').append(p);
    } else status('sd', `✔ ${j.text}${j.result && k === 'backup' ? ` in <span class="mono">${esc(j.result)}</span>` : ''}`, 'done');
  } catch (e) { status('sd', `✖ ${e.message}`, 'err'); }
  busy = false; render();
}

// ---------------------------------------------------------- tools panel ----
function selDisk() {
  const d = chosenDisk();
  if (!d) status('tools', 'Bitte zuerst bei „Karte“ eine SD-Karte auswählen.', 'err');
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
    } else if (!j.missed) status('tools', j.text || 'Keine passenden Dateien auf der Karte.');
    if (j.missed) {
      const s = $('tools-status'), p = document.createElement('div');
      if (!j.result) status('tools', '✖ Auf der Karte ließ sich nichts lesen.', 'err');
      p.className = 'missed'; p.innerHTML = missedText(j); s.append(p);
    }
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
  if (!await askDisk(d, 'Karte für den Original-VRX formatieren?',
    `<p><b>${diskName(d)}</b>${d.letters?.length ? ` (Laufwerk ${d.letters.join(', ')}:)` : ''}</p>
     <p>Alles auf dieser Karte wird <b>gelöscht</b>, auch PandoraOS. Danach ist sie eine leere Aufnahme-Karte (exFAT, volle Größe), und der VRX startet mit ihr die Caddx-Firmware.</p>
     <p>Logs und Aufnahmen vorher mit „Logs &amp; Flugberichte holen“ oder „Karte komplett sichern“ sichern. Zurück zu PandoraOS: die Karte oben wieder patchen.</p>`, 'Formatieren')) return;
  busy = true; render();
  try {
    status('tools', 'Windows fragt gleich nach Admin-Rechten: mit <b>Ja</b> bestätigen.');
    await api('/api/sd/write', { body: { disk: d.number, serial: d.serial, size: d.size, format: true, sure: true } });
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
        const d = chosenDisk();
        if (!d) { say(`✖ ${T('Bitte zuerst bei „Karte“ eine SD-Karte auswählen.')}`, 'err'); return; }
        btn.disabled = true;
        say(T('Wird auf die Karte kopiert …'));
        try {
          const c = await api('/api/uncrashed/copy', { body: { id: m.id, disk: d.number, serial: d.serial, size: d.size } });
          say(`✔ ${T('Auf der Karte:')} <span class="mono">${esc2(c.file)}</span>${c.preview ? ` ${T('mit Vorschaubild')}` : ''}.<br>${T('Am VRX: SPIELE//RENNEN//TRICKS › Rennstrecken.')}`, 'done');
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
  const d = chosenDisk();
  if (!d) { status('trk', T('Bitte zuerst bei „Karte“ eine SD-Karte auswählen.'), 'err'); return; }
  try {
    const r = await api('/api/tracks/card', { body: { disk: d.number, serial: d.serial, size: d.size } });
    status('trk', r.tracks.length ? `${T('Auf der Karte:')} ${r.tracks.map(esc2).join(', ')}` : T('Noch keine Strecken auf der Karte.'));
  } catch (e) { status('trk', `✖ ${e.message}`, 'err'); }
};
