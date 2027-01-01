#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""nexus.py ARBEITSORDNER - Caddx Nexus X5S durch die Seite der App: Flugsteuerung (Attrappe mit echtem MSP) und Video-Teil (Modell aus
pruefstand-nexus mit Caddx' echtem Updateprogramm) am USB. Eingebaut wird 1.14 (NEXUS_NEU), geupdatet von der Testfassung 1.13-nx6 (NEXUS_ALT)."""
import base64, hashlib, os, shutil, sys, tempfile, threading, time, zipfile
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../../..')  # der Arbeitsordner
M = os.path.abspath(sys.argv[1]); HIER = os.path.dirname(os.path.realpath(__file__)); P = HAUS + '/work/pruefstand-nexus/geraete/nexus-aio/modell'
import importlib.util; sp = importlib.util.spec_from_file_location('nexusmodell', P + '/nexus.py'); N = importlib.util.module_from_spec(sp); sp.loader.exec_module(N)
sys.path.insert(0, HIER)
from app import *; import app as APP; from usbdienst import *; from seite import *; from brett import Brett; from pathlib import Path
q = open(P + '/patcher_seite.py').read(); exec(q[q.index('def crc8'):q.index('fc = FC()')])   # die Attrappe der Flugsteuerung
W = HAUS + '/work/bau/'; RA = os.environ.get('NEXUS_ALT', W + 'nexus-arbeit/PandoraOS-Nexus-1.13-nx6.pandora'); IA = os.environ.get('NEXUS_ALT_IMG', W + 'nexus-arbeit/Ascent_H_Sky_18_21_17.img'); RN = os.environ.get('NEXUS_NEU', W + 'air-1.14-paket/PandoraOS-Nexus-1.14.pandora'); IN = os.environ.get('NEXUS_NEU_IMG', W + 'air-1.14-arbeit/nexus/Ascent_H_Sky_18_21_17.img')
CADDX = HAUS + '/legal/stock/Ascent_H_Sky_18_21_17.img'; ROOT, FPV = (str(next(Path(W + 'lite-arbeit').glob(x))) for x in ('c17/rootfs/*/ubifs', 'caddx17/*/ubifs/fpv'))
T = tempfile.mkdtemp(prefix='nexus-', dir=APP.B); BILDER = os.environ.get('BILDER'); schlecht = 0; A = S = B = None
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)
def aus_image(p, n):
    z = f'{T}/{n}'; Path(z + '.ubi').write_bytes(N.image(Path(p).read_bytes())[0][4][2]); subprocess.run(['ubireader_extract_files', '-k', '-o', z, z + '.ubi'], check=True, capture_output=True); u = next(Path(z).rglob('ar_fpvhs_upgrade')); u.chmod(0o755); return str(u), (u.parent / 'air/VERSION').read_text().strip()
fc = FC()
def fcdienst(k):
    while True:
        d = k.recv(4096)
        if not d: return
        fc.rein(d); o, fc.aus = fc.aus, b''; o and k.sendall(o)
