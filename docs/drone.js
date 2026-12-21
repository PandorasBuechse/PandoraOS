/* PandoraOS-Webseite: eine Drohne aus der Büchse, die dem Mauszeiger folgt.
   Nur Optik und nur mit Maus: nicht auf dem Handy, nicht bei reduzierter Bewegung.
   Canvas 2D, keine Bibliothek, keine Verbindung nach außen, speichert nichts.
   Bleibt die Maus 12 s stehen oder verlässt sie das Fenster, fliegt die Drohne zurück.
   Esc oder ein Klick auf die kleine Büchse oben schickt sie zurück oder holt sie wieder. */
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
  var lid = function (on) { var i = icon(); if (i) i.classList.toggle('pb-go', on); };

  var resize = function () {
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
  var recall = function () { if (state === 'fly' || state === 'up') { state = 'back'; since = 0; } };
  var stop = function () {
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
      fly(ptr.x + 52 * side, ptr.y + 44 * up + bob, dt, 26, 7.2, 5200);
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
  var toggle = function () { off = !off; if (off) recall(); else { first = 1; state === 'back' ? state = 'fly' : launch(); } };
  addEventListener('keydown', function (e) { if (e.key === 'Escape' && !off && state !== 'home') toggle(); });
  root.addEventListener('pointerleave', function (e) { if (e.pointerType === 'mouse') recall(); });
  addEventListener('blur', recall);
  addEventListener('resize', resize);
  resize();
  d.body.appendChild(cv);
  w.__pbDrone = function () { return { state: state, x: p.x, y: p.y, scale: scale, raf: !!raf }; };   // for tests
})();
