/* PandoraOS-Webseite: Kacheln oben. Kleine Videos laufen, solange man sie sieht, große erst unter der Maus.
   Sprungziele in zugeklappten Bereichen öffnet beta.js. */
(function () {
  'use strict';
  var d = document;
  if (!window.matchMedia || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  var play = function (v) { var p = v.play(); if (p && p.catch) p.catch(function () {}); };
  d.querySelectorAll('video[data-kz]').forEach(function (v) {
    v.addEventListener('playing', function () { v.classList.add('on'); });
  });
  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (e) { if (e.isIntersecting) play(e.target); else e.target.pause(); });
    });
    d.querySelectorAll('video[data-kz=see]').forEach(function (v) { io.observe(v); });
  }
  d.querySelectorAll('video[data-kz=hover]').forEach(function (v) {
    var a = v.closest('a'), stop = function () { v.pause(); v.classList.remove('on'); };
    a.addEventListener('pointerenter', function (e) { if (e.pointerType === 'mouse') play(v); });
    a.addEventListener('focus', function () { if (a.matches(':focus-visible')) play(v); });
    a.addEventListener('pointerleave', stop); a.addEventListener('blur', stop);
  });
})();
