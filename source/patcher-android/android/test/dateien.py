#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""dateien.py - Einstellungen, Strecken und Formatieren über die Seite der App, Karte im simulierten Kartenleser.
Es urteilen der Linux-Kernel (mount) und das fsck.exfat des VRX (HANDY_FSCK=Wurzel seines Systems). Braucht root."""
import hashlib, json, os, shutil, subprocess, sys, tempfile, time
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__)))
from app import *; from seite import *
W = os.environ['HANDY_FSCK']; BILDER = os.environ.get('BILDER'); T = tempfile.mkdtemp(prefix='dateien-', dir=os.environ.get('KARTEN', B)); schlecht = 0
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)
def lauf(*c, **k): return subprocess.run(c, check=True, capture_output=True, text=True, **k).stdout
GR = 16_000_000_000; K = T + '/karte'
def pro(k):
    """Eine VRX-Pro-Karte, wie die App sie schreibt: vier Partitionen, die letzte noch ohne Dateisystem."""
    open(k, 'wb').truncate(GR); lauf('sfdisk', k, input='label: gpt\nfirst-lba: 34\n32768,131072,,\n163840,1267712,,\n2000896,131072,,\n2132992,,EBD0A0A2-B9E5-4433-87C0-68B6B72699C7,\n')
    for i, n in enumerate(('bootfat', 'rootfs', 'boot', 'dvr')): lauf('sfdisk', '--part-label', k, str(i + 1), n)
    with open(k, 'r+b') as f:
        for s in (32768, 163840, 2000896): f.seek(s * 512); f.write(os.urandom(4 << 20))
def vorn(k, bis): return hashlib.sha256(open(k, 'rb').read(bis)).hexdigest()
class Fs:
    """Die Partition ab off, vom Kernel eingehängt; vorher prüft fsck."""
    def __init__(self, k, off, n): self.a = (k, off, n)
    def __enter__(self):
        k, off, n = self.a; self.l = lauf('losetup', '-f', '--show', '-o', str(off), '--sizelimit', str(n), k).strip()
        r = subprocess.run(['qemu-aarch64-static', '-L', W, W + '/usr/sbin/fsck.exfat', '-n', self.l], capture_output=True, text=True); self.sauber = r.returncode == 0 and 'clean' in r.stdout; self.fsck = r.stdout + r.stderr
        self.name = lauf('blkid', '-o', 'value', '-s', 'LABEL', '-p', self.l).strip(); self.m = tempfile.mkdtemp(dir=T); lauf('mount', '-t', 'exfat', '-o', 'ro', self.l, self.m); return self
    def lies(self, n): p = self.m + '/' + n; return open(p, 'rb').read() if os.path.exists(p) else None
    def __exit__(self, *_): lauf('umount', self.m); lauf('losetup', '-d', self.l)
P4 = (2132992 * 512, (GR // 512 - 34 - 2132992 + 1) * 512); A = None; S = None
try:
    os.environ.get('GEBAUT') or bauen(); A = App(T + '/a', PROBE_MBS='3'); D = T + '/d'; os.makedirs(D); pro(K); v = vorn(K, 2132992 * 512)
    def leser(*z): open(T + '/a/neu', 'w').write('\n'.join(z) + '\n'); os.rename(T + '/a/neu', T + '/a/leser')
    with sync_playwright() as pw:
        S = Seite(pw, A, os.environ.get('SPRACHE', 'en')); s = S.s; s.goto(re.sub(r'lang=\w+', 'lang=' + S.lang, A.url)); s.wait_for_selector('#set-save')
        def karte(z): leser(z); s.wait_for_timeout(3500);  S.bis("!document.getElementById('fmt-go').disabled", 20)
        def erg(w): S.bis(f"/done|err/.test(document.getElementById('{w}-status').className) && !document.getElementById('units').disabled", 90); t = S.text(f'#{w}-status'); s.evaluate(f"document.getElementById('{w}-status').className = ''"); return t
        def datei(k, *p):
            with s.expect_file_chooser() as fc: k()
            fc.value.set_files(list(p))
        ok('ohne Karte sind die Knöpfe aus', all(s.is_disabled('#' + x) for x in ('set-save', 'set-back', 'tracks-go', 'fmt-go')) and s.is_enabled('#units'))
        BILDER and S.bild(BILDER + '/karte-1.png')
        karte(f'l1 {K} {GR} 1'); s.tap('#set-save'); e = erg('files'); ok('frische Karte, nichts zu sichern: ' + e[:90], '✖' in e)
        y = 'ui_lang: 1\nhud_style: 4\n' + ''.join(f'key_{i}: {i}\n' for i in range(900)); open(D + '/meine.yaml', 'w').write(y); open(D + '/film.bin', 'wb').write(os.urandom(5000))
        def zurueck(p): s.tap('#set-back'); s.wait_for_selector('#ask[open]'); s.locator('[name=set]').last.check(); datei(lambda: s.tap('#ask-yes'), p); return erg('files')
        e = zurueck(D + '/film.bin'); ok('falsche Datei abgelehnt: ' + e[:70], '✖' in e)
        e = zurueck(D + '/meine.yaml'); ok('Einstellungen auf frische Karte: ' + e[:90], '✔' in e)
        with Fs(K, *P4) as f: ok('fsck sauber', f.sauber, f.fsck); ok('Name dvr', f.name == 'dvr', f.name); ok('Datei gleich', f.lies('PandoraOS/settings.yaml') == y.encode()); ok('Datum für den VRX', (f.lies('PandoraOS/date.txt') or b'').decode() == time.strftime('%Y-%m-%d\n'))
        ok('PandoraOS davor unberührt', vorn(K, 2132992 * 512) == v)
        s.tap('#set-save'); e = erg('files'); l = [os.path.join(d, x) for d, _, fs in os.walk(T + '/a/Download') for x in fs]; ok('gesichert: ' + e[:110], len(l) == 1 and open(l[0]).read() == y, l)
        open(l[0], 'a').write('neu: 1\n'); s.tap('#set-back'); s.wait_for_selector('#ask[open]'); BILDER and s.screenshot(path=BILDER + '/karte-2.png'); s.tap('#ask-yes'); e = erg('files')
        with Fs(K, *P4) as f: ok('aus der Liste zurückgespielt', '✔' in e and f.sauber and f.lies('PandoraOS/settings.yaml') == y.encode() + b'neu: 1\n', e)
        # eine Strecke wie im Go-Test: Uncrashed-Datei mit Bild und .info
        tr = lambda x, z=0: dict(Rotation=dict(X=0, Y=0, Z=0, W=1), Translation=dict(X=x, Y=0, Z=z), Scale3D=dict(X=1, Y=1, Z=1))
        json.dump(dict(Race=dict(RaceName='Runde', StartTransform=tr(0), Checkpoints=[dict(Transform=tr(1000 * i)) for i in range(1, 6)])), open(D + '/map.json', 'w')); json.dump(dict(Name='Neon Käfig'), open(D + '/map.info', 'w'))
        import struct, zlib; c = lambda n, b: struct.pack('>I', len(b)) + n + b + struct.pack('>I', zlib.crc32(n + b))
        open(D + '/map.png', 'wb').write(b'\x89PNG\r\n\x1a\n' + c(b'IHDR', struct.pack('>IIBBBBB', 1280, 720, 8, 2, 0, 0, 0)) + c(b'IDAT', zlib.compress((b'\0' + b'\xc8\0\xa0' * 1280) * 720)) + c(b'IEND', b''))
        datei(lambda: s.tap('#tracks-go'), D + '/map.png'); e = erg('files'); ok('Bild allein abgelehnt: ' + e[:80], '✖' in e)
        datei(lambda: s.tap('#tracks-go'), D + '/map.json', D + '/map.info', D + '/map.png'); e = erg('files'); ok('Strecke kopiert: ' + e[:80], '✔' in e)
        with Fs(K, *P4) as f:
            n = os.listdir(f.m + '/PandoraOS/Tracks') if os.path.isdir(f.m + '/PandoraOS/Tracks') else []; j = [x for x in n if x.endswith('.json')]; t = json.loads(f.lies('PandoraOS/Tracks/' + j[0])) if j else {}
            ok('Strecke lesbar, mit Bild', f.sauber and t.get('format') == 'pandora-track/1' and len(t['gates']) == 5 and f.lies('PandoraOS/Tracks/' + t['preview'])[:2] == b'\xff\xd8', (n, f.fsck)); ok('Einstellungen noch da', f.lies('PandoraOS/settings.yaml') == y.encode() + b'neu: 1\n')
        # formatieren: abbrechen, abziehen, ganz
        v = vorn(K, 1 << 30); s.tap('#fmt-go'); S.nein(); ok('ohne Bestätigung nichts gelöscht', vorn(K, 1 << 30) == v)
        s.tap('#fmt-go'); s.wait_for_selector('#ask[open]'); ok('Knopf gesperrt bis zum Haken', s.is_disabled('#ask-yes')); BILDER and s.screenshot(path=BILDER + '/karte-3.png'); S.ja(); e = erg('fmt'); ok('formatiert: ' + e, '✔' in e)
        n = ((GR - (1 << 20)) >> 20) << 20; r = lauf('sfdisk', '-d', K); ok('eine Partition, exFAT, volle Größe', 'label: dos' in r and f'size={n // 512}' in r.replace(' ', '') and 'type=7' in r and r.count('start=') == 1, r)
        with Fs(K, 1 << 20, n) as f: ok('fsck sauber, leer, DVR', f.sauber and f.name == 'DVR' and os.listdir(f.m) == [], (f.fsck, f.name))
        BILDER and S.bild(BILDER + '/karte-4.png')
        # Gegenproben: der Leser verliert Schreibbefehle oder liest falsch
        for n, z in (('nicht geschrieben', 'lose 0x2A 8 40'), ('Bitfehler', 'flip 0x28 30 1')):
            k = T + '/f'; os.path.exists(k) and os.remove(k); karte(f'{n[:3]} {k} {GR} 1 {z}'); s.tap('#fmt-go'); S.ja(); e = erg('fmt'); ok(f'{n} gemeldet: ' + e[:120], '✖' in e and 'does not hold' in e)
        k = T + '/f'; os.remove(k); karte(f'zieh {k} {GR} 1 lose 0x2A 0 0'); s.tap('#fmt-go'); S.ja()
        while not os.path.exists(k) or os.stat(k).st_blocks < 1: time.sleep(.001)
        leser(''); e = erg('fmt'); ok('abgezogen gemeldet: ' + e[:80], '✖' in e); karte(f'neu {k} {GR} 1'); s.tap('#fmt-go'); S.ja(); e = erg('fmt'); ok('danach geht es: ' + e[:50], '✔' in e)
        # zwei Laufwerke: das bestätigte fällt weg, während die Frage offen ist, das andere darf nicht getroffen werden
        x, y2 = T + '/x', T + '/y'; leser(f'zx {x} {GR} 1', f'zy {y2} {GR} 1'); s.wait_for_selector('[name=card] >> nth=1', timeout=30000); s.locator('[name=card]').first.check(); s.tap('#fmt-go'); s.wait_for_selector('#ask[open]')
        leser(f'zy {y2} {GR} 1'); s.wait_for_timeout(4500); S.ja(); e = erg('fmt'); ok('anderes Laufwerk nicht getroffen: ' + e[:90], '✖' in e and not open(y2, 'rb').read(4 << 20).strip(b'\0'))
        ok('keine Seitenfehler', not S.fehler, S.fehler); s.tap('#units'); s.wait_for_selector('#unit-model option', state='attached'); s.tap('#home'); s.wait_for_selector('#fmt-go'); ok('zu den Geräten und zurück', True); ok('nichts von fremden Servern', not S.fremd, S.fremd[:3]); S.ende()
    print(A.ende())
except BaseException:
    try: print({x: S.text(f'#{x}-status') for x in ('files', 'fmt', 'sd')}); S.bild((BILDER or T) + '/fehler.png')
    except Exception: pass
    print('\n'.join(A.zeilen[-12:])); raise
finally:
    if A and A.p.poll() is None: A.tot()
    shutil.rmtree(T, ignore_errors=True)
print('ENDE', schlecht, 'Fehler'); sys.exit(schlecht > 0)
