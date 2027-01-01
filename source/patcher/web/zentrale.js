// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// 1.13: the event centre, a window of its own beside the patcher's page: the VRX's live picture and
// who else sees it. Everything goes through this program (/api/zuschauer..., zuschauer.go) with the
// patcher's token; viewers have another port and another page (package zuschauer).
// The VRX's code is sent once and then forgotten: not stored, not logged, not kept in the field.
import { TX, translatePage } from './i18n.js';
import { sign, viewers } from './ezknopf.js';
import { qr } from './qr.js';
import { menue } from './menue.js';

const $ = (id) => document.getElementById(id);
const TOKEN = location.hash.slice(1);
const put = (el, s) => { if (el.textContent !== s) el.textContent = s; };

// The service's keys in words. [title, what helps]
const STAND = {
  aus: ['Übertragung ist aus', 'VRX-Adresse und Code eingeben, dann START.'],
  verbindet: ['Verbindung zum VRX …', ''],
  code_fehlt: ['VRX-Code fehlt', 'Der sechsstellige Code steht im VRX-Menü unter INFOS//WLAN.'],
  code_falsch: ['VRX-Code falsch', 'Nach 5 falschen Codes sperrt der VRX für mindestens eine Minute.'],
  nicht_privat: ['VRX-Adresse ungültig', 'Erlaubt sind pandora.local oder eine Adresse aus dem eigenen WLAN, zum Beispiel 192.168.1.40.'],
  nicht_da: ['VRX nicht erreichbar', 'Neuer Versuch läuft. Prüfen: VRX an, WLAN am VRX an, gleiches WLAN, Adresse richtig. Im Flug muss am VRX „WLAN im Flug“ eingeschaltet sein.'],
  kein_vrx: ['Dort antwortet kein PandoraOS', 'Neuer Versuch läuft. Der Code wurde nicht gesendet. Die richtige Adresse steht im VRX-Menü unter INFOS//WLAN.'],
  wlan_schwach: ['WLAN zu schwach, Bild pausiert', 'Es kommt von selbst zurück, sobald das WLAN reicht. Das Menü geht weiter. Hilft: VRX oder PC näher an den Router.'],
  kein_bild: ['Der VRX sendet kein Bild', 'Neuer Versuch läuft. Prüfen: Air Unit an und verbunden.'],
};
const FEHLER = {
  aus: 'Die Übertragung läuft nicht mehr.',
  laeuft: 'Die Übertragung läuft schon.',
  anfrage_ungueltig: 'Ungültige Anfrage. Fenster schließen und neu öffnen.',
  wert_ungueltig: 'Erlaubt sind 1 bis 200 Zuschauer und 0 bis 60 Sekunden Verzögerung.',
  port_belegt: 'Die Ports 8090 bis 8099 sind belegt. Andere Programme schließen, dann noch einmal.',
  patcher_weg: 'Der Patcher antwortet nicht. Läuft er noch?',
  kein_token: 'Dieses Fenster bitte im Patcher öffnen.',
};
const GEGANGEN = 'Dieser Zuschauer ist schon weg.';

async function api(path, body) {
  let r;
  try {
    r = await fetch('/api/zuschauer' + path, { method: body ? 'POST' : 'GET', headers: { 'X-Token': TOKEN }, body: body && JSON.stringify(body) });
  } catch { throw new Error('patcher_weg'); }
  if (r.status === 403) throw new Error('kein_token');
  const j = await r.json().catch(() => ({ error: 'anfrage_ungueltig' }));
  if (!r.ok) throw new Error(j.error);
  return j;
}

const setMenu = menue(api);
let Z = null, timer = 0, changing = false, sending = 0, wo = '';
const setSign = sign($('zahl').querySelector('canvas'));
const told = new BroadcastChannel('pandora-zentrale'); // the band on the patcher's page

function fail(key) { $('fehler').hidden = !key; if (key) put($('fehler'), FEHLER[key] || !STAND[key] ? TX(FEHLER[key] ?? key) : STAND[key].map(TX).join('. ')); }

