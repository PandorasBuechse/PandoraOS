// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The phone's page: a card in a USB reader for the VRX Pro. The work is done by the
// program behind it (handy.go); this shows it and asks.
import { T, TX, texts, LANG } from './i18n.js';
import { H } from './handy-lang.js';
import { presetDialog, closed, esc, germanUnlessTold } from './handy-preset.js';
import { progress, ended, decorate } from './progress.js';
import { toBeta } from './tobeta.js';
import { highscores } from './highscore.js';

const $ = (id) => document.getElementById(id);
const TOKEN = location.hash.slice(1);
const nf = (n, d) => n.toLocaleString(LANG === 'zh' ? 'zh-CN' : LANG, { maximumFractionDigits: d });
const GB = (n) => `${nf(n / 1e9, n < 10e9 ? 1 : 0)} GB`;
const MB = (n) => `${nf(n / 1e6, 0)} MB`;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function api(path, { body } = {}) {
  const opt = { method: 'POST', headers: { 'X-Token': TOKEN } };
  if (body instanceof Blob) opt.body = body;
  else if (body !== undefined) opt.body = JSON.stringify(body);
  const r = await fetch(path, opt);
  if (!r.ok) {
    let msg = `${r.status}`;
    try { msg = (await r.json()).error ?? msg; } catch { /* not json */ }
    throw new Error(msg);
  }
  return r.json();
}

// ------------------------------------------------------------- dialogs --
// html is finished: translated, values escaped. True only for the yes button.
function ask(title, html, yes, no = 'Abbrechen', tick = '') {
  const d = $('ask'), y = $('ask-yes');
  $('ask-title').textContent = H(title);
  $('ask-text').innerHTML = html + (tick ? `<label class="chk"><input type="checkbox" id="ask-tick"><span>${tick}</span></label>` : '');
  y.textContent = H(yes);
  $('ask-no').textContent = H(no);
  $('ask-no').hidden = !no;
  y.disabled = !!tick;
  if (tick) $('ask-tick').onchange = (e) => { y.disabled = !e.target.checked; };
  d.showModal();
  d.scrollTop = 0;
  return new Promise((res) => {
    y.onclick = () => { d.close(); res(true); };
    $('ask-no').onclick = () => { d.close(); res(false); };
    closed(d, () => res(false));
  });
}
// Android's back button: true when it closed something here.
window.zurueck = () => {
  for (const id of ['ask', 'preset']) if ($(id).open) { $(id).close(); return true; }
  return !!flights?.back();
};

function status(which, html, kind = '') {
  ended(which, kind === 'err' ? 'fail' : kind);
  const s = $(`${which}-status`);
  s.hidden = !html;
  s.className = `status ${kind}`;
  s.innerHTML = html;
}
const failed = (which, e) => status(which, `✖ ${esc(H(e.message))}<button class="btn ghost" data-report>${esc(H('Protokoll teilen'))}</button>`, 'err');
// The log: shown first, then Android's own way to share a text.
document.addEventListener('click', async (ev) => {
  if (!ev.target.closest('#report, [data-report]')) return;
  try {
    const { text } = await api('/api/report');
    if (await ask('Protokoll teilen', `<p>${esc(H('Darin stehen Handymodell, Kartenleser, die Schritte und Fehler. Dateinamen und Adressen sind nicht enthalten.'))}</p><div class="logtext">${esc(text)}</div>`, 'Teilen')) await api('/api/share');
  } catch (e) { status('more', esc(H(e.message)), 'err'); }
});

// --------------------------------------------------------------- state --
let S = {};
let busy = false;
let picked = '';
const versions = () => S.options?.sd ?? [];
const verText = (v) => v.replace(/^v/, '').replace(/-beta(\d+)$/, ' Beta $1'); // 1.12.6-beta1 is shown as 1.12.6 Beta 1
// the version of the package itself, and the release it comes in where that has another number (app.js)
const fwVer = (o) => verText(/^PandoraOS-(\d+(?:\.\d+)*(?:-[a-z]+\d+)?)-/.exec(o?.file)?.[1] ?? o?.tag ?? '');
const verName = (o) => (fwVer(o) === verText(o.tag) ? verText(o.tag) : `${fwVer(o)} (${o.tag})`);
const chosen = () => versions().find((o) => o.tag === picked) ?? versions()[0] ?? null;
let own = false;    // a file of the user's own counts, not the version chosen
const ready = () => !!S.sd && (own ? S.sd.from === 'file' : S.sd.from === 'github' && S.sd.tag === chosen()?.tag);

