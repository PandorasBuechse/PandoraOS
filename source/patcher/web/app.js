// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// PandoraOS Patcher page. The SD card goes through this program's backend
// (/api); the air unit is flashed right here over Web Serial with the fpvOS
// Flasher's modules (./fpvos, unchanged), after the backend's brick check.
import { WebSerialLink } from './fpvos/transports/web-serial.js';
import { LinkLostError, TimeoutError } from './fpvos/transports/ascent.js';
import { getProfile, CONNECT_FILTERS, USB_FILTERS, profileForUsb, profileForDevice, leftInUpdateMode } from './fpvos/devices/index.js';
import { prepareFirmware, evaluateSelection, flashFirmware } from './fpvos/flasher.js';
import { vrxStockRestore, unitStockRoot, VRX_STOCK_ROOTS } from './fpvos/stages/vrx-stock-restore.js';
import { checkGoggles, canCheckGoggles, isCheckProgram } from './fpvos/stages/ar9311-check.js';
import { T, TX, byGerman, texts, translatePage, LANG, L } from './i18n.js';
import { D } from './fpvos_de.js';
import { GROUPS_EN, ITEMS_EN, FIX } from './catalog_en.js';
import { makeP1, P1_DEVICES } from './p1.js';
import { makeNexus } from './nexus.js';
import { RELEASED, CHECK_ONLY } from './freigabe.js';
import { OPENIPC, REFUSED, BASE, above, nameFor, caddxOf, runsOpenIPC, tooLow, tooOld, unknownCaddx, isRefused } from './airguard.js';
import { highscores } from './highscore.js';
import { progress, ended, decorate } from './progress.js';
import { band } from './ezknopf.js';
import { schild, showWay } from './schild.js';
import { api, readable } from './abruf.js';

const $ = (id) => document.getElementById(id);
const TOKEN = location.hash.slice(1);
const GB = (n) => (n / 1e9).toFixed(n < 10e9 ? 1 : 0).replace('.', ',') + ' GB';
const MB = (n) => (n / 1e6).toFixed(0) + ' MB';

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
  s.innerHTML = which === 'vrx' ? words(text) : T(text);
}
// Something that runs: all of it goes through progress.js.
function show(which, p) { progress(which, { ...p, text: which === 'vrx' ? words(p.text) : T(p.text) }); }

const logLines = [];
// The goggles' serial number is not for a screenshot or a copied log: the end of it tells two units apart.
const shortSn = (sn) => (!sn ? '?' : sn.length > 6 ? `…${sn.slice(-3)}` : '…');
const hiddenSn = new Set();
function log(msg, level = 'info') {
  msg = T(msg);
  for (const sn of hiddenSn) msg = msg.replaceAll(sn, shortSn(sn));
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

// Tells when the connection ends: the unit unplugged or switched off. After an operation in which
// the unit restarted this is a new connection, so it is called again then. X: A or V.
// render() calls it too: a connection that ended while the page was busy is noticed as soon as it is not.
function watchLink(X, gone) {
  const link = X.link, c = link?.closed;
  if (!c || X.watched === c) return;
  X.watched = c;
  c.then(() => {
    if (X.watched === c) X.watched = null;
    if (X.link === link && link.closed === c && !busy) gone();
  });
}
// Has it ended? Nobody has to have said so: while the page is busy, A and V keep the old one.
const linkGone = async (link) => !link?.writer || await Promise.race([link.closed.then(() => true), new Promise((res) => { setTimeout(res, 0, false); })]);
// A line that is neither a result nor an error gives way ("connected", "press ..."), those two stay.
function quiet(which, text) { if (!/\b(?:err|done)\b/.test($(`${which}-status`).className)) status(which, text); }
const CANCELLED = 'Abgebrochen. Auf dem Gerät wurde nichts installiert.';
const cancelled = (which, note) => status(which, marked(note) ? 'Abgebrochen. Den Strom anlassen.' : CANCELLED);
// Every button of a unit goes through here: whatever nobody thought of ends in a message, with the buttons free again.
const guarded = (which, note, f) => async () => {
  try { await f(); } catch (e) {
    console.error(e);
    log(`Fehler: ${e?.stack ?? e}`, 'error');
    if (!auto) busy = false;
    V.phase = '';
    $('reselect').hidden = $('vrx-reselect').hidden = true;
    status(which, `✖ Im Patcher ist ein Fehler aufgetreten. ${marked(note()) ? 'Den Strom anlassen. ' : ''}Neu verbinden und nochmal versuchen. Kommt der Fehler wieder, unten auf der Seite „Protokoll“ öffnen, den Text kopieren und im Discord schicken.`, 'err');
    render();
  }
};

let listed = '';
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
  // the list may come after the user has chosen a device: its box must not stay at "no version found"
  caddxNote();
  const l = JSON.stringify([S.options, r, S.releaseError]);
  if (l !== listed) { listed = l; render(); }
  return S;
}

