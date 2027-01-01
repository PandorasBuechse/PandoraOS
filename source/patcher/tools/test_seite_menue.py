#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The VRX's menu in the event centre: the real patcher against a rebuilt VRX (Chromium, headless, muted).
   go build -o ZM ./tools/zuschauer-messung; go build -o P .; python3 tools/test_seite_menue.py P ZM [folder for pictures]
Needs a private address on this machine (the patcher refuses 127.x as the VRX's)."""
import json, os, re, shutil, subprocess, sys, tempfile, threading, time, urllib.request, urllib.error
import http.cookiejar
from playwright.sync_api import sync_playwright

P, ZM = map(os.path.abspath, sys.argv[1:3]); BILDER = sys.argv[3] if len(sys.argv) > 3 else ''
MC = '246810'; fehler = 0
def soll(ok, was):
    global fehler
    fehler += not ok
    print('ok   ' if ok else 'FEHLT', was.replace(IP, 'IP'), flush=True)
def bis(f, s=10):
    t = time.time()
    while time.time() - t < s:
        if f(): return True
        z.wait_for_timeout(50)
    return False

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
basis, token = re.match(r'(http://[^/]+)', url)[1], url.split('#')[1]

try:
    with sync_playwright() as p:
        b = p.chromium.launch(channel='chromium', headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
        c = b.new_context(viewport={'width': 1600, 'height': 900}, locale='de-DE'); logs = []; netz = []
        def fenster(lang):
            s = c.new_page(); s.on('pageerror', lambda e: logs.append(e.message)); s.on('request', lambda r: netz.append(r.url))
            s.goto(f'{basis}/zentrale.html?lang={lang}#{token}'); s.wait_for_selector('html.ready'); return s
        z = fenster('de')
        T = lambda s: re.sub(r'\s+', ' ', z.inner_text(s)) if z.is_visible(s) else ''
        reihe = lambda i: f'#mliste li[data-id="{i}"]'
        def login(code=MC): z.fill('#mc', code); z.click('#mlos')
        def tuer(wort, s=10): return bis(lambda: wort in T('#mfehler'), s)
        def seite(i): z.click(f'#mseiten [data-id={i}]')
        def lage(wort, s=6): return bis(lambda: wort in T('#mlage'), s)
        soll(not z.is_visible('#menuek'), 'no menu before the VRX is connected')
        z.fill('#adr', VRX); z.fill('#vc', VC); z.click('#los')
        soll(bis(lambda: z.is_visible('#menuek')), 'connected: the button is there'); z.click('#menuek')
        # the door
        soll(bis(lambda: z.is_visible('#mc')), 'asks for the code'); login(); soll(tuer('noch kein Fernmenü'), 'old VRX: ' + T('#mfehler'))
        sag('menue neu'); sag('menue aus'); login(); soll(tuer('ist am VRX aus'), 'off at the VRX: ' + T('#mfehler')); sag('menue an')
        login('111111'); soll(tuer('falsch'), 'wrong code: ' + T('#mfehler')); soll(z.input_value('#mc') == '', 'the field is empty again')
        for _ in range(4): login('111111'); z.wait_for_timeout(300)
        soll(tuer('sperrt noch 60'), 'five wrong ones: ' + T('#mfehler')); sag('menue code ' + MC)
        sag('menue fremder'); login(); soll(tuer('anderer Veranstalter'), 'second organiser: ' + T('#mfehler')); sag('menue weg')
        login(); soll(bis(lambda: z.is_visible('#mliste')), 'right code: the menu'); soll(lage('OFFEN'), 'state: ' + T('#mlage'))
        n = z.locator('#mseiten button').all_inner_texts(); soll(len(n) == 7 and 'SPIELE//RENNEN//TRICKS' in n, f'pages: {n}')
        # rows
        seite('signal'); soll('nur am VRX' in T(reihe('radio.channel')) and 'CH 3' in T(reihe('radio.channel')) and not z.locator(reihe('radio.channel') + ' select').count(), 'only at the VRX: ' + T(reihe('radio.channel')))
        seite('hud'); z.hover(reihe('hud.debug-info')); soll('Hilfe zu Debug-Infos' in T('#mhilfe'), 'help')
        sag('menue lahm 900ms'); z.click(reihe('hud.debug-info') + ' input')
        soll(bis(lambda: 'wartet' in T(reihe('hud.debug-info')), 1) and sag('menue wert hud.debug-info') == '', 'not done before the VRX says so: ' + T(reihe('hud.debug-info')))
        soll(bis(lambda: 'bestätigt' in T(reihe('hud.debug-info'))) and sag('menue wert hud.debug-info') == 'ON', 'confirmed: ' + T(reihe('hud.debug-info'))); sag('menue lahm 0s')
        z.select_option(reihe('hud.hud-style') + ' select', 'FIGHTER JET'); soll(bis(lambda: sag('menue wert hud.hud-style') == 'FIGHTER JET'), 'a list of values')
        z.wait_for_timeout(1500); soll(z.input_value(reihe('hud.hud-style') + ' select') == 'FIGHTER JET', 'and it stays after the next reading')
        # an answer lost: read again, not claimed
        sag('menue reisst'); a = int(sag('menue zahl')); z.click(reihe('system.signal-compass') + ' input')
        soll(bis(lambda: 'Keine Bestätigung' in T(reihe('system.signal-compass')), 3), 'answer lost: ' + T(reihe('system.signal-compass')))
        soll(bis(lambda: 'bestätigt' in T(reihe('system.signal-compass'))) and int(sag('menue zahl')) == a + 1, 'read again: it had been taken, and was sent once')
        # games
        seite('games'); sag('menue safety'); soll(bis(lambda: 'Sicherheitshinweis' in T(reihe('tricks-race.ar-games'))), 'safety note: ' + T(reihe('tricks-race.ar-games'))[-90:]); sag('menue gelesen')
        g, r = reihe('tricks-race.ar-games') + ' select', reihe('tricks-race.race-tracks') + ' select'
        bis(lambda: z.is_enabled(g)); z.select_option(g, 'asteroids'); soll(bis(lambda: 'ASTEROIDEN' in T('#mspiel')), 'game: ' + T('#mspiel'))
        z.wait_for_timeout(1500); z.select_option(r, 'karte & größe +1'); soll(bis(lambda: 'Karte & Größe' in T('#mspiel') and z.input_value(g) == 'OFF'), 'race instead of it: ' + T('#mspiel'))
        seite('info'); z.click('#mende'); soll(bis(lambda: not z.is_visible('#mspiel')) and sag('menue wert tricks-race.race-tracks') == 'OFF', 'ended from another page')
        seite('hud'); z.mouse.move(5, 5)
        if BILDER: seite('games'); z.select_option(g, 'asteroids'); z.wait_for_timeout(4000); z.hover(reihe('tricks-race.space')); z.fill('#adr', 'pandora.local') if z.is_visible('#adr') else 0
        def bild(name):
            if not BILDER: return
            z.evaluate("""() => { const s = document.getElementById('wo'); s.replaceChildren(new Option('http://192.168.1.20:8090')); }""")
            z.screenshot(path=f'{BILDER}/zentrale-menue-{name}.png')
        bild('offen')
        # armed: the VRX locks, the page says so
        seite('hud'); z.evaluate("window.alt = document.querySelector('#mliste li[data-id=\"hud.debug-info\"] input')")
        sag('menue rec 1'); sag('menue arm armed'); soll(lage('GESPERRT') and 'gearmt' in T('#mlage'), 'armed: ' + T('#mlage'))
        soll(z.is_disabled(reihe('hud.debug-info') + ' input') and 'gesperrt' in T(reihe('hud.debug-info')) and z.is_enabled(reihe('hud.hud-style') + ' select') and z.is_visible('#mrec'), 'rows locked, HUD style not, recording shown')
        soll(z.evaluate("window.alt === document.querySelector('#mliste li[data-id=\"hud.debug-info\"] input')"), 'rows are not built anew by a reading'); soll('Armen' not in T('#mspiel'), 'armed: the game no longer waits for it'); bild('gesperrt')
        # armed between the reading and the click: the VRX refuses, the page follows it
        sag('menue rec 0'); sag('menue arm disarmed'); lage('OFFEN'); z.evaluate("document.querySelector('#mliste li[data-id=\"display.betaflight-warnings\"] input').id = 'x1'")
        vrx.stdin.write('menue arm armed\n'); vrx.stdin.flush(); vrx.stdout.readline(); z.evaluate("document.getElementById('x1').disabled || document.getElementById('x1').click()")
        soll(bis(lambda: 'gearmt' in T(reihe('display.betaflight-warnings')), 3) and z.is_checked('#x1') and sag('menue wert display.betaflight-warnings') == '', 'armed just now: ' + T(reihe('display.betaflight-warnings')))
        sag('menue arm unknown'); soll(lage('unbekannt'), 'unknown: ' + T('#mlage')); sag('menue arm disarmed'); sag('menue offen'); soll(lage('Am VRX ist das Menü offen'), 'menu open at the VRX: ' + T('#mlage')); sag('menue zu'); lage('OFFEN')
        # the VRX goes and comes back
        sag('aus'); soll(lage('KEINE VERBINDUNG', 15), 'gone: ' + T('#mlage')); soll(z.is_disabled(reihe('hud.debug-info') + ' input'), 'nothing to click meanwhile')
        sag('an'); soll(lage('OFFEN', 15), 'back without the code'); sag('menue stumm'); soll(lage('KEINE VERBINDUNG', 15), 'its HUD does not answer'); sag('menue spricht'); lage('OFFEN', 10)
        sag('menue weg'); z.wait_for_timeout(2500); soll(lage('OFFEN') and z.is_visible('#mliste'), 'session over: renewed without a word')
        sag('menue fremder'); soll(tuer('anderer Veranstalter'), 'taken over: ' + T('#mfehler')); sag('menue weg'); login(); lage('OFFEN')
        l = int(sag('menue logins')); sag('menue code 135790'); soll(tuer('abgelaufen'), 'new code at the VRX: ' + T('#mfehler')); z.wait_for_timeout(2500); soll(int(sag('menue logins')) == l + 1, 'the old code tried once, no more'); sag('menue code ' + MC); login(); lage('OFFEN')
        # a receiver without WiFi: no button, no menu; the VRX Pro at the same address: both again
        sag('ohnenetz'); soll(bis(lambda: not z.is_visible('#menuek') and not z.is_visible('#menue'), 20), 'a receiver without WiFi: no menu')
        sag('mitnetz'); soll(bis(lambda: z.is_visible('#menuek'), 20), 'a VRX with WiFi: the button is back'); z.click('#menuek'); soll(lage('OFFEN') and not z.is_visible('#mc'), 'and its menu, without the code again: the patcher still has it')
        # viewers: logged in, and still nothing of it
        st = json.loads(z.evaluate("async () => (await fetch('/api/zuschauer', { headers: { 'X-Token': location.hash.slice(1) } })).text()"))
        o = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar())); zu = f"http://{IP}:{st['port']}"
        def frag(path, data=None, kopf={}):
            try: return o.open(urllib.request.Request(zu + path, data=data, headers=kopf), timeout=5).status
            except urllib.error.HTTPError as e: return e.code
        soll(frag(f"/?c={st['code']}") == 200, 'a viewer is in'); x = {w: (frag(w), frag(w, b'{}', {'X-Token': token})) for w in ('/api/menu', '/api/menu/login', '/api/zuschauer/menue?lang=0', '/api/zuschauer/menue/setzen')}
        soll(all(v >= 400 for y in x.values() for v in y), f'and gets no menu: {x}')
        # the code nowhere, no strangers asked
        soll(MC not in z.evaluate('JSON.stringify(localStorage) + document.documentElement.outerHTML') and MC not in ''.join(zeilen) and not [u for u in netz if MC in u], "code: not in the page, the addresses or the patcher's output")
        wo = [f for d, _, fs in os.walk(heim) for f in fs if MC.encode() in open(os.path.join(d, f), 'rb').read()]; soll(not wo, f'nor in its folder {wo}')
        soll(all(u.startswith((basis, 'data:', 'blob:' + basis)) for u in netz), 'only the patcher is asked')
        # log out, the other languages, a small window
        z.click('#mraus'); soll(bis(lambda: z.is_visible('#mc')), 'logged out'); z.click('#stop'); soll(bis(lambda: not z.is_visible('#menue') and not z.is_visible('#menuek')), 'STOPP: menu gone')
        z.fill('#adr', VRX); z.fill('#vc', VC); z.click('#los'); bis(lambda: z.is_visible('#menuek')); z.click('#menuek'); login(); soll(lage('OFFEN'), 'started again')
        for la in ('en', 'es', 'it', 'fr', 'zh', 'ja'):
            z.close(); z = fenster(la); z.wait_for_selector('#menuek'); z.click('#menuek'); z.wait_for_selector('#mliste li'); z.wait_for_timeout(200)
            t = z.inner_text('#menue'); quer = z.evaluate("[...document.querySelectorAll('#menue *')].filter(e => e.clientWidth && e.scrollWidth > e.clientWidth + 1 && !['SELECT','INPUT'].includes(e.tagName)).map(e => e.id || e.tagName)")
            soll(not re.search(r'[äöüß]|Drohne|Abmelden', t) and not quer, f'{la}: {T("#mlage")} {quer}')
            soll(z.evaluate("[...document.querySelectorAll('#mseiten button')].every(b => b.clientHeight < 45)"), f'{la}: each page name on one line')
            if la == 'en': z.click('#mseiten [data-id=games]'); bis(lambda: z.evaluate("document.getElementById('v').currentTime > 0.5")); bild('en')
        for w in (1280, 800):
            z.set_viewport_size({'width': w, 'height': 800}); z.wait_for_timeout(300); soll(z.is_visible('#mliste') and z.evaluate('document.documentElement.scrollWidth <= innerWidth'), f'{w} px wide')
        soll(not logs, f'script errors: {logs[:3]}'); b.close()
finally:
    for x in (pt, vrx): x.terminate(); x.wait()
    shutil.rmtree(heim, ignore_errors=True)
print('errors:', fehler); sys.exit(1 if fehler else 0)