async function refresh() {
  S = await api('/api/state');
  render();
  return S;
}

let flights = null; // the window for the highscores
let verHtml = null;
function render() {
  $('ver').textContent = verText(S.version ?? '');
  $('half').hidden = !S.halfCard;
  const u = S.patcherUpdate;
  $('upd').hidden = !u;
  if (u) $('upd').textContent = H('Neue Version der App: $1. Auf GitHub herunterladen', verText(u.tag));
  const mine = own && ready() ? S.sd.name : '';
  const html = (mine ? `<option value="" selected>${esc(T('Eigene Datei'))}: ${esc(mine)}</option>` : '')
    + versions().map((o) => `<option value="${esc(o.tag)}">${esc(verName(o))} · ${esc(H(o.beta ? 'Beta (Vorabversion)' : 'stabil'))}</option>`).join('');
  if (html !== verHtml) { verHtml = html; $('sd-ver').innerHTML = html || `<option value="">${esc(H('Suche nach Versionen …'))}</option>`; }
  $('sd-ver').value = mine ? '' : chosen()?.tag ?? '';
  $('sd-ver').disabled = busy;
  const none = !!S.releaseError && !versions().length;
  $('rel-err').hidden = $('rel-again').hidden = !none;
  if (none) $('rel-err').innerHTML = `<span class="bad">${esc(H('Die Versionen lassen sich gerade nicht laden. Internet prüfen; die App versucht es von selbst weiter.'))}</span><br>${esc(H(S.releaseError))}`;
  $('beta-sub').hidden = !!S.beta;
  $('beta-hint').hidden = !!S.beta || !S.version; // not before it is known
  $('need').hidden = busy || ready();
  $('sd-go').hidden = busy;
  $('sd-go').textContent = H(ready() ? 'Karte schreiben' : 'Karte fertig machen');
  $('sd-go').disabled = !ready() && !chosen();
  for (const id of ['logs-go', 'backup-go', 'set-save', 'set-back', 'tracks-go', 'fmt-go']) $(id).disabled = busy || !card();
  for (const id of ['own', 'clean', 'lang', 'beta-on', 'preset-ask', 'units']) $(id).disabled = busy;
  betaSw?.set(!!S.beta);
  $('beta-on').checked = !!S.beta;
  flights?.update();
}

// ---------------------------------------------------------- the reader --
let cards = [];
let picks = 0;      // the number of the card chosen where there are several drives
let power = null;
const CARD = '<svg viewBox="0 0 34 44" aria-hidden="true"><path d="M3 3h19l9 9v29H3z" fill="none" stroke="currentColor" stroke-width="2.5"/><path d="M9 8v7M14 8v7M19 8v7" stroke="currentColor" stroke-width="2.5"/></svg>';
const good = () => cards.filter((c) => c.state === 'ok');
const card = () => (good().length === 1 && cards.length === 1 ? good()[0] : good().find((c) => c.number === picks) ?? null);

