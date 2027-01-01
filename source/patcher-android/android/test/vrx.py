#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""vrx.py [teil ...] - Ascent VRX ohne Pro durch die Seite der App, am Installationsprüfstand (pruefstand-avrx/installation: Caddx' und unsere
echten Programme unter qemu). AVRX_RAM=/dev/shm/avrx/<name>, vorher dort teile.py; die Vorlagen dürfen Verweise auf die Platte
sein, das laufende Gerät nicht (Schutz im Updateprogramm: nur RAM eingehängt). Teile: einbau, kabel, app, sperre."""
import os, sys, tempfile, shutil, time
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../../..')  # der Arbeitsordner
PS = os.environ.get('PRUEFSTAND', HAUS + '/work/pruefstand-avrx/installation'); sys.path[:0] = [os.path.dirname(os.path.realpath(__file__)), PS]
from geraet import *
import geraet as G
from app import *; import app as APP; from usbdienst import Dienst; import usbdienst; from seite import *
from pathlib import Path
teile = sys.argv[1:] or ['einbau', 'kabel', 'app', 'sperre']; BILDER = os.environ.get('BILDER'); schlecht = 0; T = tempfile.mkdtemp(prefix='vrx-', dir=APP.B)
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)
nr = 0
def geraet(name, stand=None):
    global nr; nr += 1
    for f in os.listdir(U): os.unlink(U + '/' + f)
    g = Geraet(f'{R}/{name}', b''.join(stand[n] for n, _, _ in STUECKE) if stand else caddx_nand(0)); os.rmdir(g.D + '/usb'); os.symlink(U, g.D + '/usb'); g.port_nr = nr * 1000; g.start(); return g
def schluss(g): g.schluss(); shutil.rmtree(g.D, ignore_errors=True)   # /dev/shm gehört allen: ein Gerät zur Zeit
def bild(g): return {n: g.lies(n) for n, _, _ in STUECKE}
def laeuft(g, art, sek=300): return g.warte(lambda: g.zustand == art and getattr(g, 'port', None) and g.port.offen, sek)
A = S = g = None; U = T + '/usb'
try:
    os.environ.get('GEBAUT') or bauen(); D = Dienst(U); h = T + '/a/heim/patcher/caddx/833dc686a71e8e83'; os.makedirs(h); os.symlink(HAUS + '/legal/Ascent_V18.21.10.zip', h + '/Ascent_V18.21.10.zip'); open(T + '/a/akku', 'w').write('80'); A = App(T + '/a', D.tor)
    with sync_playwright() as pw:
        S = Seite(pw, A, os.environ.get('SPRACHE', 'en')); s = S.s; st = lambda: S.text('#vrx-status'); S.beta(); S.geraet('1:avrx')
        def verbinde(n=0):
            S.s.tap('#vrx-connect'); S.s.wait_for_timeout(500)
            if not S.s.locator('dialog.pick').count(): S.s.tap('#vrx-connect')
            S.waehle(n); S.s.wait_for_timeout(500); S.warte('#vrx-status', r'^(?!connecting)', 60); S.s.wait_for_timeout(500); return st()
        def lauf(frist=900, bis=None):
            """Bis die Seite fertig ist; meldet sich das Gerät neu, wählt der Mensch es aus. Gibt die Meldungen zurück."""
            e = time.time() + frist; m = []; S.s.wait_for_timeout(300)
            while time.time() < e:
                t = st().split('\n')[0]; t in m or m.append(t)
                if bis and bis(): return m
                if not S.s.evaluate('window.patcherBusy()'): return m
                if S.s.locator('#vrx-reselect').is_visible() and not S.s.locator('dialog.pick').count() and any(f.endswith('.json') for f in os.listdir(U)):
                    S.s.tap('#vrx-reselect')
                    try: S.waehle(0, 60)
                    except Exception as x: print('   wählen:', str(x)[:100])
                S.s.wait_for_timeout(100)
            raise TimeoutError(m[-3:])
        def paket(p=PAKET): S.s.set_input_files('#vrx-file', p); lauf(); return st()
        def flash():
            S.s.tap('#vrx-go'); S.s.wait_for_selector('#ask[open]', timeout=90000); BILDER and S.s.screenshot(path=BILDER + '/vrx-frage.png'); return S.ja()
        neu = None
        def fertig(soll, v):
            t = st(); ok('✔: ' + t[:120].replace('\n', ' '), '✔' in t, g.log[-6:]); g.strom_weg('Probe'); g.warte(lambda: g.zustand == 'aus', 30); time.sleep(1); g.start(); ok(f'nach Strom aus und an läuft {soll}', laeuft(g, soll), (g.zustand, g.log[-4:])); n = bild(g); f = [k for k in v if k in ('kette', 'daten', 'ende', 'userapp0') and n[k] != v[k]]; ok('nichts außerhalb verändert, Flash-Regeln eingehalten', not f and not g.regel, (f, g.regel[:3])); return n
        if set(teile) & {'einbau', 'kabel', 'app'}:
            print('== PandoraOS einbauen', flush=True); g = geraet('e'); laeuft(g, 'stock'); v = bild(g); e = paket(); ok('Paket zusammengesetzt: ' + e[:80], '✖' not in e); e = verbinde(); ok('verbunden: ' + e, '✖' not in e); t = flash(); ok('Warnung steht in der Frage', 'BETA' in t); m = lauf(); print('  ', ' | '.join(x[:60] for x in m[:4])); neu = fertig('fpvos', v)
        if 'einbau' in teile:
            print('== zurück zu Caddx', flush=True); s.wait_for_timeout(500); e = verbinde(); ok('verbunden: ' + e, '✖' not in e); v = bild(g); s.evaluate("document.getElementById('vrx-stock').closest('details').open = true"); s.tap('#vrx-stock'); S.ja(); s.wait_for_timeout(1000); s.wait_for_selector('#ask[open]', timeout=120000); S.ja(); lauf(); n = fertig('stock', v); c = caddx_nand(0); ok('Kernel und Gerätebaum wie von Caddx', all(n[k].rstrip(b'\xff') == c[o:o + l].rstrip(b'\xff') for k, o, l in STUECKE if k in ('kernel', 'dtb')))
        g and schluss(g)
        def weiter(titel):
            """Rettung: neu verbinden und noch einmal einspielen."""
            ok('das Gerät meldet sich wieder', laeuft(g, 'fpvos', 600), (g.zustand, g.log[-4:])); e = verbinde(); ok('neu verbunden: ' + e[:100], '✖' not in e or 'writing' in e); paket(); flash(); lauf(); n = fertig('fpvos', v); ok(titel + ': am Ende derselbe Stand', all(n[k] == neu[k] for k in ('kernel', 'dtb')))
        if 'kabel' in teile:
            print('== Kabel ab beim Senden', flush=True); g = geraet('k', neu); laeuft(g, 'fpvos'); v = bild(g); verbinde(); D.bremse = 1_000_000; flash(); lauf(bis=lambda: re.search(r'[2-5]\d ?%', st())); g.port.zu(); D.bremse = 0; lauf(120); e = st(); ok('fängt sich nach dem Wiederanstecken selbst oder sagt es: ' + e[:200].replace('\n', ' '), '✔' in e or '✖' in e); ok('Kernel und Gerätebaum unberührt', g.lies('kernel') == v['kernel'] and g.lies('dtb') == v['dtb'])
            g.strom_weg('Rettung'); g.warte(lambda: g.zustand == 'aus', 30); time.sleep(1); g.start(); weiter('Kabel ab'); schluss(g)
        if 'app' in teile:
            print('== Kabel ab, während der VRX schreibt', flush=True); g = geraet('w', neu); laeuft(g, 'fpvos'); v = bild(g); verbinde(); flash(); lauf(bis=lambda: len(g.buch) > 20); p = g.port; p.zu(); n = len(g.buch); s.wait_for_timeout(5000); ok(f'der VRX schreibt ohne Kabel weiter ({n} -> {len(g.buch)} Schritte)', len(g.buch) > n); p.auf(); lauf(); e = st(); print('   Auskunft:', e[:250].replace('\n', ' ')); laeuft(g, 'fpvos', 600); ok('sagt, wie es steht', '✔' in e or '✖' in e)
            if '✔' not in e: s.wait_for_timeout(15000); weiter('Kabel ab beim Schreiben')
            else: fertig('fpvos', v)
            schluss(g)
            print('== App abgeschossen, während der VRX schreibt (ab Caddx, mit Kernel)', flush=True); g = geraet('t'); laeuft(g, 'stock'); v = bild(g); verbinde(); flash(); lauf(bis=lambda: any(x[0] == 'kernel' for x in g.buch)); A.tot(); S.zu(); n = 0
            while n < 60 and (g.zustand != 'fpvos'): n = 0 if (z := len(g.buch)) != getattr(g, 'zuletzt', -1) else n + 1; g.zuletzt = z; time.sleep(.2)
            ok('der VRX schreibt es allein fertig: Kernel und Gerätebaum ganz', all(bild(g)[k] == neu[k] for k in ('kernel', 'dtb')) and g.uboot()[0] == 'fpvos', g.log[-4:])
            A = App(T + '/a', D.tor); S.auf(A); s = S.s; s.wait_for_timeout(2500); BILDER and S.bild(BILDER + '/vrx-erinnert.png'); ok('die App erinnert an den Strom', s.locator('#vrx-keep').is_visible() and S.app.ruf('/api/state')['writing'].get('avrx')); e = verbinde(); print('   Auskunft:', e[:250].replace('\n', ' ')); paket(); flash(); lauf(); fertig('fpvos', v); ok('die Erinnerung ist weg', not S.app.ruf('/api/state')['writing'].get('avrx')); schluss(g)
        if 'sperre' in teile:
            print('== falsche Datei, falsches Gerät', flush=True); g = geraet('s'); laeuft(g, 'stock'); v = bild(g); e = paket(HAUS + '/work/bau/1.12.5-beta1-paket/PandoraOS-1.12.4-P1-Air.pandora-p1'); ok('P1-Paket abgelehnt: ' + e[:100], '✖' in e); open(T + '/x.fwu', 'wb').write(open(BASIS, 'rb').read()); e = paket(T + '/x.fwu'); ok('fpvOS-Paket abgelehnt: ' + e[:100], '✖' in e)
            S.geraet('0:ascent'); s.tap('#connect'); s.wait_for_timeout(500); s.locator('dialog.pick').count() and S.waehle(); s.wait_for_timeout(2500); e = S.text('#air-status'); ok('VRX beim Lite+ abgelehnt: ' + e[:100], '✖' in e); ok('nichts geschrieben', bild(g) == v and not g.buch); schluss(g)
        ok('keine Seitenfehler', not S.fehler, S.fehler); ok('nichts von fremden Servern', not S.fremd, S.fremd[:3]); S.ende()
    x = A.ende(); ok('Leitung ohne Verstoß', any('offen=0 verstoesse=[]' in z for z in x), x)
except BaseException:
    try: print('Status:', S.text('#vrx-status')); print(S.s.locator('#log').text_content()[-2000:]); S.bild((BILDER or T) + '/fehler.png')
    except Exception: pass
    print('\n'.join((g.log if g else [])[-10:])); print('\n'.join(A.zeilen[-6:]) if A else ''); raise
finally:
    try: g and schluss(g)
    except Exception: pass
    if A and A.p.poll() is None: A.tot()
    shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
