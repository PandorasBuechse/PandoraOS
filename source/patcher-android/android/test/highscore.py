#!/usr/bin/env python3
"""highscore.py - Highscores von der Karte hochladen, bedient über die Seite der App; Karte im simulierten Kartenleser,
Ersatz für den Server auf diesem PC (highscore_server.mjs). Ohne Netz starten: unshare -n sh -c 'ip link set lo up; python3 highscore.py'
HANDY_FSCK: Wurzel des VRX-Systems (sein mkfs.exfat), HS_SERVER: Ordner server der Webseite. Braucht root."""
import glob, hashlib, os, shutil, subprocess, sys, tempfile, time
sys.path.insert(0, os.path.dirname(os.path.realpath(__file__)))
from app import *; from seite import *
import playwright; os.environ['PATH'] = os.path.dirname(playwright.__file__) + '/driver:' + os.environ['PATH']  # node steckt in Playwright
W = os.environ['HANDY_FSCK']; SRV = os.environ['HS_SERVER']; BILDER = os.environ.get('BILDER'); T = tempfile.mkdtemp(prefix='hs-', dir=os.environ.get('KARTEN', B)); PORT = 47991; schlecht = 0; apps = []; srv = None
F = sorted(glob.glob(SRV + '/test/flights/*.pflight')); GR = 16_000_000_000; P4 = 2132992; N4 = 29115392  # wie sfdisk sie anlegt
def ok(n, b, x=''):
    global schlecht; schlecht += not b; print('  ok    ' if b else '  FEHLER', n, x if not b else '', flush=True)
def lauf(*c, **k): return subprocess.run(c, check=True, capture_output=True, text=True, **k).stdout
def flug(i, pilot, nr, wer):
    o = f'{T}/v-{wer}-{nr}'; lauf('node', SRV + '/test/make_variant.mjs', F[i], o, pilot, str(nr), f'{T}/{wer}.json'); return {f'PandoraOS/Flights/PF-{nr:06d}-20261224-1504.pflight': open(o, 'rb').read()}
DEUTSCH = re.findall(r'<[^>]* data-t>([^<]*)<', open(REPO + '/web/handy.html').read().split('id="hs"')[1])
class Loop:
    """Die vierte Partition, vom Kernel eingehängt."""
    def __init__(self, k): self.k = k
    def __enter__(self): self.l = lauf('losetup', '-f', '--show', '-o', str(P4 * 512), '--sizelimit', str(N4 * 512), self.k).strip(); return self.l
    def __exit__(self, *_): lauf('losetup', '-d', self.l)
def karte(name, dateien):
    """Eine VRX-Pro-Karte: vier Partitionen, die letzte vom mkfs.exfat des VRX, die Dateien schreibt der Kernel."""
    k = f'{T}/{name}'; open(k, 'wb').truncate(GR); lauf('sfdisk', k, input=f'label: gpt\nfirst-lba: 34\n32768,131072,,\n163840,1267712,,\n2000896,131072,,\n{P4},,EBD0A0A2-B9E5-4433-87C0-68B6B72699C7,\n')
    with Loop(k) as l:
        lauf('qemu-aarch64-static', '-L', W, W + '/usr/sbin/mkfs.exfat', '-n', 'dvr', l); m = tempfile.mkdtemp(dir=T); lauf('mount', '-t', 'exfat', l, m)
        for n, b in dateien.items(): os.makedirs(os.path.dirname(f'{m}/{n}'), exist_ok=True); open(f'{m}/{n}', 'wb').write(b)
        lauf('umount', m)
    return k
def summe(k):
    h = hashlib.sha256()
    with open(k, 'rb') as f:  # nur die belegten Stücke, die Datei ist fast leer
        e = 0
        while True:
            try: a = os.lseek(f.fileno(), e, os.SEEK_DATA)
            except OSError: return h.hexdigest()
            e = os.lseek(f.fileno(), a, os.SEEK_HOLE); f.seek(a); h.update(b'%d' % a); r = e - a
            while r: b = f.read(min(r, 1 << 20)); h.update(b); r -= len(b)
