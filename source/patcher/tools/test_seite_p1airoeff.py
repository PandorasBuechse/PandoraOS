#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_p1airoeff.py - P1 Air Unit, das öffentliche Paket für beide Kameras (.pandora-p1, Version 3), die ganze Strecke: echtes Patcherprogramm,
echte Seite mit echtem Flasher im Chromium (stumm, ohne Fenster), beide fpvOS-Dateien von einem Server auf diesem PC. Nachgebaut ist nur die Air Unit:
ihr serieller Anschluss (hier in Python, nach dem Protokoll von fpvOS) und ihr SSH-Zugang (tools/p1-modell). Dazu GitHub, Windows' USB-Liste und fpvOS' Hilfsprogramm.
   python3 tools/test_seite_p1airoeff.py ORDNER
ORDNER: PandoraOS-1.14-nt1-P1-Air.pandora-p1 und .fwu, PandoraOS-1.12.4-P1-Air.pandora-p1, fpvos-p1-air-2026.11.beta1.fwu, fpvos-p1-aio-2026.12.beta1.fwu
Gegenprobe, muss durchfallen: GEGENPROBE=unterwegs (ein Byte kommt falsch an, das Gerät merkt es an der MD5) oder geschrieben (ein Byte der
angenommenen Datei ist anders, und nur dieser Test kann es merken).
Läuft als root in einem eigenen Netz ohne Außenwelt: Nur so gehört 192.168.2.1 dem Modell, und nichts kann wirklich aus dem Internet kommen."""
import base64, hashlib, http.server, json, os, re, shutil, struct, subprocess, sys, tempfile, threading, time, zipfile, zlib
if len(sys.argv) != 2: sys.exit(__doc__)
if os.environ.get('P1_NETZ') != 'eigen': os.execvpe('unshare', ['unshare', '-n', sys.executable, '-B', os.path.abspath(__file__), os.path.abspath(sys.argv[1])], {**os.environ, 'P1_NETZ': 'eigen'})
from playwright.sync_api import sync_playwright
ip = lambda *a: subprocess.run(['ip', *a], check=True, capture_output=True, text=True).stdout
assert [l.split()[0] for l in ip('-br', 'link').splitlines()] == ['lo'], 'kein eigenes Netz'
ip('link', 'set', 'lo', 'up'); ip('addr', 'add', '192.168.2.1/24', 'dev', 'lo'); ip('addr', 'add', '192.168.2.200/24', 'dev', 'lo')

E = sys.argv[1]; B = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); T = tempfile.mkdtemp(prefix='p1airoeff-'); USB = T + '/usb'; WURZEL = T + '/luft'
NEU, ALT, ERSTE, ZWEITE = 'PandoraOS-1.14-nt1-P1-Air.pandora-p1', 'PandoraOS-1.12.4-P1-Air.pandora-p1', 'fpvos-p1-air-2026.11.beta1.fwu', 'fpvos-p1-aio-2026.12.beta1.fwu'
lies = lambda n: open(f'{E}/{n}', 'rb').read()
FERTIG = lies('PandoraOS-1.14-nt1-P1-Air.fwu'); SUMME = '82591ff03079d87f5da65609d8589290510f994e11112211d57dd3c2bcbcbedf'; assert hashlib.sha256(FERTIG).hexdigest() == SUMME
bad = 0; GEGEN = os.environ.get('GEGENPROBE', ''); assert GEGEN in ('', 'unterwegs', 'geschrieben')
def soll(ok, was, *mehr):
    global bad; bad += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else [str(x)[:900] for x in mehr]), flush=True)

# ---- GitHub und fpvOS auf diesem PC. MODUS gilt für die zweite Datei von fpvOS: '', 404, riss (ein Stück, dann nichts mehr)
MODUS = ''; GEHOLT = []
class G(http.server.BaseHTTPRequestHandler):
    def log_message(*a): pass
    def do_GET(s):
        p = s.path.strip('/'); ab = int((re.match(r'bytes=(\d+)-$', s.headers.get('Range', '')) or [0, 0])[1]); GEHOLT.append((p, ab))
        b = json.dumps(LISTE).encode() if p == 'liste' else SUMMEN if p == 'summen' else lies(p) if p in (NEU, ALT, ERSTE, ZWEITE) else b''
        if not b or p == ZWEITE and MODUS == '404': s.send_response(404); s.send_header('Content-Length', '0'); s.end_headers(); return
        riss = p == ZWEITE and MODUS == 'riss'
        if riss and ab: s.close_connection = True; return
        s.send_response(206 if ab else 200); s.send_header('Content-Length', str(len(b) - ab))
        if ab: s.send_header('Content-Range', f'bytes {ab}-{len(b) - 1}/{len(b)}')
        s.end_headers(); ende = len(b) // 5 if riss else len(b); n = len(b) // 20 + 1
        for i in range(ab, ende, n): # wie über eine Leitung: gut eine Sekunde
            try: s.wfile.write(b[i:min(i + n, ende)])
            except OSError: return
            if p != NEU: time.sleep(0.07)
        s.close_connection = riss
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), G); URL = f'http://127.0.0.1:{srv.server_port}'; threading.Thread(target=srv.serve_forever, daemon=True).start()
SUMMEN = ''.join(f'{hashlib.sha256(lies(n)).hexdigest()}  {n}\n' for n in (NEU, ALT)).encode()
LISTE = [{'tag_name': t, 'name': t, 'prerelease': pre, 'published_at': tag + 'T00:00:00Z', 'assets': [{'name': n, 'size': len(lies(n)), 'browser_download_url': f'{URL}/{n}'}, {'name': 'SHA256SUMS.txt', 'size': len(SUMMEN), 'browser_download_url': URL + '/summen'}]}
         for t, pre, tag, n in (('v1.14-nt1', True, '2027-01-01', NEU), ('v1.12.4', False, '2026-12-24', ALT))] # ohne fertiges Release bleibt die Liste leer

# ---- die Air Unit
class Luft:
    """kamera: was verbaut ist. lage: stock (BETAFPV) oder fpvos. Antwortet wie fpvOS' Installationsprogramm und hält fest, was ankommt."""
    def __init__(s, kamera, lage='fpvos'):
        s.kamera, s.befehle, s.auf, s.datei, s.fertig, s.puffer, s.fehler, s.ram, s.weg, s.fw, s.ansage = kamera, [], 0, b'', b'', b'', [], lage == 'stock', 0, 'a' * 64, None
        shutil.rmtree(WURZEL, ignore_errors=True); os.makedirs(WURZEL + '/run/pandora'); os.makedirs(WURZEL + '/proc'); s.seit = time.time() - 600; s.lage = lage
        open(WURZEL + '/run/ar9311-camera.sensor', 'w').write(kamera + '\n'); s.zustand()
    def zustand(s):
        """Was Windows sieht und was über SSH zu lesen ist."""
        da = time.time() >= s.weg
        if s.lage == 'stock' and os.path.exists(T + '/vorbereitet'): s.lage = 'fpvos'; s.seit = time.time(); os.remove(T + '/vorbereitet')
        open(USB + '.neu', 'w').write('' if not da else 'USB\\VID_1D6B&PID_0101\\1\nUSB\\VID_1D6B&PID_0101&MI_00\\6\tUSB\\Class_E0\nUSB\\VID_1D6B&PID_0101&MI_01\\6\tUSB\\Class_02\n' if s.lage == 'stock' else 'USB\\VID_1D6B&PID_0104\\FPVOS-P1-AIR\n'); os.replace(USB + '.neu', USB)
        aus = WURZEL + '/aus'
        if not da or s.ram: open(aus, 'w').close()
        elif os.path.exists(aus): os.remove(aus)
        open(WURZEL + '/proc/uptime.neu', 'w').write(f'{max(0, time.time() - s.seit):.2f} 1.00\n'); os.replace(WURZEL + '/proc/uptime.neu', WURZEL + '/proc/uptime')
        return da and s.lage == 'fpvos'
    def neustart(s, ram):
        s.ram, s.weg, s.seit = ram, time.time() + 1.5, time.time() + 1.5
        if s.fertig and not ram: # jetzt läuft, was geschrieben wurde: PandoraOS nennt die Kamera selbst
            s.fw = hashlib.sha256(s.fertig).hexdigest(); os.remove(WURZEL + '/run/ar9311-camera.sensor'); open(WURZEL + '/run/pandora/camera', 'w').write(f'camera={s.kamera}\n')
    def nimm(s, b64):
        """Bytes vom PC: Antwort, und ob sie danach neu startet."""
        s.puffer += base64.b64decode(b64); aus = b''; weg = False
        while len(s.puffer) >= 36:
            k = struct.unpack('<4sHHHHIHHIIII', s.puffer[:36]); cmd, n, seq, crc = k[5], k[8], k[9], k[11]
            if k[0] != b'OTRA' or k[1] != 3292 or k[2] != 1: s.fehler.append(f'kein Rahmen: {k}'); s.puffer = b''; break
            if len(s.puffer) < 36 + n: break
            r, p = s.puffer[:32] + bytes(4), s.puffer[36:36 + n]; s.puffer = s.puffer[36 + n:]
            if zlib.crc32(p, zlib.crc32(r)) != crc: s.fehler.append(f'Prüfsumme von Befehl {cmd}'); break
            a = s.antwort(cmd, p)
            if a is None: continue
            a, w = a if isinstance(a, tuple) else (a, False); weg |= w
            r = struct.pack('<4sHHHHIHHIIII', b'OTRA', 3292, 2, 0, 0xabcd, cmd, 2, 0, len(a), seq, 0, 0); aus += r[:32] + struct.pack('<I', zlib.crc32(a, zlib.crc32(r))) + a
        return [base64.b64encode(aus).decode(), weg]
    def antwort(s, cmd, p):
        t = lambda x, n: x.encode().ljust(n, b'\0'); ok = lambda x='OK': struct.pack('<i', 0) + t(x, 64)
        stand = lambda n: struct.pack('<iiii', n, len(s.datei), s.ansage[1], 0) + t('OK', 64)
        if cmd == 60: return struct.pack('<i', 65536) + t('PandoraOS Air 1.14-nt1' if s.fw == SUMME else '2026.11.beta1', 32) + t('fpvOS updater', 64) + struct.pack('<i', 45) + t(s.fw, 64) + t('fpvos-p1-air', 32) + t('P1_SKY', 32) + struct.pack('<i', 0) + t('clean RAM mode' if s.ram else 'normal mode', 64)
        wort = p.split(b'\0')[0].decode('latin1') if cmd == 3 else ''
        if cmd != 116 and (cmd != 118 or 118 not in [b[0] for b in s.befehle]): s.befehle.append((cmd, wort))
        if cmd == 3 and wort == 'clean':
            if s.ram: return ok('already in clean RAM mode')
            s.neustart(True); return ok('rebooting into clean RAM mode'), True
        if cmd == 3 and wort == 'reboot': s.neustart(False); return ok('rebooting'), True
        if cmd == 114: return ok()
        if cmd == 115: s.datei = b''; s.ansage = p[:64].rstrip(b'\0').decode(), struct.unpack('<i', p[64:68])[0], p[72:200].split(b'\0')[0].decode(); return ok()
        if cmd == 116 and s.ansage:
            if GEGEN == 'unterwegs' and len(s.datei) <= 5000000 < len(s.datei) + len(p): i = 5000000 - len(s.datei); p = p[:i] + bytes([p[i] ^ 1]) + p[i + 1:]
            s.datei += p; return stand(len(p))
        if cmd == 117:
            if len(s.datei) != s.ansage[1] or hashlib.md5(s.datei).hexdigest() != s.ansage[0] or not s.ram: s.fehler.append('Datei unvollständig, andere MD5 oder nicht im Arbeitsspeicher'); return struct.pack('<iiii', 0, 0, 0, -1) + t('bad', 64)
            s.ab = time.time(); return stand(0)
        if cmd == 118:
            n = min(100, int((time.time() - s.ab) * 50))
            if n == 100: s.fertig = s.datei if GEGEN != 'geschrieben' else s.datei[:5000000] + bytes([s.datei[5000000] ^ 1]) + s.datei[5000001:]
            return struct.pack('<ii', n, 4 if n == 100 else 3) + t('writing', 64)
        s.fehler.append(f'unbekannt: {cmd} {wort}'); return ok()
