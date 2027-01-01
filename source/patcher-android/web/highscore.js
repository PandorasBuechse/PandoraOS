// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// 1.12.5: the small window for the flights with tricks found on a card (highscore.go).
// On the phone the same, there a card has a size instead of a letter (handy.js).
// It is only there when there are any, and nothing is sent before the click on
// "Hochladen". What a card or the server says goes in as text, never as HTML.
import { TX, LANG } from './i18n.js';

const $ = (id) => document.getElementById(id);
const LOCALE = { en: 'en-GB', de: 'de-DE', es: 'es-ES', it: 'it-IT', fr: 'fr-FR', zh: 'zh-CN', ja: 'ja-JP' }[LANG];
const SITE = 'https://pandorasbuechse.github.io/PandoraOS/';
const LOOK = 5000, WATCH = 500; // how often the program is asked: as a rule, while it sends

const say = (de, ...v) => TX(de).replace(/\$(\d)/g, (_, n) => v[n - 1]);
const num = (n) => Number(n).toLocaleString(LOCALE);
const time = (ms) => { const s = Math.round(ms / 1000); return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')} min`; };
const when = (iso) => (iso ? new Date(iso).toLocaleString(LOCALE, { dateStyle: 'medium', timeStyle: 'short' }) : TX('Datum unbekannt'));
function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
}

// Why the server did not take a flight, or took it without counting it.
const WHY = {
  name_taken: 'Der Pilotenname gehört schon zu einem anderen VRX. Im Menü des VRX unter INFOS//WLAN › Pilotenname einen anderen einstellen. Er gilt für die Flüge danach.',
  noname: 'Im Flug steht kein Pilotenname. Im Menü des VRX unter INFOS//WLAN › Pilotenname einen einstellen. Er gilt für die Flüge danach.',
  signature: 'Die Datei wurde nach dem Flug verändert.',
  score: 'Die Punkte in der Datei passen nicht zu den Gyro-Messwerten.',
  replay: 'Die Gyro-Messwerte lassen sich nicht werten.',
  file: 'Die Flugdatei ist beschädigt.',
  flag_short: 'Weniger als 10 Sekunden Gyro-Messwerte.',
  flag_rates: 'Keine schnelle Drehung im Flug.',
  flag_fw: 'PandoraOS auf dem VRX ist älter als 1.11.',
  flag_air: 'Die Version der Air Unit ist unbekannt oder älter als 1.9.',
  flag_chain: 'Die Flugnummer gibt es schon.',
  flag: 'Die Gyro-Messwerte sehen ungewöhnlich aus.',
};
const why = (c) => TX(WHY[c] ?? (c.startsWith('flag_') ? WHY.flag : WHY.file));
const STOP = {
  network: 'Keine Verbindung zum Server. Internetverbindung prüfen und nochmal versuchen.',
  server: 'Fehler auf dem Server. Bitte später nochmal versuchen.',
  limit: 'Der Server nimmt heute keine weiteren Flüge von diesem VRX an.',
  card: 'Die Karte ließ sich nicht mehr lesen.',
  busy: 'Angehalten, weil der Patcher gerade etwas anderes macht.',
  user: 'Angehalten.',
};