let shown = '';
function showCards() {
  let h = '';
  if (!cards.length) {
    h = `<div class="card none">${CARD}<span>${esc(H('Stecke den Kartenleser mit der microSD-Karte in die USB-Buchse des Handys.'))}</span></div>
      <p class="sub">${esc(H('Es muss ein USB-Kartenleser sein. Der Kartenschacht im Handy geht nicht.'))}</p>`;
  }
  if (cards.length > 1) h += `<p>${esc(H('Mehrere Laufwerke gefunden. Welches ist die Karte für den VRX?'))}</p>`;
  for (const c of cards) {
    if (c.state === 'ok') {
      const radio = cards.length > 1 ? `<input type="radio" name="card" value="${c.number}"${c.number === picks ? ' checked' : ''}>` : CARD;
      h += `<label class="card">${radio}<span>${esc(H('Karte gefunden'))}<b>${GB(c.size)}</b>${esc(c.name)}${c.protected ? ` · <span class="bad">${esc(H('schreibgeschützt'))}</span>` : ''}</span></label>`;
    } else if (c.state === 'ask') {
      h += `<div class="card ask">${CARD}<span>${esc(H('Kartenleser gefunden: $1', c.name))}<br>${esc(H('Android fragt gleich, ob die App ihn benutzen darf. Bitte erlauben.'))}</span></div>
        <button class="btn" data-allow="${c.number}">${esc(H('Zugriff erlauben'))}</button>`;
    } else if (c.state === 'empty') {
      h += `<div class="card ask">${CARD}<span>${esc(H('Kartenleser gefunden: $1', c.name))}<br>${esc(H('Im Kartenleser steckt keine Karte.'))}</span></div>`;
    } else h += `<div class="card no">${CARD}<span>${esc(c.name)}<br>${esc(H(c.text))}</span></div>`;
  }
  $('otg').hidden = cards.length > 0;
  if (h === shown) return;
  shown = h;
  $('reader').innerHTML = h;
  for (const b of $('reader').querySelectorAll('[data-allow]')) b.onclick = () => api(`/api/allow?card=${b.dataset.allow}`).catch((e) => failed('sd', e));
  for (const r of $('reader').querySelectorAll('[name=card]')) r.onchange = () => { picks = Number(r.value); showCards(); render(); };
}
async function loadCards() {
  const r = await api('/api/disks');
  cards = r.cards ?? [];
  power = r.battery >= 0 && !r.charging ? r.battery : null;
  showCards();
  render();
}
(async () => {
  for (;;) {
    if (!busy && !document.hidden) await loadCards().catch(() => {});
    await sleep(1500);
  }
})();

// ------------------------------------------------------------ the jobs --
const STEPS = ['Laden', 'Zusammenbauen', 'Schreiben', 'Prüfen'];
async function waitJob(which) {
  for (;;) {
    const j = (await refresh().catch(() => S)).job;
    if (!j) throw new Error(H('Die App antwortet nicht. Bitte neu starten.')); // the program began anew
    if (j.finished) {
      if (j.need === 'caddx') { const e = new Error(j.error); e.caddx = j.page; ended(which, 'fail'); throw e; }
      if (j.error) { const e = new Error(j.error); e.half = j.phase === 'half'; throw e; }
      ended(which, '');
      return j;
    }
    const n = j.kind === 'sd' ? (j.phase === 'verify' ? 4 : 3) : j.art === 'laden' || !j.phase || j.phase === 'caddx' ? 1 : 2;
    const art = j.art || (j.kind === 'backup' || j.kind === 'download' ? 'laden' : 'pruefen');
    const frac = j.total ? j.done / j.total : null;
    const amount = !j.total ? '' : art === 'laden' ? ` ${MB(j.done)} / ${MB(j.total)}` : '';
    const s = $(`${which}-status`);
    s.hidden = false;
    progress(which, { art, frac, text: esc(H(j.text) + amount), step: which === 'sd' ? { n, of: 4, name: H(STEPS[n - 1]) } : null });
    if (j.kind !== 'card') $(which === 'sd' ? 'stop' : 'tools-stop').hidden = j.phase === 'build' && j.art !== 'laden';
    $('keep').hidden = which !== 'sd' || j.kind !== 'sd';
    await sleep(500);
  }
}
async function work(which, f) {
  if (busy) return;
  busy = true;
  render();
  try { await f(); } catch (e) {
    if (e.message === 'Download angehalten.') status(which, esc(H('Angehalten. Beim nächsten Mal geht der Download an derselben Stelle weiter.')));
    else {
      const stopped = e.message.endsWith('Abgebrochen.');
      if (stopped) status(which, esc(H('Abgebrochen.')), e.half ? 'err' : '');
      else failed(which, e);
      if (e.half) $(`${which}-status`).innerHTML += `<br>${esc(H('Die Karte ist nicht fertig, der VRX startet damit nicht. Bitte noch einmal schreiben.'))}`;
    }
  } finally {
    busy = false;
    $('stop').hidden = $('tools-stop').hidden = $('keep').hidden = true;
    render();
    loadCards().catch(() => {});
  }
}
async function stop() {
  if (S.job?.kind === 'sd' && !await ask('Wirklich abbrechen?', `<p>${esc(H('Die Karte ist nicht fertig, der VRX startet damit nicht. Bitte noch einmal schreiben.'))}</p>`, 'Schreiben abbrechen', 'Weiter schreiben')) return;
  await api('/api/stop').catch(() => {});
}
$('stop').onclick = $('tools-stop').onclick = stop;

