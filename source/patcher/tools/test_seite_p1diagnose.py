#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_p1diagnose.py [WURZEL] - der Knopf „Diagnose speichern“ bei P1 HD VRX (+ Nano), VR04 HD und P1 Air Unit.
Echte Seite, nachgestelltes Programm: Rückfrage, Speichern, Teilergebnis, Browser-Download, Abbrechen, falscher Zustand, Fehlertexte in allen
Sprachen, nichts Schreibendes wird aufgerufen. Bei den anderen P1-Geräten fehlt der Knopf, bei Draco und SteadyDigital bleibt der alte Weg."""
import functools, http.server, json, os, re, sys, threading
from playwright.sync_api import sync_playwright
B = os.path.abspath(sys.argv[1]) if len(sys.argv) > 1 else os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W = B + '/web'; bad = 0
def soll(ok, was, *mehr):
    global bad; bad += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else [str(x)[:400] for x in mehr]), flush=True)
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
WAHL = ['sd', 'air', 'nexus', 'avrx', 'cx10', 'p1-gnd', 'p1-air', 'p1-aio', 'vr04', 'vr04-pro', 'steadydigital', 'draco']
TEXTE = re.findall(r'errP1Diag(?:Away|Login|Other) += errors\.New\("([^"]*)"\)', open(B + '/p1diag.go', encoding='utf-8').read()); assert len(TEXTE) == 3
class Seite:
    def __init__(z, k, lang='de', zustand=('fpvos', True), antwort=None, fehler='', beta=False):
        z.rufe = []; z.err = []; z.k = k; z.zustand = zustand; z.fehler = fehler; z.antwort = antwort or {'text': 'INHALT', 'name': 'PandoraOS-P1-Diagnose.txt', 'path': 'C:\\x\\PandoraOS-P1-Diagnose.txt'}
        z.Z = {'version': '2.1-test', 'beta': beta, 'release': {'tag': 'v2.0'}, 'options': {w: [{'tag': 'v2.0', 'file': f'PandoraOS-{w}-v2.0', 'size': 5e6, 'beta': False}] for w in WAHL}, 'writing': {}}
        g = z.g = b.new_page(viewport={'width': 1280, 'height': 1000}); g.on('pageerror', lambda e: z.err.append(str(e))); g.route('**/api/**', z.api)
        g.goto(f'http://127.0.0.1:{s.server_port}/?lang={lang}#t'); g.wait_for_timeout(500)
        g.select_option('#air-model' if k in ('p1a', 'p1o') else '#vrx-model', k); g.wait_for_timeout(300)
    def api(z, r):
        u = r.request.url.split('/api/')[1]; x = {'ok': True}
        if r.request.method == 'POST': z.rufe.append((u, r.request.post_data or ''))
        if u == 'state': x = z.Z
        elif u.startswith('use'): z.Z['job'] = {'kind': 'x', 'text': '', 'finished': True, 'error': 'TESTENDE'}
        elif u == 'p1/detect': x = {'state': z.zustand[0], 'sure': z.zustand[1], 'text': 'Das angesteckte Gerät ist kein P1.'}
        elif u in ('p1/diag', 'p1/draco-diag'):
            if z.fehler: return r.fulfill(status=500, body=json.dumps({'error': z.fehler}), content_type='application/json')
            x = z.antwort
        elif u in ('disks',) or 'list' in u: x = []
        r.fulfill(body=json.dumps(x), content_type='application/json')
    def auf(z): z.g.evaluate(f"document.querySelector('#{z.k}-diag').closest('details').open = true")
    def knopf(z, ja=True):
        z.auf(); z.g.click(f'#{z.k}-diag'); z.g.wait_for_selector('#ask[open]', timeout=5000); t = z.g.inner_text('#ask'); z.g.click('#ask-yes' if ja else '#ask-no'); z.g.wait_for_timeout(700); return t
    def status(z): return z.g.inner_text(f'#{z.k}-status')
    def gerufen(z): return [u for u, _ in z.rufe if u.startswith('p1/') and u != 'p1/detect']
    def zu(z, was): soll(not z.err, was + ': keine Seitenfehler', z.err); z.g.close()
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio'])
    for k, board in (('p1v', 'p1-gnd'), ('vr04', 'vr04'), ('p1a', 'p1-air')):
        z = Seite(k, beta=True); t = z.knopf(); st = z.status()
        soll('nichts verändert' in t and 'Pilotenname' in t and 'Speicher aufgeteilt' not in t, k + ': die Rückfrage passt', t)
        soll(z.gerufen() == ['p1/diag'] and json.loads(dict(z.rufe)['p1/diag']) == {'board': board}, k + ': ein Aufruf, nichts anderes', z.rufe)
        soll('gespeichert' in st and 'Ein Teil' not in st and z.g.inner_text(f'#{k}-path').endswith('Diagnose.txt') and z.g.is_visible(f'#{k}-folder'), k + ': gespeichert, mit Pfad', st)
        soll(z.g.is_enabled(f'#{k}-diag') and z.g.is_enabled(f'#{k}-go'), k + ': danach wieder frei'); z.g.click(f'#{k}-folder'); z.g.wait_for_timeout(200); soll(z.gerufen()[-1] == 'p1/diag-folder', k + ': Ordner öffnen', z.rufe); z.zu(k)
        z = Seite(k, beta=True, antwort={'text': 'INHALT', 'name': 'a.txt', 'path': 'C:\\a.txt', 'part': 'yes'}); z.knopf(); soll('gespeichert' in z.status() and 'Ein Teil' in z.status(), k + ': unvollständig wird gesagt', z.status()); z.zu(k)
        z = Seite(k, beta=True); z.knopf(False); soll('Abgebrochen' in z.status() and not z.gerufen(), k + ': abgebrochen, nichts gelesen', z.status(), z.rufe); z.zu(k)
        for zu in (('stock', True), ('other', False), ('stop', False)):
            z = Seite(k, beta=True, zustand=zu); z.auf(); z.g.click(f'#{k}-diag'); z.g.wait_for_timeout(800)
            soll(('kein P1' if zu[0] == 'stop' else 'läuft kein PandoraOS') in z.status() and 'An Firmware und Einstellungen wurde nichts verändert.' in z.status() and 'Es wurde nichts' not in z.status() and not z.gerufen() and not z.g.query_selector('#ask[open]'), f'{k}: {zu[0]}, nichts gelesen', z.status(), z.rufe); z.zu(k)
    z = Seite('p1v', antwort={'text': 'INHALT', 'name': 'a.txt', 'part': 'yes'}); z.auf()
    with z.g.expect_download(timeout=8000) as d: z.knopf()
    soll(open(d.value.path()).read() == 'INHALT' and 'Download-Ordner' in z.status() and 'Ein Teil' in z.status(), 'ohne Ordner speichert der Browser', z.status()); z.zu('Browser')
    gesehen = {}
    for lang in ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'):
        for i, f in enumerate(TEXTE):
            z = Seite('vr04', lang=lang, fehler=f); t = z.knopf(); st = z.status(); gesehen.setdefault(i, set()).add(st)
            soll('✖' in st and z.gerufen() == ['p1/diag'] and (lang == 'de' or not re.search('[Gg]erät|nichts|PandorasDiagnose', st + t)), f'{lang}: Fehler {i + 1} übersetzt', st, t); z.zu(f'{lang} {i + 1}')
    soll(all(len(x) == 7 for x in gesehen.values()), 'jede Sprache mit eigenem Text', gesehen)
    for k in ('p1o', 'vr04p'):
        z = Seite(k, beta=True); soll(z.g.locator(f'#{k}-go').count() == 1 and z.g.locator(f'#{k}-diag').count() == 0, k + ': kein Knopf'); z.zu(k)
    for k in ('draco', 'sky'):
        z = Seite(k, beta=True); t = z.knopf(); soll('Speicher aufgeteilt' in t and z.gerufen() == ['p1/draco-diag'], k + ': der alte Weg', t, z.rufe); z.zu(k)
    b.close()
s.shutdown(); print('BESTANDEN' if not bad else f'NICHT BESTANDEN: {bad}'); sys.exit(bool(bad))
