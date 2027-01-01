// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// 1.13: the VRX's own menu in the event centre, for the organiser. Rows, values and what is locked
// come from the VRX with every reading; it alone decides, this page only shows it. A change counts
// once the VRX has confirmed it. The code goes to the patcher once and is not kept here.
import { TX, LANG } from './i18n.js';

const $ = (id) => document.getElementById(id);
const put = (el, s) => { if (el.textContent !== s) el.textContent = s; };
const NR = { de: 0, en: 1, es: 2, it: 3, zh: 4, ja: 5, fr: 6 }[LANG];

// The door: what stands under the code field.
const TUER = {
  menue_code: 'Veranstalter-Code falsch oder abgelaufen. Der VRX macht bei jedem WLAN-Start einen neuen.',
  menue_aus: 'Das Fernmenü ist am VRX aus. Einschalten unter INFOS//WLAN › Fernmenü.',
  menue_besetzt: 'Ein anderer Veranstalter bedient das Menü. Frei wird es 30 Sekunden, nachdem er aufhört.',
  menue_alt: 'Dieser VRX hat noch kein Fernmenü. Dafür braucht er eine neuere PandoraOS-Version.',
  menue_fremd: 'Der VRX lehnt diese Adresse ab. Seine IP-Adresse oder pandora.local eingeben.',
  menue_stumm: 'Der VRX antwortet gerade nicht. Noch einmal versuchen.',
  nicht_da: 'VRX nicht erreichbar',
  nicht_privat: 'VRX-Adresse ungültig',
  patcher_weg: 'Der Patcher antwortet nicht. Läuft er noch?',
  kein_token: 'Dieses Fenster bitte im Patcher öffnen.',
};
// Why a row does not go, or did not.
const GRUND = {
  armed: 'Die Drohne ist gearmt.',
  arm_unknown: 'Arm-Status unbekannt.',
  vrx_only: 'nur am VRX',
  not_here: 'Bei diesem VRX nicht verfügbar.',
  safety: 'Der Pilot muss am VRX erst den Sicherheitshinweis der AR-Spiele bestätigen.',
  vrx_menu: 'Am VRX ist das Menü offen. Erst dort schließen.',
  blocked: 'Geht am VRX gerade nicht. Später noch einmal versuchen.',
  busy: 'Der VRX ist noch beschäftigt. Noch einmal versuchen.',
  dropped: 'Der VRX ist noch beschäftigt. Noch einmal versuchen.',
  value: 'Der VRX kennt diesen Wert nicht.',
  unknown_row: 'Der VRX kennt diese Zeile nicht.',
  refused: 'Der VRX hat die Änderung nicht übernommen.',
  menue_stumm: 'Keine Antwort vom VRX. Nichts geändert.',
  nicht_da: 'VRX nicht erreichbar. Nichts geändert.',
};
// The bar on top: [class, title, what helps]
const LAGE = {
  weg: ['rot', 'KEINE VERBINDUNG', 'Neuer Versuch läuft. Angezeigt ist der letzte Stand.'],
  armed: ['rot', 'GESPERRT', 'Die Drohne ist gearmt. Einstellen geht erst wieder nach dem Disarmen.'],
  offen: ['gelb', 'GESPERRT', 'Am VRX ist das Menü offen. Erst dort schließen.'],
  unknown: ['gelb', 'GESPERRT', 'Arm-Status unbekannt. Die Drohne muss an und verbunden sein.'],
  disarmed: ['', 'OFFEN', 'Die Drohne ist nicht gearmt.'],
};
const SPIEL = ['tricks-race.ar-games', 'tricks-race.race-tracks'];