def server(warten=100):
    global srv; srv and (srv.kill(), srv.wait()); srv = subprocess.Popen(['node', os.path.dirname(os.path.realpath(__file__)) + '/highscore_server.mjs', str(PORT), SRV + '/src'], env=dict(os.environ, WARTEN=str(warten)), stdout=open(T + '/srv.log', 'a')); time.sleep(1)
def gesendet(): return open(T + '/srv.log').read().count('POST')
class Handy:
    def __init__(self, pw, lang, *k, ordner=None, url=f'http://127.0.0.1:{PORT}', groesse=(412, 915), **env):
        self.o = ordner or tempfile.mkdtemp(dir=T); self.n = 0; self.leser(*k)
        self.a = App(self.o, PATCHER_HS_URL=url, **env); apps.append(self.a); self.S = Seite(pw, self.a, lang, *groesse); s = self.s = self.S.s; s.goto(re.sub(r'lang=\w+', 'lang=' + lang, self.a.url)); s.wait_for_selector('#set-save')
    def leser(self, *k):
        self.n += 1; open(self.o + '/neu', 'w').write(''.join(f'l{self.n}{i} {x} {GR} 1\n' for i, x in enumerate(k))); os.rename(self.o + '/neu', self.o + '/leser')
    def da(self, frist=25): self.s.wait_for_selector('#hs:visible', timeout=frist * 1000); self.s.wait_for_timeout(900)
    def ist(self): return self.s.locator('#hs').is_visible()
    def bild(self, n):
        self.s.wait_for_timeout(300); BILDER and self.s.screenshot(path=f'{BILDER}/{n}.png'); b = self.s.locator('#hs').bounding_box(); v = self.s.viewport_size
        b and ok(f"{n}: Fenster {b['width']:.0f}x{b['height']:.0f} ganz im Bild", b['x'] >= 0 and b['y'] >= 0 and b['x'] + b['width'] <= v['width'] and b['y'] + b['height'] <= v['height'], b)
        z = self.s.evaluate("(() => { const e = document.querySelector('.hs-in'); return e.scrollWidth - e.clientWidth; })()"); ok(n + ': nichts ragt seitlich hinaus', z <= 0, z)
    def ergebnis(self, frist=40): self.S.bis("document.querySelector('#hs-result').textContent && document.querySelector('#hs-stop').hidden", frist); return self.s.inner_text('#hs-result')
    def zu(self, n):
        ok(n + ': keine Seitenfehler, nichts von fremden Servern', not self.S.fehler and not self.S.fremd, (self.S.fehler, self.S.fremd[:3])); self.S.ende(); e = self.a.ende(); ok(n + ': kein Schreibbefehl an die Karte', any('verstoesse=0 schreibbefehle=0' in z for z in e), e)
