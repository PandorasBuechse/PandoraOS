// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The pages are written in German and stay hidden until their script has put them into the
// chosen language (:root:not(.ready), .unit on the phone's page for the cable). The list of
// languages is there from the start and works before, and without, that script: this file
// stands right behind it. Should the script fail after the page is translated, show the page
// anyway; before that, never the German words, but one line in the chosen language.
// A file of its own: the app's content rules allow no script inside the page.
{
  const root = document.documentElement, sel = document.getElementById('lang');
  const SLOW = {
    en: 'Loading takes too long. Please close it and open it again.',
    de: 'Das Laden dauert zu lange. Bitte schließen und neu öffnen.',
    es: 'La carga tarda demasiado. Cierra y vuelve a abrir.',
    it: 'Il caricamento dura troppo. Chiudi e riapri.',
    fr: 'Le chargement prend trop de temps. Ferme puis rouvre.',
    zh: '加载时间过长。请关闭后重新打开。',
    ja: '読み込みに時間がかかりすぎています。いったん閉じて、開き直してください。',
  };
  const asked = new URLSearchParams(location.search).get('lang');
  const lang = Object.hasOwn(SLOW, asked ?? '') ? asked : 'en';
  root.lang = lang === 'zh' ? 'zh-CN' : lang;
  sel.value = lang;
  sel.onchange = async () => { // until app.js or handy.js puts its own here
    const to = sel.value;
    await fetch('/api/lang', { method: 'POST', headers: { 'X-Token': location.hash.slice(1), 'Content-Type': 'application/json' }, body: JSON.stringify({ lang: to }) }).catch(() => {});
    location.href = `${location.pathname}?lang=${to}${location.hash}`;
  };
  // counted from the load event: a slow PC or phone is not a failure
  addEventListener('load', () => setTimeout(() => {
    if (root.dataset.translated) { root.classList.add('ready', 'unit'); return; }
    const p = document.createElement('p');
    p.id = 'slow'; p.textContent = SLOW[lang];
    p.style.cssText = 'visibility:visible;position:fixed;left:16px;right:16px;top:60%;text-align:center';
    document.body.append(p);
    const t = setInterval(() => { if (root.dataset.translated) { clearInterval(t); p.remove(); } }, 200);
  }, 8000));
}