PORT = """(() => { const auf = (b) => Uint8Array.from(atob(b), (c) => c.charCodeAt(0)), zu = (u) => { let s = ''; for (let i = 0; i < u.length; i += 32768) s += String.fromCharCode(...u.subarray(i, i + 32768)); return btoa(s); };
 const port = { readable: null, writable: null, getInfo: () => ({ usbVendorId: 0x1d6b, usbProductId: 0x0104 }), addEventListener() {}, removeEventListener() {},
  async open() { if (!await luftDa()) throw new DOMException('Failed to open serial port.', 'NetworkError'); await luftAuf(); let c; this.readable = new ReadableStream({ start(x) { c = x; } });
   this.writable = new WritableStream({ write: async (d) => { const [a, weg] = await luftNimm(zu(d)); if (a) c.enqueue(auf(a)); if (weg) setTimeout(() => { this.readable = null; c.error(new DOMException('The device has been lost.', 'NetworkError')); }, 60); } }); },
  async close() { this.readable = this.writable = null; } };
 Object.defineProperty(navigator, 'serial', { value: { getPorts: async () => (await luftDa() ? [port] : []), requestPort: async () => port, addEventListener() {}, removeEventListener() {} } });
 const holen = window.fetch; window.HOCH = null; window.fetch = async (...a) => { const r = await holen(...a); if (String(a[0]).startsWith('/api/upload')) window.HOCH = await r.clone().json(); return r; };
 window.TEXTE = []; addEventListener('DOMContentLoaded', () => { const s = document.getElementById('p1a-status'); new MutationObserver(() => { const t = s.textContent.trim(); if (t && t !== TEXTE.at(-1)) TEXTE.push(t); }).observe(s, { childList: true, subtree: true, characterData: true }); }); })();"""