// Said before the button is clicked: Caddx's big zip is still to come. Air from 1.14 on takes a small one.
const CADDX_BIG = 'Dafür lädt der Patcher einmalig rund 350 MB von Caddx. Das kann ein paar Minuten dauern.';
function caddxNote() {
  const air = chosen('air');
  for (const [id, needs] of [['sd', sdFrom === 'release' && chosen('sd')], ['air', A.from === 'release' && air && !nFits('air').includes(air)], ['vrx', cx10() && !checkOnly() && chosen('cx10')]]) {
    $(`${id}-caddx`).hidden = !needs || S.caddxReady !== false;
    $(`${id}-caddx`).textContent = T(CADDX_BIG);
  }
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
    const img = esc(S.sd.file || S.sd.name), v0 = S.sd.from === 'github' ? fwVer(chosen('sd')) : S.sd.file && S.sd.catalog?.version, ver = v0 ? `PandoraOS ${esc(verText(v0))}${S.sd.file ? ` (${img})` : ''}` : '';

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
const AIR_HINT = 'Für den Ascent Lite / Lite+: die Air Unit verbinden. Dann holt und prüft der Patcher die ausgewählte Version von selbst.';
// The version already chosen in the list counts as chosen: it is fetched and checked without another click - at the start
// for the VRX Pro without beta, and for everyone as soon as an air unit is connected that can take it.
// Whoever is here for another device does not wait for it.
const airHere = () => !!A.link && A.profile?.meta.id === 'ascent-air' && !airWrites(A.info) && !tooLow(A.info);
const wantsAir = () => airHere() || betaOff() && $('vrx-model').value === 'pro';
async function endAuto() {
  if (!auto) return;
  await api('/api/stop', { method: 'POST' }).catch(() => {});
  while (auto) await auto;
}
function autoLoad() {
  if (busy) { status('air', AIR_HINT); return; }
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
  if (A.link) { await A.link.close().catch(() => {}); if (A.link) disconnected(); quiet('air', 'Bereit.'); return; }
  if (otherLinked('air')) { status('air', '✖ Erst das verbundene Gerät trennen.', 'err'); return; }
  if (!('serial' in navigator)) { status('air', '✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
  let port;
  // OpenIPC on an air unit is a network adapter as a rule: the browser's list stays empty
  // then, and only Windows can say why.
  api('/api/air/openipc').then((r) => { if (r.openipc && !port) status('air', `✖ ${OPENIPC}`, 'err'); }, () => {});
  try { port = await navigator.serial.requestPort({ filters: CONNECT_FILTERS }); } catch { return; }
  await endAuto(); // whoever has the unit at hand does not wait for a firmware that may not go on it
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
  const still = () => { if (A.link !== link) throw new Error(UNIT_GONE); }; // "Trennen" clicked meanwhile
  try {
    const info = await A.session.deviceInfo({ timeoutMs: usbProfile.transport.timeouts.connect ?? 6000 });
    still();
    A.info = info;
    const stranded = leftInUpdateMode(A.info, port.getInfo());
    A.profile = stranded ? null : profileForDevice(A.info, port.getInfo());
    log(`verbunden: ${A.info.firmware || A.info.name} (hw ${A.info.hardware}, sn ${A.info.serial})`);
    const openipc = !stranded && port.getInfo().usbVendorId === 0x1d76 && await runsOpenIPC(A.session, A.info);
    still();
    if (openipc) A.profile = null; // so nothing can be flashed or switched
    if (airRuns(A.info, A.profile)) { await unmark('air'); await unmark('air-sends'); still(); }
    const writes = A.profile?.meta.id === 'ascent-air' && airWrites(A.info); // it says so itself
    if (writes) await mark('air', true).catch((e) => log(e.message, 'warn'));
    still();
    await airNew();
    still();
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
    if (!stranded && !openipc && A.profile && !['ascent-air', 'ascent-nexus'].includes(A.profile.meta.id)) wrongDevice(A.profile.meta.id);
  } catch (e) {
    log(`keine Antwort: ${e.message}`, 'error');
    if (A.link !== link) return; // disconnected on purpose, or another connection already
    status('air', '✖ Die Air Unit antwortet nicht. Ein paar Sekunden warten, bis sie gestartet ist, dann neu verbinden. Andere USB-Geräte (Flugcontroller) abziehen.' + (marked('air') ? ` ${AIR_KEEP}` : ''), 'err');
    await link.close().catch(() => {});
    A.link = A.session = A.info = A.profile = null;
  }
  watchLink(A, disconnected);
  if (A.image) A.image = await prepareFirmware(A.image.file, { profile: A.profile }).catch(() => A.image);
  render();
  // the download stopped above, or another version now
  if ((betaOff() || airHere()) && A.from === 'release' && !A.image && (!N.need || N.auto) && chosen('air') && !busy) autoLoad();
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
  $('air-new-x').innerHTML = !o && N.need === 'nexus' && S.airNew // the list is here, and nothing in it for the Nexus (beta.go, deadNexus)
    ? `${T('PandoraOS für den Nexus ist noch nicht verfügbar. Sobald es eine Beta gibt, erscheint sie hier von allein.')} ${T('Läuft auf dem Nexus schon PandoraOS, geht es so zurück auf die Caddx-Firmware: oben in der Liste „Caddx Nexus X5 / X5S AIO“ auswählen.')}`
    : T(!o ? 'Dafür braucht es PandoraOS Air 1.14 oder neuer. Die Liste von GitHub lässt sich gerade nicht laden: Internet prüfen und neu verbinden.'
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
  quiet('air', 'Das Gerät ist nicht mehr verbunden.');
  log('Air Unit getrennt');
  render();
  if (auto && !wantsAir()) endAuto().then(() => { if (!A.link && !busy && !A.image) { showChecks(); status('air', AIR_HINT); } }); // it was for this unit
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
  status('air', 'Warte auf deine Antwort');
  if (!await ask('Air Unit patchen?', `${A.from === 'release' ? preNote('air') : ''}${airWritesBoot() ? '<div class="beta"><b>⚠ Strom auf keinen Fall unterbrechen!</b><span>Diese Firmware schreibt auch den Bootlader neu. Fällt dabei der Strom aus, startet die Air Unit nicht mehr. Ab PandoraOS Air 1.14 bleibt der Bootlader unberührt.</span></div>' : ''}${airWritesBoot() && above(caddxOf(A.info) ?? [0], [18, 21, 10]) ? '<div class="beta"><b>⚠ Älterer Bootlader</b><span>Diese Version ersetzt außerdem den Bootlader durch einen älteren. Lief auf der Air Unit vorher Caddx 18.21.17 oder neuer, hat das noch niemand ausprobiert, und sie startet danach vielleicht nicht mehr. Dann lieber bei Air 1.14 bleiben oder auf die Caddx-Firmware zurückgehen: Beides lässt den Bootlader unberührt.</span></div>' : ''}<p><b>${esc(airName(A.verdict.app) || A.image.name)}</b> auf deine <b>${model}</b> flashen.</p>
    <p class="sub mono">${esc(A.image.parsed.remoteName ?? A.image.name)}</p>
    <p>Air Unit während des Vorgangs <b>nicht abziehen</b>. Sie startet am Ende neu.</p>`, 'Patchen')) { cancelled('air', 'air'); return; }
  if (A.link !== link || await linkGone(link)) { status('air', `✖ ${UNIT_GONE}`, 'err'); return; } // unplugged while the question stood there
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
    if (A.link && !A.link.writer) disconnected();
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
  status('air', 'Warte auf deine Antwort');
  if (kind !== 'bank' && kind !== 'bank-if-kept') {
    // 1.5.1: no Caddx firmware left on the unit - the patcher takes it from the Caddx zip and flashes it
    // the one its boot loader goes with: a unit on Air 1.14 has 18.21.17's kernel, earlier ones 18.21.10's
    const neu = /_18_21_17$/.test(A.info.firmware ?? ''), name = neu ? 'Ascent_H_Sky_18_21_17.img' : 'Ascent_H_Sky_18_21_10.img';
    if (!await ask('Zurück auf Caddx-Firmware?', '<p>Auf dieser Air Unit liegt keine Caddx-Firmware mehr bereit (ein PandoraOS-Update hat sie überschrieben).</p>'
      + (neu ? '<p>Der Patcher nimmt die Original-Firmware <b>Ascent_H_Sky_18_21_17.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx), prüft sie und flasht sie.</p>'
        : '<p>Der Patcher nimmt die Original-Firmware <b>Ascent_H_Sky_18_21_10.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx), prüft sie und flasht sie.</p>' + (S.caddxReady ? '' : `<p>${CADDX_BIG}</p>`)), 'Laden und flashen')) { cancelled('air', 'air'); return; }
    if (A.link !== link || await linkGone(link)) { status('air', `✖ ${UNIT_GONE}`, 'err'); return; }
    try {
      busy = true; render();
      await buildWith('air', () => api(`/api/caddx/air${neu ? '?v=18.21.17' : ''}`, { method: 'POST' }), 'Lade die Caddx-Firmware');
      busy = false;
      A.from = 'file';
      $('air-rel').classList.remove('on'); $('air-own').classList.add('on');
      $('air-own-name').textContent = T(`${name} (Caddx-Original)`);
      await refresh();
      await loadAirFirmware();
      if (A.link !== link || await linkGone(link)) throw new Error(UNIT_GONE);
      if (A.image && A.verdict?.ok) await airGo();
    } catch (e) { status('air', `✖ ${D(e.message)}`, 'err'); }
    finally { busy = false; render(); }
    return;
  }
  if (!await ask('Zurück auf Caddx-Firmware?', '<p>Die Air Unit startet die Caddx-Originalfirmware, die auf ihrem zweiten Speicher liegt.</p><p>PandoraOS bleibt installiert, startet aber erst wieder, wenn du es hier erneut patchst.</p>', 'Umschalten')) { cancelled('air', 'air'); return; }
  if (A.link !== link || await linkGone(link)) { status('air', `✖ ${UNIT_GONE}`, 'err'); return; }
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
    if (A.link) disconnected();
    render();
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
  if (!busy) { watchLink(A, disconnected); watchLink(V, vrxDisconnected); }
  hsWindow?.update();
  caddxNote();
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
  for (const id of ['sd-rel', 'sd-own', 'air-rel', 'disk', 'disk-refresh', 'verify', 'preset-ask', 'rescue', 'logs-go', 'backup-go', 'set-save', 'set-restore', 'sd-format']) $(id).disabled = busy;
  $('sd-ver').disabled = busy;
  $('air-ver').disabled = $('air-own').disabled = busy && !auto; // another choice ends that download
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
$('air-own').onclick = () => { if (!busy || auto) $('air-file').click(); };
$('air-file').onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = '';
  if (!f) return;
  await endAuto();
  if (busy) return;
  busy = true; render();
  try { await uploadFile('air', f); $('air-own-name').textContent = f.name; busy = false; A.from = 'file'; pickAir('file'); await loadAirFirmware(); }
  catch (err) { status('air', `✖ ${err.message}`, 'err'); }
  busy = false; render();
};
$('connect').onclick = guarded('air', () => 'air', connect);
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
$('air-go').onclick = guarded('air', () => 'air', airGo);
$('stock').onclick = guarded('air', () => 'air', toStock);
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
const V = { link: null, session: null, info: null, profile: null, image: null, own: '', built: '', portRequest: null, note: null, unit: 'avrx' };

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
const fwVer = (o) => verText(/^PandoraOS-(\d+(?:\.\d+)*(?:-[a-z]+\d+)?)-/.exec(o.file)?.[1] ?? o.tag);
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
    <p>${isReleased('p1v') ? 'Danach erscheinen Geräte, die noch getestet werden (BETAFPV VR04 HD Pro, P1 Air Unit, P1 AIO, Ascent VRX ohne Pro, Skyzone SteadyDigital, HGLRC Draco VRX, Caddx Nexus X5 / X5S), und Vorabversionen von PandoraOS. Die stabile Version bleibt immer wählbar, und der Schalter lässt sich jederzeit wieder ausschalten.'
      : 'Danach erscheinen Geräte, die noch getestet werden (BETAFPV P1 HD VRX, VR04 HD Pro, P1 Air Unit, P1 AIO, Ascent VRX ohne Pro, Skyzone SteadyDigital, HGLRC Draco VRX, Caddx Nexus X5 / X5S), und Vorabversionen von PandoraOS. Die stabile Version bleibt immer wählbar, und der Schalter lässt sich jederzeit wieder ausschalten.'}</p>`, 'Einschalten')) {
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
  }
  if (A.info && !A.image) await airNew();
  if (N.need && !N.auto) status('air', N.o ? N_TICK : 'Air Unit verbunden.');
  else if (wantsAir() && A.from === 'release' && !A.image) autoLoad(); // as at every start without beta
  else if (A.from === 'release' && !A.image) { showChecks(); status('air', AIR_HINT); }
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
// 1.13: the event centre in a window of its own (zentrale.html); a second click brings it back.
let ezWin = null;
band($('ez'), { api, open: () => {
  if (ezWin && !ezWin.closed) { ezWin.focus(); return; }
  ezWin = window.open(`zentrale.html?lang=${LANG}#${TOKEN}`, 'pandora-zentrale', 'popup,width=1600,height=900');
  ezWin?.focus();
} });
// Another device at the cable than the ones chosen: a drone with a sign, and a button that goes there. Two ways in:
// the program sees the USB id (before anybody clicks anything), or a device connected says who it is (wrongDevice).
// keys: every entry of the two lists such a device may be; the button takes the first.
const SEEN = {
  pro: ['Caddx Ascent VRX Pro', ['pro']], cx10: ['Caddx Ascent Goggles', ['cx10']], avrx: ['Caddx Ascent VRX', ['avrx']],
  air: ['Caddx Ascent Lite / Lite+', ['ascent', 'nexus']], nexus: ['Caddx Nexus X5 / X5S', ['nexus']],
  'p1-gnd': ['BETAFPV P1 HD VRX / VR04 HD', ['p1v', 'vr04', 'vr04p']], 'p1-air': ['BETAFPV P1 Air Unit / P1 AIO', ['p1a', 'p1o']], 'p1-aio': ['BETAFPV P1 AIO', ['p1o']],
  steadydigital: ['Skyzone SteadyDigital', ['sky']], draco: ['HGLRC Draco VRX', ['draco']],
};
const BY_PROFILE = { 'fpvos-vrx-pro': 'pro', 'ascent-goggles': 'cx10', 'fpvos-f401': 'cx10', 'ascent-vrx': 'avrx', 'fpvos-ar9311': 'avrx', 'ascent-air': 'air', 'ascent-nexus': 'nexus',
  'fpvos-p1-gnd': 'p1-gnd', 'fpvos-p1-air': 'p1-air', 'fpvos-p1-aio': 'p1-aio', 'fpvos-steadydigital': 'steadydigital', 'fpvos-draco': 'draco' };
const wrongSign = schild($('falsch-schild'));
let wrong = null, wrongSaid = false, wrongShut = ''; // said: the device itself said it, so the USB list does not take it away; shut: closed by hand
function showWrong(id, said) {
  const [name, keys] = SEEN[id];
  wrong = id; wrongSaid = said;
  const beta = betaOff() && !isReleased(keys[0]);
  wrongSign('weg', TX('HIER LANG'), TX(beta ? 'PandoraOS für dieses Gerät ist noch Beta. Der Knopf fragt dich erst und bringt dich dann hin.' : 'Ausgewählt ist gerade ein anderes Gerät. Der Knopf bringt dich an die richtige Stelle.'), keys[0] in LEFT);
  $('falsch-schild').querySelector('b').textContent = `${TX('Erkannt:')} ${name}`;
  $('falsch').hidden = false;
}
function hideWrong() { wrong = null; wrongSaid = false; $('falsch').hidden = true; }
// profile: of the device that has just answered at the wrong button.
function wrongDevice(profile) {
  const id = BY_PROFILE[profile];
  if (!id) return;
  showWrong(id, true);
  $('falsch').scrollIntoView({ block: 'nearest' });
}
$('falsch-x').onclick = () => { wrongShut = wrong ?? ''; hideWrong(); };
$('falsch-hin').onclick = async () => {
  if (!wrong || busy && !auto) return;
  const id = wrong, key = SEEN[id][1][0], right = key in RIGHT, sel = $(right ? 'air-model' : 'vrx-model');
  if (A.link) { await A.link.close().catch(() => {}); disconnected(); }
  if (V.link) { await V.link.close().catch(() => {}); vrxDisconnected(); }
  if (betaOff() && !isReleased(key)) { if (!await setBeta(true, key)) return; } else {
    if (!SEEN[id][1].includes(sel.value)) { sel.value = key; await changeModel(right ? 'right' : 'left'); }
  }
  hideWrong();
  sel.scrollIntoView({ block: 'center' });
  sel.focus({ preventScroll: true });
};
const fitsChosen = (id) => SEEN[id][1].some((k) => k === $('vrx-model').value || k === $('air-model').value);
async function lookWrong() {
  if (!S.version || busy && !auto || document.hidden || otherLinked('')) return;
  try {
    const l = (await api('/api/usb/who')).devices.filter((id) => SEEN[id]);
    if (busy && !auto || otherLinked('')) return; // started meanwhile
    if (!l.includes(wrongShut)) wrongShut = ''; // unplugged: the next time it says so again
    if (wrongSaid && l.length) return;
    const id = l.some(fitsChosen) ? '' : l.find((x) => x !== wrongShut) ?? '';
    if (id) { if (id !== wrong) showWrong(id, false); } else if (wrong && !wrongSaid) hideWrong();
  } catch { /* the next time */ }
}
setInterval(lookWrong, 3000);

$('sd-ver').onchange = async (e) => { picked.sd = e.target.value; pickSd('release'); await refresh(); };
$('air-ver').onchange = async (e) => { const v = e.target.value; await endAuto(); picked.air = v; await refresh(); pickAir('release'); };

// What a step of the fpvOS Flasher does, for the bar.
const stageArt = (stage, text) => (/verif|check|restart|reboot|done/i.test(`${stage} ${text}`) ? 'pruefen' : /writ|install|flash/i.test(`${stage} ${text}`) ? 'schreiben' : 'laden');

// ----------------------------------------------- 1.12.3: which device ----
// Left the VRX, right the air unit; the VRX Pro and the Ascent Lite+ unless
// chosen otherwise. A device that is not released (freigabe.js) says so in big letters.
const LEFT = { pro: 'box-pro', avrx: 'avrx', cx10: 'avrx', p1v: 'box-p1v', vr04: 'box-vr04', vr04p: 'box-vr04p', sky: 'box-sky', draco: 'box-draco' };
const RIGHT = { ascent: 'box-ascent', p1a: 'box-p1a', p1o: 'box-p1o', nexus: 'box-nexus' };
const P1 = {};
const ways = { left: schild($('left-weg')), right: schild($('right-weg')) };
function showModels() {
  for (const [side, sel, boxes] of [['left', 'vrx-model', LEFT], ['right', 'air-model', RIGHT]]) {
    const v = $(sel).value;
    for (const k in boxes) $(boxes[k]).hidden = boxes[k] !== boxes[v]; // the Ascent VRX and the goggles share one box
    $(`${side}-beta`).hidden = isReleased(v);
    showWay(ways[side], v);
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
const changeUnit = () => { if (V.unit !== unit()) { V.unit = unit(); V.image = V.note = null; V.own = V.built = ''; unitTexts(); vrxChecks(); status('vrx', 'Bereit.'); } }; // one box, two units
async function changeModel(side) {
  showModels();
  if (side === 'left') {
    if (!V.link) changeUnit(); // before the wait below: the box must not show the other unit's words meanwhile
    if (auto && !wantsAir()) { // the P1 needs nothing of Caddx's
      await endAuto();
      if (A.from === 'release' && !A.image) { showChecks(); status('air', AIR_HINT); }
    }
    if (V.link) { await V.link.close().catch(() => {}); vrxDisconnected(); }
    for (const k in LEFT) await P1[k]?.close();
    changeUnit();
  } else {
    if (A.link) { await A.link.close().catch(() => {}); disconnected(); }
    for (const k in RIGHT) await P1[k]?.close();
  }
  hideWrong();
  render();
}
// Another device than the one chosen: where to find it. id: the profile's.
const elsewhere = (id) => (betaOff() && !(CX10_IDS.includes(id) && isReleased('cx10')) && !Object.keys(P1_DEVICES).some((k) => P1_DEVICES[k].profile === id && isReleased(k)) ? BETA_HINT : 'Oben das richtige Gerät auswählen.');
const VRX_IDS = ['ascent-vrx', 'fpvos-ar9311'];
const CX10_IDS = ['ascent-goggles', 'fpvos-f401'];

// ------------------------------------------- Ascent Goggles (CX10) ----
// The Ascent VRX with a panel: installed the same way, so they share its box and its texts. `unit` is
// the one chosen above (its name in the program, p1build.go); the goggles' name goes in after the
// translation, as "CX10", which fits every sentence in every language.
const cx10 = () => $('vrx-model').value === 'cx10';
const unit = () => (cx10() ? 'cx10' : 'avrx');
const vrxLocked = () => betaOff() && !isReleased(unit()); // each of the two by itself (freigabe.js)
const checkOnly = () => CHECK_ONLY.includes(unit()); // nothing is installed on it (freigabe.js)
const CHECK_ONLY_SAYS = 'Für die Ascent Goggles gibt es in dieser Version nur die Prüfung. Das Installieren kommt, wenn es auf einer echten Brille getestet ist.';
const unitIds = () => (cx10() ? CX10_IDS : VRX_IDS);
const named = (s) => (cx10() ? s.replace(/Ascent VRX(?!\s*(?:<b>)?\s*Pro)(?:\s*[(（][^)）<]*Pro[^)）<]*[)）])?/g, 'Ascent Goggles CX10').replace(/(?<!Ascent )VRX(?!\s*(?:<b>)?\s*Pro)/g, 'CX10').replace(/Ascent_G_Gnd/g, 'Ascent_L_Gnd').replace(/Gnd485/g, 'Gnd401') : s);
const words = (s) => named(T(s));
const askUnit = (title, html, yes, no) => ask(words(title), words(html), yes && words(yes), no);
function unitTexts() { // the box's own texts, from what they said first
  const walk = document.createTreeWalker($('avrx'), NodeFilter.SHOW_TEXT);
  while (walk.nextNode()) {
    const n = walk.currentNode;
    if (n.parentElement.closest('select,#cx10-report,#vrx-status,#vrx-checks,#vrx-unit,#vrx-fw')) continue;
    n.said ??= n.nodeValue;
    n.nodeValue = named(n.said);
  }
  $('vrx-intro').hidden = cx10();
  const only = checkOnly();
  $('cx10-intro').hidden = $('cx10-warn').hidden = !cx10() || only;
  $('cx10-check').hidden = !cx10();
  $('cx10-lock').hidden = !only;
  $('vrx-fwrow').hidden = $('vrx-go').hidden = $('vrx-own').hidden = only; // the way back stays
  $('cx10-report').hidden = !cx10() || !$('cx10-result').textContent;
}

function vrxChecks(err) {
  const ul = $('vrx-checks');
  if (err) { ul.innerHTML = words(`<li><b class="bad">✖</b> ${esc(err)}</li>`); return; }
  if (!V.image) { ul.innerHTML = words('<li>Noch keine Firmware geprüft.</li>'); return; }
  const p = V.image.parsed ?? {};
  const rows = [];
  const ok = !p.errors?.length && p.profileId === unitIds()[1];
  rows.push([ok, 'Format', ok ? `fpvOS-Paket für den Ascent VRX (Gnd485), ${p.kind === 1 ? 'Rückweg zu Caddx' : 'zum Installieren'}` : (D(p.errors?.[0]) ?? 'kein Paket für den Ascent VRX')]);
  if (ok) rows.push([true, 'Prüfsummen', 'alle drei Teile (Kernel, Gerätebaum, System) stimmen']);
  if (ok && p.kind === 0) {
    const pandora = /^PandoraOS /.test(p.versionText ?? '');
    rows.push([true, 'Version', `${esc(p.versionText ?? '?')}${pandora ? '' : ' <b class="bad">(kein PandoraOS-Paket)</b>'}`]);
  }
  if (V.note) rows.push([true, 'Rückweg', esc(V.note)]);
  ul.innerHTML = words(rows.map(([g, n, t]) => `<li><b class="${g ? 'ok' : 'bad'}">${g ? '✔' : '✖'}</b><span><b style="width:auto">${n}:</b> ${t}</span></li>`).join(''));
}

async function vrxCheck(file) {
    const image = await prepareFirmware(file, { profile: V.profile });
    const p = image.parsed ?? {};
    log(`VRX: ${file.name}: ${image.bytes?.length ?? file.size} Bytes, ${p.boardName ?? 'kein Image'} ${p.versionText ?? ''}${image.md5 ? `, md5 ${image.md5}` : ''}`);
    if (p.profileId !== unitIds()[1] || p.kind !== 0 || !/^PandoraOS /.test(p.versionText ?? '')) throw new Error('Das ist kein PandoraOS-Paket für den Ascent VRX (ohne Pro).');
    if (p.errors?.length) throw new Error(`Die Datei ist beschädigt: ${p.errors[0]}`);
    if (p.versionText.includes('1.8-avrx')) throw new Error('Diese alte Testversion startet auf dem Ascent VRX nicht. Bitte die aktuelle Version nehmen.');
    return image;
}

// The goggles' spectator mode is a package of its own (watchKey in beta.go). V.watching: this run is for it.
const WATCH = 'cx10-watch';
const vrxKind = () => (V.watching ? WATCH : unit());
const isWatch = (image) => / Spectator$/.test(image?.parsed?.versionText ?? '');
const vrxWant = () => { const o = chosen(vrxKind()); return o ? `${vrxKind()} ${optKey(o)}` : ''; };
const vrxHas = () => !!V.image && (!!V.own || V.built === vrxWant()); // the image is what is chosen above
async function vrxTake() {
  show('vrx', { art: 'pruefen', text: 'Prüfe die fertige Firmware' });
  const r = await api(`/api/p1/firmware?board=${unit()}${V.watching ? '&watch=1' : ''}`, { raw: true });
  return vrxCheck(new File([await r.blob()], r.headers.get('X-File-Name') || 'PandoraOS-AscentVRX.fwu'));
}
// The version chosen: our part from GitHub, the rest from fpvOS, put together by the program.
async function vrxLoad() {
  if (vrxHas()) return;
  V.image = V.note = null;
  const o = chosen(vrxKind());
  if (!o) throw new Error(S.releaseError ? 'GitHub ist nicht erreichbar. Internetverbindung prüfen und den Patcher neu starten, oder unten bei „Weitere Möglichkeiten“ eine eigene PandoraOS-Datei wählen.'
    : 'PandoraOS für den Ascent VRX (ohne Pro) ist noch nicht verfügbar. Sobald es eine Beta gibt, erscheint sie hier von allein.');
  const k = vrxWant();
  await api('/api/p1/build', { body: { board: unit(), tag: o.tag, file: o.file, watch: !!V.watching } });
  await waitJob('vrx', 'Lade PandoraOS für den Ascent VRX');
  const image = await vrxTake();
  if (isWatch(image) !== !!V.watching) throw new Error('Das ist nicht die gewählte Version. Es wird nichts installiert.');
  V.image = image;
  V.built = k;
  vrxChecks();
}

async function vrxOpenFile(f) {
  if (checkOnly()) { status('vrx', `✖ ${CHECK_ONLY_SAYS}`, 'err'); return; }
  busy = true; render();
  try {
    let image;
    if (f.name.toLowerCase().endsWith('.pandora-p1')) {
      await api(`/api/upload?what=p1&board=${unit()}&name=${encodeURIComponent(f.name)}`, { body: f });
      await waitJob('vrx', 'Prüfe die PandoraOS-Datei');
      image = await vrxTake();
    } else image = await vrxCheck(f);
    V.image = image; V.own = f.name; V.built = ''; V.note = null;
    vrxChecks();
    status('vrx', 'Eigene Datei geprüft. „PandoraOS installieren“ drücken.');
  } catch (x) {
    const e = readable(x);
    V.image = null; V.own = V.built = '';
    vrxChecks(D(e.message));
    status('vrx', `✖ ${D(e.message)}`, 'err');
  }
  busy = false; render();
}

const VRX_LOST = 'Die USB-Verbindung zum VRX ist weg. Er schreibt wahrscheinlich weiter: <b>Den Strom auf keinen Fall abziehen!</b> USB-Kabel prüfen und wieder anstecken.';
function vrxAskForPort() {
  $('vrx-reselect').hidden = false;
  status('vrx', V.phase === 'check' ? 'Die Brille startet das Prüfprogramm. Den Strom anlassen. Chrome/Edge braucht sie noch einmal: <b>„VRX erneut auswählen“</b> klicken und den neuen Eintrag wählen.'
    : V.phase === 'writing' ? `${VRX_LOST} Dann <b>„VRX erneut auswählen“</b> klicken und ihn in der Liste wählen.`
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
  quiet('vrx', 'Das Gerät ist nicht mehr verbunden.');
  log('VRX getrennt');
  render();
}

// first: the first step of an installation or a check. Nothing chosen ends that, and what an earlier one came to must not stand there as its result.
async function vrxConnect(first = false) {
  if (vrxLocked() || busy) return;
  if (V.link) { await V.link.close().catch(() => {}); if (V.link) vrxDisconnected(); if (!first) { quiet('vrx', 'Bereit.'); return; } }
  if (otherLinked('vrx')) { status('vrx', '✖ Erst das verbundene Gerät trennen.', 'err'); return; }
  if (!('serial' in navigator)) { status('vrx', '✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', 'err'); return; }
  let port;
  if (first) status('vrx', 'Verbinde …');
  try { port = await navigator.serial.requestPort({ filters: CONNECT_FILTERS }); } catch { if (first) cancelled('vrx', unit()); return; }
  const usbProfile = profileForUsb(port.getInfo());
  if (!usbProfile) { status('vrx', '✖ Das ist kein Gerät, das der Patcher kennt.', 'err'); return; }
  const link = new WebSerialLink(port, {
    acceptPort: (info) => profileForUsb(info) !== null,
    serial: usbProfile.transport.serial, filters: USB_FILTERS, log,
    onNeedPort: vrxAskForPort, onPortBack: () => { $('vrx-reselect').hidden = true; V.portRequest = null; },
  });
  status('vrx', 'Verbinde …');
  try { await link.open(); } catch (e) {
    status('vrx', `✖ Port lässt sich nicht öffnen (${D(e.message)}). Andere Programme schließen, die den VRX benutzen (Caddx-Tool, fpvOS Flasher in einem anderen Tab).` + (marked(unit()) ? ' Den Strom anlassen.' : ''), 'err');
    return;
  }
  V.link = link;
  V.session = usbProfile.transport.protocol.createSession(link, log, usbProfile.transport);
  const still = () => { if (V.link !== link) throw new Error(UNIT_GONE); }; // "Trennen" clicked meanwhile
  try {
    const info = await V.session.deviceInfo({ timeoutMs: usbProfile.transport.timeouts.connect ?? 6000 });
    still();
    V.info = info;
    const stranded = leftInUpdateMode(V.info, port.getInfo());
    V.profile = stranded ? null : profileForDevice(V.info, port.getInfo());
    if (CX10_IDS.includes(V.profile?.meta.id)) hiddenSn.add(V.info.serial);
    log(`VRX verbunden: ${V.info.firmware || V.info.name} (hw ${V.info.hardware}, sn ${V.info.serial})`);
    const bad = (!V.profile || unitIds().includes(V.profile.meta.id)) && vrxSays(V.info.detail); // it knows by itself that something is half written
    if (bad && vrxWritten(V.info.detail)) await unmark(unit()); // the chosen unit: all of it is written and checked, whatever an earlier attempt left
    else if (bad && bad !== VRX_AGAIN) await mark(unit(), true).catch((e) => log(e.message, 'warn')); // the old state is back: nothing is half written
    if (bad) still();
    if (bad) status('vrx', `✖ ${bad}`, 'err');
    else if (isCheckProgram(V.info)) status('vrx', '✖ Auf der Brille läuft noch das Prüfprogramm. Nach fünf Minuten startet sie von allein die Caddx-Firmware. Schneller geht es, wenn du den Strom aus- und wieder einschaltest.', 'err');
    else if (stranded) status('vrx', '✖ Der VRX ist im Update-Modus von Caddx. Den Strom anlassen. Schreibt gerade ein anderes Programm darauf, das zu Ende bringen. Sonst bitte im Discord melden.', 'err');
    else if (V.profile?.meta.id === 'fpvos-vrx-pro' || /VRX[_ ]?Pro/i.test(`${V.info.name} ${V.info.hardware}`)) status('vrx', '✖ Das ist ein Ascent VRX <b>Pro</b>. Der bekommt PandoraOS über die SD-Karte: oben „Caddx Ascent VRX Pro“ auswählen.', 'err');
    else if (CX10_IDS.includes(V.profile?.meta.id) && !cx10()) status('vrx', '✖ Das sind Ascent Goggles: oben „Caddx Ascent Goggles“ auswählen.', 'err');
    else if (VRX_IDS.includes(V.profile?.meta.id) && cx10()) status('vrx', '✖ Das ist nicht die gewählte Brille. Oben das richtige Gerät auswählen.', 'err');
    else if (!V.profile) status('vrx', '✖ Dieses Gerät wird nicht unterstützt.', 'err');
    else if (V.profile.meta.id === 'ascent-air') status('vrx', '✖ Das ist eine Air Unit: rechts unter „Air Unit“ patchen.', 'err');
    else if (!unitIds().includes(V.profile.meta.id)) status('vrx', `✖ Das ist ${V.profile.meta.name}, kein Ascent VRX.`, 'err');
    else status('vrx', !V.profile.meta.describe(V.info).fpvos ? 'Ascent VRX mit Caddx-Firmware verbunden.' : 'Ascent VRX mit PandoraOS/fpvOS verbunden.');
    if (!bad && !stranded && V.profile && !unitIds().includes(V.profile.meta.id)) wrongDevice(V.profile.meta.id);
  } catch (e) {
    log(`VRX: keine Antwort: ${e.message}`, 'error');
    if (V.link !== link) return; // disconnected on purpose, or another connection already
    status('vrx', '✖ Der VRX antwortet nicht. Den Strom anlassen, warten, bis er ganz gestartet ist, dann neu verbinden.', 'err');
    await link.close().catch(() => {});
    V.link = V.session = V.info = V.profile = null;
  }
  watchLink(V, vrxDisconnected);
  render();
}

function vrxReady() { return !!V.info && !!V.profile && unitIds().includes(V.profile.meta.id); }
function vrxPlan(image = V.image) { return evaluateSelection({ info: V.info, profile: V.profile, image }); }

// Is it still the unit that was checked? The USB id does not tell: a P1 on fpvOS has the same.
async function vrxSame(timeoutMs = 6000) {
  if (!V.session || !vrxReady()) throw new Error(UNIT_GONE);
  const link = V.link;
  let now;
  try { now = await V.session.deviceInfo({ timeoutMs }); } catch (e) {
    log(`VRX: ${e.message}`, 'warn');
    await link.close().catch(() => {}); // no answer is as good as gone: "neu verbinden" must find the button for it
    throw new Error(UNIT_GONE);
  }
  if (profileForDevice(now, V.link.port.getInfo())?.meta !== V.profile.meta || now.serial !== V.info.serial || now.hardware !== V.info.hardware) throw new Error('Am Kabel hängt nicht mehr derselbe VRX. Auf „Trennen“ klicken, neu verbinden und nochmal versuchen.');
}

const VRX_KEEP = 'Den VRX nicht vom Strom nehmen: Kernel oder Gerätebaum können halb geschrieben sein. Am Strom lassen, neu verbinden und gleich noch einmal versuchen. Klappt es wieder nicht oder lässt er sich nicht verbinden: Strom anlassen und im Discord melden.';
// What the VRX itself says about a half-written kernel or device tree (fpvos-update, receiver.c).
// After a failed write it puts back what was there and reads it again: then a power cycle is safe, and needed, for the
// backups fill its memory and it refuses a second try. Not when an earlier attempt may have left something half written.
const vrxRestored = (m) => /previous affected regions restored/i.test(m ?? '') && !marked(unit());
// Its last word before the restart: every part is written and has been read back. Nothing of that is lost without power,
// so when it does not restart by itself, turning it off and on is safe, and the only thing missing.
const vrxWritten = (m) => /(?:fpvOS installed|vendor kernel restored); reboot required/i.test(m ?? '');
const VRX_DONE = 'Alles ist geschrieben und geprüft, nur der Neustart ist ausgeblieben. Den Strom einmal aus- und wieder einschalten, zwei Minuten warten und neu verbinden. Meldet sich der VRX dann nicht, bitte im Discord melden.';
const VRX_BACK = 'PandoraOS ist nicht installiert. Den VRX neu verbinden und noch einmal installieren.'; // it lost power and has started with Caddx again: nothing writes any more
const VRX_AGAIN = 'Der alte Stand ist zurückgeschrieben und geprüft. Den Strom einmal aus- und wieder einschalten, warten, bis der VRX ganz gestartet ist, neu verbinden und noch einmal versuchen. Kommt der Fehler wieder, bitte im Discord melden.';
function vrxSays(m) {
  if (vrxRestored(m)) return VRX_AGAIN;
  if (vrxWritten(m)) return VRX_DONE;
  if (/runs the Caddx firmware again/.test(m ?? '')) return VRX_BACK;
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
  const link = V.link;
  status('vrx', 'Warte auf deine Antwort');
  const asked = askUnit(title, `${text}<p><label><input type="checkbox" id="vrx-ok"> Verstanden: Der VRX hängt an externem Strom, und ich ziehe nichts ab, bis der Patcher fertig ist.</label></p>`, button);
  const yes = $('ask-yes');
  yes.disabled = true;
  $('vrx-ok').onchange = (e) => { yes.disabled = !e.target.checked; };
  const ok = await asked;
  yes.disabled = false;
  if (!ok) { cancelled('vrx', unit()); render(); return; }
  busy = true; render();
  const held = marked(unit()); // from an earlier attempt, perhaps before a restart of the patcher
  try {
    if (V.link !== link) throw new Error(UNIT_GONE);
    await vrxSame();
    if (cx10Unchecked(V.info)) throw new Error(CX10_FIRST);
    await mark(unit(), true);
    if (await linkGone(link)) throw new Error(UNIT_GONE);
  } catch (e) { // the question may have stood there for long
    busy = false;
    if (!held) await unmark(unit());
    status('vrx', `✖ ${D(e.message)}${held ? ' Den Strom anlassen.' : ''}`, 'err');
    render();
    return;
  }
  const t0 = Date.now();
  render(); // the note about the power
  let writing = false; // from here on a power cut can be the end of it
  let written = false; // all of it written and read back: only the restart is missing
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
      progress: ({ stage, frac, text: t }) => { if (stage === 'install' || frac > 0.799) writing = true; /* all of it sent: the VRX starts writing by itself */ if (stage === 'restart') written = true; V.phase = stage === 'restart' || stage === 'done' ? 'restart' : writing ? 'writing' : ''; vrxCritical(); watch(); if ($('vrx-reselect').hidden) show('vrx', { art: stageArt(stage, t), frac, text: D(stage === 'install' ? 'Writing the firmware to flash' : t ?? stage) }); }, log,
    });
    const secs = Math.round((Date.now() - t0) / 1000);
    api('/api/tidy', { method: 'POST' }).catch(() => {}); // old images go, the two newest stay
    if (!after) throw new Error('The device did not come back.');
    await unmark(unit()); // it has started, and says it runs what was sent
    status('vrx', `✔ ${done} (${secs} s). Der VRX meldet jetzt ${/^[0-9a-f]{64}$/.test(after.firmware) ? esc(image.parsed.versionText ?? after.name) : after.firmware || after.name}.`, 'done');
    log(`VRX: fertig in ${secs} s`);
    if (after) { V.info = after; V.profile = profileForDevice(after, V.link.port.getInfo()); }
  } catch (e) {
    if (!held && (!writing || /previous affected regions restored/i.test(e.message)) && !vrxSays(e.message)) await unmark(unit()); // nothing has reached its flash, for certain, or all of it is as before
    const stays = written && /did not disconnect for reboot|did not answer REBOOT/.test(e.message);
    if (stays) await unmark(unit());
    const says = stays ? VRX_DONE : vrxSays(e.message);
    status('vrx', `✖ ${D(e.message)} ${says || (writing || held ? VRX_KEEP : 'Installiert wurde noch nichts. Den Strom anlassen, neu verbinden und noch einmal versuchen. Meldet sich der VRX nicht mehr, bitte im Discord melden.')}`, 'err');
    log(`VRX Fehler: ${e.message}`, 'error');
  } finally {
    V.phase = ''; seen = null;
    vrxCritical();
    ended('vrx');
    $('vrx-reselect').hidden = true;
    busy = false;
    if (V.link && !V.link.writer) vrxDisconnected();
    render();
  }
}

