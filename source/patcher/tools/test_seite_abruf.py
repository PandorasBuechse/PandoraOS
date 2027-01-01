#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_abruf.py - Abrufe der Seite reißen ab, obwohl das Programm läuft („Failed to fetch“): einer, mehrere, mitten in der Firmware, dauerhaft; die Antwort
auf einen Auftrag geht verloren oder er kommt nie an; zweiter Klick; Datei nicht lesbar; Karte schreiben. Echte Seite im Chromium ohne Fenster, das Programm ist
nachgebaut (das echte prüft abruf_test.go). SEITE=ORDNER prüft eine andere Fassung (Ordner mit web/); der Stand vor dem 1.1.2027 muss durchfallen."""
import functools, http.server, json, os, sys, threading, time
from urllib.parse import urlparse, parse_qs
from playwright.sync_api import sync_playwright
W = os.environ.get('SEITE', os.path.dirname(os.path.dirname(os.path.abspath(__file__)))) + '/web'; bad = 0
def soll(ok, was, *mehr):
    global bad; bad += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else [str(x)[:300] for x in mehr]), flush=True)
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
class Programm:
    """riss(pfad, n-ter Abruf dieses Pfads) -> '' | 'vorher' (kommt nie an) | 'nachher' (kommt an, die Antwort geht verloren)"""
    def __init__(p, riss=lambda pfad, n: '', dauer=2.0, caddx=True): p.riss, p.dauer, p.caddx, p.n, p.job, p.seit, p.antworten, p.starts, p.schreibt = riss, dauer, caddx, {}, None, 0, {}, 0, 0
    def state(p):
        j = p.job
        if j:
            f = min(1, (time.time() - p.seit) / p.dauer); j = {**j, 'done': int(f * 350e6), 'total': 350000000, 'finished': f >= 1}
        o = lambda f: [{'tag': 'v1.14', 'file': f, 'size': 350}]
        return {'version': '1.14', 'beta': True, 'release': {'tag': 'v1.14', 'name': 'v1.14'}, 'writing': {}, 'job': j, 'caddxReady': p.caddx,
                'options': {'sd': o('PandoraOS-1.14-VRX-Pro.pandora'), 'air': o('PandoraOS-Air-1.14.pandora'), 'nexus': [], 'avrx': o('a.pandora-p1'), 'cx10': o('c.pandora-p1'), 'p1-air': o('PandoraOS-1.14-P1-Air.pandora-p1')}}
    def tu(p, r):
        u = urlparse(r.url).path; q = parse_qs(urlparse(r.url).query)
        if u == '/api/state': return p.state()
        if u == '/api/answer': return p.antworten.get(q['id'][0], {'known': False, 'done': False})
        if u == '/api/p1/build':
            if p.job and not p.state()['job']['finished']: return p.job # wie das echte: dieselbe Datei, also zuschauen
            p.starts += 1; p.seit = time.time(); p.job = {'kind': 'p1build', 'text': 'Lade die Firmware', 'art': 'laden'}; return p.job
        if u == '/api/beta': p.schreibt += 1; return {'ok': True}
        return [] if u == '/api/disks' else {'ok': True}
    def route(p, route):
        r = route.request; u = urlparse(r.url).path; p.n[u] = p.n.get(u, 0) + 1; w = p.riss(u, p.n[u])
        if w == 'vorher': return route.abort('connectionfailed')
        if u == '/api/p1/firmware': b, t = b'kein Paket' * 50, 'application/octet-stream'
        else: v = p.tu(r); b, t = json.dumps(v).encode(), 'application/json'
        if r.method == 'POST' and (i := r.headers.get('x-id')): p.antworten[i] = {'known': True, 'done': True, 'value': v}
        if w: return route.abort('connectionfailed')
        route.fulfill(body=b, content_type=t)
def seite(b, p, geraet=('air-model', 'p1a'), lang='de'):
    g = b.new_page(); g.add_init_script("Object.defineProperty(navigator, 'serial', { value: { getPorts: async () => [], addEventListener() {}, requestPort: async () => { throw new Error('x'); } }, configurable: true });")
    g.on('pageerror', lambda e: soll(False, 'Seitenfehler', e)); g.route('**/api/**', p.route); g.goto(f'http://127.0.0.1:{s.server_port}/?lang={lang}#t')
    g.wait_for_function("document.documentElement.classList.contains('ready')"); g.wait_for_timeout(700); g.select_option('#' + geraet[0], geraet[1]); g.wait_for_timeout(300); return g
def lauf(g, warte=9):
    """Klick auf Installieren, bis ein Ende dasteht."""
    g.click('#p1a-go'); g.wait_for_timeout(300)
    if g.evaluate("document.querySelector('#ask').open"): g.evaluate("document.querySelectorAll('#ask input').forEach((x) => { if (!x.checked) x.click(); })"); g.click('#ask-yes')
    try: g.wait_for_function("document.querySelector('#p1a-status').className.includes('err')", timeout=warte * 1000)
    except Exception: pass
    return g.inner_text('#p1a-status')
ZU_ENDE = lambda t: '✖' in t and 'fetch' not in t and 'Programm' not in t and 'Vorgang' not in t # bis zur Prüfung der (hier falschen) Datei gekommen
GONE, NICHTS = 'Das Programm antwortet nicht mehr', 'Auf das Gerät wurde dabei nichts geschrieben.'
with sync_playwright() as w:
    b = w.chromium.launch(headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
    def fall(name, riss, starts=1):
        an = [False]; p = Programm(lambda u, n: riss(u, n) if an[0] else ''); g = seite(b, p); p.n.clear(); an[0] = True; t = lauf(g)
        soll(ZU_ENDE(t) and p.starts == starts, name, t, p.starts); g.close(); return t
    ref = fall('ohne Abriss bis zur Prüfung der Datei', lambda u, n: '')
    for name, r in [('ein Abruf reißt ab', lambda u, n: 'vorher' if u == '/api/state' and n == 2 else ''), ('fünf hintereinander', lambda u, n: 'vorher' if u == '/api/state' and 2 <= n < 7 else ''),
                    ('die fertige Firmware, zweimal', lambda u, n: 'vorher' if u == '/api/p1/firmware' and n < 3 else ''), ('der Auftrag kommt an, seine Antwort nicht', lambda u, n: 'nachher' if u == '/api/p1/build' and n == 1 else ''),
                    ('der Auftrag kommt nicht an', lambda u, n: 'vorher' if u == '/api/p1/build' and n == 1 else '')]:
        t = fall(name + ': läuft durch, nur ein Auftrag', r); soll(t == ref, name + ': Ende wie ohne Abriss', t, ref)
    # dauerhaft, danach zweiter Klick
    an = [False]; p = Programm(lambda u, n: 'vorher' if an[0] else '', dauer=60); g = seite(b, p); g.click('#p1a-go'); g.wait_for_timeout(300)
    if g.evaluate("document.querySelector('#ask').open"): g.evaluate("document.querySelectorAll('#ask input').forEach((x) => { if (!x.checked) x.click(); })"); g.click('#ask-yes')
    g.wait_for_timeout(1500); an[0] = True; t0 = time.time(); g.wait_for_timeout(8000)
    soll(' MB' in g.inner_text('#p1a-status') and (g.is_visible('#p1a-bar') or g.is_visible('#p1a-bar + div')), 'Programm weg: nach 8 s steht der Fortschritt noch da', g.inner_text('#p1a-status'))
    try: g.wait_for_function("document.querySelector('#p1a-status').className.includes('err')", timeout=50000)
    except Exception: pass
    t, d = g.inner_text('#p1a-status'), time.time() - t0
    soll(GONE in t and NICHTS in t and 25 < d < 45, 'Programm weg: verständliche Meldung nach rund 30 s', t, d); soll(not g.is_disabled('#p1a-go'), 'danach ist der Knopf frei')
    an[0] = False; p.dauer = time.time() - p.seit + 3; t = lauf(g); soll(ZU_ENDE(t) and p.starts == 1, 'zweiter Klick: schaut dem laufenden Auftrag zu', t, p.starts); g.close()
    # die Schnittstelle selbst: was nicht wiederholt werden darf, und was behauptet wird
    if os.path.exists(W + '/abruf.js'):
        ruf = "async ([u, o]) => { const m = await import('./abruf.js'); try { return JSON.stringify(await m.api(u, o)); } catch (e) { return 'FEHLER ' + e.message; } }"
        for art, will in (('nachher', '{"ok":true}'), ('vorher', 'FEHLER Die Verbindung zum Programm war kurz weg')):
            p = Programm(lambda u, n: art if u == '/api/sd/write' else ''); g = seite(b, p); t = g.evaluate(ruf, ['/api/sd/write', {'body': {'disk': 1}}])
            soll(t.startswith(will) and p.n['/api/sd/write'] == 1, f'Karte schreiben, Abriss {art}: genau einmal gesendet', t, p.n); g.close()
        an = [False]; p = Programm(lambda u, n: 'vorher' if an[0] else ''); g = seite(b, p); g.evaluate(ruf, ['/api/sd/write', {'body': {}}]); an[0] = True; t = g.evaluate(ruf, ['/api/state', {}])
        soll(GONE in t and 'ist nicht sicher' in t and NICHTS not in t, 'Programm weg nach dem Schreiben: behauptet nicht, es sei nichts geschrieben', t); g.close()
        p = Programm(lambda u, n: 'vorher' if u == '/api/upload' else ''); g = seite(b, p)
        t = g.evaluate("async () => { const m = await import('./abruf.js'); const f = new File(['x'], 'x.pandora-p1'); f.slice = () => ({ arrayBuffer: async () => { throw new DOMException('x', 'NotReadableError'); } }); try { await m.api('/api/upload?what=p1', { body: f }); return ''; } catch (e) { return e.message; } }")
        soll(t.startswith('Die gewählte Datei lässt sich nicht lesen.') and NICHTS in t and p.n['/api/upload'] == 1, 'Datei nicht lesbar: eigene Meldung', t); g.close()
        g = seite(b, Programm()); g.evaluate("() => { const f = window.setTimeout; window.setTimeout = (a, t) => f(a, t > 100 ? 1 : t); const d = Date.now; let n = d(); Date.now = () => (n += 2500); Response.prototype.arrayBuffer = async () => { throw new TypeError('Failed to fetch'); }; }")
        t = g.evaluate(ruf, ['/api/p1/firmware', {'raw': True}]); soll('Speicherplatz' in t and GONE not in t, 'Browser kann die Daten nicht übernehmen: nicht „Programm antwortet nicht“', t); g.close()
    # der Hinweis auf 350 MB
    for caddx in (False, True):
        for liste, k, box in (('vrx-model', 'pro', 'sd'), ('vrx-model', 'cx10', 'vrx'), ('vrx-model', 'avrx', 'vrx')):
            g = seite(b, Programm(caddx=caddx), (liste, k)); e = g.query_selector(f'#{box}-caddx'); da = bool(e and e.is_visible() and '350 MB' in e.inner_text())
            soll(da == (not caddx and k != 'avrx'), f'350 MB, {k}, Datei {"da" if caddx else "fehlt"}: {"Hinweis" if not caddx and k != "avrx" else "kein Hinweis"}', da); g.close()
    b.close()
s.shutdown(); print('BESTANDEN' if not bad else f'NICHT BESTANDEN: {bad}'); sys.exit(bool(bad))
