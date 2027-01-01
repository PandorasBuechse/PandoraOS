#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""aio.py - BETAFPV P1 AIO durch die Seite der App, am Prüfstand pruefstand-p1aio (echtes Updateprogramm und Startskripte, Lader nachgebaut):
Update, zurück auf BETAFPV, Rettung aus dem Lademodus (HID), Original-Firmware und OpenIPC ohne einen Schreibvorgang abgelehnt."""
import hashlib, os, shutil, signal, subprocess, sys, tempfile, threading, time, urllib.error; signal.signal(signal.SIGTERM, lambda *a: sys.exit(1))
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../../..')  # der Arbeitsordner
HIER = os.path.dirname(os.path.realpath(__file__)); P = HAUS + '/work/pruefstand-p1aio/geraete/p1-aio'; PK = HAUS + '/work/hardware/p1-aio/paket/PandoraOS-1.12.5-beta%d-P1-AIO.pandora-p1'
sys.path.insert(0, HIER); from app import *; import app as APP; from usbdienst import *; from seite import *; from pathlib import Path
T = tempfile.mkdtemp(prefix='aio-', dir=APP.B); BILDER = os.environ.get('BILDER'); schlecht = 0; A = S = K = None
SPERRE = "'p1-aio'" in open(HIER + '/../../web/freigabe.js').read().split('CHECK_ONLY =')[1].split(']')[0]  # Einbau gesperrt: Pakete fertig aus dem Archiv, geprüft wird der Rückweg
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)
class Kabel:
    """Das Board am USB: folgt seinem Zustand. Im Lademodus HID, sonst seriell."""
    def __init__(self, usb, B): self.usb, self.B, self.l, self.a, self.was, self.steckt, self.lebt = usb, B, threading.RLock(), None, None, True, True; threading.Thread(target=self.wache, daemon=True).start()
    def wache(self):
        while self.lebt:
            time.sleep(.1)
            with self.l: u = self.B.usb() if self.steckt else None; was = u and (u, self.B.starts, self.B.tty)
            if was == self.was: continue
            if self.a: self.a.zieh(); self.a = None
            self.was = was
            if not u: continue
            v, p = (int(x, 16) for x in u.split(':'))
            if self.B.zustand == 'lader': self.a = Anschluss(self.usb, v, p, self.lader, klassen='03')
            elif self.B.zustand == 'pandora': self.a = Anschluss(self.usb, v, p, pty_bruecke(self.B.tty), 'fpvos-p1-aio')
            else: self.a = Anschluss(self.usb, v, p, lambda k: k.recv(1), klassen='03' if self.B.zustand == 'stock' else 'e0,0a')
    def lader(self, k):
        p = b''
        while d := k.recv(65536):
            p += d
            while len(p) >= 48 and len(p) >= (n := int.from_bytes(p[16:20], 'little')):
                with self.l: r = self.B.lader.paket(p[:n]) if self.B.lader else None
                p = p[n:]; r and k.sendall(r)
    def strom(self):
        with self.l: self.B.strom(False)
        time.sleep(3)
        with self.l: self.B.strom(True)
    def warte(self, z, sek=300):
        for _ in range(sek * 10):
            if self.B.zustand == z: time.sleep(.3); return True
            time.sleep(.1)
        return False
    def ende(self):
        self.lebt = False; time.sleep(.3); self.a and self.a.zieh()
        with self.l: self.B.zu()
def app():
    os.makedirs(T + '/a', exist_ok=True); open(T + '/a/akku', 'w').write('80'); return App(T + '/a', D.tor, PATCHER_AIO_STOCK=HAUS + '/work/pruefstand-p1aio/bau/p1-aio/stock-2.1.2.md5')
def paket(n):
    if SPERRE:
        try: A.ruf(f'/api/upload?what=p1&board=p1-aio&name={os.path.basename(PK % n)}', Path(PK % n).read_bytes(), 60); ok('Paket abgelehnt', False)
        except urllib.error.HTTPError as e: ok('Paket abgelehnt: ' + e.read().decode()[:120], e.code >= 400)
        return HAUS + f'/work/hardware/p1-aio/paket/nicht-veroeffentlichen/PandoraOS-1.12.5-beta{n}-P1-AIO.fwu'
    A.ruf(f'/api/upload?what=p1&board=p1-aio&name={os.path.basename(PK % n)}', Path(PK % n).read_bytes(), 60)
    for _ in range(600):
        j = A.ruf('/api/state')['job']
        if j and j['finished']: break
        time.sleep(.2)
    assert not j.get('error'), j; Path(T, f'b{n}.fwu').write_bytes(A.ruf('/api/p1/firmware?board=p1-aio', roh=True).read()); return f'{T}/b{n}.fwu'
try:
    os.environ.get('GEBAUT') or bauen(); D = Dienst(T + '/usb'); A = app(); A.ruf('/api/beta', dict(on=True)); f1, f2 = paket(1), paket(2)
    os.environ.update(FWU=f1, BASIS=f1, TMPDIR=T); tempfile.tempdir = T; sys.path.insert(0, P); import pruefen as Q; M = Q.M; b = Q.Basis(); b.setUp(); board = b.brett(); anfang = bytes(board.nor.b)
    def einbau():
        """Der erste Einbau geht nur am PC: hier über das Prüfwerkzeug."""
        with K.l: s, t = b.einbau(board, f1)
        assert s is None, t; K.strom(); assert K.warte('pandora'); time.sleep(1)
    K = Kabel(D.o, board); flash = lambda: hashlib.sha256(bytes(board.nor.b)).hexdigest()
    with sync_playwright() as pw:
        S = Seite(pw, A, os.environ.get('SPRACHE', 'en')); s = S.s; st = lambda: S.text('#p1o-status'); S.beta() if not s.is_checked('#beta-on') else None; S.geraet('0:p1o'); BILDER and S.bild(BILDER + '/aio.png'); fr = []
        def lauf(knopf, frist=900):
            """Drücken, jede Frage mit Ja beantworten, Geräte in der Liste antippen, bis Ruhe ist."""
            s.evaluate("document.querySelector('#box-p1o details').open = true"); s.tap(knopf); s.wait_for_timeout(500); e = time.time() + frist
            while time.time() < e:
                if s.locator('dialog.pick .unitpick').count():
                    try: S.waehle(0, 5)
                    except Exception: pass
                elif s.locator('#ask[open]').count(): fr.append(S.ja())
                elif s.locator('#p1o-reselect').is_visible(): s.tap('#p1o-reselect')
                elif s.is_enabled('#p1o-stock' if SPERRE else '#p1o-go') and not s.evaluate('window.patcherBusy()'): s.wait_for_timeout(300); return st()
                s.wait_for_timeout(200)
            raise TimeoutError(st())
        if SPERRE:
            print('== Einbau gesperrt', flush=True); zu = lambda: all(s.is_disabled('#p1o-' + x) for x in ('go', 'own', 'ver')) and s.is_enabled('#p1o-stock')
            ok('Hinweis steht da', s.locator('#box-p1o .beta b').first.is_visible(), S.text('#box-p1o')[:200]); ok('nur der Rückweg geht', zu())
            s.set_input_files('#p1o-file', PK % 1); s.wait_for_timeout(1500); ok('eigene Datei: ' + st()[:120], '✖' in st()); ok('nichts geschrieben', bytes(board.nor.b) == anfang)
            einbau(); s.wait_for_timeout(1500); ok('mit PandoraOS drauf ebenso', zu())
        else:
            print('== Original-Firmware: nur am PC', flush=True); s.set_input_files('#p1o-file', PK % 1); S.ruhe(); e = lauf('#p1o-go', 200); ok('abgelehnt: ' + e[:160], '✖' in e and 'Windows' in e); ok('nichts geschrieben', bytes(board.nor.b) == anfang)
            print('== Update', flush=True); einbau(); s.set_input_files('#p1o-file', PK % 2); S.ruhe(); e = lauf('#p1o-go'); ok(e[:120], '✔' in e); ok('BETA in der Frage', any('BETA' in x for x in fr)); K.strom(); ok('nach Strom aus und an läuft die neue Fassung', K.warte('pandora') and b.laeuft(board, f2), board.zustand)
        try: b.original_da(); ok('BETAFPVs Teil unberührt', True)
        except AssertionError as x: ok('BETAFPVs Teil unberührt', False, x)
        print('== zurück auf BETAFPV', flush=True); s.wait_for_timeout(2000); e = lauf('#p1o-stock'); ok(e[:120], '✔' in e); K.strom(); ok('nach Strom aus und an läuft BETAFPV', K.warte('stock'), board.zustand); n = bytes(board.nor.b); ok('Startdatensatz wie vorher', n[:0x760000] == anfang[:0x760000] and n[0x1ffb000:] == anfang[0x1ffb000:])
        print('== PandoraOS stürzt ab: Rettung aus dem Lademodus', flush=True); einbau(); board.kernel_kaputt = True; K.strom(); ok('Lademodus', K.warte('lader', 60), board.zustand); s.wait_for_timeout(1000); e = lauf('#p1o-stock'); ok(e[:160], '✔' in e); BILDER and S.bild(BILDER + '/aio-rettung.png'); K.strom(); ok('nach Strom aus und an läuft BETAFPV', K.warte('stock', 60), board.zustand)
        print('== Rettung: Kabel ab mittendrin', flush=True); board.kernel_kaputt = False; einbau(); board.kernel_kaputt = True; K.strom(); K.warte('lader', 60); s.wait_for_timeout(1000); z = board.lader.paket; n = [0]
        def zaehl(p):
            n[0] += 1
            if n[0] == 60: K.steckt = False
            return z(p)
        board.lader.paket = zaehl; e = lauf('#p1o-stock'); ok(f'sagt es (nach {n[0]} Paketen): ' + e[:160], '✖' in e, e); K.strom(); K.steckt = True; ok('startet in den Lademodus oder BETAFPV', K.warte('lader', 60) or board.zustand == 'stock', board.zustand)
        if board.zustand == 'lader': s.wait_for_timeout(1000); e = lauf('#p1o-stock'); ok('zweiter Versuch: ' + e[:120], '✔' in e); K.strom()
        ok('BETAFPV läuft', K.warte('stock', 60), board.zustand)
        print('== OpenIPC', flush=True); K.l.acquire(); board.strom(False); board.kernel_kaputt = False; board.nor.b[:] = M.tester()[0]; board.nor.log.clear(); board.strom(True); K.l.release(); v = flash(); s.wait_for_timeout(1500); e = lauf('#p1o-stock' if SPERRE else '#p1o-go', 200); ok('abgelehnt: ' + e[:160], '✖' in e); ok('nichts geschrieben', flash() == v and not board.nor.log)
        ok('keine Seitenfehler', not S.fehler, S.fehler); ok('nichts von fremden Servern', not S.fremd, S.fremd[:3]); S.ende()
    x = A.ende(); ok('Leitung ohne Verstoß', any('offen=0 verstoesse=[]' in z for z in x), x)
except BaseException:
    try: print('Board', K and K.B.zustand); print('Status:', S.text('#p1o-status'), S.text('#ask')); print(S.s.locator('#log').text_content()[-2000:]); S.bild((BILDER or T) + '/fehler.png')
    except Exception: pass
    print('\n'.join(A.zeilen[-8:]) if A else ''); raise
finally:
    try: K and K.ende()
    except Exception as x: print(x)
    if A and A.p.poll() is None: A.tot()
    time.sleep(.5); shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
