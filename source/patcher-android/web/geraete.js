// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The phone's page for everything on a USB cable: the PC's page (index.html, app.js) with
// the phone's USB port behind it, and only the parts that have to do with a cable.
import './handy-serial.js';
import { H } from './handy-lang.js';
import { T } from './i18n.js';
import { toBeta } from './tobeta.js';
import { P1_DEVICES } from './p1.js';

await import('./app.js');

const $ = (id) => document.getElementById(id);
const SIDES = [['air-model', 'air', 'ascent'], ['vrx-model', 'sd', 'pro']];

// One list instead of two: which unit is it?
const sel = document.createElement('select');
sel.id = 'unit-model';
const row = document.createElement('section');
row.className = 'panel';
row.innerHTML = '<h2></h2><p class="sub"></p>';
row.firstChild.textContent = H('Welches Gerät?');
row.firstChild.after(sel);
const tip = row.querySelector('.sub');
$('sd').before(row); // the VRX's box is the first on the page
let side = 0, was = '', vrx = 'pro';
function sync() {
  const l = [];
  SIDES.forEach(([id, , std], i) => {
    for (const o of $(id).options) if (!o.disabled && !o.hidden && !(i === 1 && o.value === std) && !P1_DEVICES[o.value]?.never) l.push([`${i}:${o.value}`, o.textContent]);
  });
  // app.js chooses it by itself where a VRX may be half written: its warning must be seen
  if ($('vrx-model').value !== vrx) { vrx = $('vrx-model').value; side = vrx === 'pro' ? 0 : 1; }
  const now = JSON.stringify(l);
  if (now !== was) {
    was = now;
    sel.replaceChildren(...l.map(([v, t]) => new Option(t, v)));
    tip.textContent = H($('beta-on').checked ? 'Den VRX Pro macht die App über die Speicherkarte fertig: zurück zur ersten Seite. Für Skyzone SteadyDigital, HGLRC Draco VRX, Caddx Ascent Goggles (CX10), BETAFPV VR04 HD und VR04 HD Pro brauchst du den Patcher am Windows-PC.' : 'Mehr Geräte zeigt der Schalter „Beta-Versionen“ weiter unten.');
  }
  sel.value = `${side}:${$(SIDES[side][0]).value}`;
  sel.disabled = $('air-model').disabled;
  SIDES.forEach(([, box], i) => $(box).classList.toggle('off', i !== side));
}
sel.onchange = () => {
  const [i, v] = sel.value.split(':');
  side = Number(i);
  SIDES.forEach(([id, , std], k) => {
    const to = k === side ? v : std;
    if ($(id).value !== to) { $(id).value = to; $(id).dispatchEvent(new Event('change')); }
  });
  sync();
};
setInterval(sync, 300);
sync();

const home = () => location.replace(`handy.html${location.search}${location.hash}`);
const back = document.createElement('button');
back.className = 'btn ghost small';
back.id = 'home';
back.textContent = `‹ ${H('Zurück zur Speicherkarte')}`;
back.onclick = () => { if (!window.patcherBusy()) home(); };
document.querySelector('main').prepend(back);
setInterval(() => { back.disabled = window.patcherBusy(); }, 300);

// Android's back button: closes what is open, then leads to the first page. While a unit
// is worked on, the app only goes to the background.
window.zurueck = () => {
  const d = [...document.querySelectorAll('dialog[open]')].pop();
  if (d) { d.close(); return true; }
  if (window.patcherBusy()) return false;
  home();
  return true;
};
document.title = T('PandoraOS Patcher');
$('beta-hint').onclick = toBeta;
document.documentElement.classList.add('unit'); // handy_usb.go: shown only now, in its language and with the phone's parts
