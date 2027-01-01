#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""lite.py ARBEITSORDNER [teil ...] - Ascent Lite+ und Lite durch die Seite der App, mit dem Modell der Air Unit aus pruefstand-lite (Caddx'
echte Updateprogramme 18.21.10 und 18.21.17 und unsere aus dem jeweiligen Image) am USB. Teile: einbau, abbruch, schlaf, akku, sperre, lite.
AIR_NEU, AIR_ALT: die Pakete 1.14 und 1.13."""
import hashlib, importlib.util, os, sys, tempfile, threading, time
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../../..')  # der Arbeitsordner
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__)))
from app import *; from usbdienst import *; from seite import *; from brett import Brett; from pathlib import Path
_s = importlib.util.spec_from_file_location('litemodell', os.environ.get('LITE_MODELL', HAUS + '/work/pruefstand-lite/geraete/ascent-lite/modell/lite.py')); L = importlib.util.module_from_spec(_s); _s.loader.exec_module(L)
M = Path(sys.argv[1]).resolve(); teile = sys.argv[2:] or ['einbau', 'abbruch', 'schlaf', 'akku', 'sperre', 'lite']; R = os.environ.get('AIR_NEU', HAUS + '/work/bau/air-1.14-paket/PandoraOS-Air-1.14.pandora'); R0 = os.environ.get('AIR_ALT', HAUS + '/work/bau/1.12.5-beta1-paket/PandoraOS-Air-1.13.pandora'); NEU, ALT = 'PandoraOS Air 1.14', 'PandoraOS Air 1.13'
T = tempfile.mkdtemp(prefix='lite-', dir=str(M)); BILDER = os.environ.get('BILDER'); schlecht = 0
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)

def brett(usb, v='10', typ=472, **k): return Brett(usb, L.Geraet(typ, v, **k))

def app():
    os.makedirs(T + '/a', exist_ok=True); open(T + '/a/akku', 'w').write('80'); a = App(T + '/a', D.tor); h = Path(HAUS + '/legal/hisi/libs.tgz').read_bytes(); q = T + '/a/heim/patcher/quellen'; os.makedirs(q, exist_ok=True); Path(q, hashlib.sha256(h).hexdigest()).write_bytes(h); c = T + '/a/heim/patcher/caddx-nexus'; os.makedirs(c, exist_ok=True); shutil.copy(L.STOCK['17'][0], c + '/Nexus_Ascent_H_Sky_18_21_17-Caddx.img'); return a
def mach(p):
    """Das fertige Image, wie es der Kern der App baut."""
    A.ruf(f'/api/upload?what=air&name={os.path.basename(p)}', Path(p).read_bytes(), 120)
    for _ in range(600):
        j = A.ruf('/api/state')['job']
        if j and j['finished']: break
        time.sleep(.2)
    assert not j.get('error'), j; return A.ruf('/api/air/file', roh=True, frist=60).read()
B = None; S = None
try:
    os.environ.get('GEBAUT') or bauen(); D = Dienst(T + '/usb')
    z = T + '/a/heim/patcher/caddx/833dc686a71e8e83'; os.makedirs(z); os.symlink(HAUS + '/legal/Ascent_V18.21.10.zip', z + '/Ascent_V18.21.10.zip'); A = app()
    b = mach(R); ok(f'Image 1.14 vom Kern der App bytegleich mit dem Bau: {hashlib.sha256(b).hexdigest()[:12]}', b == Path(L.IMG['1.14']).read_bytes())
    L.IMG['1.13'] = T + '/a113.img'; Path(L.IMG['1.13']).write_bytes(mach(R0))   # die veröffentlichte Fassung; das Rezept prüft ihre Summe
    with sync_playwright() as pw:
        S = Seite(pw, A, os.environ.get('SPRACHE', 'en')); s = S.s; st = lambda: S.text('#air-status')
        def datei(p): S.s.set_input_files('#air-file', p); S.ruhe(); return st()
        def verbinde():
            if S.s.locator('#air-go').is_visible() and B.a is None: B.steck()
            for _ in range(2):
                S.s.tap('#connect'); S.s.wait_for_timeout(400)
                if S.s.locator('dialog.pick').count(): break
            S.waehle(); S.bis("!/connecting|verbinde …/i.test(document.getElementById('air-status').innerText)", 30); S.s.wait_for_timeout(500); return st()
        def flash(): S.s.tap('#air-go'); return S.ja()
        def fertig(soll):
            S.ruhe(500); e = st(); ok(f'{soll}: {e[:140]!r}', '✔' in e, B.log[-6:]); B.strom(); ok(f'nach Strom aus und an läuft {soll}', B.g.laeuft == soll, B.g.laeuft); ok('Bootlader, Umgebung, Werksdaten unberührt', B.g.heil() == [], B.g.heil())
        if 'einbau' in teile:
            print('== Lite+: einbauen, Update, zurück'); B = brett(D.o, andere='leer'); BILDER and S.bild(BILDER + '/lite-1.png'); print('  ', datei(R0)); e = verbinde(); ok('verbunden: ' + e, s.is_enabled('#air-go'))
            t = flash(); ok('Frage nennt das Gerät', 'Lite+' in t, t); S.warte('#air-status', r'[2-6]\d ?%'); BILDER and S.bild(BILDER + '/lite-2.png'); fertig(ALT)
            datei(R); verbinde(); flash(); fertig(NEU); verbinde(); s.tap('#stock'); S.ja(); S.s.wait_for_timeout(1500)
            if s.locator('#ask[open]').count(): S.ja()
            fertig('stock'); ok('zurück auf Caddx 18.21.17, passend zum Kernel', B.g.caddx_jetzt == '17', B.g.caddx_jetzt); B.ende()
            print('== Lite+ mit Caddx 18.21.17: 1.14 direkt'); B = brett(D.o, '17', andere='leer'); datei(R); e = verbinde(); ok('verbunden: ' + e, s.is_enabled('#air-go')); flash(); fertig(NEU); B.ende()
        if 'abbruch' in teile:
          if 'nur' not in teile:
            print('== Kabel ab beim Senden'); B = brett(D.o, andere='leer'); datei(R); verbinde(); v = B.flash(); flash(); S.warte('#air-status', r'[1-4]\d ?%'); B.zieh(); t = time.time(); S.ruhe(60); e = st(); ok(f'sagt es nach {time.time() - t:.0f} s: {e[:170]!r}', '✖' in e); ok('nichts geschrieben', B.flash() == v)
            B.strom(); B.steck(); verbinde(); flash(); fertig(NEU); B.ende()
            print('== App abgeschossen beim Senden'); B = brett(D.o, andere='leer'); datei(R); verbinde(); v = B.flash(); flash(); S.warte('#air-status', r'[1-4]\d ?%'); A.tot(); time.sleep(1); S.zu(); ok('nichts geschrieben', B.flash() == v, [n for n, h in B.flash().items() if h != v[n]])
            A = app(); S.auf(A); s = S.s; ok('die App weiß es noch', A.ruf('/api/state')['writing']['air-sends']); datei(R); e = verbinde(); ok('erklärt den Update-Modus: ' + e[:150], '✖' in e and s.is_disabled('#air-go')); B.strom(); verbinde(); flash(); fertig(NEU); B.ende()
          if True:
            print('== App abgeschossen beim Schreiben'); B = brett(D.o, andere='leer'); datei(R); verbinde(); flash(); S.warte('#air-status', r'(8[3-9]|9\d) ?%', 200); A.tot(); S.zu(); time.sleep(45); heil = B.g.heil(); B.strom(); w = B.g.laeuft
            ok(f'das Gerät startet danach ({w})', w in (NEU, 'stock') and heil == [], B.log); A = app(); S.auf(A); s = S.s; ok('Vermerk übersteht es', A.ruf('/api/state')['writing']['air']); datei(R); e = verbinde(); ok('verbindet neu: ' + e[:150], '✖' not in e); ok('Vermerk ist weg', not A.ruf('/api/state')['writing']['air']); w == 'stock' and (flash(), fertig(NEU)); B.ende()
            print('== Strom weg beim Schreiben'); B = brett(D.o, andere='leer'); B.zieh(); B.g.aus(); B.g.schnitt = 200; B.g.ein(); B.steck(); datei(R); verbinde(); flash(); S.ruhe(400); e = st(); ok('kein Erfolg gemeldet: ' + e[:170], '✔' not in e, B.log); B.strom(); ok('startet noch mit Caddx', B.g.laeuft == 'stock'); verbinde(); flash(); fertig(NEU); B.ende()
        if 'schlaf' in teile:
            print('== Android friert die Seite 20 s ein (Anruf, Bildschirm aus, falls die Vorkehrungen der App nicht greifen)')
            for wann in (r'[1-3]\d ?%', r'(8[3-9]|9\d) ?%'):
                B = brett(D.o, andere='leer'); datei(R); verbinde(); flash(); S.warte('#air-status', wann, 200); s.evaluate("window.__l = 0; window.__t = performance.now(); setInterval(() => { const x = performance.now(); __l = Math.max(__l, x - __t); __t = x; }, 50)"); c = S.c.new_cdp_session(S.s); c.send('Debugger.enable'); c.send('Debugger.pause'); time.sleep(20); c.send('Debugger.resume'); c.send('Debugger.disable'); s.wait_for_timeout(200); l = s.evaluate('__l'); ok(f'die Seite stand wirklich ({l / 1000:.0f} s)', l > 19000); S.ruhe(400); e = st(); ok('klare Auskunft: ' + e[:150], '✔' in e or '✖' in e)
                if '✖' in e: ok('Gerät startet noch', B.g.laeuft in ('stock', NEU)); B.strom(); verbinde(); flash()
                fertig(NEU); B.ende()
        if 'akku' in teile:
            print('== Akku des Handys fast leer'); B = brett(D.o, andere='leer'); v = B.flash(); datei(R); verbinde(); open(T + '/a/akku', 'w').write('12'); flash(); S.ruhe(60); e = st(); ok('abgelehnt: ' + e[:150], '12' in e and '✖' in e); ok('nichts gesendet', B.flash() == v and not B.log); open(T + '/a/akku', 'w').write('80'); B.ende()
        if 'sperre' in teile:
            print('== falsche Geräte'); a = Anschluss(D.o, 0x0483, 0x5740, lambda k: k.recv(1), 'FC'); s.tap('#connect'); s.wait_for_timeout(1200)
            if not s.locator('dialog.pick').count(): s.tap('#connect'); s.wait_for_timeout(1200)
            ok('Flugsteuerung steht nicht in der Liste: ' + s.inner_text('dialog.pick .sub'), s.locator('.unitpick').count() == 0); BILDER and s.screenshot(path=BILDER + '/liste-leer.png'); a.zieh(); s.locator('dialog.pick .btns button').tap()
            a = Anschluss(D.o, 0x1d6b, 0x104, lambda k: k.recv(1), 'OPENIPC-HI3516CV6XX', 'e0,0a'); [A.ruf(f"/api/serial/allow?id={u['id']}") for u in A.ruf('/api/serial/list')]; time.sleep(.6); s.tap('#connect'); s.wait_for_timeout(1200); e = st(); ok('OpenIPC als Netzwerkgerät: ' + e[:120], 'OpenIPC' in e); s.locator('dialog.pick .btns button').tap(); a.zieh()
            print('== Lite+ mit Caddx 18.21.17 und Air 1.13'); B = brett(D.o, '17'); datei(R0); v = B.flash(); e = verbinde(); x = S.text('#air-new'); ok('kein 1.13, dafür Hinweis auf 1.14 mit Häkchen: ' + x[:200].replace('\n', ' '), '1.14' in x and s.is_visible('#air-new') and s.is_disabled('#air-go')); BILDER and S.bild(BILDER + '/sperre17.png')
            s.evaluate("document.getElementById('air-go').disabled = false"); s.tap('#air-go'); s.wait_for_timeout(800); ok('Knopf von Hand freigegeben: trotzdem nein', not s.locator('#ask[open]').count()); ok('nichts geschrieben', B.flash() == v); B.ende()
        if 'lite' in teile:
            print('== Ascent Lite ohne Plus'); B = brett(D.o, '17', typ=482, andere='leer'); datei(R); e = verbinde(); ok('verbunden: ' + e, s.is_enabled('#air-go') and 'Lite' in S.text('#unit') and 'Lite+' not in S.text('#unit'), S.text('#unit')); ok('freigegeben: keine Beta-Warnung', s.is_hidden('#right-beta')); t = flash(); ok('keine Beta-Warnung in der Frage', 'BETA' not in t, t); fertig(NEU); B.ende()
        ok('keine Seitenfehler', not S.fehler, S.fehler); ok('nichts von fremden Servern', not S.fremd, S.fremd[:3]); S.ende()
    x = A.ende(); ok('Leitung ohne Verstoß', any('offen=0 verstoesse=[]' in z for z in x), x)
except BaseException:
    print('Neustarts', B and B.log[-6:])
    try: print('Status:', S.text('#air-status')); print(S.s.locator('#log').text_content()[-2500:]); S.bild(T + '/../fehler.png')
    except Exception: pass
    print('\n'.join(A.zeilen[-8:])); raise
finally:
    try: B and B.ende()
    except Exception: pass
    if A.p.poll() is None: A.tot()
    shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
