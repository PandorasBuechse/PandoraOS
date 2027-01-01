#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The event centre with the real patcher, a rebuilt VRX and real viewers' pages (Chromium, headless, muted).
   go build -o ZM ./tools/zuschauer-messung; go build -o P .; python3 tools/test_seite_zentrale.py P ZM [folder for pictures]
Needs a private address on this machine (the patcher refuses 127.x as the VRX's). Pictures: every address in them is made up."""
import json, os, re, shutil, socket, subprocess, sys, tempfile, threading, time
import cv2, numpy
from playwright.sync_api import sync_playwright

P, ZM = map(os.path.abspath, sys.argv[1:3]); BILDER = sys.argv[3] if len(sys.argv) > 3 else ''
fehler = 0
def soll(ok, was):
    global fehler
    fehler += not ok
    print('ok   ' if ok else 'FEHLT', was, flush=True)
def bis(f, s=10):     # waits until f() is true; the seconds it took, or None
    t = time.time()
    while time.time() - t < s:
        if f(): return round(time.time() - t, 2) or .01
        host.wait_for_timeout(50)
def geheim(s): return IP not in s and VC not in s

IP = subprocess.check_output(['hostname', '-I'], text=True).split()[0]
heim = tempfile.mkdtemp()
vrx = subprocess.Popen([ZM, '-vrx', IP + ':0'], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
def sag(w): vrx.stdin.write(w + '\n'); vrx.stdin.flush(); return vrx.stdout.readline().strip()
VRX, VC = vrx.stdout.readline().split()
pt = subprocess.Popen([P], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, env={**os.environ, 'HOME': heim, 'TMPDIR': heim, 'LANG': 'de_DE.UTF-8'})
zeilen, url = [], ''
while not url:
    zeilen.append(pt.stdout.readline()); m = re.search(r'http://127\S+', zeilen[-1]); url = m and m[0]
threading.Thread(target=lambda: zeilen.extend(pt.stdout), daemon=True).start()
url = re.sub(r'lang=\w+', 'lang=de', url)

def geraet(k):   # a viewer's device with an address of its own: a relay from 127.0.0.k, for the browser a proxy
    ls = socket.create_server(('127.0.0.1', 0))
    def eins(a):
        o = socket.socket(); o.bind((f'127.0.0.{k}', 0))
        try: o.connect((IP, PORT))
        except OSError: a.close(); return
        def hin(x, y):
            try:
                while (d := x.recv(65536)): y.sendall(d)
            except OSError: pass
            for s in (x, y):
                try: s.shutdown(socket.SHUT_RDWR)
                except OSError: pass
        threading.Thread(target=hin, args=(o, a), daemon=True).start(); hin(a, o)
    def nimm():
        while True: threading.Thread(target=eins, args=(ls.accept()[0],), daemon=True).start()
    threading.Thread(target=nimm, daemon=True).start()
    return {'server': f'http://127.0.0.1:{ls.getsockname()[1]}'}

STAT = '''() => { const v = document.getElementById('v'), q = v.getVideoPlaybackQuality(); return { n: q.totalVideoFrames, weg: q.droppedVideoFrames, t: v.currentTime, w: v.videoWidth, src: !!v.getAttribute('src'), ...window.__stat } }'''
try:
    with sync_playwright() as p:
        b = p.chromium.launch(channel='chromium', headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
        c = b.new_context(viewport={'width': 1600, 'height': 900}, locale='de-DE'); logs = []; netz = []
        def hoere(s, wer):
            s.on('pageerror', lambda e: logs.append(f'{wer}: {e.message} {(e.stack or "")[:200]}'))
            s.on('console', lambda m: m.type == 'error' and logs.append(f'{wer}: {m.text} {m.location.get("url", "")}'))
        haupt = c.new_page(); hoere(haupt, 'patcher'); haupt.goto(url); host = haupt
        haupt.wait_for_timeout(1500)
        band = lambda: re.sub(r'\s+', ' ', haupt.inner_text('#ez'))
        soll('EVENT-ZENTRALE' in band() and 'Livebild für alle im WLAN' in band(), 'band, off: ' + band())
        n = lambda s, w: int(s.get_attribute(w + ' canvas', 'data-n') or 0)
        a = n(haupt, '#ez'); haupt.wait_for_timeout(1000); soll(n(haupt, '#ez') == a, f'band, off: drawn {a} time(s), then still')
        with haupt.expect_popup() as w: haupt.click('#ez')
        z = host = w.value; hoere(z, 'zentrale'); z.on('request', lambda r: netz.append((time.time(), r.url))); z.wait_for_selector('html.ready')
        z.set_viewport_size({'width': 1600, 'height': 900})
        haupt.click('#ez'); z.wait_for_timeout(300); soll(len(c.pages) == 2, 'a second click opens no second window')
        T = lambda q: re.sub(r'\s+', ' ', z.inner_text(q)).strip()
        soll('Übertragung ist aus' in T('#stand') and 'AUS' in T('#zahl'), 'centre, off: ' + T('#stand'))
        def start(adr, code):
            z.fill('#adr', adr); z.fill('#vc', code); z.click('#los')
        # not a VRX's address
        start('8.8.8.8', '123456'); soll(bis(lambda: 'ungültig' in T('#fehler')), 'address outside: ' + T('#fehler'))
        # wrong code
        start(VRX, '654321'); soll(bis(lambda: 'VRX-Code falsch' in T('#stand')), 'wrong VRX code: ' + T('#stand'))
        soll(z.is_visible('#vrx') and z.input_value('#vc') == '', 'the form stays open, the code field is empty')
        z.wait_for_timeout(6000); f = sag('stand').split(); soll(f[3] == '1', f'the wrong code is tried once, not again and again ({f[3]})')
        # the right one
        z.fill('#vc', VC); z.click('#los'); t = bis(lambda: z.evaluate(STAT)['t'] > .1, 15)
        soll(t, f'right code: first picture after {t} s'); soll('LIVE' in T('#pille') and not z.is_visible('#stand') and not z.is_visible('#vrx'), 'LIVE, form gone')
        z.wait_for_timeout(1500); a = z.evaluate(STAT); z.wait_for_timeout(10000); e = z.evaluate(STAT)
        soll(e['n'] - a['n'] > 270 and e['neu'] == 0 and e['lag'] < 1, f"host's picture: {(e['n'] - a['n']) / 10} pictures/s, {e['weg'] - a['weg']} dropped, {e['lag'] * 1000:.0f} ms buffered")
        soll(bis(lambda: 'Livebild läuft' in band() and re.search(r'\b0 ?Zuschauer', band()), 4), 'band: ' + band())
        # limit, then viewers by QR code and by hand
        z.fill('#max', '2'); z.press('#max', 'Enter'); z.wait_for_timeout(500)
        def lies():
            png = numpy.frombuffer(z.locator('#qr').screenshot(), numpy.uint8); i = cv2.imdecode(png, 1)
            return cv2.QRCodeDetector().detectAndDecode(cv2.resize(i, None, fx=3, fy=3, interpolation=cv2.INTER_NEAREST))[0]
        code = lambda: T('#code').replace(' ', '')
        qr = lies(); soll(re.fullmatch(r'http://[\d.]+:80\d\d/\?c=' + code(), qr) and z.input_value('#wo') in qr, 'the QR code reads as the address and the code shown')
        PORT = int(z.input_value('#wo').rsplit(':', 1)[1].strip('/')); nr = iter(range(11, 99))
        def gast(per=None, warte=True):
            k = b.new_context(proxy=geraet(next(nr)), locale='de-DE', viewport={'width': 390, 'height': 700}); s = k.new_page(); hoere(s, 'gast')
            if per: s.goto(per)
            else: s.goto(z.input_value('#wo')); s.fill('#c', code()); s.click('#tb')
            if warte: soll(bis(lambda: s.evaluate(STAT)['t'] > .1, 15), 'a viewer sees the picture')
            return s
        def zahl(n, wer='', s=4):
            ok = bis(lambda: T('#zahl').startswith(str(n)) and z.locator('#leute li').count() == n and re.search(rf'\b{n} ?Zuschauer', band()), s)
            soll(ok, f'{n} viewer(s) in window, list and band {wer}({ok} s): {T("#zahl")} | {band()}')
        g1 = gast(qr); zahl(1); g2 = gast(); zahl(2)
        soll(z.evaluate("document.querySelector('#plaetze i').style.width") == '100%', 'seats: full at 2 of 2')
        g3 = gast(warte=False); g3.wait_for_timeout(3000); soll(g3.evaluate(STAT)['t'] == 0, 'the third stays out: ' + re.sub(r'\s+', ' ', g3.inner_text('body')).strip()[:90]); zahl(2)
        soll(sag('stand').split()[1] == '1', 'the VRX never had more than one connection for pictures')
        if BILDER: foto = z
        z.fill('#max', '20'); z.press('#max', 'Enter'); t = bis(lambda: g3.evaluate(STAT)['t'] > .1, 15); soll(t, f'more seats: the third comes in by itself ({t} s)'); zahl(3)
        g3.context.close(); zahl(2, 'after one has gone ', 8)
        # delay: the VRX falls silent, the host's picture stands at once, the viewer's later
        def steht(s):
            alt, t0 = -1, time.time()
            while time.time() - t0 < 15:
                n = s.evaluate(STAT)['n']
                if n == alt: return time.time()
                alt = n; s.wait_for_timeout(200)
        z.fill('#verz', '5'); z.press('#verz', 'Enter'); z.wait_for_timeout(9000)
        soll('Zuschauer 5 s später' in T('#pille'), 'delay: ' + T('#pille')); t0 = time.time(); sag('stumm'); h = steht(z); g = steht(g1); sag('spricht')
        soll(h and g and 3.5 < g - h < 7, f'delay of 5 s: the host stands after {h - t0:.1f} s, the viewer after {g - t0:.1f} s')
        # changed again while it runs: 2 s now, not the 5 s from before
        x = z.evaluate(STAT)['n']; soll(bis(lambda: z.evaluate(STAT)['n'] > x + 60, 20), 'the picture is back after the silence')
        z.fill('#verz', '2'); z.press('#verz', 'Enter'); z.wait_for_timeout(9000)
        soll('Zuschauer 2 s später' in T('#pille'), 'delay changed: ' + T('#pille')); t0 = time.time(); sag('stumm'); h = steht(z); g = steht(g1); sag('spricht')
        soll(h and g and .8 < g - h < 3.4, f'delay changed to 2 s: the host stands after {h - t0:.1f} s, the viewer after {g - t0:.1f} s')
        z.fill('#verz', '0'); z.press('#verz', 'Enter'); soll(bis(lambda: T('#pille') == 'LIVE'), 'delay off')
        x = z.evaluate(STAT)['n']; soll(bis(lambda: z.evaluate(STAT)['n'] > x + 60, 20), 'the picture is back after the silence')
        # new code: those inside stay, the old one opens no more
        alt = code(); z.click('#newcode'); soll(bis(lambda: code() != alt), 'new code'); qr2 = lies(); soll(qr2.endswith(code()) and qr2 != qr, 'the QR code goes with it')
        g4 = gast(qr, False); g4.wait_for_timeout(1500); soll(g4.is_visible('#tuer') and g4.evaluate(STAT)['t'] == 0, 'the old code: ' + g4.inner_text('#tm')); zahl(2); g4.context.close()
        # send one away
        z.locator('#leute li button').first.click(); zahl(1, 'after disconnecting '); x = g2.evaluate(STAT)['n']; soll(bis(lambda: g2.evaluate(STAT)['n'] > x + 30, 5), 'the other one goes on watching'); g1.wait_for_timeout(1500)
        a = g1.evaluate(STAT)['n']; g1.wait_for_timeout(1500); soll(g1.evaluate(STAT)['n'] == a, 'its picture has ended: ' + re.sub(r'\s+', ' ', g1.inner_text('body')).strip()[:90])
        soll('Getrennte Geräte (1)' in T('#weg'), T('#weg')); g1.context.close()
        # the VRX goes and comes back
        sag('aus'); t = bis(lambda: 'nicht erreichbar' in T('#stand'), 40); soll(t and z.is_visible('#stand'), f'VRX gone ({t} s): {T("#stand")}'); soll('WLAN im Flug' in T('#stand'), 'names the row „WLAN im Flug“')
        soll(bis(lambda: 'wartet auf den VRX' in band(), 4), 'band: ' + band()); sag('an'); x = z.evaluate(STAT)['n']
        t = bis(lambda: z.is_visible('#pille') and z.evaluate(STAT)['t'] > .1 and z.evaluate(STAT)['n'] != x, 40); soll(t, f'VRX back: picture after {t} s'); zahl(1, 'still ')
        x = g2.evaluate(STAT)['n']; soll(bis(lambda: g2.evaluate(STAT)['n'] > x + 30, 20), "the viewer's picture goes on too")
        # box and drones: moving, and not with "reduce motion"
        a = n(z, '#zahl'), n(haupt, '#ez'); z.wait_for_timeout(2000); e = n(z, '#zahl'), n(haupt, '#ez'); soll(min(e[0] - a[0], e[1] - a[1]) > 20, f'signs drawn {e[0] - a[0]} and {e[1] - a[1]} times in 2 s')
        for s in (z, haupt): s.emulate_media(reduced_motion='reduce')
        z.wait_for_timeout(300); a = n(z, '#zahl'), n(haupt, '#ez'); z.wait_for_timeout(1500); soll((n(z, '#zahl'), n(haupt, '#ez')) == a, 'reduce motion: signs stand')
        bew = z.evaluate("document.getAnimations().filter(a => a.playState === 'running').length"); soll(bew == 0, f'reduce motion: {bew} CSS animations running'); soll(z.evaluate(STAT)['src'], 'reduce motion: the live picture goes on')
        for s in (z, haupt): s.emulate_media(reduced_motion='no-preference')
        z.wait_for_timeout(500); a = n(z, '#zahl'); z.wait_for_timeout(1000); soll(n(z, '#zahl') > a + 10, 'and move again afterwards')
        # hidden window
        d = c.new_cdp_session(z)
        try: d.send('Emulation.setFocusEmulationEnabled', {'enabled': False}); d.send('Browser.setWindowBounds', {'windowId': d.send('Browser.getWindowForTarget')['windowId'], 'bounds': {'windowState': 'minimized'}})
        except Exception as x: print('     minimise:', str(x)[:100])
        z.wait_for_timeout(500); echt = z.evaluate('document.hidden')
        if not echt: z.evaluate("Object.defineProperty(document, 'hidden', { configurable: true, get: () => window.__h ?? false }); window.__h = true; document.dispatchEvent(new Event('visibilitychange'))")
        print('     hidden:', 'really minimised' if echt else 'made up in the page (Chromium headless does not hide)')
        time.sleep(1.5); z.evaluate('1'); a = n(z, '#zahl'); t0 = time.time(); haupt.wait_for_timeout(5000); e = n(z, '#zahl'); r = [u for t, u in netz if t > t0]
        soll(not z.evaluate(STAT)['src'] and not r, f'hidden: no picture fetched, {len(r)} requests in 5 s'); (soll if echt else lambda o, w: print('    ', w))(e == a, f'hidden: sign drawn {e - a} times')
        if echt: d.send('Browser.setWindowBounds', {'windowId': d.send('Browser.getWindowForTarget')['windowId'], 'bounds': {'windowState': 'normal'}})
        else: z.evaluate("window.__h = false; document.dispatchEvent(new Event('visibilitychange'))")
        t = bis(lambda: z.evaluate(STAT)['t'] > .1, 10); soll(t, f'seen again: picture after {t} s')
        # a low window: everything can still be reached
        z.set_viewport_size({'width': 1100, 'height': 560}); z.click('#anders'); z.locator('#leute li').last.scroll_into_view_if_needed(); k = z.locator('#leute li button').last.bounding_box()
        soll(k and 0 <= k['y'] < 560 and 0 <= k['x'] < 1100, 'low window: the last viewer can be scrolled to'); z.click('#anders'); z.set_viewport_size({'width': 1600, 'height': 900})
        # stop
        z.click('#stop'); soll(bis(lambda: 'Übertragung ist aus' in T('#stand') and 'AUS' in T('#zahl')), 'stopped'); soll(bis(lambda: 'Livebild für alle im WLAN' in band(), 4), 'band: ' + band())
        soll(not z.evaluate(STAT)['src'] and bis(lambda: sag('stand').split()[0] == '0', 5), 'the VRX is let go'); g2.wait_for_timeout(2500)
        a = g2.evaluate(STAT)['n']; g2.wait_for_timeout(1000); soll(g2.evaluate(STAT)['n'] == a, "the viewer's picture has ended"); g2.context.close()
        # nothing kept
        ls = z.evaluate('JSON.stringify(localStorage)'); soll(VC not in ls, 'the VRX code is not in the browser: ' + ls.replace(IP, 'IP')); soll(geheim(''.join(zeilen)), "neither code nor address in the patcher's output")
        wo = [x for o, _, d in os.walk(heim) for x in d if VC.encode() in open(os.path.join(o, x), 'rb').read()]; soll(not wo, f'nor in its folder {wo}')
        # pictures, with made-up addresses
        if BILDER:
            def tausche(r):
                a = r.fetch(); t = a.text(); j = json.loads(t)
                if isinstance(j, dict) and j.get('adressen'): j['adressen'] = [f"http://192.168.1.20:{j['port']}/"]
                for i, g in enumerate(j.get('zuschauer') or []): g['adresse'] = f'192.168.1.{51 + i}'
                r.fulfill(response=a, json=j)
            z.route(re.compile(r'/api/zuschauer(/(start|werte|quelle|stop|code|trennen))?$'), tausche)
            shot = lambda s, n, **k: s.screenshot(path=f'{BILDER}/zentrale-echt-{n}.jpg', type='jpeg', quality=88, **k)
            haupt.evaluate("document.getElementById('ez').scrollIntoView({ block: 'center' })"); shot(haupt, 'aus')
            start(VRX, VC); z.wait_for_selector('#pille:not([hidden])', timeout=15000); wahr = json.loads(z.evaluate("async () => (await fetch('/api/zuschauer', { headers: { 'X-Token': location.hash.slice(1) } })).text()"))
            innen = f"http://{IP}:{wahr['port']}/?c={wahr['code']}"; gs = [gast(innen) for _ in range(3)]; z.wait_for_timeout(3500); shot(haupt, 'an'); shot(z, 'fenster')
            for s in gs: s.context.close()
            z.click('#stop'); z.wait_for_timeout(800); start(VRX, '654321'); z.wait_for_timeout(2500); z.fill('#adr', '192.168.1.40'); shot(z, 'fehler'); z.click('#stop'); z.wait_for_timeout(500)
        # the patcher itself goes
        z.unroute_all(behavior='ignoreErrors'); pt.terminate(); pt.wait(); soll(bis(lambda: z.is_visible('#fehler') and 'antwortet nicht' in T('#fehler'), 6), 'patcher closed: ' + T('#fehler'))
        logs = [l for l in logs if 'Failed to load resource' not in l]; aus = sorted(set(l.replace(IP, 'IP') for l in logs)); soll(not aus, f'console: {len(logs)} script errors (refused requests, which are part of the test, left out)'); [print('      ', l[:260]) for l in aus[:10]]
        b.close()
finally:
    for x in (pt, vrx): x.terminate(); x.wait()
    shutil.rmtree(heim, ignore_errors=True)
print('errors:', fehler); sys.exit(1 if fehler else 0)