function pickFile(id, many = false) {
  return new Promise((res) => {
    const inp = $(id);
    inp.value = '';
    inp.onchange = () => res(many ? [...inp.files] : inp.files[0] ?? null);
    inp.oncancel = () => res(null);
    inp.click();
  });
}
// The Caddx zip by hand, when its server does not give it to the program.
async function askCaddx(page) {
  const link = /^https:\/\//.test(page) ? page : 'https://wiki.caddxfpv.com/en/Download/Ascent-HD-Firmware';
  if (!await ask('Original-Firmware von Caddx', T(`<p>Der automatische Download hat nicht geklappt. Bitte die ZIP selbst laden:</p>
     <p>1. <a href="${link}" target="_blank" rel="noopener">Caddx-Wiki › Ascent HD Firmware</a> öffnen, bei <b>V18.21.10</b> (nicht der neuesten Version!) auf „Click to Download“ klicken.<br>2. Hier „ZIP auswählen“ klicken und die geladene <b>Ascent_V18.21.10.zip</b> wählen (nicht entpacken).</p>`), 'ZIP auswählen')) {
    throw new Error('Ohne die Caddx-Firmware kann der Patcher PandoraOS nicht zusammenbauen.');
  }
  const f = await pickFile('caddx-file');
  if (!f) throw new Error('Keine Datei gewählt.');
  $('sd-status').hidden = false;
  progress('sd', { art: 'pruefen', text: esc(T(`Prüfe ${f.name} …`)) });
  await api(`/api/upload?what=caddx&name=${encodeURIComponent(f.name)}`, { body: f });
}
async function build(start) {
  for (let i = 0; i < 3; i++) {
    await start();
    try {
      const j = await waitJob('sd');
      if (j.warn) await ask('Hinweis', `<p>${esc(H(j.warn))}</p>`, 'OK', '');
      return;
    } catch (e) {
      if (!e.caddx) throw e;
      await askCaddx(e.caddx);
    }
  }
  throw new Error('Die Caddx-Firmware fehlt.');
}

