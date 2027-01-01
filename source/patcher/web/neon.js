// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
/* PandoraOS-Patcher: Beta-Schalter und Ladebalken mit Drohnen.
   Neon.betaSwitch(el, {on, lang, onChange})   Neon.progress(el, {lang})   Neon.kindOf(text, phase)
   Nur Optik. Geht hier etwas schief, bleiben Schalter, Balken, Prozentzahl und Text ohne Animation bedienbar.
   Höchstens 30 Bilder/s, nichts bei verdecktem Tab, wird es zu teuer, erst 15 Bilder/s, dann ganz aus.
   Keine Bibliothek, keine Verbindung nach außen, kein Ton. Drohne und Büchse wie auf der Webseite. */
(function () {
  'use strict';
  var d = document, w = window, TAU = 6.28319;
  var CY = '25,245,211', PK = '255,43,214', RD = '255,77,106', GR = '61,255,160';
  var now = function () { return performance.now(); };
  var lim = function (v, a, b) { return v < a ? a : v > b ? b : v; };
  var ease = function (k) { k = lim(k, 0, 1); return k * k * (3 - 2 * k); };
  var out = function (k) { return 1 - Math.pow(1 - lim(k, 0, 1), 3); };
  var mix = function (a, b, k) { return a + (b - a) * k; };
  var dpr = function () { return lim(w.devicePixelRatio || 1, 1, 2); };
  var mq = w.matchMedia ? matchMedia('(prefers-reduced-motion: reduce)') : { matches: false };
  var make = function (tag, cls, parent) { var e = d.createElement(tag); if (cls) e.className = cls; if (parent) parent.appendChild(e); return e; };
  var clock = function (ms) { var s = Math.floor(ms / 1000); return Math.floor(s / 60) + ':' + ('0' + s % 60).slice(-2); };

  // ------------------------------------------------------------------ loop --
  // One loop for everything here. Each item: tick(dt) draws and says whether it wants another picture.
  var items = [], raf = 0, last = 0, gap = 31, cost = 0, late = 0, seen = 0, off = false;
  var stats = { frames: 0, ms: 0, max: 0, reset: function () { this.frames = this.ms = this.max = 0; } };
  var frame = function (n) {
    raf = 0;
    if (n - last < gap) { raf = requestAnimationFrame(frame); return; }
    var dt = lim((n - last) / 1000, 0.001, 0.1), t0 = now(), more = false;
    late += (Math.min(400, n - last) - late) * 0.06;
    last = n;
    for (var i = items.length - 1; i >= 0; i--) {
      var it = items[i];
      try { if (it.tick(dt)) more = true; else items.splice(items.indexOf(it), 1); } catch (e) { drop(it, e); }
    }
    var ms = now() - t0;
    stats.frames++; stats.ms += ms; stats.max = Math.max(stats.max, ms);
    cost += (ms - cost) * 0.06;
    // too dear for this machine: half the pictures, then none at all
    if (++seen > 30 && cost > 7) {
      if (gap < 60) { gap = 63; seen = 0; } else { off = true; items.slice().forEach(function (x) { drop(x); }); return; }
    }
    // pictures come late: the page has more important work (writing to a device), so ask for fewer
    if (seen > 30 && gap < 200 && late > gap + 15) { gap = gap < 60 ? 63 : gap < 120 ? 125 : 250; seen = 0; late = gap; }
    if (more && !raf) raf = requestAnimationFrame(frame);
  };
  var drop = function (it, e) {
    var i = items.indexOf(it);
    if (i >= 0) items.splice(i, 1);
    if (e && w.console) console.warn('Neon:', e);
    try { it.plain(); } catch (x) { /* nothing left to do */ }
  };
  var wake = function (it) {
    if (off) { it.plain(); return; }
    if (items.indexOf(it) < 0) items.push(it);
    if (!raf) { last = Math.max(last, now() - gap - 5); raf = requestAnimationFrame(frame); }
  };
  // draws once, without the loop (reduced motion)
  var still = function (it) { try { it.tick(0); } catch (e) { drop(it, e); } };

  // --------------------------------------------------------------- drawing --
  var A = 1;                     // fades a whole scene
  var line = function (c, p, zu) { c.beginPath(); c.moveTo(p[0][0], p[0][1]); for (var i = 1; i < p.length; i++) c.lineTo(p[i][0], p[i][1]); if (zu) c.closePath(); };
  var fill = function (c, p, f, a) { c.globalAlpha = A * (a == null ? 1 : a); c.fillStyle = f; line(c, p, 1); c.fill(); };
  // neon without blur: a wide weak line, a narrow bright one
  var glow = function (c, p, col, lw, a, zu) {
    c.strokeStyle = 'rgb(' + col + ')'; a = A * (a == null ? 1 : a); line(c, p, zu);
    c.globalAlpha = a * 0.09; c.lineWidth = lw * 6; c.stroke();
    c.globalAlpha = a * 0.22; c.lineWidth = lw * 2.8; c.stroke();
    c.globalAlpha = a; c.lineWidth = lw; c.stroke();
  };

  // the website's drone (docs/drone.js), drawn once per view and blade position, then only copied
  var U = 17;
  var paintDrone = function (c, X, Y, s, yaw, t, run) {
    var cp = Math.cos(0.52), sp = Math.sin(0.52), cy = Math.cos(yaw), sy = Math.sin(yaw);
    var at = function (x, y, z) { var a = x * cy - z * sy, b = x * sy + z * cy, y2 = y * cp - b * sp, z2 = y * sp + b * cp, k = U * s * (1 + z2 * 0.07); return [X + a * k, Y - y2 * k, z2]; };
    var st = function (p, col, lw, zu) { line(c, p, zu); c.strokeStyle = col; c.lineWidth = lw; c.stroke(); };
    var thin = Math.max(0.55, s);
    c.lineCap = c.lineJoin = 'round';
    var mot = [[-1.02, -0.82, PK, 1], [1.02, -0.82, PK, -1], [-1.02, 0.82, CY, -1], [1.02, 0.82, CY, 1]].sort(function (a, b) { return at(a[0], 0, a[1])[2] - at(b[0], 0, b[1])[2]; });
    mot.forEach(function (m) {
      var q = [at(m[0] * 0.16, 0, m[1] * 0.3), at(m[0], 0, m[1])];
      st(q, '#05040a', 5 * s); st(q, '#6a5f9a', 3 * thin);
      st([at(m[0], 0, m[1]), at(m[0], 0.18, m[1])], '#b9b2e0', 3.6 * s);
    });
    [[-0.12, -0.42], [0.12, 0.42]].forEach(function (o) {
      var e = at(o[1], 0.86, -0.95);
      st([at(o[0], 0.2, -0.55), e], '#a99fd0', 1.2 * thin);
      c.fillStyle = 'rgb(' + PK + ')'; c.beginPath(); c.arc(e[0], e[1], 1.7 * s, 0, 6.3); c.fill();
    });
    var box = function (x0, x1, y0, y1, z0, z1, top, front, side, edge) {
      var v = [at(x0, y0, z0), at(x1, y0, z0), at(x1, y1, z0), at(x0, y1, z0), at(x0, y0, z1), at(x1, y0, z1), at(x1, y1, z1), at(x0, y1, z1)];
      [[[7, 6, 2, 3], top], [[4, 5, 6, 7], front], [[1, 0, 3, 2], front], [[5, 1, 2, 6], side], [[0, 4, 7, 3], side]].forEach(function (f) {
        var q = f[0].map(function (i) { return v[i]; }), a = 0;
        for (var i = 0; i < 4; i++) { var n = q[(i + 1) % 4]; a += q[i][0] * n[1] - n[0] * q[i][1]; }
        if (a > 0) return;
        line(c, q, 1); c.fillStyle = f[1]; c.fill(); c.strokeStyle = edge; c.lineWidth = 0.9 * thin; c.stroke();
      });
    };
    box(-0.27, 0.27, -0.12, 0.2, -0.62, 0.6, '#2a1d4a', '#150c28', '#0d0718', 'rgba(' + CY + ',.8)');
    box(-0.17, 0.17, 0.2, 0.42, -0.5, 0.3, '#3a2a63', '#22153f', '#170e2c', 'rgba(' + PK + ',.6)');
    var L = at(0, 0.06, 0.66);
    if (L[2] > -0.2) {
      var eye = run ? 'rgb(' + CY + ')' : 'rgb(' + RD + ')';
      c.fillStyle = '#05040a'; c.beginPath(); c.arc(L[0], L[1], 3.7 * s, 0, 6.3); c.fill();
      c.strokeStyle = eye; c.lineWidth = 1.3 * thin; c.stroke();
      c.fillStyle = eye; c.beginPath(); c.arc(L[0], L[1], 1.6 * s, 0, 6.3); c.fill();
    }
    mot.forEach(function (m) {
      var p = [], i, a;
      if (run) {
        for (i = 0; i < 24; i++) { a = i / 24 * TAU; p.push(at(m[0] + Math.cos(a) * 0.68, 0.2, m[1] + Math.sin(a) * 0.68)); }
        line(c, p, 1); c.fillStyle = 'rgba(' + m[2] + ',.13)'; c.fill();
        c.strokeStyle = 'rgba(' + m[2] + ',.24)'; c.lineWidth = 3.4 * s; c.stroke();
        c.strokeStyle = 'rgba(' + m[2] + ',.95)'; c.lineWidth = 1.2 * thin; c.stroke();
      }
      for (i = 0; i < 3; i++) {
        a = m[3] * t + i * 2.0944 + (run ? 0 : m[0] * 2);
        st([at(m[0], 0.2, m[1]), at(m[0] + Math.cos(a) * 0.64, 0.2, m[1] + Math.sin(a) * 0.64)], run ? 'rgba(238,247,255,.35)' : 'rgba(' + m[2] + ',.8)', 1.5 * thin);
      }
    });
  };
  var pics = {};
  var pic = function (key, W, H, paint) {
    var k = dpr(), id = key + '@' + k, p = pics[id];
    if (!p) {
      var cv = d.createElement('canvas'); cv.width = Math.ceil(W * k); cv.height = Math.ceil(H * k);
      var c = cv.getContext('2d'); c.scale(k, k); paint(c);
      p = pics[id] = { cv: cv, w: cv.width / k, h: cv.height / k };
    }
    return p;
  };
  // yaw: 0 to the viewer, 1 flying right, -1 flying left. tilt in rad, clockwise. phase: 0..3
  var drone = function (c, x, y, s, yaw, tilt, t, a, dead) {
    var q = dead ? 0 : Math.floor(t * 22) % 4, R = 40 * s, v = yaw < -0.4 ? -1 : yaw > 0.4 ? 1 : 0;
    var p = pic('d' + s + '/' + v + '/' + (dead ? 'x' : q), 2 * R, 2 * R, function (g) { paintDrone(g, R, R, s, -v * 1.05, q * 0.52, !dead); });
    c.globalAlpha = A * (a == null ? 1 : a);
    if (Math.abs(tilt) < 0.01) { c.drawImage(p.cv, x - R, y - R, p.w, p.h); return; }
    c.save(); c.translate(x, y); c.rotate(tilt); c.drawImage(p.cv, -R, -R, p.w, p.h); c.restore();
  };

  // Pandora's box: X/Y middle of its opening, front 150 x 120 at s = 1. inside() draws between lid and front.
  var kiste = function (c, X, Y, s, auf, inside, a) {
    var W = 150 * s, H = 120 * s, k = 42 * s, dy = 30 * s, lw = Math.max(1.2, 2.6 * s);
    var P = function (x, y) { return [X + x, Y + y]; };
    var v = [P(-W / 2 - k / 2, dy / 2), P(W / 2 - k / 2, dy / 2), P(W / 2 - k / 2, dy / 2 + H), P(-W / 2 - k / 2, dy / 2 + H)];
    var r = [v[1], P(W / 2 + k / 2, -dy / 2), P(W / 2 + k / 2, -dy / 2 + H), v[2]], b0 = P(-W / 2 + k / 2, -dy / 2), b1 = r[1];
    var o = auf * 1.9, hx = Math.cos(o), hy = Math.sin(o), dl = Math.sqrt(k * k + dy * dy);
    var lid = [b0, b1, [b1[0] - k * hx, b1[1] + dy * hx - dl * 2.1 * hy], [b0[0] - k * hx, b0[1] + dy * hx - dl * 2.1 * hy]];
    var deckel = function () { fill(c, lid, '#160a28', 0.95); glow(c, lid, PK, lw, 1, 1); };
    a = a == null ? 1 : a;
    fill(c, [v[0], v[1], b1, b0], 'rgb(' + CY + ')', 0.1 + 0.45 * auf);
    if (auf > 0.5) deckel();
    if (auf > 0.02) {
      var g = c.createLinearGradient(0, Y, 0, Y - 170 * s);
      g.addColorStop(0, 'rgba(190,255,244,' + 0.26 * auf + ')'); g.addColorStop(1, 'rgba(' + CY + ',0)');
      fill(c, [b0, b1, P(W * 0.72, -170 * s), P(-W * 0.72, -170 * s)], g);
    }
    if (inside) inside();
    fill(c, v, '#091420'); fill(c, r, '#0b1a26'); glow(c, r, CY, lw, a, 1); glow(c, v, CY, lw, a, 1);
    if (auf <= 0.5) deckel();
    var m = P(-k / 2, dy / 2 + H / 2), z = 24 * s, z2 = 11 * s;
    glow(c, [[m[0], m[1] - z], [m[0] + z, m[1]], [m[0], m[1] + z], [m[0] - z, m[1]]], PK, lw * 0.8, a, 1);
    fill(c, [[m[0], m[1] - z2], [m[0] + z2, m[1]], [m[0], m[1] + z2], [m[0] - z2, m[1]]], 'rgb(' + PK + ')');
  };

  // a canvas that knows its size without asking the page in every picture
  var Stage = function (host, cls, changed) {
    var cv = make('canvas', cls, host), me = this;
    cv.setAttribute('aria-hidden', 'true');
    this.cv = cv; this.c = cv.getContext('2d'); this.W = this.H = 0;
    if (!this.c) throw new Error('kein Canvas');
    this.fit = function () {
      var W = cv.clientWidth, H = cv.clientHeight, k = dpr();
      if (W === me.W && H === me.H && k === me.k) return;
      me.W = W; me.H = H; me.k = k; cv.width = Math.round(W * k); cv.height = Math.round(H * k);
      changed();
    };
    this.begin = function () { var c = me.c; c.setTransform(me.k, 0, 0, me.k, 0, 0); c.globalAlpha = 1; c.clearRect(0, 0, me.W, me.H); c.lineCap = c.lineJoin = 'round'; A = 1; return c; };
    if (w.ResizeObserver) { this.ro = new ResizeObserver(function () { try { me.fit(); } catch (e) { /* keeps its old size */ } }); this.ro.observe(cv); }
    else addEventListener('resize', this.fit);
    me.W = -1; this.fit();
  };

  // ------------------------------------------------------------- beta switch --
  // In German; the page passes its own language's (o.texts, from i18n.js and lang/<xx>.js).
  var TXT = {
    label: 'Beta-Versionen',
    on: 'AN',
    off: 'AUS',
    jokeOff: 'Büchse zu. Vernünftig.',
    jokeOn: 'Büchse offen. Du wurdest gewarnt.',
    jokeBack: 'Büchse wieder zu. Als wäre nichts gewesen.',
    warnTitle: 'Beta ist noch nicht fertig.',
    warn: 'Im schlimmsten Fall startet das Gerät danach nicht mehr und ist unbrauchbar. Du machst das auf eigenes Risiko.',
    run: 'läuft',
    done: 'Fertig',
    fail: 'Abgebrochen',
    bar: 'Fortschritt',
    step: 'Schritt',
  };
  var texts = function (o) {
    var r = {}, k;
    for (k in TXT) r[k] = o.texts && o.texts[k] != null ? o.texts[k] : TXT[k];
    return r;
  };
  var nr = 0, working = 0;       // working: progress shows running; the switch then keeps still

  var betaSwitch = function (el, o) {
    o = o || {};
    var L = texts(o), on = !!o.on, id = 'nx' + ++nr, been = false, stage = null, waiting = false;
    var root = make('div', 'nx nx-beta');
    root.innerHTML = '<div class="nx-label" id="' + id + 'l"></div>' +
      '<div class="nx-sw"><button type="button" role="switch" class="nx-btn" aria-labelledby="' + id + 'l" aria-describedby="' + id + 'w">' +
      '<span class="nx-knob"></span><span class="nx-say"><b></b><i></i></span></button></div>' +
      '<div class="nx-warn" id="' + id + 'w"><b></b> <span></span></div>';
    el.textContent = ''; el.appendChild(root);
    var btn = root.querySelector('.nx-btn'), say = root.querySelector('.nx-say'), sw = root.querySelector('.nx-sw');
    root.querySelector('.nx-label').textContent = L.label;
    root.querySelector('.nx-warn b').textContent = '⚠ ' + L.warnTitle;
    root.querySelector('.nx-warn span').textContent = L.warn;
    var words = function () {
      root.classList.toggle('nx-on', on); btn.setAttribute('aria-checked', on ? 'true' : 'false');
      say.querySelector('b').textContent = on ? L.on : L.off;
      say.querySelector('i').textContent = on ? L.jokeOn : been ? L.jokeBack : L.jokeOff;
    };
    words();

    // --- the picture
    var pos = on ? 1 : 0, open = on ? 1 : 0, t = 0, since = 99, peep = -1, peepTimer = 0, nudge = 0, view = true, hover = false;
    var TOP = 40;                // the canvas reaches this far above the button
    var frameLine = function (i, W, H) { var e = 20 - i * 0.45; return [[i, TOP + i], [W - e - i * 0.55, TOP + i], [W - i, TOP + e + i * 0.55], [W - i, H - i], [e + i * 0.55, H - i], [i, H - e - i * 0.55]]; };
    var walk = function (p, k) { // the point at k (0..1) of a closed line
      var len = [], sum = 0, i, a, b;
      for (i = 0; i < p.length; i++) { a = p[i]; b = p[(i + 1) % p.length]; len.push(Math.sqrt((a[0] - b[0]) * (a[0] - b[0]) + (a[1] - b[1]) * (a[1] - b[1]))); sum += len[i]; }
      k = ((k % 1) + 1) % 1 * sum;
      for (i = 0; k > len[i]; i++) k -= len[i];
      a = p[i]; b = p[(i + 1) % p.length];
      return [mix(a[0], b[0], k / len[i]), mix(a[1], b[1], k / len[i])];
    };
    var FLY = 9;                 // seconds the drones stay up before they sit down on the frame
    var it = {
      tick: function (dt) {
        var calm = mq.matches, W = stage.W, H = stage.H;
        if (!W) return false;
        t += dt; since += dt;
        if (calm) { pos = open = on ? 1 : 0; since = 99; peep = -1; }
        // first the box slides over, then the lid springs open; back: lid down first
        var slide = on || open < 0.12;
        if (slide) pos += (( on ? 1 : 0) - pos) * Math.min(1, dt * 9);
        if (Math.abs(pos - (on ? 1 : 0)) < 0.002) pos = on ? 1 : 0;
        open += ((on && pos > 0.9 ? 1 : 0) - open) * Math.min(1, dt * (on ? 11 : 16));
        if (Math.abs(open - (on ? 1 : 0)) < 0.004) open = on ? 1 : 0;
        if (nudge > 0) nudge = Math.max(0, nudge - dt * 1.6);
        if (peep >= 0) { peep += dt; if (peep > 2.6) peep = -1; }
        var c = stage.begin(), s = W < 400 ? 0.44 : 0.62, half = 96 * s + 16;
        var X = mix(half + 4, W - half - 4, pos), floor = H - 20, Y = floor - 135 * s;
        var a = mix(0.62, 1, open), f0 = frameLine(3, W, H), f1 = frameLine(10, W, H);
        fill(c, f0, '#0b0716');
        // the rail the box slides on
        c.globalAlpha = 0.5; c.strokeStyle = '#4a4170'; c.lineWidth = 2; line(c, [[30, floor + 1], [W - 30, floor + 1]]); c.stroke();
        glow(c, f1, CY, 1.4, a * 0.75, 1); glow(c, f0, PK, 2.6, a, 1);
        // after switching on, two lights run once or twice around the frame
        if (on && since < 5 && !calm) for (var n = 0; n < 2; n++) {
          var tail = [], fade = Math.min(1, (5 - since) * 1.5);
          for (var q = 0; q < 8; q++) tail.push(walk(n ? f0 : f1, (n ? 1 : -1) * (since * 0.36 - q * 0.008) + n * 0.5));
          c.globalAlpha = 0.9 * fade; c.strokeStyle = '#fff'; c.lineWidth = 2.2; line(c, tail); c.stroke();
        }
        // someone lifts the lid from inside now and then
        var up = peep >= 0 ? 0.25 * ease(peep / 0.5) * (1 - ease((peep - 2.1) / 0.18)) : 0;
        var shake = (hover && !on && peep < 0 || nudge > 0) && !calm ? Math.sin(t * 38) * 1.1 : 0;
        if (hover && !on && peep < 0 && !calm) up = 0.035 + 0.03 * Math.sin(t * 19);
        kiste(c, X + shake, Y, s, Math.max(open, up), function () { if (on || open > 0.02) swarm(c, X, Y, s, W, true); }, a);
        if (up > 0.08 && open < 0.05) { // two eyes in the gap
          var ex = X - 21 * s + Math.sin(peep * 3.2) * 12 * s, blink = Math.abs(peep - 1.35) < 0.07 ? 0.2 : 1;
          c.fillStyle = 'rgb(' + CY + ')'; c.globalAlpha = ease((up - 0.08) / 0.06);
          [-1, 1].forEach(function (k) { c.beginPath(); c.ellipse(ex + k * 11 * s, Y + 7 * s, 5.4 * s, 6.4 * s * blink, 0, 0, TAU); c.fill(); });
        }
        if (on || open > 0.02) swarm(c, X, Y, s, W, false);
        if (calm || !view) return false;
        return pos !== (on ? 1 : 0) || open !== (on ? 1 : 0) || peep >= 0 || nudge > 0 || (hover && !on) || (on && since < FLY + 3);
      },
      plain: function () { root.classList.add('nx-plain'); if (stage) stage.cv.style.display = 'none'; clearTimeout(peepTimer); stage = null; },
    };
    // five drones: out of the box, a few rounds, then they sit on the frame and look at you
    var swarm = function (c, X, Y, s, W, inside) {
      for (var n = 0; n < 5; n++) {
        var g = since - 0.62 - n * 0.24, ds = W < 400 ? 0.42 : 0.52;
        if (g < 0) continue;
        if (inside !== (g < 0.3)) continue;
        var seatX = W - 46 - n * 104 * ds - (n > 2 ? 14 : 0), seatY = TOP - 5;
        var rise = out(g / 0.8), ang = g * (1.15 + n * 0.13) + n * 1.4, dir = n % 2 ? -1 : 1;
        var R = (W < 400 ? 52 : 78) + n * 7, cx = Math.min(X, W - R - 24);
        var fx = mix(X, cx + Math.sin(ang * dir) * R, ease(g / 1.3)), fy = mix(Y + 6, TOP + 18 + Math.cos(ang * 1.7) * 15, rise);
        var land = ease((since - FLY - n * 0.22) / 1.4), x = mix(fx, seatX, land), y = mix(fy, seatY - 5, land);
        var vx = Math.cos(ang * dir) * dir * (1 - land), sit = land >= 1;
        drone(c, x, y + (sit ? 0 : Math.sin(t * 5 + n * 2) * 1.2 * (1 - land)), ds, sit ? 0 : vx, vx * 0.28, sit ? 0 : t + n * 0.1, Math.min(1, g * 5) * lim((open - 0.1) * 2.5, 0, 1), false);
      }
    };
    var kick = function () { if (!stage) return; if (mq.matches || !view) still(it); else wake(it); };
    var plan = function () { // the next look out of the box
      clearTimeout(peepTimer);
      peepTimer = setTimeout(function () {
        if (stage && root.isConnected && !on && view && !d.hidden && !mq.matches && !working) { peep = 0; kick(); }
        if (stage && root.isConnected) plan();
      }, 6500);
    };
    try {
      stage = new Stage(sw, 'nx-cv', function () { root.classList.toggle('nx-slim', sw.clientWidth < 400); if (stage) kick(); });
      kick(); plan();
      if (w.IntersectionObserver) new IntersectionObserver(function (e) { view = e[e.length - 1].isIntersecting; if (view) kick(); }).observe(sw);
    } catch (e) { it.plain(); }
    var hov = function (v) { return function () { hover = v; kick(); }; };
    btn.addEventListener('pointerenter', hov(true)); btn.addEventListener('pointerleave', hov(false));
    btn.addEventListener('focus', hov(true)); btn.addEventListener('blur', hov(false));

    var turn = function (v) {
      v = !!v; if (v === on) return;
      if (on) been = true;
      on = v; since = 0; peep = -1; words(); kick();
    };
    // onChange may refuse with false or a promise of false
    // (say after a question). Until the promise is settled the box stays as it is.
    btn.addEventListener('click', function () {
      if (waiting || btn.getAttribute('aria-disabled')) return;
      var to = !on, r, no = function () { waiting = false; nudge = 1; kick(); };
      r = o.onChange && o.onChange(to);
      if (r && r.then) { waiting = true; r.then(function (v) { if (v === false) no(); else { waiting = false; turn(to); } }, no); }
      else if (r === false) no();
      else turn(to);
    });
    // aria-disabled instead of disabled: the keyboard focus stays where it is
    return { el: root, get on() { return on; }, set: turn, setDisabled: function (v) { if (v) { btn.setAttribute('aria-disabled', 'true'); hover = false; } else btn.removeAttribute('aria-disabled'); } };
  };

  // ---------------------------------------------------------------- progress --
  // What a step is, from the backend's phase or the text itself (German or English).
  var kindOf = function (text, phase) {
    var s = String(text || '').replace(/<[^>]*>/g, '').trim();
    if (/^(verify|write|build|download)$/.test(phase || '')) {
      if (phase === 'build' && /^(prüf|check|verif)/i.test(s)) return 'verify';
      return phase;
    }
    if (phase === 'install') return 'write';
    if (phase === 'upload') return 'download';
    if (/^(clean|restart|unlock|uac|prepare)$/.test(phase || '')) return 'wait';
    if (/^(prüf|check|verif|scan)/i.test(s)) return 'verify';
    if (/start(e|et)?\b.*\b(neu|gerät|installation)|restart|reboot|^(warte|wait|verbind|connect|starte?|starting)\b/i.test(s)) return 'wait';
    if (/zusammen|\bbaue|\bsetze\b.*\bein\b|übernehme die einst|\bbuild|assembl|putting|insert|\bapply/i.test(s)) return 'build';
    if (/\blade\b|herunter|download|übertrag|upload|transfer|\bsend|sichere|kopier|copy|copying|back(ing)? ?up|\bhole\b/i.test(s)) return 'download';
    if (/schreib|lösche|formatier|flash|writ|eras|format|install/i.test(s)) return 'write';
    return 'wait';
  };

  var ART = { laden: 'download', bauen: 'build', schreiben: 'write', pruefen: 'verify', warten: 'wait' };
  var progress = function (el, o) {
    o = o || {};
    var L = texts(o), own = o.text !== false, stage = null, root = make('div', 'nx nx-prog');
    root.innerHTML = '<div class="nx-head"><div class="nx-txt"><small></small><span></span></div><b class="nx-num"></b></div>' +
      '<div class="nx-stage"><div class="nx-track" role="progressbar" aria-valuemin="0" aria-valuemax="100"><i></i></div></div>';
    el.textContent = ''; el.appendChild(root);
    var eStep = root.querySelector('small'), eText = root.querySelector('.nx-txt span'), eNum = root.querySelector('.nx-num'), eBar = root.querySelector('.nx-track'), eFill = eBar.firstChild;
    eBar.setAttribute('aria-label', L.bar);
    if (!own) root.classList.add('nx-bare');      // the page shows the text itself
    var mode = 'idle', kind = 'wait', pct = null, shown = 0, t = 0, kt = 0, mt = 0, hits = {}, heard = 0, moved = 0, began = 0, timer = 0, fx = null, fy = 50, busy = false, view = true;
    root.hidden = true;
    var put = function (e, s) { if (e.textContent !== s) e.textContent = s; };
    var barTo = function (v) { eFill.style.transform = 'translateX(' + (v - 100).toFixed(2) + '%)'; };
    var claim = function (v) { if (v !== busy) { busy = v; working += v ? 1 : -1; } };
    var number = function () { put(eNum, mode === 'run' && pct == null ? L.run + ' ' + clock(now() - began) : pct == null ? '' : Math.floor(pct + 1e-6) + ' %'); };
    var count = function (v) { if (v && !timer) timer = setInterval(function () { if (!root.isConnected) { count(false); claim(false); return; } number(); }, 1000); if (!v && timer) { clearInterval(timer); timer = 0; } };

    // --- the scenes. x(p): where p percent is on the bar; the bar itself is a page element under the canvas
    var M = 24, x = function (p) { return M + (stage.W - 2 * M) * p / 100; };
    var smooth = function (p) { return 54 + Math.sin(p * 0.19) * 8; };     // the flight line through the gates
    var big = function () { return stage.W < 420 ? 0.62 : 0.92; };
    var packet = function (c, X, Y, s, a, col) {
      var z = 7 * s, h = 4 * s, tp = [[X - z, Y - h], [X, Y - 2 * h], [X + z, Y - h], [X, Y]];
      fill(c, tp, 'rgb(' + col + ')', 0.55 * a);
      fill(c, [[X - z, Y - h], [X, Y], [X, Y + 2 * h], [X - z, Y + h]], '#10202c', a); fill(c, [[X + z, Y - h], [X, Y], [X, Y + 2 * h], [X + z, Y + h]], '#0a1520', a);
      c.globalAlpha = A * a; c.strokeStyle = 'rgb(' + col + ')'; c.lineWidth = 1.3;
      line(c, [[X - z, Y - h], [X, Y - 2 * h], [X + z, Y - h], [X + z, Y + h], [X, Y + 2 * h], [X - z, Y + h]], 1); c.stroke();
      line(c, [[X - z, Y - h], [X, Y], [X + z, Y - h]]); c.stroke(); line(c, [[X, Y], [X, Y + 2 * h]]); c.stroke();
    };
    var ropes = function (c, X, Y, Y2, r, a) { c.globalAlpha = A * 0.6 * a; c.strokeStyle = '#b9b2e0'; c.lineWidth = 1; line(c, [[X - 5, Y + 3], [X - r, Y2]]); c.stroke(); line(c, [[X + 5, Y + 3], [X + r, Y2]]); c.stroke(); };
    var scan = function (c, X, y0, y1, col, a) { // the scan line: thin, with a short tail
      var g = c.createLinearGradient(X - 34, 0, X, 0); g.addColorStop(0, 'rgba(' + col + ',0)'); g.addColorStop(1, 'rgba(' + col + ',.16)');
      c.globalAlpha = A * a; c.fillStyle = g; c.fillRect(X - 34, y0, 34, y1 - y0); glow(c, [[X, y0], [X, y1]], col, 1.5, a);
    };
    var gate = function (c, i, state, H, a, z) {
      var gap = (stage.W - 2 * M) / 10, k = lim(gap / 62, 0.32, 0.56), X = x(i * 10), Y = smooth(i * 10), hw = 20 * k, col = state ? PK : CY;
      a *= state === 1 ? 0.5 : state === 2 ? 1 : 0.42;
      if (z < 0) { c.globalAlpha = A * 0.35; c.strokeStyle = '#6a5f9a'; c.lineWidth = 1.5; line(c, [[X, Y + 78 * k * 0.72], [X, H - 14]]); c.stroke(); }
      var v = z < 0 ? [[X, Y - 60 * k], [X - hw, Y - 47 * k], [X - hw, Y + 47 * k], [X, Y + 60 * k]] : [[X, Y - 60 * k], [X + hw, Y - 74 * k], [X + hw, Y + 74 * k], [X, Y + 60 * k]];
      glow(c, v, col, z < 0 ? 1.6 : 2.2, a);
    };
    var S = {};
    // downloading: drones bring packets in and set each one down where its 5 percent belong
    S.download = function (c, W, H, calm) {
      for (var n = 3; n >= -1; n--) {
        var k = Math.floor(shown / 5) + n + (n < 0 ? 1 : 0), p = k * 5;
        if (n === 0) continue;
        if (n < 0) { // the one that has just let go climbs away
          var u = (shown - p) / 5;
          if (k < 1 || u > 0.98) continue;
          drone(c, x(p - 2.5) - u * 46, 62 - u * 74, 0.6, -1, -0.2 * u, t, 1 - ease((u - 0.6) / 0.38)); continue;
        }
        if (p > 100) continue;
        var f = 1 - (p - shown) / 15, side = out(f * 1.15), X = mix(W + 60, x(p - 2.5), side), low = ease((f - 0.72) / 0.28), Y = mix(26 + (k % 2) * 13, 62, low);
        X += Math.sin(t * 1.7 + k) * 2; var bob = Math.sin(t * 2.6 + k * 2) * 2;
        ropes(c, X, Y + bob, Y + 27 + bob, 6, 1); packet(c, X, Y + 32 + bob + low * Math.max(0, H - 14 - 62 - 32 - 10), 1.15, 1, k % 2 ? CY : PK);
        drone(c, X, Y + bob, 0.6, low > 0.6 ? 0 : -1, -0.16 * (1 - low), t + k * 0.03);
      }
    };
    // building: the box grows out of 20 parts, each worth 5 percent
    var parts = null;
    var partsOf = function (W, H) {
      var s = 0.52, X = W / 2, w0 = 150 * s, h0 = 120 * s, k = 42 * s, dy = 30 * s, Y = H - 18 - 135 * s, l = X - w0 / 2 - k / 2, r = l + w0, top = Y + dy / 2, p = [], i, j;
      for (j = 2; j >= 0; j--) {
        for (i = 0; i < 4; i++) p.push([[l + w0 * i / 4, top + h0 * j / 3], [l + w0 * (i + 1) / 4, top + h0 * j / 3], [l + w0 * (i + 1) / 4, top + h0 * (j + 1) / 3], [l + w0 * i / 4, top + h0 * (j + 1) / 3]]);
        for (i = 0; i < 2; i++) p.push([[r + k * i / 2, top - dy * i / 2 + h0 * j / 3], [r + k * (i + 1) / 2, top - dy * (i + 1) / 2 + h0 * j / 3], [r + k * (i + 1) / 2, top - dy * (i + 1) / 2 + h0 * (j + 1) / 3], [r + k * i / 2, top - dy * i / 2 + h0 * (j + 1) / 3]]);
      }
      for (i = 0; i < 2; i++) p.push([[l + k + w0 * i / 2, top - dy], [l + k + w0 * (i + 1) / 2, top - dy], [l + w0 * (i + 1) / 2, top], [l + w0 * i / 2, top]]);
      return { W: W, H: H, p: p, mid: p.map(function (q) { return [(q[0][0] + q[2][0]) / 2, (q[0][1] + q[2][1]) / 2]; }), X: X, Y: Y, s: s,
        ghost: [[[l, top], [r, top], [r, top + h0], [l, top + h0]], [[r, top], [r + k, top - dy], [r + k, top - dy + h0], [r, top + h0]], [[l, top], [l + k, top - dy], [r + k, top - dy], [r, top]]] };
    };
    var ghost = function (c, a) { c.setLineDash([4, 5]); c.lineWidth = 1.2; c.strokeStyle = 'rgb(' + CY + ')'; c.globalAlpha = A * a; parts.ghost.forEach(function (g) { line(c, g, 1); c.stroke(); }); c.setLineDash([]); };
    S.build = function (c, W, H) {
      if (!parts || parts.W !== W || parts.H !== H) parts = partsOf(W, H);
      var P = parts, n = Math.floor(shown / 5 + 1e-6), i, j;
      ghost(c, 0.42);
      for (i = 0; i < Math.min(20, n); i++) {
        var col = i > 17 ? PK : CY, fresh = lim(1 - (shown - (i + 1) * 5) / 3, 0, 1);
        fill(c, P.p[i], i > 17 ? '#1d0d33' : '#0b1a26'); if (fresh) fill(c, P.p[i], 'rgb(' + col + ')', 0.5 * fresh);
        c.globalAlpha = A * 0.85; c.strokeStyle = 'rgb(' + col + ')'; c.lineWidth = 1.2; line(c, P.p[i], 1); c.stroke();
      }
      for (j = 3; j >= 0; j--) {
        i = n + j - 1; if (i < 0 || i > 19) continue;
        var f = j ? 1 - ((i + 1) * 5 - shown) / 15 : 1, m = P.mid[i], side = i % 2 ? 1 : -1, sx = side > 0 ? W + 40 : -40, X, Y;
        if (!j) { // on its way back out, empty
          var u = (shown - n * 5) / 5; X = mix(m[0], sx, u * u * 0.6); Y = m[1] - 30 - 46 * ease(u);
          drone(c, X, Y, 0.6, side, side * 0.22 * u, t, 1 - ease((u - 0.55) / 0.4)); continue;
        }
        var go = out(f * 1.1), low = ease((f - 0.7) / 0.3), bob = Math.sin(t * 2.4 + i) * 1.8 * (1 - low);
        X = mix(sx, m[0], go) + Math.sin(t * 1.6 + i) * 2 * (1 - low); Y = mix(44 + (i % 3) * 7, m[1], low) + bob;
        var ox = X - m[0], oy = Y - m[1], q = P.p[i].map(function (v) { return [v[0] + ox, v[1] + oy]; });
        ropes(c, X, Y - 28, Y - 6, 8, 1); fill(c, q, '#0f2632'); glow(c, q, i > 17 ? PK : CY, 1.2, 1, 1);
        drone(c, X, Y - 30, 0.6, low > 0.5 ? 0 : -side, -side * 0.16 * (1 - low), t + i * 0.03);
      }
    };
    // writing: the drone is the tip of the bar and flies through a gate every 10 percent
    S.write = function (c, W, H, calm) {
      var i, X = x(shown), Y = smooth(shown) + (calm ? 0 : Math.sin(t * 2.7) * 1.6), next = Math.floor(shown / 10 + 1e-6) + 1, live = now() - moved < 1500;
      var st = function (k) { return shown >= k * 10 - 0.01 ? 1 : k === next ? 2 : 0; }, pinkNext = function (k) { return st(k) === 1 ? 1 : 0; };
      var each = function (z) {
        for (i = 1; i <= 10; i++) {
          var age = hits[i] ? (now() - hits[i]) / 450 : 9, bright = i === next ? 2.1 : 1 + (age < 1 ? (1 - age) * 1.2 : 0);
          gate(c, i, pinkNext(i), H, Math.min(2.2, bright), z);
        }
      };
      each(-1);
      if (live || calm) { c.globalAlpha = 0.5 * A; glow(c, [[X, Y + 8], [X, H - 14]], CY, 1, calm ? 0.6 : 0.45 + 0.25 * Math.sin(t * 40)); }
      drone(c, X, Y, big(), 1, live ? 0.17 : 0.03, t);
      each(1);
    };
    // checking: a drone draws the scan line over the image, what it has passed is lit
    S.verify = function (c, W, H) {
      var y0 = 42, step = 9, rows = Math.floor((H - 14 - 10 - y0) / step), w0 = W - 2 * M, X = x(shown);
      var strip = function (lit) {
        return pic('v' + lit + W + 'x' + H, w0, rows * step, function (g) {
          for (var i = 0; i * step < w0 - 5; i++) for (var j = 0; j < rows; j++) {
            var r = (Math.sin(i * 12.9898 + j * 78.233) * 43758.5453 % 1 + 1) % 1;
            g.fillStyle = lit ? 'rgba(' + (r > 0.9 ? PK : CY) + ',' + (0.22 + 0.5 * r) + ')' : 'rgba(169,159,208,' + (0.08 + 0.12 * r) + ')';
            g.fillRect(i * step + 1, j * step, step - 3, step - 3);
          }
        });
      };
      var k = stage.k, a = strip(0), b = strip(1), cut = lim(X - M, 0, w0);
      c.globalAlpha = A; c.drawImage(a.cv, M, y0, a.w, a.h);
      if (cut > 0.5) c.drawImage(b.cv, 0, 0, cut * k, b.cv.height, M, y0, cut, b.h);
      scan(c, X, 32, H - 14, CY, 0.95);
      drone(c, X, 22 + Math.sin(t * 2.5) * 1.5, 0.7, 1, 0.08, t);
    };
    // no percentage known: work around the box that has no beginning and no end, and an empty bar
    var unknown = function (c, W, H, calm) {
      var s = 0.42, X = W / 2, Y = H - 18 - 135 * s, live = calm || now() - heard < 6000, g = t * 0.9, i;
      var ring = function (front) {
        for (i = 0; i < 2; i++) {
          var a = g + i * 3.1416, f = Math.sin(a) > 0;
          if (f !== front) continue;
          drone(c, X + Math.cos(a) * Math.min(W * 0.32, 118), Y + 14 + Math.sin(a) * 15 + Math.sin(t * 2.4 + i) * 2, 0.68, -Math.sin(a), -Math.sin(a) * 0.12, t);
        }
      };
      if (kind === 'download' && live) {
        kiste(c, X, Y, s, 0.62);
        for (i = 0; i < 2; i++) { // brought to the box and dropped in, over and over
          var u = ((t * 0.32 + i * 0.5) % 1), side = i ? 1 : -1, near = ease(u / 0.55), away = ease((u - 0.68) / 0.32), px = X + side * mix(mix(W * 0.5 + 40, 0, near), W * 0.5 + 40, away), py = 22 + Math.sin(t * 2 + i) * 2, fall = lim((u - 0.55) / 0.13, 0, 1);
          if (fall < 1) { if (!fall) ropes(c, px, py, py + 19, 5, 1); A *= 1 - fall * 0.9; packet(c, X * (fall ? 1 : 0) + px * (fall ? 0 : 1), py + 24 + fall * fall * 26, 0.95, 1, i ? PK : CY); A = 1; }
          drone(c, px, py, 0.6, away > 0 ? side : near < 0.95 ? -side : 0, (away > 0 ? side : -side) * 0.14 * (near < 0.95 || away > 0 ? 1 : 0), t);
        }
        return;
      }
      ring(false);
      if (kind === 'build') { if (!parts || parts.W !== W || parts.H !== H) parts = partsOf(W, H); ghost(c, 0.55); } else kiste(c, X, Y, s, 0, null, 0.85);
      if (kind === 'verify') scan(c, X + Math.sin(t * 1.3) * 56, Y - 14, H - 15, CY, 0.9);
      ring(true);
    };
    var finish = function (c, W, H, calm) {
      var s = 0.46, X = W / 2, Y = H - 18 - 135 * s, auf = calm ? 1 : lim(out((mt - 0.15) / 0.45) * 1.08 - 0.08 * ease((mt - 0.5) / 0.3), 0, 1.05), k = calm ? 9 : mt;
      var fly = function (inside) {
        for (var n = 0; n < 10; n++) {
          var g = k - 0.35 - n * 0.16, dir = n % 2 ? 1 : -1, home = n < 4;
          if (g < 0 || (g < 0.28) !== inside) continue;
          if (home) { // four stay and settle on the floor beside the box
            var hx = X + dir * (64 + 40 * (n >> 1)), l = ease(g / 2.4), hy = mix(Y + 4, H - 24, l) - Math.sin(l * 3.1416) * 62;
            drone(c, mix(X, hx, l), hy, 0.5, l < 0.95 ? dir : 0, l < 1 ? dir * 0.2 * Math.sin(l * 3.1416) : 0, l < 1 ? t : 0); continue;
          }
          var X2 = X + dir * g * g * (60 + n * 13) + dir * g * 26, Y2 = Y + 4 - out(g / 0.7) * (34 + n * 3) - g * 7;
          if (X2 < -30 || X2 > W + 30) continue;
          drone(c, X2, Y2, 0.5, dir, dir * Math.min(0.42, g * 0.3), t);
        }
      };
      kiste(c, X, Y, s, auf, function () { fly(true); }); fly(false);
      return k < 6;
    };
    var crash = function (c, W, H, calm) {
      var X = fx == null ? W / 2 : fx, k = calm ? 9 : mt, floor = H - 27, h = Math.max(4, floor - fy), T = Math.sqrt(h / 210), y, tilt = 0.3;
      if (k < T) { y = fy + 210 * k * k; tilt = Math.sin(k * 17) * 0.3 + 0.3 * k / T; }
      else { var b = k - T; y = floor - (b < 0.36 ? Math.sin(b / 0.36 * 3.1416) * 13 : 0); tilt = b < 0.36 ? 0.3 + Math.sin(b / 0.36 * 3.1416) * 0.25 : 0.3; }
      // a few puffs, thinner and thinner, until it is quiet
      var puff = pic('puff', 40, 40, function (g) { var r = g.createRadialGradient(20, 20, 0, 20, 20, 20); r.addColorStop(0, 'rgba(176,166,206,.75)'); r.addColorStop(0.55, 'rgba(130,120,165,.34)'); r.addColorStop(1, 'rgba(110,100,150,0)'); g.fillStyle = r; g.fillRect(0, 0, 40, 40); });
      var smoke = function (from, to) {
        for (var n = from; n < to; n++) {
          var born = n * 0.33, q = (calm ? 1.1 + n * 0.33 : k) - born, life = 2.2;
          if (calm && n > 2) return;
          if (q < 0 || q > life) continue;
          var u = q / life, size = 9 + 30 * u, py = (born < T && !calm ? Math.min(y, fy + 210 * born * born) : floor) - 8 - u * 58, px = X + 3 + Math.sin(n * 2.1 + u * 3) * (4 + 11 * u);
          c.globalAlpha = 0.95 * (1 - u) * Math.min(1, u * 8) * (1 - n / 22); c.drawImage(puff.cv, px - size / 2, py - size / 2, size, size);
        }
      };
      smoke(0, 16);
      drone(c, X, y, big(), 1, tilt, t, 1, true);
      return k < 8;
    };

    var it = {
      tick: function (dt) {
        var W = stage.W, H = stage.H, calm = mq.matches, more = true;
        if (!W || mode === 'idle' || !root.isConnected) return false;
        t += dt; kt += dt; mt += dt;
        var c = stage.begin();
        if (mode === 'run' && pct != null) {
          // the picture follows the real number and never runs ahead of it
          var was = shown;
          shown = calm || pct < shown ? pct : shown + (pct - shown) * Math.min(1, dt * 7);
          if (pct - shown < 0.02) shown = pct;
          for (var i = Math.floor(was / 10 + 1e-6) + 1; i <= shown / 10 + 1e-6; i++) hits[i] = now();
        } else if (mode === 'done') shown = 100;
        barTo(mode !== 'done' && pct == null ? 0 : shown);
        // the scan line of the page's background, once every seven seconds
        if (!calm && mode === 'run') { var sy = (t / 7 % 1) * H; c.globalAlpha = 0.07; c.fillStyle = 'rgb(' + CY + ')'; c.fillRect(0, sy, W, 1); c.globalAlpha = 0.025; c.fillRect(0, sy - 16, W, 16); }
        A = calm ? 1 : ease(kt / 0.35);
        if (mode === 'done') { A = 1; more = finish(c, W, H, calm); }
        else if (mode === 'fail') { A = 1; more = crash(c, W, H, calm); }
        else if (pct == null) {
          unknown(c, W, H, calm); A = 1;
          // back and forth, so that nobody takes it for a percentage
          var gx = mix(M + 14, W - M - 14, calm ? 0.5 : (1 - Math.cos(t * 1.5)) / 2);
          c.globalAlpha = 0.85; c.strokeStyle = 'rgb(' + CY + ')'; c.lineWidth = 2; line(c, [[gx - 11, H - 7], [gx + 11, H - 7]]); c.stroke();
        } else { S[kind](c, W, H, calm); if (kind === 'write') { fx = x(shown); fy = smooth(shown); } else if (kind === 'verify') { fx = x(shown); fy = 22; } else { fx = x(shown); fy = 40; } }
        if (pct == null && mode === 'run') { fx = null; fy = 40; }
        A = 1;
        return more && !calm && view;
      },
      plain: function () { root.classList.add('nx-plain'); if (stage) stage.cv.style.display = 'none'; stage = null; barTo(pct == null ? 0 : mode === 'done' ? 100 : pct); },
    };
    S.wait = S.write;            // waiting with a known percentage: the bar's own flight
    var kick = function () {
      if (!stage || d.hidden) { barTo(mode === 'done' ? 100 : pct == null ? 0 : pct); if (!stage) return; }
      if (mq.matches || !view) still(it); else wake(it);
    };
    var go = function (m) {
      mode = m; mt = 0; root.hidden = m === 'idle'; root.dataset.mode = m; claim(m === 'run');
      root.classList.toggle('nx-unk', m === 'run' && pct == null); count(m === 'run' && pct == null);
    };
    var say = function (s, role) {
      if (s != null && own) put(eText, String(s));
      if (role) eText.setAttribute('role', role); else eText.removeAttribute('role');
    };
    try { stage = new Stage(root.querySelector('.nx-stage'), 'nx-cv', function () { root.classList.toggle('nx-slim', root.clientWidth < 400); if (stage && mode !== 'idle') kick(); }); if (w.IntersectionObserver) new IntersectionObserver(function (e) { view = e[e.length - 1].isIntersecting; if (view && mode !== 'idle') kick(); }).observe(root); } catch (e) { it.plain(); }

    var drawn = '', hide = function () { pct = null; shown = 0; go('idle'); };
    return {
      el: root,
      // {step: "Schritt 2/5", percent: 0..100 or null, text, kind: download | build | write | verify | wait}
      // or as progress.js says it: {step: {n, of, name}, frac: 0..1 or null, text, art: laden | bauen | schreiben | pruefen}
      set: function (s) {
        s = s || {};
        var v = s.frac != null ? s.frac * 100 : s.percent, st = s.step && s.step.n ? L.step + ' ' + s.step.n + '/' + s.step.of + (s.step.name ? ': ' + s.step.name : '') : s.step;
        var p = v == null || !isFinite(v) ? null : lim(+v, 0, 100), k = s.kind || ART[s.art] || (s.text != null ? kindOf(s.text) : kind), fresh = mode !== 'run';
        if (!S[k]) k = 'wait';
        heard = now();
        if (fresh) { shown = 0; hits = {}; fx = null; }
        if (fresh || k !== kind) { kt = 0; hits = {}; }
        if (fresh || (p == null) !== (pct == null)) began = now();
        if (p !== pct) moved = heard;
        if (p != null && (pct == null || p < shown)) { shown = Math.min(shown, p); hits = {}; }
        kind = k;
        var unk = (p == null) !== (pct == null); pct = p;
        if (fresh || unk) go('run');
        say(s.text);
        if (s.step !== undefined || fresh) put(eStep, st || '');
        number();
        if (p == null) eBar.removeAttribute('aria-valuenow'); else if (eBar.getAttribute('aria-valuenow') !== String(Math.floor(p))) eBar.setAttribute('aria-valuenow', Math.floor(p));
        if (stage && fresh) stage.fit();
        var key = kind + (p == null ? 'x' : Math.floor(p));
        if (mq.matches || !stage || d.hidden) { if (key !== drawn || fresh) kick(); } else kick();
        drawn = key;
      },
      done: function (text) { pct = 100; eBar.setAttribute('aria-valuenow', 100); go('done'); say(text == null ? L.done : text, 'status'); put(eStep, ''); number(); if (stage) stage.fit(); kick(); },
      fail: function (text) { var p = pct; go('fail'); if (p == null) shown = 0; say(text == null ? L.fail : text, 'alert'); number(); if (stage) stage.fit(); kick(); },
      reset: hide, hide: hide,
    };
  };

  w.Neon = { TXT: TXT, betaSwitch: betaSwitch, progress: progress, kindOf: kindOf, stats: stats };
})();
