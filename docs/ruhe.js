/* PandoraOS-Webseite: der Knopf „Animationen aus“ oben. Ist er gedrückt, gibt es kein Drohnenspiel, keinen Ton und
   keine Bewegung, und Videos starten erst beim Klick. Die Wahl steht nur im Browser (localStorage), nichts wird gesendet.
   Muss vor den anderen Skripten laufen: sie fragen alle nach „weniger Bewegung“ und bekommen hier ein Ja. */
(function () {
  'use strict';
  var d = document, w = window, root = d.documentElement, KEY = 'pandora-ruhe', de = root.lang === 'de', ruhe = false;
  try { ruhe = localStorage.getItem(KEY) === '1'; } catch (e) {}
  if (ruhe) {
    root.classList.add('ruhe');
    var alt = w.matchMedia;
    if (alt) w.matchMedia = function (q) {
      return /prefers-reduced-motion:\s*reduce/.test(q)
        ? { matches: true, media: q, addEventListener: function () {}, removeEventListener: function () {}, addListener: function () {}, removeListener: function () {} }
        : alt.call(w, q);
    };
  }
  d.addEventListener('DOMContentLoaded', function () {
    var nav = d.querySelector('header .nav');
    if (!nav) return;
    var b = d.createElement('button');
    b.type = 'button'; b.className = 'an-k';
    b.textContent = de ? (ruhe ? 'Animationen an' : 'Animationen aus') : (ruhe ? 'Animations on' : 'Animations off');
    b.title = de ? (ruhe ? 'Drohnenspiel, Bewegung und Videovorschau wieder einschalten' : 'Kein Drohnenspiel, kein Ton, keine Bewegung. Videos starten erst beim Klick.')
                 : (ruhe ? 'Turn the drone game, motion and video previews back on' : 'No drone game, no sound, no motion. Videos only start when you click.');
    b.addEventListener('click', function () {
      try { if (ruhe) localStorage.removeItem(KEY); else localStorage.setItem(KEY, '1'); } catch (e) { return; }
      location.reload();
    });
    var logo = nav.querySelector('.logo');
    nav.insertBefore(b, logo ? logo.nextSibling : null);
  });
})();
