#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_liste.py [WURZEL] - die Liste von GitHub kommt erst, nachdem ein Gerät ausgewählt ist: Dann muss die Version trotzdem in dessen Kasten stehen, ohne weiteren Klick.
Echtes Programm, echte Seite, GitHub auf diesem PC antwortet nach 3 s. WURZEL: ein anderer Stand zur Gegenprobe (vor 1.1.2027 blieb „keine Version gefunden“ stehen)."""
import http.server, json, os, re, shutil, subprocess, sys, tempfile, threading, time
from playwright.sync_api import sync_playwright
R = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else os.path.dirname(os.path.dirname(os.path.abspath(__file__)))); T = tempfile.mkdtemp(prefix='liste-'); bad = 0; ANTWORT = {}
def soll(ok, was, *mehr):
    global bad; bad += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else mehr), flush=True)
def rel(tag, pre): return {'tag_name': tag, 'name': tag, 'prerelease': pre, 'published_at': '2027-01-01T00:00:00Z', 'assets': [{'name': f'PandoraOS-{tag[1:]}-{g}.pandora-p1', 'size': 9, 'browser_download_url': 'http://127.0.0.1:9/x'} for g in ('P1-Air', 'P1-HD-VRX')]}
class G(http.server.BaseHTTPRequestHandler):
    def log_message(*a): pass
    def do_GET(s):
        time.sleep(3); l = ANTWORT['l']; b = b'' if l is None else json.dumps(l if s.path == '/liste' else next(x for x in l if not x['prerelease'])).encode()
        s.send_response(200 if b else 503); s.send_header('Content-Length', str(len(b))); s.end_headers(); s.wfile.write(b); ANTWORT['da'] = time.time()
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), G); URL = f'http://127.0.0.1:{srv.server_port}'; threading.Thread(target=srv.serve_forever, daemon=True).start()
FREI = bool(re.search(r"(?m)^  'p1-gnd',", open(R + '/web/freigabe.js').read()))
FAELLE = [('Beta an, P1 Air Unit', True, 'air-model', 'p1a', [rel('v1.14-beta1', True), rel('v1.12.4', False)], '1.14 Beta 1'), ('Beta an, P1 HD VRX', True, 'vrx-model', 'p1v', [rel('v1.14-beta1', True), rel('v1.12.4', False)], '1.14 Beta 1'),
          ('Beta an, nur Vorabversionen', True, 'air-model', 'p1a', [rel('v1.14-beta1', True)], '1.14 Beta 1'), ('GitHub antwortet mit Fehler', True, 'air-model', 'p1a', None, None)]
if FREI: FAELLE.append(('Beta aus, P1 HD VRX', False, 'vrx-model', 'p1v', [rel('v1.14-beta1', True), rel('v1.12.4', False)], '1.12.4'))
try:
    subprocess.run(['go', 'build', '-o', T + '/patcher', '.'], cwd=R, check=True)
    with sync_playwright() as w:
        b = w.chromium.launch(headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
        for name, beta, liste, k, l, will in FAELLE:
            ANTWORT.clear(); ANTWORT['l'] = l; h = tempfile.mkdtemp(dir=T); c = h + '/.config/PandoraOS-Patcher'; os.makedirs(c)
            if beta: open(c + '/beta', 'w').write('1')
            p = subprocess.Popen([T + '/patcher'], env=dict(os.environ, HOME=h, TMPDIR=h, XDG_CONFIG_HOME=h + '/.config', XDG_CACHE_HOME=h + '/.cache', PATCHER_NO_CADDX_DOWNLOAD='1', PATCHER_RELEASES_API=URL + '/liste', PATCHER_RELEASE_API=URL + '/letzte'), stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, cwd=h)
            try:
                url = next(m[0] for z in p.stdout if (m := re.search(r'http://\S+', z))); threading.Thread(target=p.stdout.read, daemon=True).start()
                g = b.new_page(locale='de-DE'); g.on('pageerror', lambda e: soll(False, 'Seitenfehler', e)); g.goto(re.sub(r'lang=\w+', 'lang=de', url))
                g.wait_for_function(f"document.querySelector('#beta-badge').hidden === {str(not beta).lower()} && document.querySelector('#ver').textContent"); g.select_option('#' + liste, k); g.wait_for_timeout(200)
                soll('da' not in ANTWORT and 'keine Version' in g.text_content(f'#{k}-ver'), name + ': Gerät gewählt, Liste noch nicht da', g.text_content(f'#{k}-ver'))
                while 'da' not in ANTWORT: g.wait_for_timeout(100)
                g.wait_for_timeout(2000); v, f = g.text_content(f'#{k}-ver'), g.inner_text(f'#{k}-fw')
                soll(will in v and f.startswith('Wird beim Installieren geladen') if will else 'GitHub ist nicht erreichbar' in f, name + ': der Kasten zeigt es 2 s nach der Antwort', v, '|', f); g.close()
            finally: p.kill(); p.wait()
        b.close()
finally: srv.shutdown(); shutil.rmtree(T, ignore_errors=True)
print('BESTANDEN' if not bad else f'NICHT BESTANDEN: {bad}'); sys.exit(bool(bad))
