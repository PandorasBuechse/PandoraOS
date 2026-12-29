/* PandoraOS-Webseite: YouTube-Videos. Bis zum Klick ist nur ein eigenes Vorschaubild da, nichts kommt von YouTube.
   Ein Klick setzt den Player an die Stelle des Bildes. Ohne JavaScript und mit Strg/Mittelklick öffnet sich YouTube. */
(function () {
  'use strict';
  var d = document, de = d.documentElement.lang === 'de';
  if (d.documentElement.classList.contains('ruhe')) d.querySelectorAll('img.yt-p').forEach(function (i) { i.src = i.getAttribute('src').replace('play.svg', 'play-ruhe.svg'); });
  d.addEventListener('click', function (e) {
    var a = e.target.closest && e.target.closest('a[data-yt]');
    if (!a || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
    if (!/^[\w-]{11}$/.test(a.dataset.yt)) return;
    e.preventDefault();
    var box = d.createElement('div'), f = d.createElement('iframe');
    box.className = 'yt-f';
    f.src = 'https://www.youtube-nocookie.com/embed/' + a.dataset.yt + '?autoplay=1&rel=0&playsinline=1&start=' + (parseInt(a.dataset.t, 10) || 0) +
      (de ? '&hl=de' : '&hl=en') + (a.dataset.cc ? '&cc_load_policy=1&cc_lang_pref=de' : '');
    f.title = a.getAttribute('aria-label') || 'YouTube';
    f.allow = 'autoplay; encrypted-media; picture-in-picture; fullscreen';
    f.allowFullscreen = true;
    f.referrerPolicy = 'strict-origin-when-cross-origin';
    box.appendChild(f);
    a.replaceWith(box);
    f.focus({ preventScroll: true });
  });
})();