// Limit, delay and prompts: kept for the next time, sent at once while it runs.
const keep = (k, v) => { try { localStorage.setItem('zentrale-' + k, v); } catch { /* not kept then */ } };
const kept = (k, or) => { try { return localStorage.getItem('zentrale-' + k) ?? or; } catch { return or; } };
const num = (id) => { const e = $(id), n = Math.round(+e.value); return Math.min(+e.max, Math.max(+e.min, Number.isFinite(n) ? n : +e.min)); };
const values = () => ({ max: num('max'), verz_s: num('verz'), ton: $('ton').checked });
function fields(w) { for (const [id, v] of [['max', w.max], ['verz', w.verz_s]]) if (document.activeElement !== $(id)) $(id).value = v; $('ton').checked = w.ton; }
let wait = 0;
function changed(ms) {
  const w = values();
  $('max').value = w.max; $('verz').value = w.verz_s;
  keep('max', w.max); keep('verz', w.verz_s); keep('ton', w.ton ? 1 : 0);
  clearTimeout(wait);
  if (Z?.an) wait = setTimeout(() => { wait = 0; act('/werte', values()); }, ms); else wait = 0;
}

// act: one change; what comes back is the new state.
async function act(path, body) {
  sending++;
  try { const z = await api(path, body); fail(''); render(z); told.postMessage(1); return true; }
  catch (e) { fail(path === '/trennen' && e.message === 'nicht_da' ? GEGANGEN : e.message); return false; }
  finally { sending--; ask(); }
}

async function ask() {
  clearTimeout(timer);
  if (document.hidden) return;
  try {
    const z = await api('');
    if (!sending) render(z);
    if (['patcher_weg', 'kein_token'].includes($('fehler').dataset.k)) { fail(''); $('fehler').dataset.k = ''; }
  } catch (e) { fail(e.message); $('fehler').dataset.k = e.message; if (!sending) render({ ...AUS, weg: true }); }
  clearTimeout(timer);
  if ($('fehler').dataset.k !== 'kein_token') timer = setTimeout(ask, Z?.an ? 1000 : 2000);
}
const AUS = { an: false, quelle: 'aus', adressen: [], zuschauer: [], zahl: 0, menue: false, codec: '' };

function render(z) {
  Z = z; setMenu(z);
  const live = z.an && z.quelle === 'live', falsch = ['code_fehlt', 'code_falsch', 'nicht_privat'].includes(z.quelle);
  setSign(z.an); $('zahl').classList.toggle('an', z.an);
  put($('zahl').querySelector('b'), z.an ? String(z.zahl) : TX('AUS'));
  put($('zahl').querySelector('i'), z.an ? viewers(z.zahl) : '');
  // the picture
  $('stand').hidden = live; $('bild').classList.toggle('steht', z.an && !live);
  $('stand').classList.toggle('err', z.an && z.quelle !== 'verbindet');
  const s = STAND[z.quelle] ?? STAND.verbindet;
  if (!live) { put($('stand').children[0], TX(s[0])); put($('stand').children[1], z.weg ? '' : s[1] && TX(s[1])); }
  // which address was tried, and the way to another one
  const [, , wohin, neu] = $('stand').children, ort = z.an && z.vrx;
  wohin.hidden = !ort; if (ort) put(wohin, TX('Versuchte Adresse: $1').replace('$1', z.vrx_nr ? `${z.vrx} (${z.vrx_nr})` : z.vrx));
  neu.hidden = !z.an || changing || !['nicht_da', 'kein_vrx', 'kein_bild'].includes(z.quelle);
  if (live && z.vrx_nr && kept('nr', '') !== z.vrx_nr) keep('nr', z.vrx_nr); // asked first the next time
  $('pille').hidden = !live;
  if (live) put($('pille').children[1], TX('LIVE') + (z.werte.verz_s ? ' · ' + TX('Zuschauer $1 s später').replace('$1', z.werte.verz_s) : ''));
  picture();
  // start, stop, another VRX
  $('lauf').hidden = !z.an; $('anders').hidden = falsch;
  $('vrx').hidden = z.an && !falsch && !changing;
  put($('los'), z.an ? TX('VERBINDEN') : TX('START'));
  // the viewers
  $('gaeste').hidden = $('plaetze').hidden = !z.an;
  if (!z.an) { $('leute').replaceChildren(); return; }
  if (!wait) fields(z.werte);
  $('plaetze').firstChild.style.width = Math.min(100, z.zahl / z.werte.max * 100) + '%';
  door(z); people(z.zuschauer);
  $('weg').hidden = !z.gesperrt;
  put($('weg'), TX('Getrennte Geräte ($1) kommen erst mit einem neuen Code wieder herein.').replace('$1', z.gesperrt));
}