# ---- das Programm
open(T + '/helfer', 'w').write(f"#!/bin/sh\nprintf 'S\\tVerifying the bootloader\\n' >> \"$3\"; sleep 0.5\n: > {T}/vorbereitet; sleep 0.6\nprintf 'D\\t0\\n' >> \"$3\"\n"); os.chmod(T + '/helfer', 0o755)
with zipfile.ZipFile(T + '/helfer.zip', 'w') as z: z.write(T + '/helfer', 'fpvOS Flasher Companion.exe')
for ziel, was, mehr in (('patcher', '.', ['-ldflags', '-X main.p1HelperSHA=' + hashlib.sha256(open(T + '/helfer.zip', 'rb').read()).hexdigest()]), ('modell', './tools/p1-modell', [])): subprocess.run(['go', 'build', *mehr, '-o', f'{T}/{ziel}', was], cwd=B, check=True)
os.makedirs(WURZEL); modell = subprocess.Popen([T + '/modell', '192.168.2.1:22', WURZEL], stdout=subprocess.PIPE, text=True); assert modell.stdout.readline() == 'bereit\n'
PROGRAMME = []
class Lauf:
    """Ein frisch gestarteter Patcher mit leerem Zwischenspeicher und seine Seite, daran diese Air Unit."""
    def __init__(s, name, luft):
        global MODUS; MODUS = ''; GEHOLT.clear(); s.name, s.luft, s.h, s.log, s.fragen, s.ab = name, luft, tempfile.mkdtemp(dir=T), [], [], 0
        os.makedirs(s.h + '/.config/PandoraOS-Patcher'); open(s.h + '/.config/PandoraOS-Patcher/beta', 'w').write('1'); os.makedirs(s.h + '/neben'); shutil.copy(T + '/helfer.zip', s.h + '/neben/fpvOS-Flasher-Companion-win.zip')
        e = dict(os.environ, HOME=s.h, TMPDIR=s.h, XDG_CONFIG_HOME=s.h + '/.config', XDG_CACHE_HOME=s.h + '/.cache', LANG='de_DE.UTF-8', PATCHER_BESIDE=s.h + '/neben', PATCHER_NO_CADDX_DOWNLOAD='1', PATCHER_RELEASES_API=URL + '/liste', PATCHER_RELEASE_API=URL + '/letzte', PATCHER_FPVOS_BASE=URL + '/', PATCHER_P1_USB=USB, PATCHER_P1_ANYOS='1')
        s.p = subprocess.Popen([T + '/patcher'], env=e, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, cwd=s.h); PROGRAMME.append(s.p)
        for l in s.p.stdout:
            s.log.append(l)
            if m := re.search(r'http://\S+', l): url = m[0]; break
        threading.Thread(target=lambda: s.log.extend(s.p.stdout), daemon=True).start()
        s.g = g = b.new_page(locale='de-DE'); g.on('pageerror', lambda e: soll(False, name + ': Seitenfehler', e)); g.expose_function('luftNimm', lambda d: s.luft.nimm(d)); g.expose_function('luftDa', lambda: s.luft.zustand()); g.expose_function('luftAuf', s.geoeffnet); g.add_init_script(PORT)
        g.goto(re.sub(r'lang=\w+', 'lang=de', url)); g.wait_for_function("!document.querySelector('#beta-badge').hidden", timeout=20000)
        g.select_option('#air-model', 'p1a'); g.wait_for_function("document.querySelector('#p1a-ver').textContent.includes('1.14-nt1')", timeout=20000); g.evaluate("document.querySelectorAll('details').forEach(d=>{d.open=true})"); g.select_option('#p1a-ver', label=next(x for x in g.evaluate("[...document.querySelector('#p1a-ver').options].map((o) => o.label)") if '1.14-nt1' in x)); g.wait_for_timeout(300)
    def geoeffnet(s): s.luft.auf += 1
    def texte(s): return s.g.evaluate('TEXTE')
    def bis(s, f, sek=90):
        """Beantwortet Fragen mit Ja, bis f gilt."""
        end = time.time() + sek
        while time.time() < end:
            s.luft.zustand(); s.g.wait_for_timeout(50)
            if s.g.evaluate("document.querySelector('#ask').open"):
                s.fragen.append(s.g.inner_text('#ask')); s.g.evaluate("for (const c of document.querySelectorAll('#ask input[type=checkbox]')) { c.checked = true; c.onchange?.({ target: c }); }"); s.g.click('#ask-yes'); continue
            if f(): return True
        return False
    def text(s): return s.g.inner_text('#p1a-status').strip()
    def datei(s, n):
        s.ab = len(s.texte())
        s.g.evaluate('HOCH = null'); s.g.set_input_files('#p1a-file', f'{E}/{n}'); s.g.wait_for_function('HOCH', timeout=20000)
        a = s.g.evaluate('HOCH'); soll(a.get('text') == PRUEF, s.name + ': das Programm beginnt mit „Prüfe die PandoraOS-Datei“', a); s.g.wait_for_timeout(300)
        soll(s.bis(lambda: s.text().startswith('✖') or 'Eigene Datei geprüft' in s.text()), s.name + ': Datei ist durchgelaufen', s.texte()); return s.text()
    def los(s):
        """Klick auf Installieren, der letzte Satz."""
        s.ab = len(s.texte()); s.g.click('#p1a-go'); s.g.wait_for_timeout(300); soll(s.bis(lambda: s.g.is_enabled('#p1a-go') and s.text()[:1] in '✔✖⚠A'), s.name + ': Lauf ist zu Ende', s.texte()[-3:]); return s.text()
    def reihe(s, *soll_):
        """Diese Texte kamen seit dem letzten Klick, in dieser Reihenfolge, und keine anderen. Prozente und MB zählen nicht. Nur PRUEF darf fehlen:
        Das Programm braucht dafür wenige ms, die Seite fragt alle 400 ms nach. Dass es so beginnt, prüft datei() an der Antwort des Programms."""
        l = []
        for t in s.texte()[s.ab:]:
            t = re.sub(r':? [\d.,]+ (%|[KMG]?B von [\d.,]+ [KMG]?B)$', '', t)
            if not l or l[-1] != t: l.append(t)
        if PRUEF in soll_ and not any(x.startswith(PRUEF) for x in l): soll_ = [x for x in soll_ if x != PRUEF]
        soll(len(l) == len(soll_) and all(a.startswith(x) for a, x in zip(l, soll_)), s.name + ': Ladebalken-Texte in der Reihenfolge', '\n  ist:  ' + '\n        '.join(x[:110] for x in l))
    def geholt(s, *soll_, was=''): l = [x for x in GEHOLT if x[0].startswith(('fpvos', 'Pandora'))]; soll(l == list(soll_), f'{s.name}: {was or "geladen"}', l)
    def unberuehrt(s, was): soll(not s.luft.auf and not s.luft.befehle and not s.luft.datei and not s.luft.fehler, f'{s.name}: {was}: nichts an das Gerät geschickt, Anschluss nicht einmal geöffnet', s.luft.auf, s.luft.befehle)
    def installiert(s, ende, von='fpvos'):
        x = s.luft; soll(ende.startswith('✔ PandoraOS ist installiert') and ende.endswith(f'Kamera {x.kamera.upper()} erkannt.'), s.name + ': installiert, Kamera danach erkannt', ende, s.log[-5:])
        soll(x.fertig == FERTIG and hashlib.sha256(x.fertig).hexdigest() == SUMME, f'{s.name}: übertragen {len(x.fertig)} Byte, bytegleich 82591ff0…', len(x.fertig))
        soll(x.befehle == [(3, 'clean'), (114, ''), (115, ''), (117, ''), (118, ''), (3, 'reboot')] and not x.fehler and x.ansage[2] == '/tmp/pc/fpvos.fwu', s.name + ': Befehle an das Gerät', x.befehle, x.fehler, x.ansage)
        f = s.fragen[-1]; soll(not any('Welche Kamera' in y for y in s.fragen) and (f'Kamera: {x.kamera.upper()}' in f if von == 'fpvos' else 'kann beide Kameras' in f) and 'PandoraOS Air 1.14-nt1' in f, s.name + ': Kamera wird freigegeben, keine Frage nach dem Aufdruck', s.fragen)
    def ende(s): s.g.close(); s.p.kill(); s.p.wait(); shutil.rmtree(s.h, ignore_errors=True)
