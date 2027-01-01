#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The viewers' page in a real browser (Chromium, headless, muted): does it play?
   go build -o ZM ./tools/zuschauer-messung; python3 tools/test_seite_zuschauer.py ZM [bild.png]"""
import subprocess, sys, time
from playwright.sync_api import sync_playwright

fehler = 0
def soll(ok, was):
    global fehler
    fehler += not ok
    print('ok  ' if ok else 'FEHLT', was)

def spielt(s):   # not wait_for_function: the page's CSP forbids its eval, and stays that way
    for _ in range(150):
        if s.evaluate("document.getElementById('v').currentTime") > 0.1: return
        s.wait_for_timeout(100)
    soll(False, 'plays within 15 s')

zm = subprocess.Popen([sys.argv[1], '-seite', '40s'], stdout=subprocess.PIPE, text=True)
url = zm.stdout.readline().strip()
base, code = url.split('?c=')
try:
    with sync_playwright() as p:
        b = p.chromium.launch(headless=True, args=['--mute-audio'])
        texte = {}
        for l in ('en', 'de', 'es', 'it', 'fr', 'zh', 'ja'):
            c = b.new_context(locale=l); s = c.new_page(); s.goto(base)
            texte[l] = s.inner_text('#tt'); c.close()
        soll(len(set(texte.values())) == 7, f'door in 7 languages: {texte}')
        c = b.new_context(locale='de-DE', viewport={'width': 390, 'height': 700}); s = c.new_page()
        logs = []; s.on('console', lambda m: logs.append(m.text)); s.on('pageerror', lambda e: logs.append(str(e)))
        s.goto(base); s.fill('#c', '000000' if code != '000000' else '000001'); s.click('#tb')
        soll('Falscher Code' in s.inner_text('#tm'), 'wrong code said: ' + s.inner_text('#tm'))
        s.fill('#c', code); t0 = time.time(); s.click('#tb')
        spielt(s)
        print('     first picture after %.1f s' % (time.time() - t0))
        c2 = b.new_context(locale='en-US'); s2 = c2.new_page(); s2.goto(url)      # the QR code's way
        soll(s2.url == base, 'the code is gone from the address')
        spielt(s2)
        mess = '''() => { const v = document.getElementById('v'), q = v.getVideoPlaybackQuality();
          return { t: v.currentTime, n: q.totalVideoFrames, weg: q.droppedVideoFrames, w: v.videoWidth, h: v.videoHeight,
                   muted: v.muted, l: document.getElementById('l').textContent, m: document.getElementById('m').textContent, ...window.__stat } }'''
        s.wait_for_timeout(2000)
        a = s.evaluate(mess); s.wait_for_timeout(20000); e = s.evaluate(mess); e2 = s2.evaluate(mess)
        print('    ', a, '\n    ', e, '\n    ', e2)
        soll(e['n'] - a['n'] > 20 * 30 * .85, f"{(e['n'] - a['n']) / 20:.1f} pictures/s over 20 s, the VRX's connection broken once in it")
        soll(e['w'] == 1280 and e['muted'] and e['l'] == 'LIVE' and e['m'] == '', 'live, muted, no message')
        soll(e['neu'] == 0 and e2['neu'] == 0, 'never had to load anew')
        soll(e['lag'] < 1, f"{e['lag'] * 1000:.0f} ms buffered in the browser")
        soll(s.is_visible('#t'), 'sound button (sound is on for the viewers)')
        if len(sys.argv) > 2: s.screenshot(path=sys.argv[2])
        soll(not [x for x in logs if '403' not in x], f'console: {logs}')
        b.close()
finally:
    zm.terminate(); zm.wait()
sys.exit(1 if fehler else 0)
