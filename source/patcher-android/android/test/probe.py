#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""probe.py ORDNER CADDX.zip: der ganze Weg am PC. Echter Kern (Bau mit -tags handy), Kern.java, Karten.java und die
USB-Bibliothek über den simulierten Kartenleser. Lädt das Rezept von GitHub; ohne Netz: PAKET=die .pandora-Datei,
BEILAGE=Ordner mit fertigem patcher/ (fpvos, quellen). Braucht root (mount), java, debugfs, qemu."""
import hashlib, json, os, re, shutil, struct, subprocess, sys, threading, time, urllib.request, urllib.error
D = os.path.abspath(sys.argv[1]); ZIP = os.path.abspath(sys.argv[2]); H = os.path.dirname(os.path.abspath(__file__))
R = os.path.dirname(os.path.dirname(H)); U = os.environ.get('USB', R + '/../android-usb')
TAG = os.environ.get('TAG', 'v1.12.5-beta1'); GR = 8000000000; PAKET = os.environ.get('PAKET')
os.makedirs(D, exist_ok=True); schlecht = []
def lauf(c, **k): return subprocess.run(c, shell=isinstance(c, str), check=True, **k)
def ist(name, ok, *mehr):
    print('OK  ' if ok else 'ROT ', name, *mehr, flush=True)
    if not ok: schlecht.append(name)
os.environ['KERN_BAU'] = D; sys.path.insert(0, H); import app; app.bauen()
class App:
    def __init__(s, name):
        s.d = D + '/' + name; os.makedirs(s.d, exist_ok=True); s.log = []; s.anon = 0; s.start()
    def start(s):
        s.url = None
        s.p = subprocess.Popen(['java', '-Xmx200m', '-cp', D + '/cls', 'de.pandoraos.usb.Probe', D + '/kern', s.d], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        def r(p):
            for l in p.stdout:
                s.log.append(l.rstrip())
                if l.startswith('URL '): s.url = l[4:].strip()
        s.t = threading.Thread(target=r, args=(s.p,), daemon=True); s.t.start()
        e = time.time() + 60
        while not s.url and time.time() < e: time.sleep(.1)
        assert s.url, s.log[-5:]
        s.kern = int(subprocess.run(['pgrep', '-P', str(s.p.pid)], capture_output=True, text=True).stdout.split()[0])
    def api(s, pfad, body=None):
        m = re.match(r'(http://[^/]+)/([^/]+)/', s.url)
        try: return json.load(urllib.request.urlopen(urllib.request.Request(m[1] + pfad, method='POST', data=json.dumps(body).encode() if body is not None else b'', headers={'X-Token': m[2]}), timeout=90))
        except urllib.error.HTTPError as e: return {'FEHLER': json.load(e)['error']}
    def warte(s, bis=None, t=500):
        e = time.time() + t
        while time.time() < e:
            j = s.api('/api/state')['job']
            for l in open(f'/proc/{s.kern}/status'):
                if l.startswith('RssAnon'): s.anon = max(s.anon, int(l.split()[1]) // 1024)
            if j['finished'] or bis and bis(j): return j
            time.sleep(.05)
        raise Exception(f'Zeit {j}')
    def leser(s, *z):
        open(s.d + '/neu', 'w').write('\n'.join(z) + '\n'); os.rename(s.d + '/neu', s.d + '/leser')
    def karte(s):
        for _ in range(100):
            c = [x for x in s.api('/api/disks')['cards'] if x['state'] == 'ok']
            if c: return c[0]
            time.sleep(.1)
        raise Exception('keine Karte')
    def schreiben(s, c): return s.api('/api/sd/write', {'disk': c['number'], 'size': c['size'], 'sure': True})
    def bauen(s):
        if PAKET:
            shutil.copytree(os.environ['BEILAGE'], s.d + '/heim/patcher', dirs_exist_ok=True); m = re.match(r'(http://[^/]+)/([^/]+)/', s.url)
            urllib.request.urlopen(urllib.request.Request(m[1] + '/api/upload?what=sd&name=' + os.path.basename(PAKET), data=open(PAKET, 'rb').read(), headers={'X-Token': m[2]}), timeout=120).read(); return s.warte()
        s.api('/api/beta', {'on': True}); e = time.time() + 30
        while TAG not in [o['tag'] for o in s.api('/api/state')['options']['sd']] and time.time() < e: time.sleep(.3)
        r = s.api('/api/use?tag=' + TAG); return r if 'FEHLER' in r else s.warte()
def sha(f, off=0, n=1 << 62):
    h = hashlib.sha256()
    with open(f, 'rb') as x:
        x.seek(off)
        while n > 0 and (b := x.read(min(n, 1 << 22))): h.update(b); n -= len(b)
    return h.hexdigest()
def anders(img, k):
    ab = []; o = 0
    with open(img, 'rb') as x, open(k, 'rb') as y:
        while p := x.read(1 << 20):
            r = y.read(len(p))
            if p != r: ab += [o // 512 + i // 512 for i in range(0, len(p), 512) if p[i:i + 512] != r[i:i + 512]]
            o += len(p)
    return ab
a = App('a')
c = a.d + '/heim/patcher/caddx/833dc686a71e8e83'; os.makedirs(c, exist_ok=True)
if not os.path.exists(c + '/' + os.path.basename(ZIP)): shutil.copy(ZIP, c)
t = time.time(); j = a.bauen(); ist('gebaut', not j.get('error') and 'FEHLER' not in j, j.get('error'), j.get('FEHLER'), f'{time.time()-t:.0f} s, RAM des Kerns höchstens {a.anon} MB (RssAnon)')
img = [os.path.join(d, f) for d, _, fs in os.walk(a.d + '/heim') for f in fs if f.endswith('.img')][0]
N = os.path.getsize(img); print('    Image', N, sha(img))
GUT = {0, 1, 2, N // 512 - 1}  # nur die GPT wächst auf die ganze Karte
K = a.d + '/k1.bin'; a.leser(f'l1 {K} {GR} 1'); a.schreiben(a.karte()); j = a.warte()
ist('geschrieben', j['phase'] == 'done' and set(anders(img, K)) <= GUT, j.get('error'), anders(img, K))
r = subprocess.run(['sfdisk', '--verify', K], capture_output=True, text=True); ist('GPT fehlerfrei', 'No errors' in r.stdout, r.stderr.strip())
with open(K, 'rb') as x: x.seek(1024 + 3 * 128 + 32); s0, s1 = struct.unpack('<QQ', x.read(16))
off, ln = s0 * 512, (s1 - s0 + 1) * 512
def leer():
    with open(K, 'rb') as x: x.seek(off); return not x.read(13 * 512).strip(b'\0')
ist('p4 ohne exFAT, der VRX formatiert sie', leer(), s0, s1)
# Aufnahmen anlegen wie der VRX: sein eigenes mkfs.exfat, gefüllt vom Linux-Kernel
rf = D + '/rf'; os.makedirs(rf, exist_ok=True); lauf(f'dd if={img} of={D}/root.bin bs=1M iflag=skip_bytes,count_bytes skip={163840*512} count={1267712*512} status=none')
for f in ('usr/sbin/mkfs.exfat', 'lib/ld-linux-aarch64.so.1', 'lib/libc.so.6'):
    os.makedirs(rf + '/' + os.path.dirname(f), exist_ok=True); lauf(['debugfs', '-R', f'dump /{f} {rf}/{f}', D + '/root.bin'], stderr=subprocess.DEVNULL)
    os.chmod(f'{rf}/{f}', 0o755)
os.remove(D + '/root.bin')
P4 = D + '/p4.bin'; open(P4, 'wb').truncate(ln)
soll = {}
try:
    lauf(['qemu-aarch64-static', '-L', rf, '-E', f'LD_LIBRARY_PATH={rf}/lib', rf + '/usr/sbin/mkfs.exfat', '-L', 'dvr', P4], stdout=subprocess.DEVNULL)
    m = D + '/mnt'; os.makedirs(m, exist_ok=True); lauf(['mount', '-t', 'exfat', '-o', 'loop', P4, m])
    try:
        for n, g in (('DCIM/Tag 1/Flug – Ümläut 日本.mp4', 30_000_001), ('DCIM/leer.mp4', 0), ('logs/start.log', 5000), ('settings.yaml', 700)):
            os.makedirs(os.path.dirname(f'{m}/{n}'), exist_ok=True); open(f'{m}/{n}', 'wb').write(os.urandom(g)); soll[os.path.basename(n)] = sha(f'{m}/{n}')
        for i in range(30):
            for n in 'xy':
                with open(f'{m}/{n}.mp4', 'ab') as f: f.write(os.urandom(300_000)); f.flush(); os.fsync(f.fileno())
        for n in 'xy': soll[n + '.mp4'] = sha(f'{m}/{n}.mp4')
    finally: lauf(['umount', m])
    lauf(['dd', 'if=' + P4, 'of=' + K, 'bs=4M', 'oflag=seek_bytes', f'seek={off}', 'conv=sparse,notrunc', 'status=none'])
finally: os.remove(P4)
vor = sha(K, off); c = a.karte(); a.api('/api/backup', {'disk': c['number'], 'size': c['size']}); j = a.warte()
def geholt(): return {f: sha(os.path.join(d, f)) for d, _, x in os.walk(a.d + '/Download') for f in x}
hat = geholt(); ist('Sicherung: jede Datei gleich', all(hat.get(n) == h for n, h in soll.items()), j.get('error'), j.get('missed'), len(hat), 'Dateien')
ist('Karte dabei unverändert', vor == sha(K, off))
shutil.rmtree(a.d + '/Download'); c = a.karte(); a.api('/api/logs', {'disk': c['number'], 'size': c['size']}); j = a.warte()
ist('Logs geholt, keine Videos', 'start.log' in geholt() and not any(n.endswith('.mp4') for n in geholt()), j.get('error'), sorted(geholt()))
a.schreiben(a.karte()); j = a.warte(); ist('über alte Aufnahmen geschrieben', j['phase'] == 'done' and set(anders(img, K)) <= GUT and leer(), j.get('error'))
# Der Leser schreibt oder liest falsch: das Prüflesen muss es merken
for name, f in (('Bitfehler beim Lesen', 'flip 0x28 1300 1'), ('Blöcke nicht geschrieben', 'lose 0x2A 8 40')):
    k = a.d + '/f.bin'; os.path.exists(k) and os.remove(k); a.leser(f'{name[:4]} {k} {GR} 1 {f}'); a.schreiben(a.karte()); j = a.warte(); ist(name + ' gemeldet', j['phase'] == 'half', j.get('error'))
a.leser(f'l4 {a.d}/k4.bin {GR} 1 wp'); r = a.schreiben(a.karte()); ist('Schreibschutz abgelehnt', 'FEHLER' in r, r.get('FEHLER'))
a.leser(f'l5 {a.d}/k5.bin {GR} 1'); c = a.karte(); a.leser(f'l6 {a.d}/k6.bin {GR} 1'); r = a.schreiben(c); ist('getauschte Karte abgelehnt', 'FEHLER' in r and os.stat(a.d + '/k6.bin').st_blocks == 0 if os.path.exists(a.d + '/k6.bin') else 'FEHLER' in r, r.get('FEHLER'))
a.p.stdin.close(); a.p.wait(30); a.t.join(5); ist('keine Protokollfehler am Leser', 'verstoesse=0' in a.log[-1], a.log[-1])
print('RAM des Kerns höchstens', a.anon, 'MB (RssAnon)'); print('ROT:', schlecht or 'nichts'); sys.exit(bool(schlecht))
