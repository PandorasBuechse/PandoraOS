#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""freigabe.py - die Geräteseite der App mit Beta-Schalter aus, an und wieder aus: welche Geräte stehen da, was ist gesperrt, was sagt sie, wenn dem
fertigen Release das P1-Paket fehlt? Ohne Gerät am Kabel. Die Liste der Versionen kommt von diesem PC."""
import http.server, json, os, re, shutil, sys, tempfile, threading, urllib.error
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__))); from app import *; from seite import *; import app as APP
schlecht = 0; FREI = bool(re.search(r"(?m)^  'p1-gnd',", open(os.path.dirname(os.path.realpath(__file__)) + '/../../web/freigabe.js').read())) # P1 freigegeben oder Beta: was in web/freigabe.js gilt
def soll(ok, was, *mehr):
    global schlecht; schlecht += not ok; print('  ok    ' if ok else '  FEHLER', was, *([] if ok else mehr), flush=True)
def rel(v, beta, *n): return {'tag_name': 'v' + v, 'name': v, 'prerelease': beta, 'published_at': '2026-12-27', 'assets': [{'name': x.replace('*', v), 'size': 1, 'browser_download_url': 'http://127.0.0.1:9/x'} for x in n]}
FERTIG = ('PandoraOS-*-VRXPro.pandora', 'PandoraOS-Air-1.14.pandora'); P1 = 'PandoraOS-*-P1-HD-VRX.pandora-p1'
class G(http.server.BaseHTTPRequestHandler):
    def log_message(*a): pass
    def do_GET(s): b = json.dumps(LISTE if s.path == '/liste' else [x for x in LISTE if not x['prerelease']][0]).encode(); s.send_response(200); s.send_header('Content-Length', str(len(b))); s.end_headers(); s.wfile.write(b)
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), G); threading.Thread(target=srv.serve_forever, daemon=True).start(); U = f'http://127.0.0.1:{srv.server_port}'
T = tempfile.mkdtemp(prefix='frei-', dir=APP.B if os.path.isdir(APP.B) else None); os.environ.get('GEBAUT') or bauen()
def fall(name, *liste):
    global LISTE; LISTE = list(liste); d = f'{T}/{name}'; os.makedirs(d); open(d + '/akku', 'w').write('80'); return App(d, PATCHER_RELEASES_API=U + '/liste', PATCHER_RELEASE_API=U + '/letzte')
WAHL = "[...document.querySelectorAll('#unit-model option')].map((o) => [o.value, o.textContent])"
try:
    with sync_playwright() as pw:
        a = fall('mit', rel('1.12.7-beta1', True, P1), rel('1.12.6', False, *FERTIG, P1)); s = Seite(pw, a, 'de')
        for runde in ('aus', 'wieder aus'):
            s.s.wait_for_selector('#unit-model option[value="%s"]' % ('1:p1v' if FREI else '0:ascent'), state='attached', timeout=20000); s.s.wait_for_timeout(500); w = s.s.evaluate(WAHL); soll(w == [['0:ascent', 'Caddx Ascent Lite / Lite+']] + [['1:p1v', 'BETAFPV P1 HD VRX (+ Nano)']] * FREI, f'{runde}: Ascent Lite / Lite+' + ' und P1 HD VRX' * FREI + ', ohne BETA', w)
            if FREI: s.geraet('1:p1v'); v = s.s.evaluate("[...document.getElementById('p1v-ver').options].map((o) => o.textContent)"); soll(len(v) == 1 and '1.12.6' in v[0] and s.s.is_hidden('#left-beta'), f'{runde}: nur das fertige Release', v)
            if runde == 'aus':
                for b in ('p1-gnd',) * (not FREI) + ('p1-air', 'p1-aio', 'avrx', 'nexus', 'vr04'):
                    for p in ('/api/p1/detect', '/api/p1/unit', '/api/p1/build'):
                        try: a.ruf(p, dict(board=b, tag='v1.12.6')); t = 'angenommen'
                        except urllib.error.HTTPError as e: t = e.read().decode()
                        soll('noch Beta' in t, f'aus: {b} {p} gesperrt', t)
                if FREI: soll(a.ruf('/api/p1/unit', dict(board='p1-gnd')) == {'sure': False}, 'die Frage vor dem Schreiben kommt am Handy durch')
                s.beta(); w = dict(s.s.evaluate(WAHL)); soll('1:avrx' in w and '0:nexus' in w and all(('· BETA' in t) == (k not in ('0:ascent',) + ('1:p1v',) * FREI) for k, t in w.items()), 'an: Beta-Geräte da, BETA nur an ihnen', w)
                s.s.evaluate("document.getElementById('beta-on').click()"); s.ruhe(); s.s.wait_for_timeout(1000)
        soll(not s.fehler, 'keine Seitenfehler', s.fehler); s.ende(); a.ende()
        if FREI: a = fall('ohne', rel('1.12.6-beta1', True, P1), rel('1.12.5', False, *FERTIG)); s = Seite(pw, a, 'de'); s.geraet('1:p1v'); t = s.warte('#p1v-fw', 'Release \\(1.12.5\\)|gewählt'); soll('noch nicht dabei' in t, 'Release ohne P1-Paket: steht da', t)
        if FREI: s.s.tap('#p1v-go'); t = s.warte('#p1v-status', '✖'); soll('fertigen Release (1.12.5)' in t, 'Release ohne P1-Paket: Knopf sagt es', t); s.ende(); a.ende()
finally: shutil.rmtree(T, ignore_errors=True); srv.shutdown()
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