// The goggles: tried on two real pairs so far, said by itself and ticked before anything is done for them.
const cx10Risk = (update) => askTick('Achtung: Caddx Ascent Goggles (CX10)', `<div class="beta"><b>⚠ Vor der Installation lesen</b><span>PandoraOS lief bisher erst auf zwei echten Ascent Goggles. Auf deiner kann etwas fehlen oder nicht gehen.</span></div>
    <ul><li>Fällt beim Einbau oder auf dem Rückweg im falschen Moment der Strom aus, startet die Brille vielleicht nie mehr.</li>${update ? '' : `
    <li>Es geht nur, wenn auf der Brille die Caddx-Version 18.21.10 läuft.</li>
    <li>Ab Werk hat die Brille außen keine USB-Buchse. Für den Einbau musst du eine nachrüsten.</li>
    <li>Meldet sich die Brille nicht am PC, geht der Einbau nicht.</li>`}
    <li>Der Rückweg zu Caddx ist bisher auf einer echten Brille gelungen.</li>
    <li>Bekannte Mängel: Die Brille zeigt ihre eigene Spannung 0,2 bis 0,3 V zu hoch an, die Akkuwarnung kommt deshalb zu spät. Aufnahmen haben keinen Ton.</li>
    <li>Ein kaputtes Gerät ersetzt dir niemand.</li></ul>`,
'Ich habe das gelesen. Das Gerät kann für immer kaputtgehen, und ich mache es auf eigenes Risiko.', 'Weiter');