export function menue(api) {
  let an = false, auf = false, drin = false, S = null, seite = '', weg = false, stumm = 0;
  let timer = 0, lauf = 0, unterwegs = 0; // lauf: a reading begun before a change says nothing about it
  const nach = new Map();                 // row -> { art: wartet|unklar|ok|nein, wert, text }
  const zeilen = new Map();               // row -> its elements

  function tuer(key, s) {
    drin = false; S = null; nach.clear(); lauf++;
    $('mfehler').hidden = !key;
    if (key) put($('mfehler'), key === 'warten' ? TX('Zu viele falsche Codes. Der VRX sperrt noch $1 Sekunden.').replace('$1', s) : TX(TUER[key] ?? 'Ungültige Anfrage. Fenster schließen und neu öffnen.'));
    zeig();
  }
  function fehler(e) {
    const [key, s] = e.message.split(':');
    if (key === 'menue_warten') return tuer('warten', s);
    if (key === 'menue_anmelden' || key === 'aus') return tuer(drin ? 'menue_code' : '');
    if (key === 'menue_stumm' && drin && ++stumm < 3) return again(500);
    if (drin && ['menue_stumm', 'nicht_da', 'patcher_weg'].includes(key)) { weg = true; zeig(); return again(2000); }
    tuer(key);
  }
  const again = (ms) => { clearTimeout(timer); if (an && auf && !document.hidden) timer = setTimeout(lies, ms); };

  async function lies() {
    clearTimeout(timer);
    const l = lauf;
    try {
      const s = await api(`/menue?lang=${NR}`);
      if (l !== lauf || unterwegs || !an) return;
      if (!drin) $('mfehler').hidden = true;
      S = s; drin = true; weg = false; stumm = 0;
      for (const [id, n] of nach) if (n.art === 'unklar') merke(id, zeile(id)?.value === n.wert ? { art: 'ok' } : { art: 'nein', text: GRUND.refused });
      zeig(); again(1500);
    } catch (e) { if (l === lauf && !unterwegs && an) fehler(e); }
  }
  const zeile = (id) => S?.pages.flatMap((p) => p.rows ?? []).find((z) => z.id === id);

  function merke(id, n) {
    nach.set(id, n);
    if (n.art === 'ok' || n.art === 'nein') setTimeout(() => { if (nach.get(id) === n) { nach.delete(id); zeig(); } }, n.art === 'ok' ? 2500 : 8000);
  }
  async function setze(id, wert) {
    const z = zeile(id);
    if (!z || nach.get(id)?.art === 'wartet') return;
    clearTimeout(timer); lauf++; unterwegs++;
    merke(id, { art: 'wartet', wert }); zeig();
    let e = null;
    try {
      const a = await api('/menue/setzen', { id, value: wert });
      if (a.ok) {
        z.value = a.value; z.text = z.values.find((v) => v.value === a.value)?.text ?? a.value;
        merke(id, { art: 'ok' });
      } else merke(id, { art: 'nein', text: GRUND[a.error] ?? GRUND.refused });
    } catch (x) {
      e = x;
      if (GRUND[e.message]) merke(id, { art: 'nein', text: GRUND[e.message] });
      else if (['menue_offen', 'patcher_weg'].includes(e.message)) merke(id, { art: 'unklar', wert });
      else nach.delete(id);
    }
    unterwegs--;
    if (!an || !drin) return;
    if (e && !nach.has(id)) return fehler(e);
    if (e && e.message !== 'menue_stumm') weg = true;
    zeig();
    if (!unterwegs) again(1200); // the VRX reads its menu anew once a second at most: sooner it may still show the old value
  }

  // ---- drawing ----
  function zeig() {
    $('menuek').hidden = !an; $('menue').hidden = !an || !auf;
    document.body.classList.toggle('mitmenue', an && auf);
    $('menuek').setAttribute('aria-expanded', String(auf));
    if (!an || !auf) return;
    $('mtuer').hidden = drin; $('mdrin').hidden = !drin;
    if (!drin || !S) return;
    const lage = weg ? 'weg' : S.arm === 'armed' ? 'armed' : S.vrx_menu_open ? 'offen' : S.arm === 'disarmed' ? 'disarmed' : 'unknown', L = LAGE[lage];
    $('mlage').className = L[0]; put($('mlage').children[0], TX(L[1]));
    // what still goes in flight is the VRX's to say
    const doch = lage === 'armed' && S.pages.some((p) => p.rows?.some((z) => !z.lock && z.values?.length));
    put($('mlage').children[1], TX(L[2]) + (doch ? ' ' + TX('Nicht gesperrte Zeilen gehen auch jetzt.') : ''));
    $('mrec').hidden = !S.rec || weg;
    $('mdrin').classList.toggle('zu', lage === 'weg' || lage === 'offen');
    // the game or race that is chosen: ended from any page
    const sp = SPIEL.map(zeile).find((z) => z && z.value && z.value !== 'OFF');
    $('mspiel').hidden = !sp;
    if (sp) {
      put($('mspiel').querySelector('b'), sp.text); $('mspiel').querySelector('small').hidden = S.arm === 'armed'; $('mende').dataset.id = sp.id;
      $('mende').disabled = !!sp.lock || weg || S.vrx_menu_open || nach.get(sp.id)?.art === 'wartet';
    }
    if (!S.pages.some((p) => p.id === seite)) seite = S.pages[0].id;
    reiter(); liste(S.pages.find((p) => p.id === seite).rows ?? [], lage === 'weg' || lage === 'offen');
  }
  function reiter() {
    const nav = $('mseiten'), k = JSON.stringify(S.pages.map((p) => [p.id, p.name]));
    if (nav.dataset.k !== k) {
      nav.dataset.k = k;
      nav.replaceChildren(...S.pages.map((p) => {
        const b = document.createElement('button');
        b.dataset.id = p.id;
        p.name.split('//').forEach((x, n) => { // too long for one line it breaks after a //
          if (n) { const i = document.createElement('i'); i.textContent = '//'; b.append(i, document.createElement('wbr')); }
          b.append(x);
        });
        b.onclick = () => { seite = p.id; $('mliste').scrollTop = 0; put($('mhilfe'), ''); zeig(); };
        return b;
      }));
    }
    for (const b of nav.children) b.setAttribute('aria-current', String(b.dataset.id === seite));
  }
  const fest = (z) => z.lock === 'vrx_only' || z.lock === 'info' || !z.values?.length;
  function liste(rows, zu) {
    const ul = $('mliste'), k = seite + JSON.stringify(rows.map((z) => [z.id, z.kind, z.name, z.help, z.values, fest(z)]));
    if (ul.dataset.k !== k) { // else an open list of values would close under the hand
      ul.dataset.k = k; zeilen.clear(); ul.replaceChildren(...rows.map(neu));
    }
    for (const z of rows) if (z.id) fuell(z, zu);
  }
  function neu(z) {
    const li = document.createElement('li');
    if (z.kind === 'head') { li.className = 'kopf'; li.textContent = z.name; return li; }
    const l = document.createElement('label'), n = document.createElement('span'), g = document.createElement('small');
    l.append(n); n.append(z.name, g);
    let c;
    if (fest(z)) { c = document.createElement('em'); li.className = 'fest'; }
    else if (z.kind === 'switch') { c = document.createElement('input'); c.type = 'checkbox'; c.onchange = () => setze(z.id, c.checked ? 'ON' : 'OFF'); }
    else {
      c = document.createElement('select');
      c.append(...z.values.map((v) => new Option(v.text, v.value)));
      c.onchange = () => setze(z.id, c.value);
    }
    l.append(c); li.append(l); li.dataset.id = z.id;
    li.onmouseenter = li.onfocusin = () => put($('mhilfe'), z.help ?? '');
    zeilen.set(z.id, { li, c, g });
    return li;
  }
  function fuell(z, zu) {
    const { li, c, g } = zeilen.get(z.id), n = nach.get(z.id), wert = n?.wert ?? z.value;
    let grund = '';
    if (c.tagName === 'EM') { put(c, z.text ?? ''); if (z.lock !== 'info') grund = z.lock === 'not_here' ? GRUND.not_here : GRUND.vrx_only; }
    else {
      if (c.type === 'checkbox') c.checked = wert === 'ON';
      else if (c.value !== wert) c.value = wert;
      c.disabled = !!z.lock || zu || n?.art === 'wartet' || n?.art === 'unklar';
      grund = ['armed', 'arm_unknown'].includes(z.lock) ? 'gesperrt' : z.lock && (GRUND[z.lock] ?? GRUND.vrx_only);
    }
    const t = n ? { wartet: 'wartet auf den VRX …', unklar: 'Keine Bestätigung. Der Stand wird neu gelesen.', ok: 'vom VRX bestätigt', nein: n.text }[n.art] : grund;
    put(g, t ? TX(t) : '');
    li.classList.toggle('lock', !!z.lock); for (const a of ['wartet', 'unklar', 'ok', 'nein']) li.classList.toggle(a, n?.art === a);
  }

  // ---- the controls ----
  $('menuek').onclick = () => { auf = !auf; zeig(); if (auf) { lies(); if (!drin) $('mc').focus(); } else clearTimeout(timer); };
  $('mtuer').onsubmit = async (e) => {
    e.preventDefault();
    const code = $('mc').value; $('mc').value = '';
    $('mlos').disabled = true; $('mfehler').hidden = true; clearTimeout(timer); lauf++;
    try { await api('/menue/anmelden', { code }); if (an) await lies(); } catch (x) { if (an) fehler(x); }
    $('mlos').disabled = false;
  };
  $('mraus').onclick = async () => { clearTimeout(timer); tuer(''); try { await api('/menue/abmelden', {}); } catch { /* the VRX lets go by itself after 30 s */ } };
  $('mende').onclick = () => setze($('mende').dataset.id, 'OFF');
  document.addEventListener('visibilitychange', () => { if (document.hidden) clearTimeout(timer); else if (drin && an && auf) lies(); });

  // the service's state: no menu without a VRX, and another VRX has another menu
  return (z) => {
    if (z.weg) { if (drin) { weg = true; zeig(); } return; }
    const da = z.an && z.menue; // a receiver without WiFi has no menu here
    if (da === an) return;
    an = da;
    if (!an) { clearTimeout(timer); auf = false; tuer(''); } else zeig();
  };
}