async function go() {
  // 1. download and build; that needs no card yet
  if (!ready()) {
    const v = chosen();
    await build(() => api(`/api/use?tag=${encodeURIComponent(v.tag)}`));
    await refresh();
  }
  // 2. the card
  await loadCards();
  if (!card()) {
    status('sd', esc(H(good().length ? 'Bitte erst oben die Karte auswählen.' : 'PandoraOS ist bereit. Jetzt den Kartenleser mit der Karte anstecken.')), 'done');
    return;
  }
  const c = card();
  // 3. the settings
  const older = LANG !== 'de' && S.sd.catalog?.groups?.some((g) => g.items.some(germanUnlessTold));
  let changed = 0;
  if (S.sd.catalog) {
    let v = older ? { ui_lang: '1' } : {};
    if ($('preset-ask').checked) {
      status('sd', '');
      v = await presetDialog(S.sd.catalog);
      if (!v) { status('sd', esc(T('Abgebrochen. Es wurde nichts verändert.'))); return; }
    }
    changed = (await api('/api/preset', { body: { values: v } })).changed;
  }
  // 4. sure?
  const what = S.sd.from === 'github' ? `PandoraOS ${esc(fwVer(chosen()) || verText(S.sd.tag))}` : S.sd.file && S.sd.catalog?.version ? `PandoraOS ${esc(verText(S.sd.catalog.version))} (${esc(S.sd.file)})` : esc(S.sd.file || S.sd.name);
  const name = `${c.name || 'USB'} · ${GB(c.size)}`;
  const text = `<div class="big-card"><b>${GB(c.size)}</b>${esc(c.name)}</div>
    <p>${T(`Alles auf dieser Karte wird <b>gelöscht</b> und durch <b>${what}</b>${changed ? ` (mit ${changed} geänderten Einstellung(en))` : ''} ersetzt.`)}</p>`
    + (c.doubt ? `<div class="beta"><b>${esc(T('⚠ Ist das wirklich die SD-Karte?'))}</b><span>${T(`Dieses Laufwerk könnte auch eine Festplatte, SSD oder ein großer USB-Stick sein: ${esc(name)}. Alles darauf wird gelöscht.`)}</span></div>` : '')
    + `<p>${esc(H('Sind noch Aufnahmen darauf, die du behalten willst? Dann erst abbrechen und unten „Karte komplett sichern“ drücken.'))}</p>`
    + (power != null && power < 20 ? `<div class="keep">${esc(H('Der Akku ist nur noch zu $1 % voll. Bitte erst laden: Geht das Handy beim Schreiben aus, muss die Karte noch einmal geschrieben werden.', power))}</div>` : '');
  if (!await ask('Diese Karte überschreiben?', text, 'Karte überschreiben', 'Abbrechen', T(`Ja, ${esc(name)} ist die Karte, die überschrieben werden soll.`))) {
    status('sd', esc(T('Abgebrochen. Die Karte wurde nicht verändert.')));
    return;
  }
  // 5. write and check: the number and the size say which card, another one gets another number
  await api('/api/sd/write', { body: { disk: c.number, size: c.size, sure: true } });
  await waitJob('sd');
  written();
}
function written() {
  status('sd', `<b>✔ ${esc(H('Fertig! PandoraOS ist auf der Karte und geprüft.'))}</b><br>${esc(H('Kartenleser abziehen, Karte in den VRX Pro stecken und einschalten.'))}<br>${esc(H('Fragt Android, ob die Karte formatiert werden soll: ablehnen und die Karte herausnehmen.'))}`, 'done');
}
$('sd-go').onclick = () => work('sd', go);
$('sd-ver').onchange = async (e) => {
  if (!e.target.value) return;
  picked = e.target.value;
  own = false;
  status('sd', '');
  render();
};
$('rel-again').onclick = () => api('/api/release').then(refresh, (e) => failed('sd', e));

// ---------------------------------------------------------- the backup --
function saved(j) {
  const more = j.missed ? `<br><span class="bad">${esc(H('Nicht alles ließ sich lesen.'))}</span><br><span class="mono">${j.missedNames.map(esc).join('<br>')}</span>` : '';
  const where = j.result ? `<br><span class="mono">${esc(j.result.replace(/^.*?\/(?=Download\/)/, ''))}</span><button class="btn ghost" id="dl">${esc(H('Downloads öffnen'))}</button>` : '';
  status('tools', `${j.missed ? '⚠' : '✔'} ${esc(H(j.text))}${where}${more}`, j.missed ? 'err' : 'done');
  if (j.result) $('dl').onclick = () => api('/api/open').catch(() => {});
}
const backup = (path) => work('tools', async () => {
  const c = card();
  await api(path, { body: { disk: c.number, size: c.size } });
  saved(await waitJob('tools'));
});
$('logs-go').onclick = () => backup('/api/logs');
$('backup-go').onclick = () => backup('/api/backup');

