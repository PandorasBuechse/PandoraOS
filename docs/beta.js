/* PandoraOS-Webseite: die Büchse über dem Beta-Bereich, dieselbe wie der Beta-Schalter im Patcher
   (dort neon.js, Zeichnung und Bewegung von da übernommen). Auf- und zuklappen macht der Browser über
   <details>, hier ist nur das Bild. Ohne dieses Skript steht dort eine gezeichnete Büchse aus dem HTML.
   Höchstens 30 Bilder/s, Ruhe außerhalb des Sichtfelds und sobald die Drohnen sitzen. Wird es zu teuer,
   erst 15 Bilder/s, dann ganz aus. Keine Bibliothek, keine Verbindung nach außen. */
(function () {
  'use strict';
  var d = document, w = window, TAU = 6.28319;
  var CY = '25,245,211', PK = '255,43,214', RD = '255,77,106';
  var now = function () { return performance.now(); };
  var lim = function (v, a, b) { return v < a ? a : v > b ? b : v; };
  var ease = function (k) { k = lim(k, 0, 1); return k * k * (3 - 2 * k); };
  var out = function (k) { return 1 - Math.pow(1 - lim(k, 0, 1), 3); };
  var mix = function (a, b, k) { return a + (b - a) * k; };
  var dpr = function () { return lim(w.devicePixelRatio || 1, 1, 2); };
  var mq = w.matchMedia ? matchMedia('(prefers-reduced-motion: reduce)') : { matches: false };
  var make = function (tag, cls, parent) { var e = d.createElement(tag); if (cls) e.className = cls; if (parent) parent.appendChild(e); return e; };

  // ------------------------------------------------------------------ loop --
  // One loop for everything here. Each item: tick(dt) draws and says whether it wants another picture.
  var items = [], raf = 0, last = 0, gap = 31, cost = 0, late = 0, seen = 0, off = false;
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
    cost += (ms - cost) * 0.06;
    // too dear for this machine: half the pictures, then none at all
    if (++seen > 30 && cost > 7) {
      if (gap < 60) { gap = 63; seen = 0; } else { off = true; items.slice().forEach(function (x) { drop(x); }); return; }
    }
    // pictures come late: the page has other work, so ask for fewer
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

  // --------------------------------------------------------------- the box --
  var box = function (root) {
    var btn = root.querySelector('summary'), sw = root.querySelector('.nx-sw'), on = false, stage = null;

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
      plain: function () { root.classList.remove('nx-live'); if (stage) stage.cv.style.display = 'none'; clearTimeout(peepTimer); stage = null; },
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
        if (stage && !on && view && !d.hidden && !mq.matches) { peep = 0; kick(); }
        if (stage) plan();
      }, 6500);
    };
    try {
      stage = new Stage(sw, 'nx-cv', function () { if (stage) kick(); });
      root.classList.add('nx-live');
      kick(); plan();
      if (w.IntersectionObserver) new IntersectionObserver(function (e) { view = e[e.length - 1].isIntersecting; if (view) kick(); }).observe(sw);
    } catch (e) { it.plain(); }
    var hov = function (v) { return function () { hover = v; kick(); }; };
    btn.addEventListener('pointerenter', hov(true)); btn.addEventListener('pointerleave', hov(false));
    btn.addEventListener('focus', hov(true)); btn.addEventListener('blur', hov(false));
    var turn = function () {
      if (root.open === on) return;
      if (on) root.classList.add('nx-been');   // "closed again" instead of "closed"
      on = root.open; since = 0; peep = -1; kick();
    };
    root.addEventListener('toggle', turn);
    turn();
  };
  var root = d.querySelector('details.nx-beta');
  if (!root) return;

  // #beta and every other anchor in a closed box opens it, the long version further down too. New browsers do that alone, older ones do not.
  var visit = function () {
    var id = location.hash.slice(1), t = id && d.getElementById(id), shut = false, e;
    for (e = t; e; e = e.parentElement) if (e.tagName === 'DETAILS' && !e.open) { e.open = true; shut = true; }
    if (id === 'beta-lang') { e = t.querySelector('details'); if (e) e.open = true; }
    if (shut) t.scrollIntoView();
  };
  addEventListener('hashchange', visit);
  // the same link once more after closing it again: no hashchange then
  d.addEventListener('click', function (e) {
    var a = e.target.closest && e.target.closest('a[href^="#"]');
    if (a && a.getAttribute('href') === location.hash) visit();
  });
  visit();
  try { box(root); } catch (e) { root.classList.remove('nx-live'); }
})();