// Code, address and QR code. More than one network at the PC: the host picks.
function door(z) {
  const a = z.adressen, sel = $('wo');
  if (sel.dataset.a !== a.join()) {
    sel.dataset.a = a.join();
    if (!a.includes(wo)) wo = a[0] ?? '';
    sel.replaceChildren(...(a.length ? a : ['']).map((u) => new Option(u ? u.replace(/\/$/, '') : TX('Kein Netzwerk am PC gefunden'), u)));
    sel.value = wo; sel.disabled = a.length < 2;
  }
  put($('code'), z.code.replace(/(...)(...)/, '$1 $2'));
  const url = wo && `${wo}?c=${z.code}`, cv = $('qr');
  if (cv.dataset.u === url) return;
  cv.dataset.u = url;
  const c = cv.getContext('2d');
  c.fillStyle = '#fff'; c.fillRect(0, 0, 37, 37); c.fillStyle = '#07050e';
  if (url) qr(url).forEach((row, y) => row.forEach((v, x) => v && c.fillRect(x + 4, y + 4, 1, 1)));
}

function people(list) {
  const ul = $('leute'), old = new Map([...ul.children].map((li) => [li.dataset.nr, li]));
  for (const g of list) {
    let li = old.get(String(g.nr));
    old.delete(String(g.nr));
    if (!li) {
      li = document.createElement('li'); li.dataset.nr = g.nr;
      li.innerHTML = '<span><b></b><small></small></span><button></button>';
      const b = li.querySelector('button'); b.textContent = TX('trennen');
      b.onclick = async () => { b.disabled = true; await act('/trennen', { nr: g.nr }); b.disabled = false; };
      ul.append(li);
    }
    const slow = g.hinten_ms > 2000, min = Math.floor(g.seit_s / 60);
    li.classList.toggle('lahm', slow);
    put(li.querySelector('b'), `${g.geraet === '?' ? TX('Gerät') : g.geraet} ${g.nr}`);
    put(li.querySelector('small'), [g.adresse, `${min}:${String(g.seit_s % 60).padStart(2, '0')}`, slow && TX('WLAN zu langsam')].filter(Boolean).join(' · '));
  }
  for (const li of old.values()) li.remove();
}