try:
    os.environ.get('GEBAUT') or bauen(); (_, VA), (UPD, VN) = aus_image(IA, 'a'), aus_image(IN, 'n'); assert VA != VN; bei = T + '/bei'; os.makedirs(bei); shutil.copy(RA, bei); shutil.copy(RN, bei)
    SHIM = T + '/mtd_shim.so'; subprocess.run([HAUS + '/musl-arm/bin/arm-linux-musleabi-gcc', '-shared', '-fPIC', '-O1', '-w', '-o', SHIM, P + '/mtd_shim.c'], check=True); g = N.Nexus(CADDX, ROOT, FPV, UPD, SHIM, variante='X5S', andere='leer'); g.kenne(VA, Path(IA).read_bytes()); g.kenne(VN, Path(IN).read_bytes())
    z = zipfile.ZipFile(T + '/caddx.zip', 'w', zipfile.ZIP_DEFLATED, compresslevel=1); z.write(CADDX, 'Ascent_V18.21.17/Ascent_H_Sky_18_21_17.img'); z.close(); zf = zipfile.ZipFile(T + '/falsch.zip', 'w'); zf.writestr('Ascent_V18.21.10/Ascent_H_Sky_18_21_10.img', b'x' * 1000); zf.close()
    D = Dienst(T + '/usb'); h = Path(HAUS + '/legal/hisi/libs.tgz').read_bytes(); d = T + '/a/heim/patcher/quellen'; os.makedirs(d); Path(d, hashlib.sha256(h).hexdigest()).write_bytes(h); open(T + '/a/akku', 'w').write('80')
    env = dict(PATCHER_BESIDE=bei, PATCHER_NO_CADDX_DOWNLOAD='1'); A = App(T + '/a', D.tor, **env); B = Brett(D.o, g); F = Anschluss(D.o, 0x0483, 0x5740, fcdienst, 'FC')
    with sync_playwright() as pw:
        S = Seite(pw, A, os.environ.get('SPRACHE', 'en')); s = S.s; st = lambda: S.text('#nexus-status')
        ok('ohne Beta-Schalter nicht in der Liste', not s.locator('#unit-model option[value="0:nexus"]').count())
        def liste(knopf, n=0):
            """Knopf drücken; fragt die App nach dem Gerät, das n-te nehmen."""
            s.tap(knopf); s.wait_for_timeout(700)
            if s.locator('dialog.pick').count(): S.waehle(n)
            S.ruhe()
        s.tap('#connect'); s.wait_for_timeout(500); s.locator('dialog.pick').count() or s.tap('#connect'); S.waehle(); s.wait_for_selector('#air-new', state='visible', timeout=60000); e = S.text('#air-new').replace('\n', ' '); ok('am Feld der Lite+ erkannt, Knopf gesperrt: ' + e[:90], 'Nexus' in e and s.is_disabled('#air-go')); s.tap('#connect'); s.wait_for_timeout(700)
        S.beta(); S.geraet('0:nexus'); s.eval_on_selector('#box-nexus details', 'd => d.open = true')
        def verbinde():
            if s.evaluate("!!document.querySelector('#nexus-unit b')"): liste('#nexus-connect')
            liste('#nexus-connect'); ok('verbunden', s.evaluate("!!document.querySelector('#nexus-unit b')"), st())
        def pruefe(soll):
            e = S.ruhe(500) or st(); ok(f'{soll}: {e[:110]!r}', '✔' in e, B.log[-4:]); B.strom(); ok(f'nach Strom aus und an läuft {soll}', g.laeuft == soll, g.laeuft); ok('Bootlader, Umgebung, Flugsteuerung unberührt', not g.heil(), g.heil()); s.wait_for_timeout(1500); verbinde()
        verbinde(); ok('ohne erkannte Flugsteuerung kein Einbau', s.is_disabled('#nexus-go'))
        for name, k in dict(inav=dict(variante=b'INAV'), alt=dict(version=(4, 4, 3), kreisel=15, lage=16), kreisel=dict(kreisel=7), stumm=dict(stumm=True)).items(): fc.setze(**k); liste('#nexus-fcgo'); ok(f'Flugsteuerung {name} abgelehnt: ' + st().split('\n')[0][:80], '✖' in st() and s.is_disabled('#nexus-go'))
        fc.setze(version=(26, 12, 0)); liste('#nexus-fcgo'); ok('X5S erkannt: ' + S.text('#nexus-fc')[:80], 'X5S' in S.text('#nexus-fc'), st()); BILDER and S.bild(BILDER + '/nexus.png')
        wahl = lambda n: (s.select_option('#nexus-ver', 'file:' + os.path.basename(n)), s.wait_for_timeout(300))
        def zip_(p):
            s.wait_for_selector('#ask[open]', timeout=90000)
            with s.expect_file_chooser() as f: s.tap('#ask-yes')
            f.value.set_files(p)
        print('== Einbau, Caddx-ZIP von Hand, erst die falsche'); wahl(RA); s.tap('#nexus-go'); zip_(T + '/falsch.zip'); S.ruhe(); ok('falsche ZIP abgelehnt: ' + st()[:90], '✖' in st()); s.tap('#nexus-go'); zip_(T + '/caddx.zip'); S.ja(); pruefe(VA)
        print('== Update'); wahl(RN); s.tap('#nexus-go'); S.ja(); pruefe(VN)
        print('== zurück, die Caddx-Bank ist überschrieben'); s.tap('#nexus-stock'); S.ja(); s.wait_for_timeout(500); S.ja(); pruefe('stock')
        print('== Kabel ab beim Senden'); wahl(RN); v = B.flash(); s.tap('#nexus-go'); S.ja(); S.warte('#nexus-status', r'[1-4]\d ?%', 200); B.zieh(); S.ruhe(120); ok('sagt es: ' + st()[:140].replace('\n', ' '), '✖' in st()); ok('nichts geschrieben', B.flash() == v); B.strom(); B.steck(); s.wait_for_timeout(1500); verbinde()
        print('== Strom weg beim Schreiben'); g.schnitt = 300; g.aus(); B.zieh(); g.ein(); B.steck(); s.wait_for_timeout(1500); verbinde(); s.tap('#nexus-go'); S.ja(); S.ruhe(500); ok('kein Erfolg: ' + st()[:140].replace('\n', ' '), '✖' in st()); ok('Hinweis auf den halben Einbau', s.is_visible('#nexus-keep')); B.strom(); ok('startet noch mit Caddx', g.laeuft == 'stock' and not g.heil()); B.a or B.steck(); s.wait_for_timeout(1500); verbinde(); s.tap('#nexus-go'); S.ja(); pruefe(VN)
        print('== Rettung'); s.tap('#nexus-rescue'); S.ja(); pruefe('stock'); ok('Flugsteuerung nur gelesen', not fc.verstoss and set(fc.gefragt) == {1, 2, 3, 4, 0x300a}, fc.verstoss)
        ok('keine Seitenfehler', not S.fehler, S.fehler); ok('nichts von fremden Servern', not S.fremd, S.fremd[:3]); S.ende()
    x = A.ende(); ok('Leitung ohne Verstoß', any('offen=0 verstoesse=[]' in z for z in x), x)
except BaseException:
    print('Neustarts', B and B.log[-6:])
    try: print('Status:', S.text('#nexus-status'), S.text('#ask')); print(S.s.locator('#log').text_content()[-2000:]); S.bild((BILDER or T) + '/fehler.png')
    except Exception: pass
    print('\n'.join(A.zeilen[-8:]) if A else ''); raise
finally:
    try: B and B.ende()
    except Exception: pass
    if A and A.p.poll() is None: A.tot()
    shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