// Goggles on Caddx's firmware take PandoraOS only after they have passed "check only" here: these very goggles, this
// patcher, since the page was opened. Once our own installer or PandoraOS runs on them the check program cannot start
// any more, and trying again must stay open: a kernel may be half written.
const cx10Passed = new Set();
const cx10Key = (info) => `${info.serial}|${info.hardware}|${info.firmware}`;
const cx10Unchecked = (info) => cx10() && V.profile?.meta.id === CX10_IDS[0] && !cx10Passed.has(cx10Key(info));
const CX10_FIRST = 'Erst prüfen: PandoraOS lässt sich auf dieser Brille nur installieren, wenn sie „Nur prüfen, nichts installieren“ bestanden hat, mit diesem Patcher und ohne die Seite seitdem neu zu laden. Installiert wurde nichts.';

// The spectator mode goes only onto goggles PandoraOS runs on already: nothing else has been tried.
const watchNo = () => (!V.profile.meta.describe(V.info).fpvos ? 'Der Zuschauermodus geht nur auf eine Brille, auf der PandoraOS schon läuft. Erst die normale Version installieren.'
  : marked(unit()) ? 'Die letzte Installation auf dieser Brille ist vielleicht nicht fertig geworden. Erst die normale Version installieren, dann den Zuschauermodus.' : '');
