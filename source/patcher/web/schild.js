// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The signs two neon drones carry: how PandoraOS gets onto the chosen device (SD card or USB cable), and
// the way to the right place when another device is plugged in than the one chosen.
// Only for the eye: every sign's words stand beside it as text too. About 30 pictures a second and only
// while somebody can see it; with "reduce motion" a still picture.
import { TX } from './i18n.js';
import { drohne, glow, CY, PK } from './ezknopf.js';

const W = 300, H = 118, D = 2;
const plate = (c, x, y, w, h, col) => {
  const k = 11, p = [[x, y], [x + w - k, y], [x + w, y + k], [x + w, y + h], [x + k, y + h], [x, y + h - k]];
  c.beginPath(); p.forEach((v, i) => (i ? c.lineTo(v[0], v[1]) : c.moveTo(v[0], v[1]))); c.closePath();
  c.fillStyle = '#0b0617'; c.fill();
  glow(c, [...p, p[0]], col, 2);
};
const ICON = {
  sd(c, x, y, col) { // a card with its cut corner and contacts
    glow(c, [[x, y], [x + 15, y], [x + 23, y + 8], [x + 23, y + 30], [x, y + 30], [x, y]], col, 1.8);
    c.fillStyle = `rgb(${col})`; for (let i = 0; i < 3; i++) c.fillRect(x + 4 + i * 5, y + 4, 2.6, 7);
  },
  usb(c, x, y, col) { // a plug on its cable
    glow(c, [[x + 5, y], [x + 18, y], [x + 18, y + 9], [x + 5, y + 9], [x + 5, y]], col, 1.8);
    glow(c, [[x + 2, y + 9], [x + 21, y + 9], [x + 21, y + 21], [x + 2, y + 21], [x + 2, y + 9]], col, 1.8);
    glow(c, [[x + 11.5, y + 21], [x + 11.5, y + 31]], col, 2.4);
    c.fillStyle = `rgb(${col})`; c.fillRect(x + 8, y + 3, 2.4, 3); c.fillRect(x + 13, y + 3, 2.4, 3);
  },
  weg(c, x, y, col) { glow(c, [[x, y + 15], [x + 23, y + 15]], col, 2.4); glow(c, [[x + 13, y + 5], [x + 23, y + 15], [x + 13, y + 25]], col, 2.4); },
};
const COL = { sd: PK, usb: CY, weg: '255,176,32' };

function draw(c, art, word, t, left) {
  const col = COL[art], sway = Math.sin(t * 1.5) * 5, lift = Math.sin(t * 2.3) * 2.2, tilt = Math.cos(t * 1.5) * 0.022;
  const w = 206, h = 50, cx = W / 2 + sway, y = 60 + lift;
  // the drones lead, the sign swings after them on its two ropes
  const dr = [-1, 1].map((s) => [cx + s * 88 + Math.sin(t * 1.5 + 0.5) * 3, 27 + lift + Math.sin(t * 3.1 + s) * 1.6]);
  c.save(); c.translate(cx, y); c.rotate(tilt); c.translate(-cx, -y);
  dr.forEach(([x, dy], i) => glow(c, [[x, dy + 4], [cx + (i ? 1 : -1) * 84, y]], '185,178,224', 1, 0.8));
  plate(c, cx - w / 2, y, w, h, col);
  const right = art === 'weg' && !left; // the arrow stands on the side it points to
  c.save();
  if (art === 'weg' && left) { c.translate(cx - w / 2 + 37, 0); c.scale(-1, 1); ICON.weg(c, 0, y + 10, col); } else ICON[art](c, right ? cx + w / 2 - 38 : cx - w / 2 + 14, y + 10, col);
  c.restore();
  c.fillStyle = '#eef7ff'; c.textAlign = 'center'; c.textBaseline = 'middle';
  const cjk = getComputedStyle(document.documentElement).getPropertyValue('--cjk');
  let px = 25; do c.font = `700 ${px}px 'Chakra Petch','Segoe UI',${cjk ? `${cjk},` : ''}sans-serif`; while (c.measureText(word).width > w - 62 && --px > 11);
  c.shadowColor = `rgb(${col})`; c.shadowBlur = 14;
  c.fillText(word, cx + (right ? -15 : 17), y + h / 2 + 1);
  c.restore();
  dr.forEach(([x, dy], i) => drohne(c, x, dy, 0.62, { roll: Math.cos(t * 1.5) * 0.16, yaw: i ? -0.35 : 0.35, pitch: 0.08, t, tint: i }));
}

// el: an empty element. Returns set(art, word, text, left).
export function schild(el) {
  el.classList.add('schild');
  el.innerHTML = '<canvas aria-hidden="true"></canvas><div><b></b><span></span></div>';
  const cv = el.querySelector('canvas'), c = cv.getContext('2d'), calm = matchMedia('(prefers-reduced-motion: reduce)');
  cv.width = W * D; cv.height = H * D;
  let now = null, seen = false, raf = 0, last = -1e9;
  const paint = (t) => { c.setTransform(D, 0, 0, D, 0, 0); c.clearRect(0, 0, W, H); draw(c, now.art, now.word, t, now.left); };
  const step = (ms) => {
    raf = 0;
    if (!now || !seen || document.hidden || calm.matches) return;
    if (ms - last > 32) { last = ms; paint(ms / 1000); }
    raf = requestAnimationFrame(step);
  };
  const go = () => { if (!now) return; if (calm.matches) paint(0.4); else if (seen) raf ||= requestAnimationFrame(step); };
  new IntersectionObserver((e) => { seen = e.at(-1).isIntersecting; go(); }).observe(cv);
  calm.addEventListener('change', go);
  document.addEventListener('visibilitychange', go);
  document.fonts?.ready.then(go);
  return (art, word, text, left = false) => {
    if (now && now.art === art && now.word === word && now.text === text && now.left === left) return;
    now = { art, word, text, left };
    el.dataset.art = art;
    el.querySelector('b').textContent = word; el.querySelector('span').textContent = text;
    paint(0.4); go();
  };
}

// How PandoraOS gets onto a device. Only the VRX Pro starts from its card.
export const wayOf = (key) => (key === 'pro' ? 'sd' : 'usb');
export function showWay(set, key) {
  if (wayOf(key) === 'sd') set('sd', TX('SD-KARTE'), TX('PandoraOS kommt auf die SD-Karte. Nur die Karte in den PC stecken, nicht den VRX.'));
  else set('usb', TX('USB-KABEL'), TX('PandoraOS kommt per USB-Kabel auf das Gerät. Eine SD-Karte brauchst du dafür nicht.'));
}
