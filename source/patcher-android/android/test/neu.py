#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""neu.py ARBEITSORDNER - Air Units mit neuer Caddx-Software an der App: Lite+ und Lite mit 18.21.10, 18.21.17 und 18.21.18, Beta-Schalter aus und an,
dazu eine unbekannte Fassung, der Nexus und kein Netz. GitHub ist nachgestellt: v1.12.3 (stabil, Air 1.13) und v1.12.6-beta1 (Air und Nexus 1.14).
STABIL=1: dazu v1.12.5 als normale Version mit Air 1.14."""
import hashlib, http.server, importlib.util, os, sys, tempfile, threading, time
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../../..')  # der Arbeitsordner
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__)))
from app import *; from usbdienst import *; from seite import *; from brett import Brett; from pathlib import Path
_s = importlib.util.spec_from_file_location('litemodell', os.environ.get('LITE_MODELL', HAUS + '/work/pruefstand-lite/geraete/ascent-lite/modell/lite.py')); L = importlib.util.module_from_spec(_s); _s.loader.exec_module(L)
M = Path(sys.argv[1]).resolve(); P = HAUS + '/work/bau/'; AIR = os.environ.get('AIR_NEU', P + 'air-1.14-paket/PandoraOS-Air-1.14.pandora'); NEX = os.environ.get('NEXUS_NEU', P + 'air-1.14-paket/PandoraOS-Nexus-1.14.pandora'); ALT = os.environ.get('AIR_ALT', P + '1.12.5-beta1-paket/PandoraOS-Air-1.13.pandora')
T = tempfile.mkdtemp(prefix='neu-', dir=str(M)); BILDER = os.environ.get('BILDER'); schlecht = 0; NETZ = dict(aus=False); G = T + '/gh'; os.makedirs(G)
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)
class Still(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *a): super().__init__(*a, directory=G)
    def log_message(self, *a): pass
    def do_GET(self): self.send_error(503) if NETZ['aus'] else super().do_GET()
GS = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Still); U = f'http://127.0.0.1:{GS.server_port}'; threading.Thread(target=GS.serve_forever, daemon=True).start()
def rel(tag, pre, dateien):
    z = f'{G}/{tag}'; os.makedirs(z)
    for n, q in dateien.items(): shutil.copy(q, f'{z}/{n}')
    Path(z, 'SHA256SUMS.txt').write_text(''.join(hashlib.sha256(Path(z, n).read_bytes()).hexdigest() + '  ' + n + '\n' for n in dateien))
    return dict(tag_name=tag, name=tag, prerelease=pre, draft=False, published_at='2026-12-25T1%d:00:00Z' % pre, assets=[dict(name=n, size=os.path.getsize(f'{z}/{n}'), browser_download_url=f'{U}/{tag}/{n}') for n in os.listdir(z)])
fest = rel('v1.12.3', False, {'PandoraOS-Air-1.12.pandora': ALT}); vorab = rel('v1.12.6-beta1', True, {'PandoraOS-Air-1.14.pandora': AIR, 'PandoraOS-Nexus-1.14.pandora': NEX})
STAB = bool(os.environ.get('STABIL')); LISTE = [vorab, fest]
if STAB: fest = rel('v1.12.5', False, {'PandoraOS-Air-1.14.pandora': AIR}); LISTE.insert(1, fest)
Path(G, 'fest.json').write_text(json.dumps(fest)); Path(G, 'alle.json').write_text(json.dumps(LISTE))
B = S = None
try:
    os.environ.get('GEBAUT') or bauen(); D = Dienst(T + '/usb'); a = T + '/a'; q = a + '/heim/patcher'; os.makedirs(q + '/caddx/833dc686a71e8e83'); os.makedirs(q + '/quellen'); os.makedirs(q + '/caddx-nexus'); Path(a, 'akku').write_text('80')
    os.symlink(HAUS + '/legal/Ascent_V18.21.10.zip', q + '/caddx/833dc686a71e8e83/Ascent_V18.21.10.zip'); h = Path(HAUS + '/legal/hisi/libs.tgz').read_bytes(); Path(q, 'quellen', hashlib.sha256(h).hexdigest()).write_bytes(h); shutil.copy(L.STOCK['17'][0], q + '/caddx-nexus/Nexus_Ascent_H_Sky_18_21_17-Caddx.img')
    A = App(a, D.tor, PATCHER_RELEASE_API=U + '/fest.json', PATCHER_RELEASES_API=U + '/alle.json')
    A.ruf(f'/api/upload?what=air&name={os.path.basename(ALT)}', Path(ALT).read_bytes(), 120)
    while not (A.ruf('/api/state')['job'] or {}).get('finished'): time.sleep(.2)
    L.IMG['1.13'] = T + '/a113.img'; Path(L.IMG['1.13']).write_bytes(A.ruf('/api/air/file', roh=True, frist=60).read())   # die veröffentlichte Fassung
    with sync_playwright() as pw:
        S = Seite(pw, A, 'de'); s = S.s; st = lambda: S.text('#air-status'); box = lambda: S.text('#air-new').replace('\n', ' ') if s.is_visible('#air-new') else ''; bild = lambda n: BILDER and S.bild(f'{BILDER}/{n}.png')
        def brett(typ, v, f=None):
            global B; B and B.ende(); os.environ.pop('PS_FASSUNG', None); g = L.Geraet(typ, v)
            if f: g.fassung = os.environ['PS_FASSUNG'] = f
            B = Brett(D.o, g)
        def beta(an):
            A.ruf('/api/beta', dict(on=an)); s.reload(); s.wait_for_selector('#unit-model option', state='attached', timeout=60000); S.bis('window.patcherBusy && !window.patcherBusy()'); s.wait_for_timeout(1500); S.ruhe(); ok('Beta-Schalter ' + ('an' if an else 'aus'), s.is_checked('#beta-on') == an)
        def verbinde():
            if B.a is None: B.steck()
            if 'trennen' in s.text_content('#connect').lower(): s.tap('#connect'); s.wait_for_timeout(500)
            for _ in range(3):
                s.tap('#connect'); s.wait_for_timeout(500)
                if s.locator('dialog.pick').count(): break
            S.waehle(); S.bis("!/connecting|verbinde …/i.test(document.getElementById('air-status').innerText)", 60); s.wait_for_timeout(800); S.ruhe(); return st()
        def holen():
            if not s.is_enabled('#air-go'): s.tap('#air-rel'); s.wait_for_timeout(500); S.ruhe()
        def haken(): s.locator('#air-new-ok').tap(); s.wait_for_timeout(500); S.ruhe(); ok('Haken gesetzt, Knopf frei', s.is_checked('#air-new-ok') and s.is_enabled('#air-go'), st())
        def fertig(soll): S.ruhe(500); e = st(); ok(f'{soll}: {e[:120]!r}', '✔' in e, B.log[-6:]); os.environ.pop('PS_FASSUNG', None); B.g.fassung = None; B.strom(); ok('läuft nach Strom aus und an', B.g.laeuft == soll, B.g.laeuft); ok('Bootlader, Werksdaten unberührt', not B.g.heil(), B.g.heil())
        def patch(soll): s.tap('#air-go'); t = S.ja(); fertig(soll); return t
        N14, N13 = L.NAME['1.14'], L.NAME['1.13']
        for typ in (472, 482):
            for v, f in (('10', None), ('17', None), ('17', '18.21.18')):
                for an in (False, True):
                    print(f'== {"Lite+" if typ == 472 else "Lite"} mit Caddx {f or "18.21." + v}, Beta {"an" if an else "aus"}'); brett(typ, v, f); beta(an); w = B.flash(); e = verbinde(); x = box(); print('  ', e, '|', x)
                    if v == '10':
                        ok('kein Hinweis', not x); holen()
                        ok('patchbar', s.is_enabled('#air-go'), st()); patch(N14 if an or STAB else N13); continue
                    ohne = STAB and not an; nam = 'Air 1.14' if ohne else 'Air 1.14 (Beta)'; ok(f'Hinweis nennt {nam}', 'neue Caddx-Software' in x and nam in x and ('Beta' in x) != ohne, x); ok('ohne Haken bereit' if ohne else 'Knopf erst nach dem Haken', s.is_enabled('#air-go') and s.is_hidden('#air-new-l') if ohne else s.is_disabled('#air-go') and not s.is_checked('#air-new-ok'), st()); bild(f'neu-{typ}-{f or v}-{int(an)}'); ohne or haken(); ok('nichts geschrieben bis hier', B.flash() == w); bild(f'neu-{typ}-{f or v}-{int(an)}-haken'); patch(N14)
                    print('-- zurück und erneut patchen'); verbinde(); ok('PandoraOS drauf: kein Hinweis', not box(), box()); s.tap('#stock'); S.ja(); s.wait_for_timeout(1500)
                    if s.locator('#ask[open]').count(): S.ja()
                    fertig('stock'); verbinde(); s.is_visible('#air-new-l') and haken(); holen(); patch(N14)
        for v in ('18.21.19', '18.22.0'):
            print('== unbekannte Caddx-Fassung', v); brett(472, '17', v); beta(False); w = B.flash(); e = verbinde(); ok(e, v in e and 'Discord' in e and not box() and s.is_disabled('#air-go')); ok('nichts geschrieben', B.flash() == w)
        if not STAB: print('== kein Netz'); NETZ['aus'] = True; brett(472, '17'); beta(False); verbinde(); ok(box(), 'Internet' in box() and s.is_disabled('#air-go') and s.is_hidden('#air-new-ok')); NETZ['aus'] = False; verbinde(); ok('mit Netz: ' + box(), 'Air 1.14' in box())
        print('== Nexus, Beta aus'); brett(4722, '17'); beta(False); w = B.flash(); e = verbinde(); ok(e + ' | ' + box(), 'Nexus' in box() and 'Air 1.14 (Beta)' in box() and s.is_disabled('#air-go')); bild('nexus'); s.locator('#air-new-ok').tap(); s.wait_for_timeout(1500); ok('Nexus-Feld da: ' + S.text('#nexus-status'), s.is_visible('#box-nexus') and '1.12.6 Beta 1' in S.text('#nexus-ver') and s.input_value('#unit-model') == '0:nexus', (s.is_visible('#box-nexus'), S.text('#nexus-ver'), s.input_value('#unit-model'))); bild('nexus-feld'); ok('andere Beta-Geräte bleiben weg', s.eval_on_selector_all('#unit-model option', 'x => x.map((o) => o.value)') == ['0:ascent', '0:nexus'], s.eval_on_selector_all('#unit-model option', 'x => x.map((o) => o.value)')); ok('nichts geschrieben', B.flash() == w)
        ok('keine Seitenfehler', not S.fehler, S.fehler); ok('nichts von fremden Servern', not S.fremd, S.fremd[:3]); S.ende()
    x = A.ende(); ok('Leitung ohne Verstoß', any('offen=0 verstoesse=[]' in z for z in x), x)
except BaseException:
    print('Neustarts', B and B.log[-6:])
    try: print('Status:', S.text('#air-status')); print(S.s.locator('#log').text_content()[-2500:]); S.bild(str(M) + '/fehler-neu.png')
    except Exception: pass
    print('\n'.join(A.zeilen[-8:])); raise
finally:
    try: B and B.ende()
    except Exception: pass
    if A.p.poll() is None: A.tot()
    GS.shutdown(); shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
