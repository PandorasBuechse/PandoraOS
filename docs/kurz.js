/* PandoraOS-Webseite: Videos. Keines startet von selbst und keines wird vorher geladen.
   Mit der Maus laufen sie, solange der Zeiger darauf steht. Auf dem Handy, mit der Tastatur und bei „Animationen aus“ per Klick.
   Sprungziele in zugeklappten Bereichen öffnet beta.js. */
(function () {
  'use strict';
  var d = document, de = d.documentElement.lang === 'de';
  var ruhe = !!(window.matchMedia && matchMedia('(prefers-reduced-motion: reduce)').matches);
  var play = function (v) { var p = v.play(); if (p && p.catch) p.catch(function () {}); };

  // 1. Kacheln oben: Vorschau unter der Maus, der Klick führt zum Abschnitt.
  if (!ruhe) d.querySelectorAll('video[data-kz],#start').forEach(function (v) {
    var a = v.closest('a'), stop = function () { v.pause(); v.classList.remove('on'); };
    if (!a) return;
    v.addEventListener('playing', function () { v.classList.add('on'); });
    a.addEventListener('pointerenter', function (e) { if (e.pointerType === 'mouse') play(v); });
    a.addEventListener('focus', function () { if (a.matches(':focus-visible')) play(v); });
    a.addEventListener('pointerleave', stop); a.addEventListener('blur', stop);
  });

  // 2. Videos in den Abschnitten, mit einem Abspielzeichen.
  d.querySelectorAll('video.lazyvid').forEach(function (v) {
    var k = d.createElement('span'), z = d.createElement('i'), maus = false;
    k.className = 'vk'; z.className = 'vk-p'; z.setAttribute('aria-hidden', 'true');
    v.parentNode.insertBefore(k, v); k.appendChild(v); k.appendChild(z);
    k.tabIndex = 0; k.setAttribute('role', 'button');
    k.setAttribute('aria-label', (de ? 'Video abspielen oder anhalten' : 'Play or pause video') + (v.getAttribute('aria-label') ? ': ' + v.getAttribute('aria-label') : ''));
    v.addEventListener('play', function () { k.classList.add('an'); });
    v.addEventListener('pause', function () { k.classList.remove('an'); });
    var um = function () { if (v.paused) play(v); else v.pause(); };
    if (!ruhe) {
      k.addEventListener('pointerenter', function (e) { if (e.pointerType === 'mouse') { maus = true; play(v); } });
      k.addEventListener('pointerleave', function (e) { if (e.pointerType === 'mouse') { maus = false; v.pause(); } });
    }
    k.addEventListener('click', function () { if (!maus) um(); });
    k.addEventListener('keydown', function (e) { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); um(); } });
  });

  // Knopf nach oben: neben dem Punktestand des Drohnenspiels, auf schmalen Schirmen unten rechts.
  var o = d.createElement('button'), kopf = d.querySelector('header'), warte = false;
  o.type = 'button'; o.className = 'obn'; o.setAttribute('aria-label', de ? 'Ganz nach oben' : 'Back to top');
  o.innerHTML = '<svg viewBox="0 0 34 30" width="34" height="30" aria-hidden="true"><g fill="none" stroke-width="1.8" stroke-linecap="round">' +
    '<path d="M11 7l6 3 6-3" stroke="#19f5d3"/><rect x="14" y="8.500" width="6" height="4" fill="#0d2330" stroke="#19f5d3"/>' +
    '<ellipse class="obn-r" cx="9" cy="5.500" rx="6" ry="1.700" stroke="#ff2bd6"/><ellipse class="obn-r" cx="25" cy="5.500" rx="6" ry="1.700" stroke="#ff2bd6"/>' +
    '<path d="M17 27V17M12 21.500l5-5 5 5" stroke="#fff" stroke-width="2.600"/></g></svg><span>' + (de ? 'Nach oben' : 'To top') + '</span>';
  o.addEventListener('click', function () { scrollTo({ top: 0, behavior: ruhe ? 'auto' : 'smooth' }); o.blur(); });
  d.body.appendChild(o);
  var lage = function () {
    warte = false;
    o.classList.toggle('on', scrollY > 700);
    if (innerWidth <= 760) { o.style.left = o.style.top = ''; return; }
    var p = d.querySelector('.pb-score.on'), r = p && p.getBoundingClientRect();
    o.style.top = (Math.max(0, kopf ? kopf.getBoundingClientRect().bottom : 0) + 10) + 'px';
    o.style.left = Math.round(Math.max(innerWidth / 2 + 200, r ? r.right + 12 : 0)) + 'px';
  };
  addEventListener('scroll', function () { if (!warte) { warte = true; requestAnimationFrame(lage); } }, { passive: true });
  addEventListener('resize', lage); lage();

  // 3. Was aus dem Bild scrollt, hält an.
  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (es) { es.forEach(function (e) { if (!e.isIntersecting) e.target.pause(); }); });
    d.querySelectorAll('video.lazyvid,video[data-kz],#start').forEach(function (v) { io.observe(v); });
  }
})();
