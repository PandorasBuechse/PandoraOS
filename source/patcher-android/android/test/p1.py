#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""p1.py ORDNER - die P1- und Ascent-VRX-Pakete, vom Kern der App zusammengesetzt, bytegleich mit den gebauten .fwu? ORDNER/base: fpvOS'
öffentliche Pakete, ORDNER/done: unsere Pakete und daneben die fertigen .fwu gleichen Namens."""
import glob, hashlib, os, shutil, sys, tempfile
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__))); from app import *; import app as APP
O = os.path.abspath(sys.argv[1]); T = tempfile.mkdtemp(prefix='p1-', dir=APP.B); schlecht = 0; os.environ.get('GEBAUT') or bauen()
os.makedirs(T + '/a'); open(T + '/a/akku', 'w').write('80'); A = App(T + '/a', PATCHER_FPVOS_BASE=os.environ.get('BASIS_URL', 'http://127.0.0.1:9/'))
try:
    A.ruf('/api/beta', dict(on=True))
    for p in sorted(glob.glob(O + '/done/*.pandora-p1')):
        n = os.path.basename(p); b = next(v for k, v in {'P1-HD-VRX': 'p1-gnd', 'P1-Air': 'p1-air', 'P1-AIO': 'p1-aio', 'AscentVRX': 'avrx'}.items() if k in n)
        A.ruf(f'/api/upload?what=p1&board={b}&name={n}', open(p, 'rb').read(), 60)
        while not (j := A.ruf('/api/state')['job']) or not j['finished']: time.sleep(.2)
        g = not j.get('error') and A.ruf(f'/api/p1/firmware?board={b}', roh=True, frist=60).read() == open(p.replace('.pandora-p1', '.fwu'), 'rb').read(); schlecht += not g; print('  ok    ' if g else '  FEHLER', n, 'bytegleich' if g else j.get('error'), flush=True)
finally: A.ende(); shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