try:
    os.environ.get('GEBAUT') or bauen(); server()
    anna = {**flug(8, 'Anna_FPV', 9, 'anna'), **flug(9, 'Anna_FPV', 10, 'anna'), **flug(11, 'Anna_FPV', 12, 'anna')}; ben = {**flug(6, 'Ben', 7, 'ben'), **flug(10, 'Ben', 11, 'ben')}
    cem = {k.replace('PandoraOS/', 'fpvos/recordings/PandoraOS/', 1): v for k, v in flug(5, 'Cem', 3, 'cem').items()}
    kaputt = {'PandoraOS/Flights/PF-000001-20261224-1504.pflight': b'PFLIGHT1' + os.urandom(3000), 'PandoraOS/pilot.key': b'seed=00', 'PandoraOS/Flights/notizen.txt': b'x' * 5000}
    k = list(anna)[0]; b = bytearray(anna[k]); b[600] ^= 1; K = {n: karte(n, d) for n, d in dict(leer={}, kaputt=kaputt, anna={**anna, **kaputt}, viele={**anna, **ben, **cem}, ben=ben, film={**anna, 'DVR/film.mp4': os.urandom(6 << 20)}, fremd={**flug(7, 'Belegt', 1, 'bel'), **flug(7, '<img src=x onerror=a>', 2, 'evil'), k: bytes(b)}).items()}
    vorher = {n: summe(x) for n, x in K.items()}
    with sync_playwright() as pw:
        for n in ('leer', 'kaputt'): h = Handy(pw, 'de', K[n]); h.s.wait_for_timeout(9000); ok(f'Karte {n}: kein Fenster', not h.ist()); h.zu(n)
        for l in ('de', 'en', 'es', 'it', 'fr', 'zh', 'ja'):
            h = Handy(pw, l, K['anna'], groesse=(360, 740)); h.da(); h.bild(f'{l}-fenster'); t = h.s.inner_text('#hs'); ok(f'{l}: Name da, kein Pfad, kein Laufwerk', 'Anna_FPV' in t and 'PF-' not in t and T not in t and ': ·' not in t and '$' not in t, t)
            x = [z for z in h.s.locator('#hs [data-t]').all_text_contents() if z in DEUTSCH]; ok(f'{l}: alles übersetzt', (len(x) == len(DEUTSCH)) if l == 'de' else x in ([], ['Highscores']), x)
            if l in ('de', 'ja'): h.s.locator('.hs-in').evaluate('e => e.scrollTop = 9999'); h.bild(f'{l}-fenster-unten')
            if l in ('de', 'fr'): h.s.tap('#hs summary'); h.s.locator('#hs-contents').scroll_into_view_if_needed(); h.bild(f'{l}-alle-fluege'); ok(f'{l}: jeder Flug einzeln', h.s.locator('#hs-contents p').count() == 3)
            h.zu(l)
        ok('vor dem Antippen nichts gesendet', gesendet() == 0)
        # mehrere Piloten, einer abgewählt; die Zurücktaste; dieselbe App neu gestartet
        server(700); h = Handy(pw, 'de', K['viele']); h.da(); ok('drei Zeilen', h.s.locator('.hs-row').count() == 3); h.bild('de-mehrere'); h.s.locator('.hs-row', has_text='Ben').locator('input').uncheck(); h.s.tap('#hs-go'); h.s.wait_for_selector('#hs-stop:visible'); h.s.wait_for_timeout(900); h.bild('de-laeuft'); ok('beim Senden schließt „Zurück“ weder Fenster noch App', h.s.evaluate('window.zurueck()') is True and h.ist() and not h.s.is_hidden('#hs-stop')); ok('Android erfährt vom Senden', any(z.startswith('ARBEIT run -1 Uploading flights') for z in h.a.zeilen))
        e = h.ergebnis(); h.bild('de-fertig'); ok('nur die gewählten gesendet: ' + e.replace('\n', ' '), gesendet() == 4 and '4' in e, gesendet()); ok('der abgewählte bleibt', h.s.locator('.hs-row').count() == 1 and h.s.is_disabled('#hs-go'))
        ok('„Zurück“ schließt das Fenster', h.s.evaluate('window.zurueck()') is True and not h.ist()); h.s.wait_for_timeout(6500); ok('„Nicht jetzt“ hält', not h.ist()); h.leser(K['anna']); h.s.wait_for_timeout(9000); ok('andere Karte mit schon gesendeten Flügen: kein Fenster', not h.ist())
        h.leser(K['ben']); h.s.wait_for_timeout(9000); ok('Karte mit den zurückgestellten Flügen: kein Fenster', not h.ist()); h.zu('mehrere')
        h = Handy(pw, 'de', K['viele'], ordner=h.o); h.da(); ok('App neu gestartet: nur der nicht gesendete', h.s.locator('.hs-row').count() == 1 and 'Ben' in h.s.inner_text('#hs-list')); n = gesendet(); h.s.tap('#hs-never'); h.S.bis("document.getElementById('hs').hidden", 20); ok('nicht mehr anbieten sendet nichts', gesendet() == n); h.zu('neu gestartet')
        h = Handy(pw, 'de', K['viele'], ordner=h.o); h.s.wait_for_timeout(9000); ok('und bleibt weg', not h.ist()); h.zu('wieder')
        # ein anderes Handy: schon hochgeladen
        server(100); h = Handy(pw, 'en', K['anna']); h.da(); h.s.tap('#hs-go'); h.ergebnis(); h.leser(); h.s.wait_for_timeout(8000); h.zu('en gesendet'); h = Handy(pw, 'en', K['anna']); h.da(); h.s.tap('#hs-go'); e = h.ergebnis(); ok('schon hochgeladen: ' + e, '3' in e and 'already' in e.lower() or 'before' in e.lower(), e); h.bild('en-schon-hochgeladen'); h.zu('schon hochgeladen')
        # kein Internet, Karte gezogen, andere Karte
        h = Handy(pw, 'de', K['anna'], url='http://127.0.0.1:9'); h.da(); h.s.tap('#hs-go'); e = h.ergebnis(); ok('kein Internet: ' + e, 'Keine Verbindung' in e and h.s.is_enabled('#hs-go')); h.bild('de-kein-internet'); h.leser(); h.S.bis("document.getElementById('hs').hidden", 20); ok('Karte gezogen: Fenster weg', True); h.leser(K['ben']); h.da(); ok('andere Karte: Fenster mit deren Flügen', 'Ben' in h.s.inner_text('#hs-list') and 'Anna' not in h.s.inner_text('#hs-list')); h.zu('kein Internet')
        server(1500); n = gesendet(); h = Handy(pw, 'de', K['anna']); h.da(); h.s.tap('#hs-go'); h.s.wait_for_timeout(700); h.leser(K['ben']); e = h.ergebnis(); ok(f'Karte beim Senden getauscht: {e}', 'Karte' in e and gesendet() - n < 3, gesendet() - n); h.S.bis("document.querySelector('#hs-list').textContent.includes('Ben')", 25); ok('danach die Flüge der neuen Karte', 'Anna' not in h.s.inner_text('#hs-list')); h.zu('getauscht')
        # Name belegt, HTML im Namen, veränderte Datei
        server(); h = Handy(pw, 'de', K['fremd']); h.da(); t = h.s.inner_text('#hs-list'); ok('HTML im Namen bleibt Text, veränderte Datei fehlt', h.s.locator('#hs img').count() == 0 and '<img src=x onerror=a>' in t and 'Anna' not in t, t); h.s.locator('.hs-row', has_text='<img').locator('input').uncheck(); h.s.tap('#hs-go'); e = h.ergebnis(); ok('Name belegt: ' + e.replace('\n', ' '), 'gehört schon' in e); h.bild('de-name-belegt'); h.zu('belegt')
        # die App arbeitet an der Karte: Sichern geht vor, beim Suchen und beim Senden
        def sichern(h, n): h.s.evaluate("document.getElementById('backup-go').click()"); h.s.wait_for_timeout(300); w = h.ist(); h.S.bis("/done|err/.test(document.getElementById('tools-status').className) && !document.getElementById('units').disabled", 90); t = h.s.inner_text('#tools-status'); ok(f'{n}: Sicherung gelingt, Fenster solange weg', '✔' in t and not w, (t, w))
        h = Handy(pw, 'de', K['anna'], PROBE_MBS='1'); h.S.bis("!document.getElementById('backup-go').disabled", 25); sichern(h, 'während der Suche'); h.da(); ok('danach das Fenster', True); h.zu('Sichern 1')
        server(1500); h = Handy(pw, 'de', K['film'], PROBE_MBS='1'); h.da(); h.s.tap('#hs-go'); h.s.wait_for_timeout(500); sichern(h, 'während des Sendens'); h.da(); e = h.ergebnis(); ok('angehalten, Rest noch da: ' + e, 'Angehalten' in e and h.s.locator('.hs-row').count() == 1 and h.s.is_enabled('#hs-go'), e); h.bild('de-angehalten'); h.zu('Sichern 2')
    for n, x in K.items(): ok(f'Karte {n} unverändert', summe(x) == vorher[n])
finally:
    for a in apps:
        if a.p.poll() is None: a.tot()
    srv and (srv.kill(), srv.wait()); shutil.rmtree(T, ignore_errors=True)
print('Fehler:', schlecht); sys.exit(schlecht > 0)