// ctx: api, quiet() - the page is at work on a device, nothing may get in its way
export function highscores({ api, quiet }) {
  const box = $('hs');
  const off = new Set();     // ticks taken away, by drive and VRX
  const later = new Set();   // "Nicht jetzt": these flights, until the patcher is started again
  let since = 0;             // when the window came: a tap meant for the page below it does not count
  const early = () => performance.now() - since < 700;
  let S = { rev: -1, groups: [], result: null };
  let closed = false, failed = '', asking = false, timer = 0;

  const key = (g) => `${g.letter}${g.card ?? ''} ${g.flights[0].key}`;
  const gb = (g) => `${(g.size / 1e9).toLocaleString(LOCALE, { maximumFractionDigits: g.size < 10e9 ? 1 : 0 })} GB`;
  const offered = () => S.groups.filter((g) => g.flights.some((f) => !later.has(f.id)));
  const chosen = () => offered().filter((g) => !off.has(key(g))).flatMap((g) => g.flights.map((f) => f.id));

  function group(g) {
    const l = el('label', 'hs-row'), t = el('input'), s = el('span');
    t.type = 'checkbox'; t.checked = !off.has(key(g)); t.disabled = S.sending;
    t.onchange = () => { if (t.checked) off.delete(key(g)); else off.add(key(g)); buttons(); };
    s.append(el('b', '', g.pilot), el('small', '', g.letter
      ? say('Laufwerk $1: · Flüge: $2 · beste Minute: $3 Punkte', g.letter, num(g.flights.length), num(g.best))
      : say('Karte mit $1 · Flüge: $2 · beste Minute: $3 Punkte', gb(g), num(g.flights.length), num(g.best))));
    s.title = g.drive;
    l.append(t, s);
    return l;
  }
  // every value that is in the files
  function contents(g) {
    const d = el('div', 'hs-all');
    d.append(el('b', '', `${g.pilot} · ${g.letter ? `${g.letter}:` : gb(g)}`), el('small', 'mono', say('Öffentlicher Schlüssel: $1', g.flights[0].key)));
    for (const f of g.flights) {
      const p = el('p');
      p.append(el('b', '', when(f.start)), el('br'),
        say('Beste Minute: $1 · alle Punkte: $2 · Tricks: $3', num(f.best), num(f.total), num(f.tricks)), el('br'),
        say('Flugzeit: $1 · Gyro-Messwerte: $2 · Flug Nr. $3', time(f.ms), num(f.readings), f.seq), el('br'),
        `VRX ${f.fw || '?'} · Air ${f.air || '?'}${f.pilot === g.pilot ? '' : ` · ${f.pilot}`}`);
      d.append(p);
    }
    return d;
  }
  function result(r) {
    const out = [];
    const add = (cls, text) => out.push(el('p', cls, text));
    if (r.new) add('ok', `✔ ${[say('Hochgeladen und gewertet: $1', num(r.new)), r.rank ? say('Platz $1', num(r.rank)) : '', r.best ? TX('neue persönliche Bestleistung') : ''].filter(Boolean).join(' · ')}`);
    if (r.dup) add('', say('Schon vorher hochgeladen: $1', num(r.dup)));
    if (r.flagged) add('wrn', say('Angenommen, aber nicht gewertet: $1', num(r.flagged)));
    if (r.refused) add('bad', say('Abgelehnt: $1', num(r.refused)));
    if (r.why) add('hs-why', why(r.why));
    if (r.stop) add(r.stop === 'user' ? '' : 'bad', `${TX(STOP[r.stop] ?? STOP.server)} ${say('Noch nicht hochgeladen: $1', num(r.left))}`);
    return out;
  }
  function buttons() {
    const open = offered().length > 0;
    $('hs-go').hidden = !open || S.sending;
    $('hs-go').disabled = !chosen().length;
    $('hs-later').hidden = S.sending;
    $('hs-later').textContent = TX(open ? 'Nicht jetzt' : 'Schließen');
    $('hs-never').hidden = !open || S.sending;
    $('hs-stop').hidden = !S.sending;
  }
  function draw() {
    const l = offered();
    const show = !closed && !quiet() && (S.sending || l.length > 0 || !!S.result);
    if (show && box.hidden) since = performance.now();
    box.hidden = !show;
    if (!show) return;
    $('hs-title').textContent = TX(l.length || S.sending ? 'Highscores gefunden' : 'Highscores');
    $('hs-list').replaceChildren(...l.map(group));
    $('hs-ask').hidden = !l.length;
    $('hs-contents').replaceChildren(...l.map(contents));
    $('hs-result').replaceChildren(...(S.sending ? [el('p', '', say('Lade hoch: Flug $1 von $2 …', num(S.done + 1), num(S.total)))]
      : failed ? [el('p', 'bad', TX(failed))] : S.result ? result(S.result) : []));
    $('hs-bar').hidden = !S.sending;
    $('hs-bar').firstElementChild.style.width = `${S.total ? 100 * S.done / S.total : 0}%`;
    $('hs-board').hidden = !S.result?.new && !S.result?.dup;
    buttons();
  }
  // Only what is new is drawn anew: the user may be reading or choosing.
  let drawn = '';
  function update() {
    const now = `${S.rev} ${closed} ${quiet()} ${failed} ${later.size}`;
    if (now !== drawn) { drawn = now; draw(); }
  }
  async function look() {
    clearTimeout(timer);
    if (!asking && (S.sending || !quiet())) {
      asking = true;
      try {
        const r = await api(`/api/highscores?rev=${S.rev}`);
        if (r.groups) {
          // another card with flights: here it is again, whatever was closed before
          const known = new Set(S.groups.flatMap((g) => g.flights.map((f) => f.id)));
          if (r.groups.some((g) => g.flights.some((f) => !known.has(f.id) && !later.has(f.id)))) closed = false;
          S = r;
        }
      } catch { /* the next time */ }
      asking = false;
    }
    update();
    timer = setTimeout(look, S.sending ? WATCH : LOOK);
  }
  async function call(path, ids) {
    failed = '';
    try { await api(`/api/highscores/${path}`, { body: { ids } }); } catch { failed = 'Das hat nicht geklappt. Bitte nochmal versuchen.'; }
    await look();
  }
  $('hs-go').onclick = () => { if (early()) return; $('hs-go').disabled = true; call('send', chosen()); };
  $('hs-stop').onclick = () => call('stop', []);
  $('hs-never').onclick = () => early() || call('skip', offered().flatMap((g) => g.flights.map((f) => f.id)));
  $('hs-later').onclick = () => {
    for (const g of S.groups) for (const f of g.flights) later.add(f.id);
    closed = true; failed = '';
    update();
  };
  const site = LANG === 'de' ? SITE : `${SITE}en/`;
  $('hs-board').href = `${site}highscores/`;
  $('hs-privacy').href = `${SITE}datenschutz.html`;
  timer = setTimeout(look, 1500); // after the page's own first look at the cards
  // back: the phone's button, as "Nicht jetzt"; true when there was one to close.
  // While it sends it stays, and so does the app.
  return { update, back: () => { if (box.hidden) return false; if (!S.sending) $('hs-later').click(); return true; } };
}