// ------------------------------------------------- settings, tracks, format --
// c is the card the person saw in the question. The list is read again while a
// question is open: with that card gone and another drive left, card() is the other one.
async function onCard(which, path, body, c = card()) {
  const now = card();
  if (!c || !now || now.number !== c.number || now.size !== c.size || now.name !== c.name) throw new Error('die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen');
  await api(path, { body: { disk: c.number, size: c.size, ...body } });
  const j = await waitJob(which);
  status(which, `✔ ${esc(H(j.text))}`, 'done');
}
$('set-save').onclick = () => work('files', () => onCard('files', '/api/card/save'));
$('set-back').onclick = async () => {
  if (busy) return;
  const c = card();
  const { files } = await api('/api/settings/list').catch(() => ({ files: [] }));
  const opts = files.map((f, i) => `<label class="chk"><input type="radio" name="set" value="${esc(f)}"${i ? '' : ' checked'}><span>${esc(f)}</span></label>`).join('')
    + `<label class="chk"><input type="radio" name="set" value=""${files.length ? '' : ' checked'}><span>${esc(H('Andere Datei auf dem Handy'))}</span></label>`;
  let name = files[0] ?? '';
  const sure = ask('Einstellungen auf die Karte kopieren?', `<p>${esc(H('Die Einstellungen auf der Karte werden ersetzt.'))}</p>${opts}`, 'Kopieren');
  for (const x of document.getElementsByName('set')) x.onchange = () => { name = x.value; };
  if (!await sure) return;
  let text = '';
  if (!name) {
    const f = await pickFile('set-file');
    if (!f) return;
    if (f.size > 1e6) { status('files', esc(H('Das ist keine Einstellungsdatei von PandoraOS.')), 'err'); return; }
    text = await f.text();
  }
  work('files', () => onCard('files', '/api/card/restore', { name, text }, c));
};
$('tracks-go').onclick = async () => {
  if (busy) return;
  const c = card();
  const l = await pickFile('track-files', true);
  if (!l?.length) return;
  work('files', async () => {
    let first = '&first=1';
    for (const f of l) {
      $('files-status').hidden = false;
      progress('files', { art: 'pruefen', text: esc(T(`Prüfe ${f.name} …`)) });
      await api(`/api/tracks/add?name=${encodeURIComponent(f.name)}${first}`, { body: f });
      first = '';
    }
    if (!card()) throw new Error('die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen');
    await onCard('files', '/api/card/tracks', {}, c);
  });
};
$('fmt-go').onclick = async () => {
  if (busy) return;
  const c = card();
  const name = `${c.name || 'USB'} · ${GB(c.size)}`;
  if (!await ask('Diese Karte leeren?', `<div class="big-card"><b>${GB(c.size)}</b>${esc(c.name)}</div>
    <p>${esc(H('Alles auf dieser Karte wird gelöscht, auch PandoraOS und alle Aufnahmen. Was du behalten willst, vorher sichern.'))}</p>`
    + (c.doubt ? `<div class="beta"><b>${esc(T('⚠ Ist das wirklich die SD-Karte?'))}</b><span>${T(`Dieses Laufwerk könnte auch eine Festplatte, SSD oder ein großer USB-Stick sein: ${esc(name)}. Alles darauf wird gelöscht.`)}</span></div>` : ''),
  'Karte leeren', 'Abbrechen', esc(H('Ja, $1 ist die Karte, die geleert werden soll.', name)))) return;
  work('fmt', () => onCard('fmt', '/api/card/format', { sure: true }, c));
};
$('units').onclick = () => { if (!busy) location.href = `geraete.html${location.search}${location.hash}`; };

// --------------------------------------------------------------- more --
$('own').onclick = async () => {
  if (busy) return;
  const f = await pickFile('own-file');
  if (!f) return;
  work('sd', async () => {
    $('go-panel').scrollIntoView({ block: 'center' });
    own = false;
    if (!f.name.toLowerCase().endsWith('.pandora')) throw new Error('Bitte eine .pandora-Datei auswählen.');
    $('sd-status').hidden = false;
    progress('sd', { art: 'laden', text: esc(T(`Übernehme ${f.name} …`)) });
    await build(() => api(`/api/upload?what=sd&name=${encodeURIComponent(f.name)}`, { body: f }));
    own = true;
    await refresh();
    status('sd', esc(H('PandoraOS ist bereit. Jetzt „Karte schreiben“ drücken.')), 'done');
  });
};
$('lic').onclick = async (ev) => {
  ev.preventDefault();
  const t = await (await fetch('lizenzen.txt')).text();
  ask('Lizenzen', `<div class="logtext">${esc(t)}</div>`, 'OK', '');
};
async function space() {
  const r = await api('/api/space').catch(() => null);
  $('clean').hidden = !r || r.used < 1e6;
  if (r) $('clean').textContent = H('Geladene Dateien löschen ($1 MB)', nf(r.used / 1e6, 0));
}
$('clean').onclick = () => work('more', async () => {
  await api('/api/clean');
  status('more', esc(H('Gelöscht. Beim nächsten Mal wird alles neu geladen.')), 'done');
  status('sd', '');
  await refresh();
  await space();
});

