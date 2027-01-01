# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""seite.py - die Geräteseite der App im Browser in Handygröße, bedient wie von einem Menschen (tippen, auswählen, warten)."""
import re, time
from playwright.sync_api import sync_playwright

class Seite:
    """key: air, vrx, nexus, p1v, p1a, p1o; knopf: der zum Verbinden."""
    def __init__(self, pw, app, lang='en', breite=412, hoehe=915):
        self.b = pw.chromium.launch(); self.c = self.b.new_context(viewport=dict(width=breite, height=hoehe), device_scale_factor=2, has_touch=True, is_mobile=True, service_workers='block'); self.fehler = []; self.fremd = []; self.lang = lang
        self.auf(app)
    def auf(self, app):
        """Neu öffnen, auch nach einem Neustart der App."""
        self.app = app; self.s = self.c.new_page(); s = self.s; s.on('pageerror', lambda e: self.fehler.append(str(e))); s.on('dialog', lambda d: d.accept())
        s.on('request', lambda r: None if r.url.startswith((app.basis, 'data:', 'blob:')) else self.fremd.append(r.url))
        s.goto(re.sub(r'lang=\w+', 'lang=' + self.lang, app.geraete)); s.wait_for_selector('#unit-model option', state='attached', timeout=60000); self.bis('window.patcherBusy && !window.patcherBusy()')
    def zu(self): self.s.close(run_before_unload=False)
    def ende(self): self.b.close()
    def text(self, q): return self.s.inner_text(q)
    def beta(self):
        if not self.s.is_checked('#beta-on'): self.s.evaluate("document.getElementById('beta-on').click()"); self.ja(); self.ruhe()
    def geraet(self, wert): self.s.wait_for_selector(f'#unit-model option[value="{wert}"]', state='attached', timeout=60000); self.s.select_option('#unit-model', wert); self.s.wait_for_timeout(400)
    def ja(self, frist=120, haken=True):
        """Beantwortet die Frage mit Ja; gibt ihren Text zurück."""
        s = self.s; s.wait_for_selector('#ask[open]', timeout=frist * 1000); t = s.inner_text('#ask')
        if haken and s.locator('#ask input[type=checkbox]').count(): s.locator('#ask input[type=checkbox]').first.tap()
        s.tap('#ask-yes'); s.wait_for_timeout(200); return t
    def nein(self): self.s.wait_for_selector('#ask[open]'); self.s.tap('#ask-no')
    def waehle(self, nr=0, frist=30):
        """In der Liste der App auf ein Gerät tippen; Android fragt, das Modell erlaubt."""
        s = self.s; s.locator('dialog.pick .unitpick').nth(nr).tap(timeout=frist * 1000); s.wait_for_selector('dialog.pick', state='detached', timeout=30000)
    def ruhe(self, frist=400): self.s.wait_for_timeout(300); self.bis('!window.patcherBusy()', frist); self.s.wait_for_timeout(300)
    def warte(self, q, muster, frist=120):
        ende = time.time() + frist
        while time.time() < ende:
            t = self.text(q)
            if re.search(muster, t, re.I): return t
            self.s.wait_for_timeout(40)
        raise TimeoutError(f'{muster} kam nicht: {t}')
    def bis(self, js, frist=60):
        """Wie wait_for_function, das die Inhaltsregeln der Seite (CSP) nicht zulassen."""
        ende = time.time() + frist
        while time.time() < ende:
            if self.s.evaluate(js): return
            self.s.wait_for_timeout(60)
        raise TimeoutError(js)
    def bild(self, p): self.s.screenshot(path=p, full_page=True)