async function vrxWatch() {
  if (vrxLocked() || busy || !cx10() || !chosen(WATCH)) return;
  V.watching = true; V.own = V.built = ''; V.image = null;
  try { await vrxGo(); } finally { V.watching = false; render(); }
}

async function vrxGo() {
  if (vrxLocked() || busy) return;
  if (checkOnly()) { status('vrx', `✖ ${CHECK_ONLY_SAYS}`, 'err'); return; }
  if (!vrxReady()) { // the port first: the browser hands it out only right after the click
    await vrxConnect(true);
    if (!vrxReady()) return;
  }
  const bad = vrxSays(V.info.detail);
  if (bad) { status('vrx', `✖ ${bad}`, 'err'); return; } // nothing to try here: it says so itself
  const no = V.watching || isWatch(V.own && V.image) ? watchNo() : '';
  if (no) { status('vrx', `✖ ${no}`, 'err'); return; }
  if (cx10() && V.profile.meta.id === CX10_IDS[0] && !canCheckGoggles(V.info)) { status('vrx', '✖ Die Installation geht nur, solange auf der Brille die Caddx-Version 18.21.10 läuft.', 'err'); return; }
  if (cx10Unchecked(V.info)) { status('vrx', `✖ ${CX10_FIRST}`, 'err'); return; }
  const link = V.link;
  status('vrx', 'Warte auf deine Antwort');
  if (cx10() && !await cx10Risk(V.profile.meta.describe(V.info).fpvos)) { cancelled('vrx', unit()); return; }
  if (V.link !== link || await linkGone(link)) { status('vrx', `✖ ${UNIT_GONE}`, 'err'); return; }
  busy = true; render();
  try {
    await vrxLoad();
    show('vrx', { art: 'pruefen', text: 'Prüfe, ob der richtige VRX angeschlossen ist' });
    await vrxSame();
    if (await linkGone(link)) throw new Error(UNIT_GONE);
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
  const fromStock = !V.profile.meta.describe(V.info).fpvos;
  const watch = isWatch(V.image);
  const pre = V.own ? /-(beta|test|t)\d/.test(V.image.parsed.versionText ?? '') : !!chosen(vrxKind())?.beta; // as in p1.js
  await vrxFlash(V.image, watch ? 'Zuschauermodus installieren?' : 'PandoraOS auf den Ascent VRX?',
    `${cx10() ? `${pre ? '<div class="beta"><b>⚠ Vorabversion</b><span>Diese Version ist noch nicht fertig getestet.</span></div>' : ''}<p>PandoraOS lief bisher erst auf zwei echten Ascent Goggles. Trotz sorgfältiger Vorbereitung kann sie danach nicht mehr starten (Brick). Du machst das auf eigenes Risiko.</p>`
      : '<div class="beta"><b>⚠ BETA: Das Gerät kann dabei kaputtgehen!</b><span>PandoraOS lief bisher erst auf einem echten Ascent VRX ohne Pro. Trotz sorgfältiger Vorbereitung kann er danach nicht mehr starten (Brick). Du machst das auf eigenes Risiko.</span></div>'}
     ${powerNote(cx10() && !fromStock ? 'Auf dieser Brille läuft PandoraOS schon. Kernel und Gerätebaum gibt es nur einmal, sie werden nur neu geschrieben, wenn sie sich geändert haben. Fällt der Strom dabei aus, startet die Brille nicht mehr.'
      : cx10() ? 'Kernel und Gerätebaum gibt es auf dieser Brille nur einmal. Fällt der Strom gegen Ende der Installation aus (etwa im letzten Viertel), startet sie nicht mehr. Einen Weg, sie danach zu retten, haben wir nicht.'
      : 'Kernel und Gerätebaum gibt es auf diesem VRX nur einmal. Fällt der Strom gegen Ende der Installation aus (etwa im letzten Viertel), startet er nicht mehr. Retten lässt er sich dann nur noch über die serielle Schnittstelle im Gerät.')}
     ${watch ? `<p><b>Mit dem Zuschauermodus kannst du nicht selbst fliegen.</b> Zum Fliegen spielst du hier wieder die normale Version auf.</p>
     <p>Nur zuschauen, wenn der Pilot einverstanden ist. Nach unserem Code sendet die Brille dabei nichts, nachgemessen ist das nicht.</p>
     <p>Jede Air einmal anlernen. Kommt später kein Bild, die Drohne aus- und wieder einschalten. Am Tisch einen Lüfter vor die Air stellen, sonst wird sie zu heiß, und die Luftöffnungen der Brille frei lassen.</p>`
      : cx10() && !fromStock ? '<p>Läuft auf der Brille gerade der Zuschauermodus, ersetzt ihn diese Version. Danach kannst du wieder selbst fliegen.</p>' : ''}
     <p><b>${esc(V.image.parsed.versionText)}</b> auf deinen <b>Ascent VRX (ohne Pro)</b> installieren.</p>
     <p>⚠ An externem Strom lassen und nicht abziehen, bis „installiert“ dasteht.${fromStock ? ' Nach dem ersten Schritt startet der VRX sein Update-Programm neu: dann <b>„VRX erneut auswählen“</b> klicken und den neuen Eintrag wählen.' : ''}</p>
     ${warn ? `<details><summary>Hinweise des Flashers (englisch)</summary><ul>${warn}</ul></details>` : ''}`,
    'Installieren', watch ? 'Der Zuschauermodus ist installiert' : 'PandoraOS ist installiert');
}

// "Check only": a program without an installer starts from RAM on the goggles, looks at what the
// installation depends on and goes back to Caddx (stages/ar9311-check.js). Nothing here loads,
// builds or sends a PandoraOS package.
const CX10_PARTS = [['Board', /^(model|kernel|board)$/], ['mtdparts', /^(mtdparts|mtd)$/], ['GPT', /^gpt$/], ['Flash-Aufteilung', /^(nand-.*|ubi)$/], ['Caddx-System für den Rückweg', /^caddx-system$/], ['Einbau könnte starten', /^(identity|ready)$/]];
const cx10Runs = []; // every report since the page was opened, the newest first: a later one never takes the place of an earlier one
function cx10Report(r, info) { // plain text to copy; the serial number stays out
  const rows = r.report?.rows ?? [];
  const lines = CX10_PARTS.map(([name, which]) => {
    const own = rows.filter((x) => which.test(x.name));
    // the last line speaks for all of them: something in the way anywhere, and it is not ticked
    if (own.some((x) => !x.ok) || name === 'Einbau könnte starten' && own.length && !r.report.ok) return `✖ ${T(name)}`;
    if (!own.length) return `– ${T(name)}: ${T('nicht geprüft')}`;
    // "ubi" is the last thing looked at on the flash
    return name !== 'Flash-Aufteilung' || own.some((x) => x.name === 'ubi') ? `✔ ${T(name)}` : `– ${T(name)}: ${T('nicht vollständig geprüft')}`;
  });
  const back = r.back ? `✔ ${T('Zurück bei der Caddx-Firmware')}` : `– ${T(r.started ? 'Zurück bei der Caddx-Firmware: unbekannt' : 'Zurück bei der Caddx-Firmware: nicht neu gestartet')}`;
  const text = [`PandoraOS: ${T('Prüfung der Ascent Goggles, nichts installiert')} (${cx10Runs.length + 1}, ${new Date().toLocaleTimeString()})`,
    `${T('Ergebnis')}: ${T(!r.report ? 'nicht fertig geworden' : r.report.ok ? 'bestanden' : 'nicht bestanden')}`,
    `Patcher ${verText(S.version ?? '?')}, ${info.firmware}, ${info.hardware}`, '', ...lines,
    back, '', T('Nicht geprüft: Bild, Farben, Tasten und Funk.'),
    ...(rows.length ? ['', ...rows.map((x) => `${x.name}: ${x.ok ? 'ok' : 'BAD'} ${x.text}`)] : []), ...(r.error ? ['', r.error.message] : [])].join('\n');
  return info.serial ? text.replaceAll(info.serial, '***') : text;
}
async function cx10Copy() {
  const box = $('cx10-result');
  try { await navigator.clipboard.writeText(box.textContent); $('cx10-copy').textContent = T('Kopiert'); } catch { getSelection().selectAllChildren(box); }
}
async function cx10Check() {
  if (vrxLocked() || busy || !cx10()) return;
  if (!vrxReady()) { // the port first, as in vrxGo
    await vrxConnect(true);
    if (!vrxReady()) return;
  } else {
    busy = true; render();
    status('vrx', 'Prüfe, ob der richtige VRX angeschlossen ist');
    const same = await vrxSame(2000).then(() => true, () => false);
    busy = false;
    if (!same || await linkGone(V.link)) { // switched off since, and nobody said so
      await vrxConnect(true);
      if (!vrxReady()) { render(); return; }
    }
    render();
  }
  const info = V.info, link = V.link; // of the unit asked about: V forgets both when it goes away meanwhile
  status('vrx', 'Warte auf deine Antwort');
  if (!canCheckGoggles(info)) { status('vrx', '✖ Die Prüfung geht nur, solange auf der Brille die Caddx-Version 18.21.10 läuft.', 'err'); return; }
  if (!await askUnit('Nur prüfen, nichts installieren', `<p>Auf der Brille startet ein kleines Prüfprogramm, das nur im Arbeitsspeicher läuft. Es prüft, ob Board, mtdparts, GPT und Flash-Aufteilung zum Einbau von PandoraOS passen. Danach startet die Brille wieder die Caddx-Firmware.</p>
    <ul><li>Dafür legt der Patcher kurz drei kleine Dateien auf der Brille ab (zusammen knapp 2 MB). Sie werden beim Start des Prüfprogramms gelöscht.</li>
    <li>Das Caddx-System auf der Brille wird mit dem verglichen, das der Rückweg zu Caddx braucht.</li>
    <li>Kernel, Gerätebaum und System werden nur gelesen. Das Prüfprogramm kann nichts installieren.</li>
    <li>Bild, Farben, Tasten und Funk sind damit nicht geprüft. Auch wenn alles passt, kann PandoraOS auf der Brille noch Fehler haben.</li>
    <li>Während der Prüfung kann das Bild schwarz sein.</li>
    <li>Fällt der Strom aus, schalte die Brille wieder ein. Startet sie dann nicht normal, noch einmal aus- und einschalten. Übrige Dateien räumt die nächste Prüfung weg.</li></ul>
    <p><b>„VRX erneut auswählen“</b> klicken und den neuen Eintrag wählen, sobald der Patcher danach fragt.</p>`, 'Prüfen')) { cancelled('vrx', unit()); return; }
  busy = true; render();
  $('cx10-copy').textContent = T('Ergebnis kopieren');
  cx10Passed.delete(cx10Key(info)); // the last one counts
  let r;
  try {
    if (V.link !== link) throw new Error(UNIT_GONE);
    await vrxSame();
    V.phase = 'check';
    r = await checkGoggles(V.session, info, { log, progress: ({ frac }) => {
      if (frac >= 0.7) V.phase = 'restart';
      if ($('vrx-reselect').hidden) show('vrx', { art: frac < 0.6 ? 'laden' : 'pruefen', frac, text: frac >= 0.7 ? 'Die Brille startet zurück zur Caddx-Firmware' : frac >= 0.6 ? 'Lese das Ergebnis der Prüfung' : 'Übertrage das Prüfprogramm (installiert nichts)' });
    } });
  } catch (e) { r = { started: false, report: null, back: null, error: e }; }
  V.phase = '';
  ended('vrx');
  $('vrx-reselect').hidden = true;
  if (r.error) log(`Prüfung der Ascent Goggles: ${r.error.message}`, 'error');
  cx10Runs.unshift(cx10Report(r, info));
  $('cx10-result').textContent = cx10Runs.join(`\n\n${'='.repeat(40)}\n\n`);
  $('cx10-report').hidden = false;
  log(cx10Runs[0]);
  const home = r.back ? 'Installiert wurde nichts, auf der Brille läuft wieder die Caddx-Firmware.'
    : r.started ? 'Installiert wurde nichts. Die Brille hat sich nicht zurückgemeldet: den Strom aus- und wieder einschalten, dann startet die Caddx-Firmware.'
      : 'Installiert wurde nichts, auf der Brille läuft weiter die Caddx-Firmware. Übrige Dateien räumt die nächste Prüfung weg.';
  if (r.report?.ok && r.back) cx10Passed.add(cx10Key(info));
  if (r.report?.ok) status('vrx', `${r.back ? '✔' : '⚠'} Prüfung bestanden: Board, mtdparts, GPT und Flash-Aufteilung passen. Das Caddx-System, das der Rückweg braucht, liegt auf der Brille. ${home} Bild, Farben, Tasten und Funk sind damit nicht geprüft.`, r.back ? 'done' : 'err');
  else if (r.report) status('vrx', `✖ Prüfung nicht bestanden: PandoraOS auf dieser Brille bitte nicht installieren. ${r.report.rows.some((x) => x.name === 'caddx-system' && !x.ok) ? 'Der Rückweg zu Caddx ist nicht gesichert: Das Caddx-System auf dieser Brille ist nicht lesbar oder nicht das aus Caddx 18.21.10, das der Patcher kennt. Deshalb bleibt die Installation gesperrt. ' : ''}${home} Das Ergebnis kopieren und im Discord melden.`, 'err');
  else status('vrx', `✖ Die Prüfung ist nicht fertig geworden: ${esc(D(r.error?.message ?? ''))} ${home}`, 'err');
  busy = false;
  if (r.back) { V.info = r.back; V.profile = profileForDevice(r.back, V.link.port.getInfo()); }
  if (V.link && !V.link.writer) vrxDisconnected();
  render();
}

// A Caddx VRX image -> the restoration bundle, as the fpvOS Flasher's page does it.
async function vrxRestoreImage(file) {
  if (!V.session || !vrxReady()) throw new Error(UNIT_GONE);
  const opened = await prepareFirmware(file, { profile: V.profile });
  if (opened.parsed.profileId !== unitIds()[0]) throw new Error('Das ist keine Caddx-Firmware für den Ascent VRX (Ascent_G_Gnd_….img).');
  if (opened.parsed.errors.length) throw new Error(opened.parsed.errors[0]);
  let unit;
  const link = V.link;
  try { unit = await unitStockRoot(V.session); } catch (e) {
    if (e instanceof LinkLostError || e instanceof TimeoutError || await linkGone(link)) {
      log(`VRX: ${e.message}`, 'warn');
      await link.close().catch(() => {});
      throw new Error(UNIT_GONE);
    }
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
  const link = V.link;
  const bad = vrxSays(V.info.detail);
  if (bad) { status('vrx', `✖ ${bad}`, 'err'); return; }
  if (!V.profile.meta.describe(V.info).fpvos) {
    await askUnit('Zurück auf Caddx', '<p>Dieser VRX läuft schon mit der Caddx-Firmware.</p>', 'OK', '');
    return;
  }
  status('vrx', 'Warte auf deine Antwort');
  if (!await askUnit('Zurück auf Caddx-Firmware?', `<p>Die Caddx-Firmware liegt noch auf dem VRX. Zurückgeschrieben werden nur ihr Kernel und ihr Gerätebaum, aus der Original-Firmware von Caddx.</p>
    <p>Der Patcher nimmt dafür <b>Ascent_G_Gnd_18_21_10.img</b> aus der Caddx-ZIP (wenn nötig lädt er sie von Caddx). Lief der VRX vorher mit einer anderen Caddx-Version, fragt er nach dieser Datei.</p>${S.caddxReady ? '' : `<p>${CADDX_BIG}</p>`}`, 'Weiter')) { cancelled('vrx', unit()); return; }
  if (V.link !== link || await linkGone(link)) { status('vrx', `✖ ${UNIT_GONE}`, 'err'); return; }
  let image = null;
  try {
    busy = true; render();
    await buildWith('vrx', () => api(`/api/caddx/vrx?unit=${unit()}`, { method: 'POST' }), 'Lade die Caddx-Firmware');
    const r = await api(`/api/vrx/caddx-file?unit=${unit()}`, { raw: true });
    const file = new File([await r.blob()], r.headers.get('X-File-Name') || named('Ascent_G_Gnd_18_21_10.img'));
    image = await vrxRestoreImage(file);
  } catch (e) {
    if (!e.wrongVersion && !e.caddx) { busy = false; status('vrx', `✖ ${D(e.message)}`, 'err'); render(); return; }
    busy = false; render();
    status('vrx', 'Warte auf deine Antwort');
    if (!await askUnit('Andere Caddx-Version nötig', `<p>${esc(e.message)}</p><p>Die passende Datei vom Caddx-Wiki laden und hier wählen.</p>`, 'Datei wählen')) { status('vrx', `✖ ${D(e.message)}`, 'err'); return; }
    const f = await vrxPickCaddxFile();
    if (!f) { status('vrx', '✖ Keine Datei gewählt.', 'err'); return; }
    if (V.link !== link || await linkGone(link)) { status('vrx', `✖ ${UNIT_GONE}`, 'err'); return; }
    try { busy = true; render(); image = await vrxRestoreImage(f); } catch (x) { const e2 = readable(x); busy = false; status('vrx', `✖ ${D(e2.message)}`, 'err'); render(); return; }
  }
  busy = false;
  if (await linkGone(link)) { status('vrx', `✖ ${UNIT_GONE}`, 'err'); render(); return; }
  vrxChecks();
  await vrxFlash(image, 'Zurück auf Caddx-Firmware?', `${powerNote(cx10() ? 'Kernel und Gerätebaum gibt es auf dieser Brille nur einmal. Fällt der Strom auf dem Rückweg aus, egal wann, startet sie höchstwahrscheinlich nicht mehr. Einen Weg, sie danach zu retten, haben wir nicht. Der Rückweg ist bisher erst auf einer echten Brille gelungen.'
    : 'Kernel und Gerätebaum gibt es auf diesem VRX nur einmal. Fällt der Strom auf dem Rückweg aus, egal wann, startet er höchstwahrscheinlich nicht mehr. Retten lässt er sich dann nur noch über die serielle Schnittstelle im Gerät. Auch der Rückweg lief bisher noch auf keinem echten Ascent VRX ohne Pro.')}
    <p>${esc(V.note ?? '')}</p><p>Das wird auf den VRX geschrieben. Danach startet er die Caddx-Firmware.</p><p>Den VRX an externem Strom lassen und nicht abziehen.</p>`, 'Zurückschreiben', 'Der VRX ist zurück auf der Caddx-Firmware');
}

function renderVrx() {
  if (vrxLocked()) return;
  const ready = vrxReady();
  $('vrx-keep').hidden = !marked(unit());
  $('vrx-unit').innerHTML = T(ready
    ? `<b>${V.profile.meta.describe(V.info).model}</b> · ${V.profile.meta.describe(V.info).firmware ?? ''} <span class="sub">(sn ${cx10() ? shortSn(V.info.serial) : V.info.serial ?? '?'})</span>`
    : V.info ? `${V.info.firmware || V.info.name}` : 'Nicht verbunden.');
  $('vrx-connect').textContent = T(V.link ? 'Trennen' : 'Verbinden');
  $('vrx-connect').disabled = busy;
  $('vrx-go').disabled = $('vrx-ver').disabled = $('cx10-check').disabled = busy;
  if (!busy && !V.own && V.image && V.built !== vrxWant()) { V.image = null; V.built = ''; vrxChecks(); }
  fillVersions($('vrx-ver'), unit(), V.own);
  $('vrx-fw').innerHTML = words(vrxHas() && V.image.parsed?.versionText ? `<b>${esc(V.image.parsed.versionText)}</b> · geprüft`
    : chosen(unit()) ? 'Wird beim Installieren geladen und auf deinem PC zusammengebaut.'
      : S.releaseError ? 'GitHub ist nicht erreichbar.' : 'Noch nicht verfügbar.');
  $('vrx-stock').disabled = busy || !ready;
  $('vrx-own').disabled = $('cx10-watch-go').disabled = busy;
  const w = cx10() ? chosen(WATCH) : null; // no such package in the release: not a word about it
  $('cx10-watch').hidden = !w;
  $('cx10-watch-ver').textContent = w ? verName(w) : '';
}

$('vrx-own').onclick = () => { if (!busy) $('vrx-file').click(); };
$('vrx-file').onchange = async (e) => {
  const f = e.target.files[0]; e.target.value = '';
  if (f) await vrxOpenFile(f);
};
$('vrx-ver').onchange = (e) => { if (e.target.value === 'own') return; V.own = ''; V.image = null; picked[unit()] = e.target.value; vrxChecks(); render(); };
$('vrx-connect').onclick = guarded('vrx', unit, () => vrxConnect());
$('vrx-reselect').onclick = vrxReselect;
$('vrx-go').onclick = guarded('vrx', unit, vrxGo);
$('cx10-watch-go').onclick = guarded('vrx', unit, vrxWatch);
$('cx10-check').onclick = guarded('vrx', unit, cx10Check);
$('cx10-copy').onclick = cx10Copy;
$('vrx-stock').onclick = guarded('vrx', unit, vrxToStock);
navigator.serial?.addEventListener('disconnect', (e) => { if (V.link && e.target === V.link.port && !busy) V.link.close().catch(() => {}); });

for (const k of Object.keys(P1_DEVICES)) {
  P1[k] = makeP1(k, $(`box-${k}`), { released: isReleased(k), elsewhere: (id) => { wrongDevice(id); return elsewhere(id); }, stable: () => (betaOff() ? S.release?.tag ?? '' : null), api, waitJob, ask, status, log, render, busy: () => busy, setBusy: (b) => { busy = b; }, linkGone,
    other: otherLinked, locked: () => betaOff() && !isReleased(k), show, chosen: () => chosen(P1_DEVICES[k].board), fillVersions, pick: (what, v) => { picked[what] = v; }, offline: () => S.releaseError });
}
P1.nexus = makeNexus($('box-nexus'), { api, waitJob, ask, status, log, render, busy: () => busy, setBusy: (b) => { busy = b; }, linkGone, mark, unmark, marked,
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
  for (const u of ['avrx', 'cx10']) if (marked(u) && (!betaOff() || isReleased(u))) { $('vrx-model').value = u; await changeModel('left'); }
  if (marked('nexus') && betaOff()) { S.airNew = await api('/api/air/new', { body: { on: true } }).then(() => true, () => false); betaLock(); } // begun without the switch
  if (marked('nexus') && (!betaOff() || S.airNew)) { $('air-model').value = 'nexus'; await changeModel('right'); } // their warning must not hide behind the VRX Pro
  loadDisks();
  hsWindow = highscores({ api, quiet: () => busy && !auto });
  // the release arrives a moment after start: then fetch and check the air image
  for (let i = 0; i < 40 && !S.release && !S.releaseError; i++) { await new Promise((r) => setTimeout(r, 500)); await refresh(); }
  // whoever tries a beta with another device must not wait for 366 MB of Caddx firmware first
  if (!wantsAir()) status('air', AIR_HINT);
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
// 1.13: the WiFi at home for the VRX Pro (wlan.go); the password leaves the field as soon as it is sent
async function wlanPut(remove) {
  if (busy) return;
  const d = selDisk(); if (!d) return;
  const key = $('wlan-key').value;
  try {
    await api('/api/wlan', { body: { disk: d.number, serial: d.serial, size: d.size, name: $('wlan-name').value, key, remove } });
    $('wlan-key').value = '';
    status('tools', remove ? '✔ Das WLAN steht nicht mehr auf der Karte. Im VRX löschst du es unter INFOS//WLAN.' : '✔ WLAN steht auf der Karte. Im VRX: INFOS//WLAN > WLAN > HEIM-WLAN.', 'done');
  } catch (e) { status('tools', e.message, 'err'); }
}
$('wlan-put').onclick = () => wlanPut(false);
$('wlan-del').onclick = () => wlanPut(true);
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