let betaSw = null;
async function setBeta(on) {
  if (busy || on === !!S.beta) return !!S.beta;
  if (on && !await ask('Beta-Versionen anzeigen?', T(`<div class="beta"><b>⚠ Noch nicht fertig!</b><span>Beta-Versionen können Fehler haben und ein Gerät im schlimmsten Fall unbrauchbar machen (Brick). Du machst das auf eigenes Risiko.</span></div>`), 'Einschalten')) { render(); return false; }
  await work('more', async () => {
    status('more', esc(T(on ? 'Suche nach Beta-Versionen …' : 'Schalte die Beta-Versionen aus …')));
    await api('/api/beta', { body: { on } });
    picked = '';
    await refresh();
    if (S.releaseError) throw new Error(S.releaseError);
    status('more', esc(T(on ? 'Beta-Versionen werden angezeigt.' : 'Nur fertige Versionen werden angezeigt.')), 'done');
  });
  return !!S.beta;
}
$('beta-on').onchange = (e) => setBeta(e.target.checked);
$('beta-hint').onclick = toBeta;
try {
  const words = texts(Neon.TXT);
  decorate((el) => Neon.progress(el, { text: false, texts: words }));
  betaSw = Neon.betaSwitch($('beta-neon'), { on: false, texts: words, onChange: async (v) => (await setBeta(v)) === v });
  $('beta-slot').hidden = true;
} catch (e) { decorate(null); betaSw = null; $('beta-neon').textContent = ''; console.error('neon:', e); }

(async () => {
  document.documentElement.lang = LANG === 'zh' ? 'zh-CN' : LANG;
  for (const el of document.querySelectorAll('[data-h]')) el.textContent = H(el.textContent);
  for (const el of document.querySelectorAll('[data-t]')) el.textContent = TX(el.textContent); // the PC's window, its words
  $('logs-go').textContent = T('Logs & Flugberichte holen');
  $('backup-go').textContent = T('Karte komplett sichern');
  $('more-title').textContent = T('Weitere Optionen');
  $('beta-word').textContent = T('Beta-Versionen anzeigen');
  $('own').textContent = T('Eigene Datei');
  $('stop').textContent = $('tools-stop').textContent = T('Abbrechen');
  $('risk').textContent = T('Nutzung auf eigene Gefahr');
  $('preset-title').textContent = T('Einstellungen vorab');
  $('preset-reset').textContent = T('Alles auf Standard');
  $('preset-no').textContent = T('Abbrechen');
  $('preset-yes').textContent = T('Übernehmen und weiter');
  $('lang').value = LANG; // its list is in handy.html, so that it is there from the start (bereit.js)
  document.documentElement.dataset.translated = 1; // bereit.js
  $('lang').onchange = async (e) => {
    const to = e.target.value;
    await api('/api/lang', { body: { lang: to } }).catch(() => {});
    location.href = `${location.pathname}?lang=${to}${location.hash}`;
  };
  render();
  await refresh().catch((e) => failed('sd', e));
  document.documentElement.classList.add('ready'); // handy.css hides the page until it is in its language and knows the beta switch
  own = S.sd?.from === 'file';
  render();
  space();
  flights = highscores({ api, quiet: () => busy || document.hidden });
  // the page was built anew while the program is at work: go on showing it
  const j = S.job;
  if (j && !j.finished) {
    const which = { backup: 'tools', card: 'files' }[j.kind] ?? 'sd';
    await work(which, async () => {
      const r = await waitJob(which);
      if (r.kind === 'backup') saved(r);
      else if (r.kind === 'card') status('files', `✔ ${esc(H(r.text))}`, 'done');
      else if (r.kind === 'sd') written();
      else status('sd', esc(H('PandoraOS ist bereit. Jetzt „Karte schreiben“ drücken.')), 'done');
    });
  }
  setInterval(space, 20000);
  for (; !versions().length; await sleep(1000)) if (!busy && !document.hidden) await refresh().catch(() => {});
})();
