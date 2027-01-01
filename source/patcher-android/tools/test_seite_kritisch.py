#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_kritisch.py [BILD.png] - Der rote Hinweis „Strom jetzt auf keinen Fall trennen!“ steht genau so lange da, wie die Brille oder der VRX schreibt:
nicht vorher, ab dem letzten gesendeten Byte, auch bei gezogenem USB-Kabel, und nach Erfolg wie nach einem Fehler nicht mehr. In allen sieben Sprachen ein eigener Text."""
import os, sys
B = os.path.dirname(os.path.abspath(__file__)); BILD_ = sys.argv[1] if len(sys.argv) > 1 else ''; q = open(B + '/test_seite_abriss.py').read(); q = q[:q.index('with sync_playwright()')].replace("sys.argv[1] if len(sys.argv) > 1 else ''", "''")
A = "progress({ stage, frac, text: stage });"; assert A in q; q = q.replace(A, A + " (window.STAND ??= []).push([stage, frac, !document.querySelector('#vrx-crit').hidden]);")
exec(compile(q, B + '/test_seite_abriss.py', 'exec'), globals())
SOLL = [['clean', .1, False], ['upload', .5, False], ['upload', .9, True], ['install', .95, True]]; zu = lambda g: g.evaluate("document.querySelector('#vrx-crit').hidden")
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio'])
    for name in ('cx10 einbauen', 'vrx einbauen', 'vrx zurück'):
        g = oeffnen(b, AB[name]); vorher = zu(g); ablauf(g); x = g.evaluate('window.STAND'); melde(name, None if vorher and x == SOLL and zu(g) and 'done' in zustand(g)['klasse'] and not g.fehler else f'{vorher} {x} {zu(g)} {zustand(g)} {g.fehler}'); g.close()
    g = oeffnen(b, AB['cx10 einbauen']); ablauf(g, ('flash', .95)); z = zustand(g); melde('USB weg beim Schreiben: am Ende Meldung statt Hinweis', None if zu(g) and 'err' in z['klasse'] and g.evaluate('window.STAND.at(-1)[2]') else str(z)); g.close()
    texte = set()
    for l in ('de', 'en', 'es', 'it', 'fr', 'zh', 'ja'):
        g = b.new_page(viewport={'width': 1280, 'height': 900}); g.route('**/api/**', antwort); g.goto(f'http://127.0.0.1:{s.server_port}/?lang={l}#t=x&token=x'); g.wait_for_timeout(500); g.select_option('#vrx-model', 'cx10'); g.evaluate("document.querySelector('#vrx-crit').hidden=false"); g.wait_for_timeout(100)
        t = g.evaluate("document.querySelector('#vrx-crit').innerText"); neu = t not in texte; texte.add(t); melde(f'Sprache {l}', None if neu and '⚠' in t and len(t) > 60 else t)
        if BILD_: g.locator('#vrx-crit').screenshot(path=BILD_.replace('.png', f'-{l}.png'))
        g.close()
s.shutdown(); print(f'{n} Fälle, schlecht: {fehl}'); sys.exit(bool(fehl))