PRUEF, LADE1, LADE2, BAUE, FERTIGE = 'Prüfe die PandoraOS-Datei', 'Lade die Grunddatei von fpvOS', 'Lade die Kameradateien von fpvOS', 'Baue die Firmware zusammen', 'Prüfe die fertige Firmware'
SCHREIB = ('Starte das Installationsprogramm auf dem Gerät', 'Übertrage PandoraOS auf das Gerät', 'Schreibe PandoraOS, Strom nicht abziehen', 'Das Gerät startet neu, danach wird die Installation geprüft', 'Fertig', 'PandoraOS ist installiert. Warte bis zu einer Minute', '✔ PandoraOS ist installiert')

try:
    with sync_playwright() as w:
        b = w.chromium.launch(headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
        l = Lauf('SC231AI, eigene Datei', Luft('sc231ai')); t = l.datei(NEU); l.geholt((ERSTE, 0), (ZWEITE, 0), was='beide fpvOS-Dateien je einmal geladen'); l.reihe(PRUEF, LADE1, LADE2, BAUE, FERTIGE, 'Eigene Datei geprüft'); l.unberuehrt('bis hier')
        l.installiert(l.los()); l.reihe('Warte auf deine Antwort', 'Sehe nach, was auf dem Gerät läuft', 'Sehe nach, welche Kamera verbaut ist', 'Warte auf deine Antwort', 'Verbinde mit dem Gerät', *SCHREIB); l.ende()
        l = Lauf('NT99235, Version aus der Liste', Luft('nt99235')); l.installiert(l.los()); l.geholt((NEU, 0), (ERSTE, 0), (ZWEITE, 0), was='Paket und beide fpvOS-Dateien je einmal geladen')
        l.reihe('Warte auf deine Antwort', 'Lade PandoraOS für das P1', PRUEF, LADE1, LADE2, BAUE, FERTIGE, 'Sehe nach, was auf dem Gerät läuft', 'Sehe nach, welche Kamera verbaut ist', 'Warte auf deine Antwort', 'Verbinde mit dem Gerät', *SCHREIB); l.ende()
        l = Lauf('NT99235, von BETAFPV aus', Luft('nt99235', 'stock')); l.datei(NEU); l.installiert(l.los(), 'stock'); l.ende()
        for kam in ('nt99235', 'sc231ai'):
            l = Lauf(f'altes Paket 1.12.4, {kam.upper()}', Luft(kam)); l.datei(ALT); l.geholt((ERSTE, 0), was='nur die erste fpvOS-Datei geladen')
            if kam == 'nt99235': t = l.los(); soll(t.startswith('✖ Diese Air Unit hat die Kamera NT99235 (Platine M25007). Dieses PandoraOS-Paket kann nur die SC231AI') and not l.fragen, l.name + ': gesperrt, ohne Frage', t, l.fragen); l.unberuehrt('gesperrt')
            else: t = l.los(); soll(t.startswith('✔ PandoraOS ist installiert') and l.luft.fertig and l.luft.fertig != FERTIG and not l.luft.fehler, l.name + ': geht weiter wie bisher', t)
            l.ende()
        for modus, worte, danach in (('404', ('404',), (ZWEITE, 0)), ('riss', ('Download abgebrochen', 'Internetverbindung prüfen', 'an derselben Stelle weiter'), (ZWEITE, len(lies(ZWEITE)) // 5))):
            for weg in ('eigene Datei', 'Version aus der Liste'):
                l = Lauf(f'zweite Datei {modus}, {weg}', Luft('nt99235')); MODUS = modus; t = l.datei(NEU) if weg == 'eigene Datei' else l.los(); print('         Meldung:', t, flush=True)
                soll(t.startswith('✖') and all(x in t for x in worte), l.name + ': Meldung', t); l.unberuehrt('Abbruch'); soll(not any(BAUE in x for x in l.texte()), l.name + ': nichts zusammengebaut', l.texte())
                MODUS = ''; GEHOLT.clear() # das Internet geht wieder, noch einmal
                if weg == 'eigene Datei': l.datei(NEU)
                l.installiert(l.los()); l.geholt(danach, was='danach nur die zweite Datei geholt' + (', ab der Abrissstelle' if modus == 'riss' else '')); l.ende()
        b.close()
finally:
    modell.kill(); srv.shutdown(); [x.kill() for x in PROGRAMME]; shutil.rmtree(T, ignore_errors=True)
print('BESTANDEN' if not bad else f'NICHT BESTANDEN: {bad}'); sys.exit(bool(bad))
