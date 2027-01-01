#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_kritisch.py [BILD.png] - Der rote Hinweis „Strom jetzt auf keinen Fall trennen!“ steht genau so lange da, wie die Brille oder der VRX schreibt:
nicht vorher, ab dem letzten gesendeten Byte, auch bei gezogenem USB-Kabel, und nach Erfolg wie nach einem Fehler nicht mehr. In allen sieben Sprachen ein eigener Text."""
import os, sys
B = os.path.dirname(os.path.abspath(__file__)); BILD_ = sys.argv[1] if len(sys.argv) > 1 else ''; q = open(B + '/test_seite_abriss.py').read(); q = q[:q.index('with sync_playwright()')].replace("sys.argv[1] if len(sys.argv) > 1 else ''", "''")
A = "progress({ stage, frac, text: stage });"; assert A in q; q = q.replace(A, A + " (window.STAND ??= []).push([stage, frac, !document.querySelector('#vrx-crit').hidden]); if (window.FEHLER && frac === 0.95) { if (window.NEUSTART) progress({ stage: 'restart', frac: .98, text: 'x' }); throw new Error(window.FEHLER); }")
exec(compile(q, B + '/test_seite_abriss.py', 'exec'), globals())
SOLL = [['clean', .1, False], ['upload', .5, False], ['upload', .9, True], ['install', .95, True]]; zu = lambda g: g.evaluate("document.querySelector('#vrx-crit').hidden")
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage'])
    for name in ('cx10 einbauen', 'vrx einbauen', 'vrx zurück'):
        g = oeffnen(b, AB[name]); vorher = zu(g); ablauf(g); x = g.evaluate('window.STAND'); melde(name, None if vorher and x == SOLL and zu(g) and 'done' in zustand(g)['klasse'] and not g.fehler else f'{vorher} {x} {zu(g)} {zustand(g)} {g.fehler}'); g.close()
    g = oeffnen(b, AB['cx10 einbauen']); ablauf(g, ('flash', .95)); z = zustand(g); melde('USB weg beim Schreiben: am Ende Meldung statt Hinweis', None if zu(g) and 'err' in z['klasse'] and g.evaluate('window.STAND.at(-1)[2]') else str(z)); g.close()
    # Schreibfehler, alles zurückgeschrieben: Strom aus und an ist dann richtig; nicht, wenn schon ein früherer Versuch offen war oder das Zurückschreiben scheiterte
    ALT_ = 'fpvOS installation failed (-1): update failed; previous affected regions restored'; TOT = 'fpvOS installation failed (-2): restoration failed; KEEP POWER ON; use USB RAM recovery'
    for name in ('cx10 einbauen', 'vrx zurück'):
        for offen, fehler, aus_an in ((False, ALT_, True), (True, ALT_, False), (False, TOT, False)):
            Z['writing'] = {'cx10': offen, 'avrx': offen}; g = oeffnen(b, AB[name]); g.evaluate('(x)=>{window.FEHLER=x}', fehler); ablauf(g); x = zustand(g); keep = g.evaluate("!document.querySelector('#vrx-keep').hidden")
            melde(f'{name}, Fehler {fehler[27:31]}, früherer Versuch offen: {offen}', None if ('power off and on once' in x['s']) == aus_an and keep != aus_an and zu(g) and 'err' in x['klasse'] and not g.fehler else f'{keep} {x} {g.fehler}'); g.close()
    # Alles geschrieben und geprüft, nur der Neustart fehlt: Strom aus und an, egal ob ein früherer Versuch offen war. Derselbe Fehler VOR dem Schreiben sagt das nicht.
    HIN = "document.querySelector('#vrx-keep').hidden"
    for name in ('cx10 einbauen', 'vrx zurück'):
        for offen, neustart, fehler in ((False, True, 'fpvOS did not disconnect for reboot.'), (True, True, 'fpvOS did not disconnect for reboot.'), (False, True, 'The unit did not answer REBOOT.'), (False, True, 'The device did not come back.'), (False, False, 'fpvOS did not disconnect for reboot.')):
            Z['writing'] = {'cx10': offen, 'avrx': offen}; g = oeffnen(b, AB[name]); g.evaluate('([x,n])=>{window.FEHLER=x;window.NEUSTART=n}', [fehler, neustart]); ablauf(g); x = zustand(g); gut = neustart and 'come back' not in fehler
            melde(f'{name}, {fehler} geschrieben: {neustart}, früherer Versuch offen: {offen}', None if ('Everything is written and checked' in x['s']) == gut == ('retry right away' not in x['s']) == g.evaluate(HIN) and zu(g) and 'err' in x['klasse'] and not g.fehler else f'{x} {g.fehler}'); g.close()
    for name in ('cx10 einbauen', 'vrx einbauen'):   # Strom war weg, Caddx läuft wieder: Knöpfe frei, neu verbinden und installieren; der Hinweis zum Strom bleibt zur Vorsicht stehen
        Z['writing'] = {}; g = oeffnen(b, AB[name]); g.evaluate('(x)=>{window.FEHLER=x}', 'The unit restarted during the installation and runs the Caddx firmware again.'); ablauf(g); x = zustand(g)
        melde(f'{name}, mitten im Einbau neu gestartet', None if 'PandoraOS is not installed. Connect' in x['s'] and 'retry right away' not in x['s'] and not x['fest'] and zu(g) and 'err' in x['klasse'] and not g.fehler else f'{x} {g.fehler}'); g.close()
    # Was die Brille beim Verbinden selbst sagt; danach auf den Knopf: nichts wird geschrieben, die Meldung bleibt
    UPD = dict(name='fpvOS updater', fw='x', sn='fpvos-ar9311', hw='Gnd485', sdk='x', usb=[0x1d6b, 0x0104])
    for detail, offen, text, hinweis in (('update failed; previous affected regions restored', False, 'power off and on once', False), ('fpvOS installed; reboot required', True, 'Everything is written and checked', False), ('vendor kernel restored; reboot required', False, 'Everything is written and checked', False),
                                         ('restoration failed; KEEP POWER ON; use USB RAM recovery', False, 'power', True)):
        Z['writing'] = {'avrx': offen}; a = list(AB['vrx einbauen']); a[2] = UPD | dict(detail=detail); g = oeffnen(b, tuple(a)); x1 = zustand(g)['s']; h1 = not g.evaluate(HIN); k = ablauf(g); x2 = zustand(g)['s']
        g.click('#vrx-connect'); g.wait_for_timeout(300); g.click('#vrx-go'); g.wait_for_timeout(1200); x3 = zustand(g)['s']; h3 = not g.evaluate(HIN)
        melde(f'beim Verbinden: {detail}', None if text in x1 and x1 == x2 == x3 and k == 0 and h1 == h3 == hinweis and not g.evaluate('window.STAND') and not g.fehler else f'{k} {h1} {h3} {[x1, x2, x3]} {g.fehler}'); g.close()
    Z['writing'] = {}
    texte = set()
    for l in ('de', 'en', 'es', 'it', 'fr', 'zh', 'ja'):
        g = b.new_page(viewport={'width': 1280, 'height': 900}); g.route('**/api/**', antwort); g.goto(f'http://127.0.0.1:{s.server_port}/?lang={l}#t=x&token=x'); g.wait_for_timeout(500); g.select_option('#vrx-model', 'cx10'); g.evaluate("document.querySelector('#vrx-crit').hidden=false"); g.wait_for_timeout(100)
        t = g.evaluate("document.querySelector('#vrx-crit').innerText"); neu = t not in texte; texte.add(t); melde(f'Sprache {l}', None if neu and '⚠' in t and len(t) > 60 else t)
        if BILD_: g.locator('#vrx-crit').screenshot(path=BILD_.replace('.png', f'-{l}.png'))
        g.close()
s.shutdown(); print(f'{n} Fälle, schlecht: {fehl}'); sys.exit(bool(fehl))
