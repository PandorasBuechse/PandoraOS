/* PandoraOS website: the start screen of the day. At Christmas, New Year,
   Easter, Halloween, the 4th of July and Thanksgiving the quads write that
   day's greeting, on the same days as on the VRX (PandoraOS 1.12). By the
   visitor's own date; ?season=halloween (or none) shows one of them. */
(function () {
  var v = document.getElementById('start');
  if (!v) return;
  function day(d) { return Math.round(Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) / 864e5); }
  function easter(y) {
    var a = y % 19, b = Math.floor(y / 100), c = y % 100, d = Math.floor(b / 4), e = b % 4, f = Math.floor((b + 8) / 25),
        g = Math.floor((b - f + 1) / 3), h = (19 * a + b - d - g + 15) % 30, i = Math.floor(c / 4), k = c % 4,
        l = (32 + 2 * e + 2 * i - h - k) % 7, m = Math.floor((a + 11 * h + 22 * l) / 451), n = h + l - 7 * m + 114;
    return new Date(y, Math.floor(n / 31) - 1, n % 31 + 1);
  }
  function thanksgiving(y) { var first = new Date(y, 10, 1); return new Date(y, 10, 1 + (4 - first.getDay() + 7) % 7 + 21); }
  function season(now) {
    var y = now.getFullYear(), md = (now.getMonth() + 1) * 100 + now.getDate(), n = day(now);
    if (md >= 1201 && md <= 1226) return 'christmas';
    if (md >= 1227) return 'newyear-' + (y + 1);
    if (md <= 106) return 'newyear-' + y;
    var e = day(easter(y));
    if (n >= e - 13 && n <= e + 1) return 'easter';
    if (md >= 1017 && md <= 1101) return 'halloween';
    if (md >= 630 && md <= 706) return 'july4';
    var t = day(thanksgiving(y));
    if (n >= t - 6 && n <= t + 3) return 'thanksgiving';
    return '';
  }
  var q = (location.search.match(/[?&]season=([a-z0-9-]+)/) || [])[1];
  var s = q === 'none' ? '' : q === 'newyear' ? 'newyear-' + (new Date().getFullYear() + (new Date().getMonth() === 11 ? 1 : 0))
        : /^(christmas|newyear-\d{4}|easter|halloween|july4|thanksgiving)$/.test(q || '') ? q : season(new Date());
  if (!s) return;
  var base = v.getAttribute('data-media') || 'media/', normal = v.getAttribute('src'), poster = v.getAttribute('poster');
  v.addEventListener('error', function back() {   /* not there (a year not made yet): the normal one */
    v.removeEventListener('error', back, true);
    v.poster = poster; v.src = normal;
  }, true);
  v.poster = base + 'start-' + s + '.jpg';
  v.src = base + 'start-' + s + '.mp4';
})();
