// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The settings page for the phone: presetDialog and what it needs, as in app.js (keep both alike).
import { T, TX, byGerman, LANG, L } from './i18n.js';
import { GROUPS_EN, ITEMS_EN, FIX } from './catalog_en.js';

const $ = (id) => document.getElementById(id);
// Esc, twice Esc (no "cancel" event then) or anything else that closes a dialog. The
// "close" of the one before arrives late, when the next may be open already.
export function closed(d, res) {
  d.oncancel = () => res(null);
  d.onclose = () => { if (!d.open) res(null); };
}
// 1.3: the settings page - the catalogue the VRX recipe carries (PandoraOS
// 1.4+): each item with its options, their tags and a description. Returns
// the chosen values (every key, chosen or default) or null when cancelled.
let presetChosen = {};   // what was chosen last time where it is not the default, so the page comes back as left, for another version too
const TAGS = { empfohlen: 'EMPFOHLEN', neutral: '', nicht_empfohlen: 'NICHT EMPFOHLEN', experimentell: 'EXPERIMENTELL' };
export const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
// 1.11: the catalogue in the page's language (catalog_en.js), with the
// corrections for both. An image before 1.12.4 starts in German unless told, so
// on the English page its language defaults to English; from 1.12.4 the VRX asks
// at its first start (the option "").
export const germanUnlessTold = (it) => it.key === 'ui_lang' && it.default === '0' && it.options?.some((o) => o.value === '1');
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
export function presetDialog(catalog0) {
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
