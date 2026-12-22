/* PandoraOS-Webseite: eine Drohne aus der Büchse, die dem Mauszeiger folgt.
   Nur Optik und nur mit Maus: nicht auf dem Handy, nicht bei reduzierter Bewegung.
   Canvas 2D, keine Bibliothek, keine Verbindung nach außen, speichert nichts.
   Bleibt die Maus 12 s stehen oder verlässt sie das Fenster, fliegt die Drohne zurück.
   Esc oder ein Klick auf die kleine Büchse oben schickt sie zurück oder holt sie wieder.
   Dazu eine Strecke aus kleinen Toren bis ans Seitenende: durchfliegen gibt Punkte und scrollt weiter, schnell hintereinander mehr, mit einer Rolle
   (Klick) extra. Der Punktestand gilt nur, solange die Seite offen ist. Das x daneben räumt die Tore weg,
   der Lautsprecher schaltet den Motorsound ein (am Anfang aus, im Browser erzeugt, keine Datei). */
(function () {
  'use strict';
  var d = document, w = window, root = d.documentElement;
  if (!w.requestAnimationFrame || !w.matchMedia || !w.PointerEvent) return;
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  if (!matchMedia('(hover: hover) and (pointer: fine)').matches) return;

  var SIZE = 260, U = 17, IDLE = 12000;
  var CY = '25,245,211', PK = '255,43,214';
  var cv = d.createElement('canvas'), ctx = cv.getContext('2d');
  if (!ctx) return;
  cv.setAttribute('aria-hidden', 'true');
  cv.style.cssText = 'position:fixed;left:0;top:0;width:' + SIZE + 'px;height:' + SIZE + 'px;pointer-events:none;z-index:40;visibility:hidden;will-change:transform';
  var css = d.createElement('style');
  css.textContent = '.pb-ico{cursor:pointer}.pb-ico.pb-go .lid{transform:rotate(-70deg)}.pb-ico.pb-go .glow{opacity:.9}';
  css.textContent +=
    '.pb-track{position:absolute;left:0;top:0;width:100%;overflow:hidden;pointer-events:none;opacity:0;transition:opacity .5s}.pb-track.on{opacity:1}' +
    '.pb-gate{position:absolute;left:0;top:0;width:0;height:0}' +
    '.pb-gate svg{position:absolute;left:-60px;top:-100px;width:120px;height:200px;overflow:visible;opacity:0;transform:scale(.3);transition:opacity .35s,transform .45s cubic-bezier(.2,1.5,.4,1)}' +
    '.pb-gate.on svg{opacity:.45;transform:none}.pb-gate.on.next svg{opacity:.95}' +
    '.pb-gate.hit svg{opacity:0;transform:scale(1.5);filter:hue-rotate(140deg) brightness(1.6);transition:opacity .45s,transform .45s}' +
    '.pb-plus{position:fixed;left:0;top:0;z-index:42;pointer-events:none;white-space:nowrap;font-weight:700;font-size:20px;letter-spacing:.04em;color:#19f5d3;text-shadow:0 0 12px #19f5d3,0 1px 3px #000;transition:transform 1.2s ease-out,opacity 1.2s ease-in}' +
    '.pb-plus.roll{color:#ffb020;text-shadow:0 0 12px #ffb020,0 1px 3px #000}' +
    '.pb-score{position:fixed;left:50%;z-index:42;display:flex;align-items:center;gap:12px;padding:6px 8px 7px 16px;background:#0b0716e8;border:1px solid #19f5d3;clip-path:polygon(0 0,calc(100% - 10px) 0,100% 10px,100% 100%,10px 100%,0 calc(100% - 10px));color:#eef7ff;pointer-events:none;opacity:0;transform:translate(-50%,-16px);transition:opacity .3s,transform .3s,visibility .3s;visibility:hidden}' +
    '.pb-score.on{opacity:1;transform:translate(-50%,0);visibility:visible}' +
    '.pb-score s{text-decoration:none;color:#eef7ff;font-variant-numeric:tabular-nums}' +
    '.pb-score small{white-space:nowrap;font-size:11px;letter-spacing:.14em;color:#b9b2e0}' +
    '.pb-score b{font-size:22px;line-height:1;min-width:3ch;text-align:right;font-variant-numeric:tabular-nums}' +
    '.pb-score i{font-style:normal;font-weight:700;color:#ff2bd6;min-width:2ch}' +
    '.pb-score u{position:absolute;left:0;bottom:0;height:2px;width:100%;background:#ff2bd6;transform:scaleX(0);transform-origin:left}' +
    '.pb-score button{pointer-events:auto;cursor:pointer;width:26px;height:26px;padding:0;border:0;background:none;color:#b9b2e0;font:inherit;font-size:18px;line-height:1}' +
    '.pb-score button:hover,.pb-score .pb-snd[aria-pressed=true]{color:#fff}.pb-score .pb-snd{margin-right:-8px}.pb-score .pb-snd svg{display:block;margin:auto}' +
    '.pb-snd .w{display:none}.pb-snd[aria-pressed=true] .w{display:inline}.pb-snd[aria-pressed=true] .m{display:none}';
  d.head.appendChild(css);

  var ptr = { x: 0, y: 0, seen: false, at: 0, link: false };
  // state: 'home' in the box, 'up' leaving it, 'fly' with the pointer, 'back' on its way home
  var state = 'home', off = false, raf = 0, last = 0, t = 0, since = 0;
  var p = { x: 0, y: 0, vx: 0, vy: 0, ax: 0, ay: 0 };
  var att = { roll: 0, pitch: 0, yaw: 0 }, flip = 0, flipDir = 1, scale = 0, tint = 0, trail = [];

  var icon = function () { return d.querySelector('.pb-ico'); };
  // where it lives now: the big box while that is in view, else the small one in the header
  var home = function () {
    var b = w.__pbBox && w.__pbBox();
    if (b && b[0] > 20 && b[0] < innerWidth - 20 && b[1] > 70 && b[1] < innerHeight - 20) return { x: b[0], y: b[1], big: true };
    var i = icon();
    if (!i) return { x: 30, y: 24 };
    var r = i.getBoundingClientRect();
    return { x: r.left + r.width / 2, y: r.top + r.height * 0.4 };
  };
  // --- the gates: a track down the whole page ---
  var EN = /^en/.test(root.lang), COMBO = 5000;
  var track = [], done = {}, count = 0, points = 0, combo = 0, passedAt = 0, gatesOff = false, board = null, layers = null, stale = true;
  // seen at an angle: the far post is drawn behind the drone, the near one in front of it
  var HALVES = ['M0 -83L-20 -66V66L0 83', 'M0 -83L20 -100V100L0 83'];
  var headerEnd = function () {
    var h = d.querySelector('header');
    return Math.max(0, h ? h.getBoundingClientRect().bottom : 0);
  };
  var gateEl = function (g, n) {
    var e = d.createElement('div'), P = HALVES[n], col = g.end ? '255,176,32' : CY;
    e.className = 'pb-gate';
    e.innerHTML = '<svg viewBox="-60 -100 120 200" fill="none" stroke-linejoin="miter">' +
      '<path d="' + P + '" stroke="rgba(' + col + ',.22)" stroke-width="16"/><path d="' + P + '" stroke="' + (g.end ? '#4a3208' : '#0a3b3c') + '" stroke-width="9"/>' +
      '<path d="' + P + '" stroke="rgb(' + col + ')" stroke-width="6"/><path d="' + P + '" stroke="rgb(' + PK + ')" stroke-width="1.4"/></svg>';
    layers[n].appendChild(e);
    return e;
  };
  // an upright gate between two sections, lying ones down the margins beside the long ones, the finish at the end
  var layTrack = function () {
    stale = false;
    if (!layers) layers = [39, 41].map(function (z) {
      var l = d.createElement('div'); l.className = 'pb-track'; l.style.zIndex = z; l.setAttribute('aria-hidden', 'true');
      d.body.appendChild(l); return l;
    });
    var W = root.clientWidth, sy = w.pageYOffset, old = {}, n = 0, side = 1;
    var height = d.body.getBoundingClientRect().bottom + sy;
    layers.forEach(function (l) { l.style.height = Math.floor(height) + 'px'; });
    track.forEach(function (g) { old[g.key] = g; }); track = [];
    var put = function (key, x, y, deg, k, end) {
      var a = deg * Math.PI / 180, g = old[key] || { key: key, end: end };
      delete old[key];
      g.x = x; g.y = y; g.k = k; g.c = Math.cos(a); g.s = Math.sin(a);
      g.ext = (Math.abs(g.c) * 100 + Math.abs(g.s) * 24) * k;
      if (!done[key]) {
        if (!g.el) g.el = [gateEl(g, 0), gateEl(g, 1)];
        g.el.forEach(function (e) { e.style.transform = 'translate(' + x.toFixed(0) + 'px,' + y.toFixed(0) + 'px) rotate(' + deg.toFixed(1) + 'deg) scale(' + k + ')'; });
      }
      track.push(g);
    };
    var secs = d.querySelectorAll('main > section'), bottom = 0;
    for (var i = 0; i < secs.length; i++) {
      var b = secs[i].getBoundingClientRect(), top = b.top + sy, m, y;
      if (!b.height) continue;
      bottom = b.bottom + sy;
      if (i && top - 20 > 0) { m = (i * 0.618) % 1; put('s' + i, W * (0.5 + 0.28 * m), top - 24, (i % 2 ? 0 : 180) + (m * 28 - 14), 0.9); }
      for (y = top + 400, n = 0; y < bottom - 260; y += 540, n++) {
        side = -side; m = ((i * 7 + n) * 0.618) % 1;
        put('s' + i + '-' + n, side < 0 ? 86 : W - 86, y, 90 + (m * 24 - 12), 0.78);
      }
    }
    if (bottom) put('end', W / 2, bottom + 6, 90, 1.15, true);
    Object.keys(old).forEach(function (key) { if (old[key].el) old[key].el.forEach(function (e) { e.remove(); }); });
    track.sort(function (a, b) { return a.y - b.y; });
  };
  // --- the sound: four motors out of the browser's own synthesizer, off until asked for ---
  var snd = null, sndOn = false;
  var AC = w.AudioContext || w.webkitAudioContext;
  var makeSound = function () {
    var a = new AC(), out = a.createGain(), low = a.createBiquadFilter(), pan = a.createStereoPanner ? a.createStereoPanner() : null, i;
    out.gain.value = 0; low.type = 'lowpass'; low.frequency.value = 1500; low.Q.value = 0.8;
    // the blades' note and its overtones; a plain sawtooth buzzes like a bee
    var im = new Float32Array([0, 1, 0.55, 0.62, 0.3, 0.26, 0.2, 0.1, 0.09, 0.05]), wave = a.createPeriodicWave(new Float32Array(im.length), im);
    var mot = [-1, 1, -1, 1].map(function (side, n) {
      var o = a.createOscillator(), g = a.createGain();
      o.setPeriodicWave(wave); o.frequency.value = 190; o.detune.value = [-9, 6, 13, -4][n]; g.gain.value = 0.2;
      o.connect(g); g.connect(low); o.start();
      return { o: o, side: side, front: n > 1 ? 1 : -1 };
    });
    // the air
    var buf = a.createBuffer(1, a.sampleRate, a.sampleRate), ch = buf.getChannelData(0);
    for (i = 0; i < ch.length; i++) ch[i] = Math.random() * 2 - 1;
    var air = a.createBufferSource(), band = a.createBiquadFilter(), ag = a.createGain();
    air.buffer = buf; air.loop = true; band.type = 'bandpass'; band.frequency.value = 1400; band.Q.value = 0.6; ag.gain.value = 0.05;
    air.connect(band); band.connect(ag); ag.connect(out); air.start();
    low.connect(out);
    if (pan) { out.connect(pan); pan.connect(a.destination); } else out.connect(a.destination);
    return { a: a, out: out, low: low, pan: pan, mot: mot, air: ag };
  };
  // every picture: more thrust, a higher note; in a turn the outer motors run faster than the inner ones
  var hum = function () {
    if (!snd || !sndOn) return;
    var n = snd.a.currentTime, v = Math.sqrt(p.vx * p.vx + p.vy * p.vy);
    var push = Math.min(1, Math.sqrt(p.ax * p.ax + (p.ay - 500) * (p.ay - 500)) / 4200 + v / 2600 + (flip > 0 ? 0.45 : 0));
    snd.mot.forEach(function (m) {
      m.o.frequency.setTargetAtTime(170 + 270 * push - m.side * att.roll * 26 + m.front * att.pitch * 16, n, 0.045);
    });
    snd.low.frequency.setTargetAtTime(1100 + 2600 * push, n, 0.06);
    snd.air.gain.setTargetAtTime(0.04 + 0.22 * push, n, 0.08);
    snd.out.gain.setTargetAtTime(scale * (0.15 + 0.24 * push), n, 0.06);
    if (snd.pan) snd.pan.pan.setTargetAtTime(Math.max(-0.7, Math.min(0.7, (p.x / innerWidth - 0.5) * 1.4)), n, 0.08);
  };
  var hush = function () { if (snd) snd.out.gain.setTargetAtTime(0, snd.a.currentTime, 0.05); };
  var ding = function (notes) {
    if (!snd || !sndOn) return;
    notes.forEach(function (f, i) {
      var o = snd.a.createOscillator(), g = snd.a.createGain(), n = snd.a.currentTime + i * 0.075;
      o.type = 'triangle'; o.frequency.value = f; g.gain.setValueAtTime(0, n); g.gain.linearRampToValueAtTime(0.16, n + 0.008); g.gain.exponentialRampToValueAtTime(0.0006, n + 0.32);
      o.connect(g); g.connect(snd.a.destination); o.start(n); o.stop(n + 0.34);
    });
  };
  var setSound = function (on) {
    if (on && !snd) { try { snd = makeSound(); } catch (e) { return; } }
    sndOn = on;
    if (on) snd.a.resume(); else { hush(); setTimeout(function () { if (!sndOn) snd.a.suspend(); }, 300); }
    var b = board.querySelector('.pb-snd'), x = on ? (EN ? 'Sound off' : 'Ton aus') : (EN ? 'Sound on' : 'Ton an');
    b.setAttribute('aria-pressed', on ? 'true' : 'false'); b.title = x;
  };
  d.addEventListener('visibilitychange', function () { if (d.hidden) hush(); });
  var showScore = function (on) {
    if (on && !board) {
      var x = EN ? 'Remove the gates' : 'Tore ausblenden';
      board = d.createElement('div'); board.className = 'pb-score';
      board.innerHTML = '<small>' + (EN ? 'POINTS' : 'PUNKTE') + '</small><b>0</b><i></i><small>' + (EN ? 'GATES' : 'TORE') + ' <s></s></small>' + (AC ? '<button type="button" class="pb-snd" aria-pressed="false" aria-label="' + (EN ? 'Sound' : 'Ton') + '" title="' + (EN ? 'Sound on' : 'Ton an') + '"><svg width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M2 6.5v5h3l4 3.5v-12l-4 3.5z" fill="currentColor" stroke-linejoin="round"/><path class="w" d="M11.8 6.4a3.6 3.6 0 0 1 0 5.2M14 4.2a6.8 6.8 0 0 1 0 9.6"/><path class="m" d="M12 6.8l4.4 4.4M16.4 6.8L12 11.2"/></svg></button>' : '') + '<button type="button" class="pb-x" title="' + x + '" aria-label="' + x + '">×</button><u></u>';
      board.querySelector('.pb-x').addEventListener('click', function () { gatesOff = true; if (sndOn) setSound(false); showTrack(false); });   // the switch goes with it
      if (AC) board.querySelector('.pb-snd').addEventListener('click', function () { setSound(!sndOn); });
      d.body.appendChild(board); board.offsetWidth;
    }
    if (!board) return;
    if (on) board.style.top = (headerEnd() + 10) + 'px';
    board.classList.toggle('on', on);
  };
  var showTrack = function (on) {
    if (layers) layers.forEach(function (l) { l.classList.toggle('on', on); });
    if (!on) endCombo();
    showScore(on && count > 0);
  };
  var endCombo = function () {
    combo = 0;
    if (board) { board.querySelector('i').textContent = ''; var u = board.querySelector('u'); u.style.transition = 'none'; u.style.transform = 'scaleX(0)'; }
  };
  var score = function (g, gy, now) {
    combo = Math.min(5, combo + 1); passedAt = now; count++; done[g.key] = 1;
    var roll = flip > 0, plus = 100 * combo + (roll ? 100 : 0) + (g.end ? 1000 : 0);
    points += plus; showScore(true);
    ding(g.end ? [523, 659, 784, 1047] : [587 + 73 * combo, 880 + 110 * combo]);
    board.querySelector('b').textContent = points;
    board.querySelector('i').textContent = combo > 1 ? '×' + combo : '';
    board.querySelector('s').textContent = count + '/' + track.length;
    var u = board.querySelector('u'); u.style.transition = 'none'; u.style.transform = 'scaleX(1)'; u.offsetWidth;
    u.style.transition = 'transform ' + COMBO + 'ms linear'; u.style.transform = 'scaleX(0)';
    var e = d.createElement('div'), x = Math.max(90, Math.min(innerWidth - 90, g.x)).toFixed(0); e.className = 'pb-plus' + (roll || g.end ? ' roll' : ''); e.setAttribute('aria-hidden', 'true');
    e.textContent = (g.end ? (EN ? 'FINISH! ' : 'ZIEL! ') : '') + '+' + plus + (roll ? (EN ? ' ROLL' : ' ROLLE') : '');
    e.style.transform = 'translate(' + x + 'px,' + (gy - 20).toFixed(0) + 'px) translate(-50%,-50%)';
    d.body.appendChild(e); e.offsetWidth; e.style.opacity = 0;
    e.style.transform = 'translate(' + x + 'px,' + (gy - 95).toFixed(0) + 'px) translate(-50%,-50%)';
    setTimeout(function () { e.remove(); }, 1250);
    g.el.forEach(function (v) { v.classList.remove('on'); v.classList.add('hit'); setTimeout(function () { v.remove(); }, 500); });
    g.el = null;
    // on to the next one further down, the page comes along
    for (var i = 0; i < track.length; i++) if (!done[track[i].key] && track[i].y > g.y) {
      if (track[i].y - w.pageYOffset > innerHeight * 0.72) w.scrollTo({ top: track[i].y - innerHeight * 0.52, behavior: 'smooth' });
      break;
    }
  };
  // from the last picture's place to this one: through an opening? Only the drone's own way counts, not the scrolling
  var stepGates = function (x0, y0, now) {
    var ok = !gatesOff && innerWidth >= 700 && innerHeight >= 480;
    if (!ok) { showTrack(false); return; }
    if (stale) layTrack();
    if (!layers[0].classList.contains('on')) showTrack(true);
    if (combo && now - passedAt > COMBO) endCombo();
    var sy = w.pageYOffset, he = headerEnd(), next = true;
    track.forEach(function (g) {
      if (done[g.key] || !g.el) return;
      var gy = g.y - sy, vis = gy - g.ext > he && gy - g.ext < innerHeight;
      if (vis !== g.vis) { g.vis = vis; g.el.forEach(function (e) { e.classList.toggle('on', vis); }); }
      if (!vis) return;
      if (g.next !== next) { g.next = next; g.el.forEach(function (e) { e.classList.toggle('next', g.next); }); }
      next = false;
      var u0 = (x0 - g.x) * g.c + (y0 - gy) * g.s, u1 = (p.x - g.x) * g.c + (p.y - gy) * g.s;
      if ((u0 < 0) === (u1 < 0)) return;
      var v0 = (y0 - gy) * g.c - (x0 - g.x) * g.s, v1 = (p.y - gy) * g.c - (p.x - g.x) * g.s;
      if (Math.abs(v0 + (v1 - v0) * (u0 / (u0 - u1))) < 66 * g.k) score(g, gy, now);
    });
  };

  var lid = function (on) { var i = icon(); if (i) i.classList.toggle('pb-go', on); };

  var resize = function () {
    stale = true;
    var k = Math.min(2, w.devicePixelRatio || 1);
    cv.width = cv.height = Math.round(SIZE * k);
    ctx.setTransform(k, 0, 0, k, 0, 0);
  };

  var launch = function () {
    if (state !== 'home' || off || d.hidden) return;
    var h = home();
    p.x = h.x; p.y = h.y; p.vx = 0; p.vy = 0; p.ax = p.ay = 0;
    scale = 0; trail = []; flip = 0; since = 0;
    if (!h.big) lid(true);
    state = 'up';
    cv.style.visibility = 'visible';
    if (!raf) { last = performance.now(); raf = requestAnimationFrame(frame); }
  };
  var recall = function () { if (state === 'fly' || state === 'up') { state = 'back'; since = 0; showTrack(false); } };
  var stop = function () {
    showTrack(false); hush();
    state = 'home'; lid(false); cv.style.visibility = 'hidden'; trail = [];
    if (raf) cancelAnimationFrame(raf);
    raf = 0;
  };

  // a quad's flight: it accelerates towards the target, tilting into it, and brakes before it
  var fly = function (tx, ty, dt, k, damp, amax) {
    var ax = (tx - p.x) * k - p.vx * damp, ay = (ty - p.y) * k - p.vy * damp;
    var a = Math.sqrt(ax * ax + ay * ay);
    if (a > amax) { ax *= amax / a; ay *= amax / a; }
    p.vx += ax * dt; p.vy += ay * dt;
    p.x += p.vx * dt; p.y += p.vy * dt;
    var f = Math.min(1, dt * 10);
    p.ax += (ax - p.ax) * f; p.ay += (ay - p.ay) * f;
  };

  var frame = function (now) {
    raf = 0;
    if (d.hidden) { stop(); return; }
    var dt = Math.min(0.034, Math.max(0.001, (now - last) / 1000)); last = now;
    t += dt; since += dt;
    var h, bob = Math.sin(t * 2.3) * 3;
    if (state === 'up') {
      h = home();
      fly(h.x + 26, h.y + (h.big ? -70 : 46), dt, 14, 5, 900);
      scale = Math.min(1, scale + dt * 1.9);
      if (since > 0.75) { state = 'fly'; since = 0; lid(false); }
    } else if (state === 'fly') {
      // beside the pointer, never on it; on the other side near the window's edge
      var side = ptr.x > innerWidth - 110 ? -1 : 1, up = ptr.y < 110 ? 1 : -1;
      var x0 = p.x, y0 = p.y;
      fly(ptr.x + 52 * side, ptr.y + 44 * up + bob, dt, 26, 7.2, 5200);
      stepGates(x0, y0, now);
      scale = Math.min(1, scale + dt * 2);
      if (now - ptr.at > IDLE) recall();
    } else if (state === 'back') {
      h = home();
      fly(h.x, h.y, dt, 20, 8, 3800);
      var far = Math.sqrt((h.x - p.x) * (h.x - p.x) + (h.y - p.y) * (h.y - p.y));
      if (!h.big && far < 160) lid(true);
      if (far < 46) scale = Math.max(0, scale - dt * 2.6);
      if (scale <= 0.02 || since > 6) { stop(); return; }
    }
    var lim = function (v, m) { return Math.max(-m, Math.min(m, v)); };
    var f = Math.min(1, dt * 9);
    var look = state === 'fly' ? lim((ptr.x - p.x) / 130, 0.75) : 0;
    att.roll += (lim(p.ax / 2600 + p.vx / 2600, 0.85) - att.roll) * f;
    att.pitch += (lim(p.ay / 5200 + p.vy / 3600, 0.5) - att.pitch) * f;
    att.yaw += (look - att.yaw) * Math.min(1, dt * 5);
    tint += ((ptr.link ? 1 : 0) - tint) * Math.min(1, dt * 8);
    if (flip > 0) flip = Math.max(0, flip - dt / 0.55);
    trail.push([p.x, p.y]); if (trail.length > 16) trail.shift();
    hum();
    draw();
    raf = requestAnimationFrame(frame);
  };

  // --- the picture: a small 5" quad seen from the front and a little above ---
  var M = [];
  var turn = function () {
    var e = flip > 0 ? (1 - Math.cos((1 - flip) * Math.PI)) / 2 : 0;
    var r = att.roll + flipDir * e * 6.28319, q = att.pitch + 0.52, y = att.yaw;
    var cr = Math.cos(r), sr = Math.sin(r), cp = Math.cos(q), sp = Math.sin(q), cy = Math.cos(y), sy = Math.sin(y);
    M = [cr, sr, cp, sp, cy, sy];
  };
  // body (x right, y up, z to the viewer) -> screen; the depth as third
  var at = function (x, y, z) {
    var x1 = x * M[4] - z * M[5], z1 = x * M[5] + z * M[4];
    var y2 = y * M[2] - z1 * M[3], z2 = y * M[3] + z1 * M[2];
    var x3 = x1 * M[0] + y2 * M[1], y3 = -x1 * M[1] + y2 * M[0];
    var s = U * scale * (1 + z2 * 0.07);
    return [SIZE / 2 + x3 * s, SIZE / 2 - y3 * s, z2];
  };
  var path = function (pts, close) {
    ctx.beginPath(); ctx.moveTo(pts[0][0], pts[0][1]);
    for (var i = 1; i < pts.length; i++) ctx.lineTo(pts[i][0], pts[i][1]);
    if (close) ctx.closePath();
  };
  var box = function (x0, x1, y0, y1, z0, z1, top, front, side, edge) {
    var c = [at(x0, y0, z0), at(x1, y0, z0), at(x1, y1, z0), at(x0, y1, z0), at(x0, y0, z1), at(x1, y0, z1), at(x1, y1, z1), at(x0, y1, z1)];
    [[[7, 6, 2, 3], top], [[4, 5, 6, 7], front], [[1, 0, 3, 2], front], [[5, 1, 2, 6], side], [[0, 4, 7, 3], side], [[0, 1, 5, 4], side]].forEach(function (f) {
      var q = f[0].map(function (i) { return c[i]; }), a = 0;
      for (var i = 0; i < 4; i++) { var n = q[(i + 1) % 4]; a += q[i][0] * n[1] - n[0] * q[i][1]; }
      if (a > 0) return;   // turned away
      path(q, true); ctx.fillStyle = f[1]; ctx.fill();
      if (edge) { ctx.strokeStyle = edge; ctx.lineWidth = 0.8; ctx.stroke(); }
    });
  };
  var prop = function (mx, mz, col, dir) {
    var pts = [], i, a, R = 0.68, Y = 0.2;
    for (i = 0; i < 22; i++) { a = i / 22 * 6.28319; pts.push(at(mx + Math.cos(a) * R, Y, mz + Math.sin(a) * R)); }
    path(pts, true);
    ctx.fillStyle = 'rgba(' + col + ',.13)'; ctx.fill();
    ctx.strokeStyle = 'rgba(' + col + ',.24)'; ctx.lineWidth = 3.4; ctx.stroke();
    ctx.strokeStyle = 'rgba(' + col + ',.95)'; ctx.lineWidth = 1.2; ctx.stroke();
    // the blades, blurred
    ctx.strokeStyle = 'rgba(238,247,255,.32)'; ctx.lineWidth = 1.5;
    for (i = 0; i < 3; i++) {
      a = dir * t * 31 + i * 2.0944;
      path([at(mx, Y, mz), at(mx + Math.cos(a) * R * 0.94, Y, mz + Math.sin(a) * R * 0.94)]); ctx.stroke();
    }
  };
  var draw = function () {
    ctx.clearRect(0, 0, SIZE, SIZE);
    cv.style.transform = 'translate3d(' + (p.x - SIZE / 2).toFixed(1) + 'px,' + (p.y - SIZE / 2).toFixed(1) + 'px,0)';
    ctx.lineCap = 'round'; ctx.lineJoin = 'round';
    var i;
    // the trail: two neon threads
    if (trail.length > 2) {
      ctx.globalCompositeOperation = 'lighter';
      for (i = 1; i < trail.length; i++) {
        var a = trail[i - 1], b = trail[i], k = i / trail.length;
        var len = Math.abs(b[0] - a[0]) + Math.abs(b[1] - a[1]);
        var al = Math.min(1, len / 9) * k * k * 0.55 * scale;
        if (al < 0.02) continue;
        [[-6, CY], [6, PK]].forEach(function (o) {
          ctx.strokeStyle = 'rgba(' + o[1] + ',' + al.toFixed(3) + ')'; ctx.lineWidth = 1 + 2 * k;
          path([[a[0] - p.x + SIZE / 2 + o[0], a[1] - p.y + SIZE / 2 + 3], [b[0] - p.x + SIZE / 2 + o[0], b[1] - p.y + SIZE / 2 + 3]]); ctx.stroke();
        });
      }
      ctx.globalCompositeOperation = 'source-over';
    }
    turn();
    // a soft light under it
    var c = at(0, 0, 0), g = ctx.createRadialGradient(c[0], c[1], 0, c[0], c[1], 46 * scale + 1);
    var mix = [CY, PK].map(function (s) { return s.split(',').map(Number); });
    var lit = mix[0].map(function (v, n) { return Math.round(v + (mix[1][n] - v) * tint); }).join(',');
    g.addColorStop(0, 'rgba(' + lit + ',.20)'); g.addColorStop(1, 'rgba(' + lit + ',0)');
    ctx.fillStyle = g; ctx.fillRect(0, 0, SIZE, SIZE);
    var mot = [[-1.02, -0.82, PK, 1], [1.02, -0.82, PK, -1], [-1.02, 0.82, CY, -1], [1.02, 0.82, CY, 1]];   // rear pink, front cyan
    mot.sort(function (m, n) { return at(m[0], 0, m[1])[2] - at(n[0], 0, n[1])[2]; });
    var under = at(0, 1, 0)[2] < 0;   // seen from below, in a flip
    var props = function () { mot.forEach(function (m) { prop(m[0], m[1], m[2], m[3]); }); };
    if (under) props();
    // the arms and motors
    mot.forEach(function (m) {
      var q = [at(m[0] * 0.16, 0, m[1] * 0.3), at(m[0], 0, m[1])];
      path(q); ctx.strokeStyle = '#05040a'; ctx.lineWidth = 5 * scale; ctx.stroke();
      path(q); ctx.strokeStyle = '#4a4170'; ctx.lineWidth = 3 * scale; ctx.stroke();
      path([at(m[0], 0, m[1]), at(m[0], 0.18, m[1])]); ctx.strokeStyle = '#b9b2e0'; ctx.lineWidth = 3.6 * scale; ctx.stroke();
    });
    // the antennas at the back
    [[-0.12, -0.42], [0.12, 0.42]].forEach(function (o) {
      path([at(o[0], 0.2, -0.55), at(o[1], 0.86, -0.95)]); ctx.strokeStyle = '#a99fd0'; ctx.lineWidth = 1.2; ctx.stroke();
      var e = at(o[1], 0.86, -0.95); ctx.fillStyle = 'rgb(' + PK + ')'; ctx.beginPath(); ctx.arc(e[0], e[1], 1.7 * scale, 0, 6.3); ctx.fill();
    });
    box(-0.27, 0.27, -0.12, 0.2, -0.62, 0.6, '#2a1d4a', '#150c28', '#0d0718', 'rgba(' + lit + ',.75)');
    box(-0.17, 0.17, 0.2, 0.42, -0.5, 0.3, '#3a2a63', '#22153f', '#170e2c', 'rgba(255,43,214,.55)');   // the battery
    // the camera: a lens that looks at the pointer
    var L = at(0, 0.06, 0.66);
    if (L[2] > -0.2) {
      ctx.fillStyle = '#05040a'; ctx.beginPath(); ctx.arc(L[0], L[1], 3.7 * scale, 0, 6.3); ctx.fill();
      ctx.strokeStyle = 'rgb(' + lit + ')'; ctx.lineWidth = 1.3; ctx.stroke();
      ctx.fillStyle = 'rgb(' + lit + ')'; ctx.beginPath(); ctx.arc(L[0], L[1], 1.6 * scale, 0, 6.3); ctx.fill();
      ctx.fillStyle = '#fff'; ctx.beginPath(); ctx.arc(L[0] - 1 * scale, L[1] - 1.1 * scale, 0.7 * scale, 0, 6.3); ctx.fill();
    }
    if (!under) props();
  };

  // --- the pointer ---
  var first = 0;
  addEventListener('pointermove', function (e) {
    if (e.pointerType !== 'mouse') return;
    ptr.x = e.clientX; ptr.y = e.clientY; ptr.at = performance.now();
    ptr.link = !!(e.target && e.target.closest && e.target.closest('a,button,summary,input,.pb-over'));
    if (state === 'back') { state = 'fly'; since = 0; lid(false); }
    if (state === 'home' && !off) {
      if (!first) first = ptr.at;
      if (ptr.at - first > 500) launch();
    }
  }, { passive: true });
  // a click on the page: a roll, to the side it flies to
  addEventListener('click', function (e) {
    var ic = e.target.closest && e.target.closest('.pb-ico');
    if (ic) { e.preventDefault(); toggle(); return; }
    if (state === 'fly' && !flip && e.detail > 0 && !e.target.closest('a,button,summary,input,video,label')) { flip = 1; flipDir = p.vx < 0 ? -1 : 1; }
  });
  var toggle = function () {
    off = !off;
    // the box brings the gates back; after the finish it is a new run
    if (!off) { gatesOff = false; if (done.end) { done = {}; count = points = 0; stale = true; if (board) board.querySelector('b').textContent = 0; } }
    if (off) recall(); else { first = 1; state === 'back' ? state = 'fly' : launch(); } };
  addEventListener('keydown', function (e) { if (e.key === 'Escape' && !off && state !== 'home') toggle(); });
  root.addEventListener('pointerleave', function (e) { if (e.pointerType === 'mouse') recall(); });
  addEventListener('blur', recall);
  addEventListener('resize', resize);
  // reading with the wheel is not standing still
  addEventListener('scroll', function () { if (state === 'fly') ptr.at = performance.now(); }, { passive: true });
  if (w.ResizeObserver) new ResizeObserver(function () { stale = true; }).observe(d.body);
  resize();
  d.body.appendChild(cv);
  w.__pbDrone = function () { return { state: state, x: p.x, y: p.y, scale: scale, raf: !!raf, points: points, combo: combo, count: count, sound: sndOn, audio: snd && snd.a.state, gates: track.filter(function (g) { return !done[g.key]; }).map(function (g) { return { key: g.key, x: g.x, y: g.y, c: g.c, s: g.s, vis: !!g.vis }; }) }; };   // for tests
})();
