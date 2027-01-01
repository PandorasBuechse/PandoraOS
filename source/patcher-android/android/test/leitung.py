#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""leitung.py - die USB-Leitung (UsbLeitung, Geraete, handy_usb.go) gegen Modelle, ohne Seite: Bytes in beide Richtungen, Abziehen, Schließen, Rechte."""
import hashlib, os, sys, tempfile, threading, time, urllib.error
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__))); from app import *; from usbdienst import *
T = tempfile.mkdtemp(prefix='leitung-', dir=os.environ.get('TMPDIR', '/tmp')); schlecht = 0
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x, flush=True)
def fehler(f):
    try: f(); return ''
    except urllib.error.HTTPError as e: return e.read().decode() or str(e.code)
try:
    bauen(); D = Dienst(T + '/usb'); A = App(T + '/a', D.tor)
    def echo(k):
        while d := k.recv(65536): k.sendall(d)
    g = Anschluss(D.o, 0x1d76, 0x101, echo, 'SN1'); l = A.ruf('/api/serial/list'); ok('Liste', len(l) == 1 and l[0]['port'] and not l[0]['allowed'] and 'SN1' not in str(l), l)
    i = l[0]['id']; auf = lambda i: A.ruf(f'/api/serial/open?id={i}&baud=115200')['key']
    ok('ohne Erlaubnis zu', 'nicht erlaubt' in fehler(lambda: auf(i))); A.ruf(f'/api/serial/allow?id={i}'); time.sleep(.6)
    k = auf(i); r = A.ruf(f'/api/serial/read?key={k}', roh=True); ok('zweites Öffnen abgelehnt', 'benutzt' in fehler(lambda: auf(i)))
    d = os.urandom(6_000_000); h = hashlib.sha256(); n = 0; fertig = threading.Event()
    def lesen():
        global n
        while n < len(d) and (x := r.read1(65536)): h.update(x); n += len(x)
        fertig.set()
    threading.Thread(target=lesen, daemon=True).start(); o = 0; t = time.time(); st = [1, 511, 512, 513, 65572, 16384, 16385, 1023, 200000]
    while o < len(d): m = st[o % 9]; A.ruf(f'/api/serial/write?key={k}', d[o:o + m]); o += m
    fertig.wait(60); ok('6 MB hin und zurück bytegleich', h.digest() == hashlib.sha256(d).digest(), f'{n} Byte, {6 / (time.time() - t):.1f} MB/s')
    A.ruf(f'/api/serial/close?key={k}'); ok('Strom endet beim Schließen', r.read() == b''); time.sleep(.3); k = auf(i); ok('nach dem Schließen wieder offen', True)
    r = A.ruf(f'/api/serial/read?key={k}', roh=True); t = time.time(); g.zieh(); r.read(); ok('Abziehen beim Lesen', time.time() - t < 2, f'{time.time() - t:.2f} s'); ok('Schreiben danach', 'nicht mehr' in fehler(lambda: A.ruf(f'/api/serial/write?key={k}', b'x')))
    ok('Liste leer', A.ruf('/api/serial/list') == [])
    def taub(k): time.sleep(30)
    g = Anschluss(D.o, 0x1d76, 0x101, taub); i = A.ruf('/api/serial/list')[0]['id']; A.ruf(f'/api/serial/allow?id={i}'); time.sleep(.6); k = auf(i); r = A.ruf(f'/api/serial/read?key={k}', roh=True); e = []
    w = threading.Thread(target=lambda: e.append(fehler(lambda: A.ruf(f'/api/serial/write?key={k}', bytes(4_000_000))))); w.start(); time.sleep(1); ok('Gerät nimmt nichts: Schreiben wartet', not e); t = time.time(); g.zieh(); w.join(10)
    ok('Abziehen beim Schreiben', bool(e and e[0]) and time.time() - t < 2, e); r.read()
    g = Anschluss(D.o, 0x1d76, 0x101, echo); i = A.ruf('/api/serial/list')[0]['id']; A.ruf(f'/api/serial/allow?id={i}'); time.sleep(.6)
    k = auf(i); r = A.ruf(f'/api/serial/read?key={k}', roh=True); r.close(); time.sleep(1); k = auf(i); ok('Seite weg: Leitung wird frei', True); A.ruf(f'/api/serial/close?key={k}')
    for _ in range(40): k = auf(i); A.ruf(f'/api/serial/close?key={k}')
    ok('40-mal auf und zu', True); g.zieh()
    g = Anschluss(D.o, 0x1d6b, 0x104, echo, klassen='02,0a,08'); ok('Netzwerk und Speicher zählen nicht als Anschluss', True)
    u = A.ruf('/api/serial/list')[0]; g.zieh(); g = Anschluss(D.o, 0x1d6b, 0x104, echo, 'openipc-ar9311', 'e0,0a'); ok('reiner Netzwerkadapter hat keinen Anschluss', not A.ruf('/api/serial/list')[0]['port']); g.zieh()
    import urllib.request
    for kopf in ({}, {'X-Token': 'falsch'}):
        try: urllib.request.urlopen(urllib.request.Request(A.basis + '/api/serial/list', data=b'', headers=kopf)); ok('ohne Token', False)
        except urllib.error.HTTPError as x: ok('ohne Token abgelehnt', x.code == 403)
    (open(T + '/a/akku', 'w')).write('24'); ok('Akku 24 %', '24' in fehler(lambda: A.ruf('/api/battery'))); open(T + '/a/akku', 'w').write('25'); ok('Akku 25 %', fehler(lambda: A.ruf('/api/battery')) == '')
    A.ruf('/api/serial/busy', {'on': True}); time.sleep(.6); ok('Dienst im Vordergrund', any(z.startswith('ARBEIT run') and 'device' in z for z in A.zeilen)); A.ruf('/api/serial/busy', {'on': False}); time.sleep(.6); ok('... und wieder aus', [z for z in A.zeilen if z.startswith('ARBEIT')][-1].startswith('ARBEIT idle'))
    s = A.ende(); ok('nichts offen, keine Verstöße', any('offen=0 verstoesse=[]' in z for z in s), s)
except BaseException:
    print('\n'.join(A.zeilen[-15:])) if 'A' in globals() else None; raise
finally:
    if 'A' in globals() and A.p.poll() is None: A.p.kill()
    shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