// ---- the host's own picture: live, without the viewers' delay; not fetched in a hidden window ----
let now = null; // { codec, stop }
const stat = window.__stat = { neu: 0, lag: 0 }; // for the tests
function picture() {
  const codec = Z.an && !document.hidden ? Z.codec : '';
  if ((now?.codec ?? '') === codec) return;
  now?.stop(); now = null;
  if (codec) now = play(codec);
}
function play(codec) {
  const v = $('v'), type = `video/mp4; codecs="${codec}"`, ctl = new AbortController(), TARGET = 0.3;
  let over = false, timer = 0;
  const me = { codec, stop() {
    over = true; clearInterval(timer); ctl.abort(); v.onerror = null; v.removeAttribute('src'); v.load();
  } };
  if (!window.MediaSource?.isTypeSupported(type)) { fail('Dieser Browser kann das Bild nicht abspielen.'); return me; }
  const again = () => { if (over) return; me.stop(); setTimeout(() => { if (now === me) { stat.neu++; now = null; picture(); } }, 700); };
  const ms = new MediaSource(), u = URL.createObjectURL(ms), q = [];
  v.onerror = again; v.src = u;
  ms.addEventListener('sourceopen', async () => {
    URL.revokeObjectURL(u);
    if (over) return;
    const sb = ms.addSourceBuffer(type);
    sb.mode = 'sequence';
    const pump = () => {
      if (over || sb.updating || !q.length || ms.readyState !== 'open') return;
      try {
        if (v.buffered.length && v.currentTime - v.buffered.start(0) > 20) { sb.remove(0, v.currentTime - 10); return; }
        sb.appendBuffer(inOne(q));
      } catch { again(); }
    };
    sb.addEventListener('updateend', pump);
    timer = setInterval(() => {
      if (over || !v.buffered.length) return;
      const end = v.buffered.end(v.buffered.length - 1), lag = stat.lag = end - v.currentTime;
      if (lag > TARGET + 2) { v.currentTime = end - TARGET; v.playbackRate = 1; }
      else v.playbackRate = lag > TARGET + 0.6 ? 1.25 : lag > TARGET * 1.5 ? 1.05 : lag < TARGET * 0.5 ? 0.95 : 1;
      if (v.paused) v.play().catch(() => {});
    }, 500);
    try {
      const r = await fetch('/api/zuschauer/bild', { cache: 'no-store', headers: { 'X-Token': TOKEN }, signal: ctl.signal });
      if (r.ok) for (const rd = r.body.getReader(); !over;) { const { done, value } = await rd.read(); if (done) break; q.push(value); pump(); }
    } catch { /* again */ }
    again();
  });
  return me;
}
// All that has come so far, in one piece.
function inOne(q) { const all = new Uint8Array(q.reduce((n, c) => n + c.length, 0)); let o = 0; for (const c of q.splice(0)) { all.set(c, o); o += c.length; } return all; }

// ---- the controls ----
$('vrx').onsubmit = async (e) => {
  e.preventDefault();
  const q = { vrx: $('adr').value.trim(), vrx_code: $('vc').value, vrx_nr: kept('nr', '') };
  $('los').disabled = true;
  const ok = await act(Z?.an ? '/quelle' : '/start', Z?.an ? q : { ...q, ...values() });
  $('los').disabled = false;
  $('vc').value = '';
  if (ok) { keep('vrx', q.vrx); changing = false; render(Z); }
};
const change = (on) => { changing = on; render(Z); if (on) { $('adr').focus(); $('adr').select(); } };
$('anders').onclick = () => change(!changing);
$('adrneu').onclick = () => change(true);
$('stop').onclick = () => { changing = false; act('/stop', {}); };
$('newcode').onclick = () => act('/code', {});
$('wo').onchange = () => { wo = $('wo').value; door(Z); };
for (const b of document.querySelectorAll('.pm')) b.onclick = () => { $(b.dataset.f).value = num(b.dataset.f) + +b.dataset.d; changed(350); };
for (const id of ['max', 'verz', 'ton']) $(id).onchange = () => changed(0);
document.addEventListener('visibilitychange', () => { if (Z) picture(); ask(); });

translatePage();
document.title = 'PandoraOS ' + TX('EVENT-ZENTRALE');
for (const b of document.querySelectorAll('.pm')) b.setAttribute('aria-label', b.parentElement.firstChild.textContent + ' ' + b.textContent);
$('max').setAttribute('aria-label', TX('Zuschauer höchstens')); $('verz').setAttribute('aria-label', TX('Verzögerung für Zuschauer (Sekunden)')); $('wo').setAttribute('aria-label', TX('Zuschauercode'));
$('adr').value = kept('vrx', 'pandora.local');
fields({ max: +kept('max', 20), verz_s: +kept('verz', 0), ton: kept('ton', '0') === '1' });
render(AUS);
document.documentElement.classList.add('ready');
ask();
