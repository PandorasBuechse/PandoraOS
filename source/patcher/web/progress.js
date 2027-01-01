// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// Everything that takes time shows here, and only here:
//   progress(box, { art, step, frac, text })   something runs
//     art   'laden' | 'bauen' | 'schreiben' | 'pruefen'
//     step  { n, of, name } or nothing
//     frac  0..1, or null while nobody knows how long it takes
//     text  what is going on, already in the page's language (HTML)
//   ended(box, 'done' | 'fail' | '')            it is over
// The plain bar always works. decorate() puts a prettier one on top of it: a
// function (element) => { set(p), done(), fail(), hide() }. If that ever throws,
// it is dropped and the plain bar goes on.
const $ = (id) => document.getElementById(id);
const boxes = {};
let make = null;

export function decorate(f) { make = f; for (const k in boxes) drop(k); }

function drop(which) {
  const b = boxes[which];
  try { b.pretty?.hide?.(); } catch { /* it is going anyway */ }
  b.pretty = null; b.broken = !make; b.slot?.remove(); b.slot = null;
  $(`${which}-bar`).classList.remove('covered');
}

function pretty(which, act) {
  const b = boxes[which];
  if (!make || b.broken) return;
  try {
    if (!b.pretty) {
      const bar = $(`${which}-bar`);
      b.slot = document.createElement('div');
      bar.after(b.slot);
      b.pretty = make(b.slot);
      bar.classList.add('covered');
    }
    act(b.pretty);
  } catch (e) {
    console.error('progress decoration dropped:', e);
    drop(which); b.broken = true;
  }
}

export function progress(which, { art = 'laden', step = null, frac = null, text = '' }) {
  const b = boxes[which] ??= {};
  b.on = true;
  if (frac != null) frac = Math.max(0, Math.min(1, frac));
  const s = $(`${which}-status`);
  s.className = 'status';
  s.innerHTML = text;
  const bar = $(`${which}-bar`);
  bar.hidden = false;
  bar.dataset.art = art;
  bar.classList.toggle('unknown', frac == null);
  bar.firstElementChild.style.width = frac == null ? '' : `${frac * 100}%`;
  pretty(which, (p) => p.set({ art, step, frac, text: s.textContent }));
}

export function ended(which, how = '') {
  const b = boxes[which];
  // a job that went well ends with '', the page's "done" comes right after
  const late = how === 'done' && b?.late;
  if (b) b.late = !!b.on && how === '';
  if (!b?.on && !late) return;
  b.on = false;
  $(`${which}-bar`).hidden = true;
  pretty(which, (p) => (how === 'done' ? p.done?.() : how === 'fail' ? p.fail?.() : p.hide?.()));
}
