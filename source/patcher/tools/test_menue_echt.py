#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The VRX's menu in the event centre: the real patcher against the VRX's real code (Chromium, headless, muted).
   go build -o ZM ./tools/zuschauer-messung; go build -o P .; python3 tools/test_menue_echt.py P ZM HUD_SHOT [folder for pictures]
HUD_SHOT is the VRX's own test program (its tools/test/hud_remote_serve.inc says what it takes). It listens on every address
and the patcher refuses 127.x, so all of it runs in a network of its own (unshare -n) with a private address on lo.
ZM, the rebuilt VRX of the other tests, is asked the same as the real one at the end: where they differ it is FEHLT.
Exit: 0 good, 1 errors, 77 not run (a program is missing)."""
import http.client, json, os, queue, re, shutil, subprocess, sys, tempfile, threading, time, zlib, urllib.parse, urllib.request, urllib.error

def nicht(warum): print('NICHT GELAUFEN:', warum, flush=True); sys.exit(77)
if len(sys.argv) < 4: nicht('P, ZM and HUD_SHOT are needed, see the head of this file')
P, ZM, HS = map(os.path.abspath, sys.argv[1:4]); BILDER = os.path.abspath(sys.argv[4]) if len(sys.argv) > 4 else ''
for x in (P, ZM, HS):
    if not os.access(x, os.X_OK) or os.path.isdir(x): nicht(x + ' is no program')
if os.environ.get('MENUE_ECHT_NETZ') != str(os.getppid()) and os.environ.get('MENUE_ECHT_NETZ') != str(os.getpid()):
    os.environ['MENUE_ECHT_NETZ'] = str(os.getpid())      # exec keeps the number
    try: os.execvp('unshare', ['unshare', '-n' if os.getuid() == 0 else '-rn', sys.executable, '-B', *sys.argv])
    except OSError as e: nicht(f'unshare: {e}')
IP, PORT = '10.77.0.1', 18473
try:
    subprocess.run(['ip', 'link', 'set', 'lo', 'up'], check=True); subprocess.run(['ip', 'addr', 'add', IP + '/32', 'dev', 'lo'], check=True)
    from playwright.sync_api import sync_playwright
except (OSError, subprocess.CalledProcessError, ImportError) as e: nicht(str(e))

fehler = zahl = 0
def soll(ok, was):
    global fehler, zahl
    fehler += not ok; zahl += 1
    print('ok   ' if ok else 'FEHLT', was, flush=True)
def bis(f, s=10):
    t = time.time()
    while time.time() - t < s:
        if f(): return True
        z.wait_for_timeout(50)
    return False

heim, vdir = tempfile.mkdtemp(), tempfile.mkdtemp()
class Echt:
    """The VRX's program: an order a line, its answer with '@' in front, the rest is its log."""
    def __init__(s):
        s.log, s.q = [], queue.Queue()
        s.p = subprocess.Popen([HS, vdir, 'canopy', '/none'], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors='replace', cwd=vdir,
                               env={**os.environ, 'HOME': vdir, 'HUD_REMOTE_SERVE': str(PORT), 'HUD_NO_EDGE': '1', 'LIBGL_ALWAYS_SOFTWARE': '1'})
        threading.Thread(target=s.lies, daemon=True).start()
        if s.antwort(180) != 'ready': nicht('HUD_SHOT does not know HUD_REMOTE_SERVE: ' + ''.join(s.log[-3:]))
    def lies(s):
        for l in s.p.stdout: s.q.put(l[1:].rstrip('\n')) if l[0] == '@' else s.log.append(l)
        s.q.put(None)
    def antwort(s, zeit=30):
        try: return s.q.get(timeout=zeit)
        except queue.Empty: return None
    def __call__(s, w):
        s.p.stdin.write(w + '\n'); s.p.stdin.flush(); a = s.antwort()
        if a is None or a in ('?', 'no'): raise SystemExit(f'the VRX to "{w}": {a} ' + ''.join(s.log[-5:]))
        return a
    def codes(s):
        a = s('codes').split(' '); alle.update(a); return a
    def stand(s): return dict(re.split(r'=|: ?', x, maxsplit=1) if re.search('[=:]', x) else (x, '') for x in s('state').split('\x1f') if x)
alle = set()     # every code there was
def anders(a, b): return sorted(k for k in a.keys() | b.keys() if a.get(k) != b.get(k))

def roh(host, m, pfad, **k):
    """One request as it is, to either VRX: status, JSON."""
    c = http.client.HTTPConnection(*host, timeout=8)
    try:
        c.request(m, pfad, headers={a.replace('_', '-'): b for a, b in k.items()}); r = c.getresponse(); b = r.read()
        return r.status, json.loads(b) if r.getheader('Content-Type', '').startswith('application/json') else None
    finally: c.close()

vrx = Echt(); pt = nb = None
try:
    pt = subprocess.Popen([P], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, env={**os.environ, 'HOME': heim, 'TMPDIR': heim, 'LANG': 'de_DE.UTF-8'})
    zeilen, url = [], ''
    while not url:
        zeilen.append(pt.stdout.readline()); m = re.search(r'http://127\S+', zeilen[-1]); url = m and m[0]
        if pt.poll() is not None: raise SystemExit('the patcher ended: ' + ''.join(zeilen))
    threading.Thread(target=lambda: zeilen.extend(pt.stdout), daemon=True).start()
    basis, token = re.match(r'(http://[^/]+)', url)[1], url.split('#')[1]
    def api(pfad, body=None):
        """The patcher's own interface, past the page."""
        q = urllib.request.Request(basis + '/api/zuschauer' + pfad, None if body is None else json.dumps(body).encode(), {'X-Token': token, 'Content-Type': 'application/json'})
        try: return json.loads(urllib.request.urlopen(q, timeout=15).read())
        except urllib.error.HTTPError as e: return json.loads(e.read())
    setz = lambda i, w: api('/menue/setzen', {'id': i, 'value': w})
    def lies(lang=0):
        for _ in range(3):
            s = api(f'/menue?lang={lang}')
            if 'pages' in s: return s
        raise SystemExit(f'no reading: {s}')
    alleZ = lambda s: [z for p in s['pages'] for z in p['rows'] if z['kind'] != 'head']
    def frisch(arm):
        """A reading taken after the arm state was changed: the VRX's is up to a second old."""
        for _ in range(30):
            s = lies()
            if s['arm'] == arm: return s
            time.sleep(.1)
        raise SystemExit(f'the reading stays {s["arm"]}, not {arm}')

    with sync_playwright() as p:
        b = p.chromium.launch(channel='chromium', headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
        c = b.new_context(viewport={'width': 1600, 'height': 900}, locale='de-DE'); logs = []; netz = []
        def fenster(lang):
            s = c.new_page(); s.on('pageerror', lambda e: logs.append(e.message)); s.on('request', lambda r: netz.append(r.url))
            s.goto(f'{basis}/zentrale.html?lang={lang}#{token}'); s.wait_for_selector('html.ready'); return s
        z = fenster('de')
        T = lambda s: re.sub(r'\s+', ' ', z.inner_text(s)) if z.is_visible(s) else ''
        reihe = lambda i: f'#mliste li[data-id="{i}"]'
        def login(code): z.fill('#mc', code); z.click('#mlos')
        def tuer(wort, s=10): return bis(lambda: wort in T('#mfehler') and z.is_enabled('#mlos'), s)
        def seite(i): z.click(f'#mseiten [data-id={i}]')
        def lage(wort, s=6): return bis(lambda: wort in T('#mlage'), s)
        def bild(n):
            if BILDER: z.screenshot(path=f'{BILDER}/echt-{n}.png')
        def verbinde(code): z.fill('#adr', f'{IP}:{PORT}'); z.fill('#vc', code); z.click('#los')

        # ---- the two codes ----
        vc, _ = vrx.codes(); soll(bool(re.fullmatch(r'\d{6}', vc)), 'the VRX shows a viewer code')
        falsch = lambda gut: '000000' if gut != '000000' else '000001'
        verbinde(falsch(vc)); soll(bis(lambda: api('')['quelle'] == 'code_falsch' and 'Code' in T('#stand')) and not T('#fehler'), f"wrong viewer code: {T('#stand')} {T('#fehler')}")
        if z.is_visible('#anders'): z.click('#anders')
        verbinde(vc); soll(bis(lambda: api('')['quelle'] not in ('code_falsch', 'aus', 'verbindet')) and bis(lambda: z.is_visible('#menuek')), f"right viewer code: the button is there, source {api('')['quelle']}")
        z.click('#menuek'); bis(lambda: z.is_visible('#mc'))
        login('123456'); soll(tuer('ist am VRX aus'), 'off at the VRX: ' + T('#mfehler'))
        vrx('menu 1'); mc = vrx.codes()[1]
        v0 = vrx.stand(); soll(setz('tricks-race.space', 'SMALL').get('error') == 'menue_anmelden' and not anders(v0, vrx.stand()), 'no change without the code')
        login(falsch(mc)); soll(tuer('falsch') and z.input_value('#mc') == '' and not z.is_visible('#mliste'), 'wrong organiser code: ' + T('#mfehler'))
        for _ in range(3): login(falsch(mc)); z.wait_for_timeout(100); tuer('falsch')
        login(falsch(mc)); soll(tuer('sperrt noch 60'), 'five wrong ones: ' + T('#mfehler'))
        login(mc); soll(tuer('sperrt noch') and not z.is_visible('#mliste'), 'the right one does not open it now: ' + T('#mfehler'))
        soll(api('/menue/anmelden', {'code': mc}).get('error', '').startswith('menue_warten:') and 'pages' not in api('/menue?lang=0'), 'nor past the page')
        vrx('menu 0'); vrx('menu 1'); alt, mc = mc, vrx.codes()[1]; soll(alt != mc, 'off and on at the VRX: a new code')
        login(mc); soll(bis(lambda: z.is_visible('#mliste')), 'right code: the menu'); soll(lage('OFFEN'), 'state: ' + T('#mlage')); bild('offen')

        # ---- each page, one value ----
        s = lies(); ids = [q['id'] for q in s['pages']]
        soll(ids == ['signal', 'video', 'hud', 'screen', 'recording', 'games', 'info'], f'pages: {[q["name"] for q in s["pages"]]}')
        EINE = {'hud': ('hud.clock', ['clock_mode', 'clock_show']), 'screen': ('display.accent', ['hud_theme']), 'recording': ('dvr.auto-record', ['dvr_auto']), 'games': ('tricks-race.space', ['ar_space'])}
        for q in s['pages']:
            seite(q['id']); z.wait_for_timeout(100); n = z.locator('#mliste li').count(); soll(n == len(q['rows']) >= 11, f"{q['name']}: {n} rows")
            if q['id'] not in EINE: soll(not z.locator('#mliste input, #mliste select').count(), f"{q['name']}: nothing to change, all of it only at the VRX"); continue
            i = EINE[q['id']][0]; r = next(x for x in q['rows'] if x.get('id') == i); w = next(v['value'] for v in r['values'] if v['value'] != r['value']); a = vrx.stand()
            if r['kind'] == 'switch': z.click(reihe(i) + ' input')
            else: z.select_option(reihe(i) + ' select', w)
            soll(bis(lambda: 'bestätigt' in T(reihe(i))), f'{i} {r["value"]} > {w}: ' + T(reihe(i))[-60:]); d = anders(a, vrx.stand()); soll(d == EINE[q['id']][1], f'at the VRX changed: {d}')
            z.wait_for_timeout(1700); soll((z.input_value(reihe(i) + ' select') if r['kind'] != 'switch' else 'ON' if z.is_checked(reihe(i) + ' input') else 'OFF') == w, 'and stays after the next reading')

        # ---- every row that is free, past the page, there and back ----
        vrx('safety 1'); time.sleep(1.1); s = lies(); frei = {x['id']: x for x in alleZ(s) if not x['lock']}; schlecht = []; laut = []
        for i, x in frei.items():
            a = vrx.stand(); w = [v['value'] for v in x['values'] if v['value'] != x['value']]
            hin = setz(i, w[-1]); m1 = vrx.stand(); her = setz(i, x['value']); m2 = vrx.stand()
            if not (hin.get('ok') and hin.get('value') == w[-1] and anders(a, m1) and her.get('ok')): schlecht.append((i, w[-1], hin, her))
            if a['asked'] != m2['asked'] or m1['asked'] != a['asked']: laut.append(i)
        soll(len(frei) > 25 and not schlecht, f'{len(frei)} free rows changed and set back {schlecht}'); soll(laut == ['hud.debug-info'], f"none of them asked the radio, camera or FC for anything, but Debug Info for the air unit's logs, as at the VRX {laut}")
        # a game, a race, never both
        seite('games'); g, r = (reihe(f'tricks-race.{x}') + ' select' for x in ('ar-games', 'race-tracks')); bis(lambda: z.locator(g).count() and z.is_enabled(g))
        gw, rw = (next(v['value'] for v in frei[f'tricks-race.{x}']['values'] if v['value'] != 'OFF') for x in ('ar-games', 'race-tracks'))
        z.select_option(g, gw); soll(bis(lambda: vrx.stand()['game'] == '1' and z.is_visible('#mspiel')), 'game chosen: ' + T('#mspiel')); z.wait_for_timeout(1500)
        z.select_option(r, rw); soll(bis(lambda: (vrx.stand()['game'], vrx.stand()['race']) == ('0', '1')), 'race instead of it'); bis(lambda: z.input_value(g) == 'OFF', 4); bild('spiele')
        seite('info'); bis(lambda: z.is_enabled('#mende')); z.click('#mende'); soll(bis(lambda: vrx.stand()['race'] == '0') and bis(lambda: not z.is_visible('#mspiel')), 'ended from another page')
        vrx('safety 0'); time.sleep(1.1); a = vrx.stand(); soll(setz('tricks-race.ar-games', gw) == {'ok': False, 'error': 'safety'} and not anders(a, vrx.stand()), 'no game before the safety note was read at the VRX')
        a = setz('tricks-race.space', 'HUGE'), setz('no.such-row', 'ON'); soll([x.get('error') for x in a] == ['value', 'unknown_row'], f'nonsense: {a}')

        # ---- never: power, channel, binding, FC, arming, and whatever else is only at the VRX ----
        nie = [x for x in alleZ(lies()) if x['lock'] in ('vrx_only', 'info', 'not_here')]; ni = {x['id'] for x in nie}
        soll({'radio.channel', 'radio.tx-power', 'radio.tx-power-mode', 'radio.profile', 'radio.max-bandwidth', 'hud.flight-controller-osd', 'system.remote-menu', 'system.wifi', 'system.area', 'dvr.format-dvr'} <= ni
             and not [i for i in frei if re.search(r'^radio|^video|power|channel|bind|arm|flight-controller|wifi|remote|format', i)], f'{len(nie)} rows never from here, channel, power and FC among them')
        soll(all(not x['values'] for x in nie), 'and no values are offered for them')
        WERTE = {'radio.channel': ['1', 'R1', '5800 MHz'], 'radio.tx-power': ['25 mW', '200', '1W'], 'radio.tx-power-mode': ['MANUAL'], 'hud.flight-controller-osd': ['ON']}
        ERFUNDEN = ['radio.bind', 'radio.binding', 'system.bind', 'fc.arm', 'system.arm', 'fc.reboot', 'radio.power', 'video.bitrate']
        def riegel(name, zeilen, erlaubt):
            """Every row and value past the page: refused with one of these words, and nothing has moved."""
            a = vrx.stand(); q = []
            for i, ws in zeilen:
                for w in ws:
                    e = setz(i, w)
                    if e.get('ok') is not False or e.get('error') not in erlaubt: q.append((i, w, e))
            d = anders(a, vrx.stand()); soll(not q and not d, f'{name}: {sum(len(w) for _, w in zeilen)} tries refused, nothing changed, nothing asked {q[:3]} {d}')
        verboten = [(x['id'], WERTE.get(x['id'], ['ON']) + ['OFF'] + ([x['value']] if x['value'] and x['value'] != 'OFF' else [])) for x in nie] + [(i, ['ON', '1']) for i in ERFUNDEN]
        worte = {'vrx_only', 'info', 'not_here', 'unknown_row'}
        riegel('disarmed', verboten, worte)

        # ---- armed, and arm state unknown ----
        FLUG = {'hud.hud-style', 'display.night-mode'}                     # these two go in flight as well
        def andere(x): return [v['value'] for v in x['values'] if v['value'] != x['value']][:2]
        boden = [(i, andere(x)) for i, x in frei.items() if i not in FLUG]
        for befehl, arm, wort, titel in (('arm 1', 'armed', 'armed', 'gearmt'), ('arm -1', 'unknown', 'arm_unknown', 'unbekannt'), ('arm_real', 'unknown', 'arm_unknown', 'unbekannt')):
            vrx('arm 0'); lage('OFFEN'); vrx(befehl)
            e = setz('tricks-race.space', 'LARGE'); soll(e == {'ok': False, 'error': wort}, f'{befehl}: refused before any reading shows it: {e}')
            s = frisch(arm); soll({x['id'] for x in alleZ(s) if not x['lock']} == FLUG, f'{befehl}: only {sorted(FLUG)} are free')
            soll(lage('GESPERRT') and titel in T('#mlage'), 'the page: ' + T('#mlage')); offen = []
            for q in s['pages']:
                seite(q['id']); z.wait_for_timeout(60)
                offen += z.evaluate("[...document.querySelectorAll('#mliste input:not(:disabled), #mliste select:not(:disabled)')].map(e => e.closest('li').dataset.id)")
            soll(set(offen) == FLUG, f"and to click: {sorted(offen)}, {T('#mlage')}"); riegel(befehl + ', free on the ground', boden, {wort}); riegel(befehl + ', never', verboten, worte | {wort})   # not_here is said on the ground only
            a = vrx.stand(); x = frei['display.night-mode']; w = andere(x)[0]; e = setz(x['id'], w); m1 = anders(a, vrx.stand()); setz(x['id'], x['value'])
            soll(e.get('ok') is True and len(m1) == 1 and 'asked' not in m1, f'{befehl}: Night Mode goes: {m1}')
        vrx('arm 1'); vrx('rec 1'); seite('hud'); soll(lage('gearmt') and bis(lambda: z.is_visible('#mrec'), 4), 'recording shown'); bild('gesperrt'); vrx('rec 0'); vrx('arm 0'); soll(lage('OFFEN') and bis(lambda: not z.is_visible('#mrec'), 4), 'disarmed: open again')
        soll(vrx('key ok') == 'open', "the pilot opens the VRX's menu"); soll(lage('Am VRX ist das Menü offen'), 'the page: ' + T('#mlage')); a = vrx.stand()
        soll(setz('hud.clock', andere(frei['hud.clock'])[0]) == {'ok': False, 'error': 'vrx_menu'} and not anders(a, vrx.stand()), 'and nothing goes past it')
        for _ in range(4):
            if vrx('key back') == 'shut': break
        soll(lage('OFFEN'), 'closed there: open again')

        # ---- gone and back ----
        vrx('server 0'); soll(lage('KEINE VERBINDUNG', 15), 'gone: ' + T('#mlage')); a = vrx.stand(); e = setz('tricks-race.space', 'SMALL'); soll(e.get('error') == 'nicht_da' and not anders(a, vrx.stand()), f'nothing goes meanwhile: {e}')
        vrx('arm 1'); vrx('server 1'); soll(lage('GESPERRT', 15) and 'gearmt' in T('#mlage'), 'back without the code, armed meanwhile: ' + T('#mlage')); vrx('arm 0'); soll(lage('OFFEN'), 'and open')
        vrx('still 1'); soll(lage('KEINE VERBINDUNG', 20), 'its HUD does not answer'); a = setz('tricks-race.space', 'SMALL').get('error'); soll(a in ('menue_stumm', 'busy'), f'a change now: {a}'); vrx('still 0'); soll(lage('OFFEN', 15), 'and answers again')
        n = lies(); n = next(x['value'] for x in alleZ(n) if x['id'] == 'tricks-race.space'); e = setz('tricks-race.space', 'LARGE' if n != 'LARGE' else 'SMALL'); soll(e.get('ok') is True, f'changes go again: {e}')
        z.click('#menuek'); time.sleep(32); z.click('#menuek'); soll(lage('OFFEN', 10) and z.is_visible('#mliste'), 'the session over after 30 s of nothing: renewed without a word')
        vrx('wifi'); alt = mc; vc, mc = vrx.codes(); soll(alt != mc, 'the WiFi started anew: new codes'); soll(tuer('abgelaufen', 20), 'the page: ' + T('#mfehler'))
        vrx('server 0'); vrx('server 1')                       # the picture's connection ends with the WiFi
        # The page asks the service once a second: what it shows counts, not what the service knows already. It opens the form by itself.
        soll(bis(lambda: z.is_visible('#vc') and 'Code' in T('#stand'), 30), f"the page asks for the viewer code by itself: {T('#stand')}, {api('')['quelle']}")
        verbinde(vc); soll(bis(lambda: 'code' not in api('')['quelle'].lower(), 20), f"new viewer code: {api('')['quelle']}")
        if not z.is_visible('#mc') and not z.is_visible('#mliste'): z.click('#menuek')
        login(mc); soll(lage('OFFEN', 10), 'new organiser code: the menu')
        z.click('#mraus'); soll(bis(lambda: z.is_visible('#mc')), 'logged out'); soll('pages' not in api('/menue?lang=0'), 'and the patcher has forgotten the code'); login(mc); lage('OFFEN')

        # ---- all languages, with the VRX's real words ----
        for la in ('de', 'en', 'es', 'it', 'fr', 'zh', 'ja'):
            z.close(); z = fenster(la); z.wait_for_selector('#menuek'); z.click('#menuek'); z.wait_for_selector('#mliste li'); quer = []
            for i in ids:
                seite(i); z.wait_for_timeout(60)
                quer += z.evaluate("[...document.querySelectorAll('#menue *')].filter(e => e.clientWidth && e.scrollWidth > e.clientWidth + 1 && !['SELECT','INPUT'].includes(e.tagName)).map(e => (e.closest('li')?.dataset.id ?? '') + ' ' + (e.id || e.tagName))")
            hoch = z.evaluate("[...document.querySelectorAll('#mseiten button')].filter(b => b.clientHeight >= (b.innerText.split('//').length > 2 ? 65 : 45)).map(b => b.innerText)")
            soll(not quer and not hoch, f'{la}: all seven pages fit {quer[:4]} {hoch}'); seite('games'); bild(la)
        # ---- the codes nowhere ----
        dom = z.evaluate('JSON.stringify(localStorage) + document.documentElement.outerHTML'); aus = ''.join(zeilen)
        soll(len(alle) >= 5 and not [x for x in alle if x in dom or x in aus or any(x in u for u in netz)], f"{len(alle)} codes: none in the page, the addresses or the patcher's output")
        wo = [f for d, _, fs in os.walk(heim) for f in fs if any(x.encode() in open(os.path.join(d, f), 'rb').read() for x in alle)]; soll(not wo, f"nor in the patcher's folder {wo}")
        soll(not [x for x in alle if x in ''.join(vrx.log)], "nor in the VRX's log"); soll(all(u.startswith((basis, 'data:', 'blob:' + basis)) for u in netz), 'the page asks only the patcher')
        soll(not logs, f'script errors: {logs[:3]}'); z.click('#mraus'); z.wait_for_timeout(500); b.close()

    # ---- the rebuilt VRX of the other tests: the same questions, the same answers ----
    nb = subprocess.Popen([ZM, '-vrx', IP + ':0'], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    def nach(w): nb.stdin.write('menue ' + w + '\n'); nb.stdin.flush(); return nb.stdout.readline().strip()
    H = [(IP, PORT), (IP, int(nb.stdout.readline().split()[0].split(':')[1]))]
    nach('neu'); vrx('menu 0'); nach('aus'); S = ['', '']
    def form(a):
        st, j = a
        return (st, None) if j is None else (st, {k: (sorted(v) if isinstance(v, dict) else len(v) if k == 'session' else '' if k in ('pages', 'seq') else v) for k, v in j.items()})
    def gleich(name, m, pfad, **k):
        a = [roh(h, m, pfad, **{x: s if y == 'SITZUNG' else y for x, y in k.items()}) for h, s in zip(H, S)]; f = [form(x) for x in a]
        soll(f[0] == f[1], f'same: {name}: {f[0]}' + ('' if f[0] == f[1] else f' / rebuilt {f[1]}')); return a
    D = {'X_Pandora_Session': 'SITZUNG'}
    gleich('off', 'GET', '/api/menu'); vrx('menu 1'); nach('an'); mc = vrx.codes()[1]; nach('code ' + mc); C = {'X_Pandora_Code': mc}
    gleich('no session', 'GET', '/api/menu'); gleich('login by GET', 'GET', '/api/menu/login', **C)
    for h in ('evil.example', 'PANDORA.local', 'pandora.local.evil', '10.77.0.1:1', ''): gleich(f'Host "{h}"', 'GET', '/api/menu', Host=h)
    for o in ('http://evil.example', 'null', 'https://1.2.3.4'): gleich(f'Origin {o}', 'POST', '/api/menu/login', Origin=o, **C)
    for o in ('cross-site', 'same-site'): gleich(f'Sec-Fetch-Site {o}', 'POST', '/api/menu/login', Sec_Fetch_Site=o, **C)
    gleich('wrong code', 'POST', '/api/menu/login', X_Pandora_Code=falsch(mc)); gleich('short code', 'POST', '/api/menu/login', X_Pandora_Code='1')
    S = [a[1]['session'] for a in gleich('right code', 'POST', '/api/menu/login', Sec_Fetch_Site='none', **C)]; gleich('a second organiser', 'POST', '/api/menu/login', **C)
    for q in ('?lang=0', '?lang=6', '?lang=7', ''): a = gleich('reading ' + q, 'GET', '/api/menu' + q, **D)
    for l in (0, 1):
        e, n = (x[1]['pages'] for x in gleich(f'reading in {l}', 'GET', f'/api/menu?lang={l}', **D)); soll([(q['id'], q['name']) for q in e] == [(q['id'], q['name']) for q in n], f'same: pages {[q["name"] for q in n]}')
    da = {x['id']: (q['id'], x['kind'], sorted(x)) for q in e for x in q['rows'] if x['kind'] != 'head'}; dn = {x['id']: (q['id'], x['kind'], sorted(x)) for q in n for x in q['rows'] if x['kind'] != 'head'}
    soll(not {i: (v, da.get(i)) for i, v in dn.items() if da.get(i) != v}, f'same: the rebuilt rows are where and what the real ones are { {i: (v[:2], da.get(i, ())[:2]) for i, v in dn.items() if da.get(i) != v} }')
    setze = lambda name, i, w: gleich(name, 'POST', '/api/menu', X_Menu_Id=i, X_Menu_Value=w, **D)
    vrx('safety 0'); nach('safety')
    for w in ('SMALL', 'LARGE', 'SM%41LL', 'small', '+SMALL', 'SMALL+', '', '%01', 'a%0Ab', 'x' * 64, 'x' * 65): setze(f'space = {w[:12]!r} {len(w)}', 'tricks-race.space', w)
    for i in ('', 'no.such-row', 'x' * 65, 'radio.channel', 'system.organizer-code', 'hud.reset-layout', 'tricks-race.ar-games'): setze(f'row {i[:24]!r} {len(i)}', i, 'ON')
    w = 'FIGHTER JET'; r = next(x for q in e for x in q['rows'] if x.get('id') == 'hud.hud-style'); soll(w in [v['value'] for v in r['values']], f'{w} is a style of the real one'); setze('%20 is a space', 'hud.hud-style', 'FIGHTER%20JET'); setze('+ is none', 'hud.hud-style', 'FIGHTER+JET')
    for a, b_ in (('1', 'armed'), ('-1', 'unknown')):
        vrx('arm ' + a); nach('arm ' + b_); setze(b_, 'tricks-race.space', 'SMALL'); setze(b_ + ', Night Mode', 'display.night-mode', 'STRONG'); setze(b_ + ', channel', 'radio.channel', '1')
        time.sleep(1.1); gleich('reading ' + b_, 'GET', '/api/menu?lang=0', **D)
    vrx('arm 0'); nach('arm disarmed'); vrx('rec 1'); nach('rec 1'); time.sleep(1.1); gleich('recording, not armed', 'GET', '/api/menu?lang=0', **D); vrx('rec 0'); nach('rec 0'); a = gleich('up to a second old', 'GET', '/api/menu?lang=0', **D); soll(all(x[1]['rec'] for x in a), 'both still say so')
    vrx('key ok'); nach('offen'); setze('menu open at the VRX', 'tricks-race.space', 'SMALL')
    for _ in range(4):
        if vrx('key back') == 'shut': break
    nach('zu'); vrx('still 1'); nach('lahm 1s'); t = [threading.Thread(target=roh, args=(h, 'POST', '/api/menu'), kwargs={'X_Pandora_Session': s, 'X_Menu_Id': 'tricks-race.space', 'X_Menu_Value': 'SMALL'}) for h, s in zip(H, S)]
    for x in t: x.start()
    time.sleep(.4); setze('one under way', 'tricks-race.space', 'LARGE')
    for x in t: x.join()
    nach('lahm 0s'); nach('stumm'); setze('HUD silent, set', 'tricks-race.space', 'LARGE'); gleich('HUD silent, read', 'GET', '/api/menu?lang=2', **D); vrx('still 0'); nach('spricht')
    # smaller answers, the real one only: compressed for who takes that, one line for who has this menu, a refusal as ever
    def kopf(**k):
        c = http.client.HTTPConnection(*H[0], timeout=8)
        try: c.request('GET', '/api/menu?lang=0', headers={a.replace('_', '-'): b for a, b in k.items()}); r = c.getresponse(); return r.status, r.getheader('X-Menu-Tag'), r.getheader('Content-Encoding'), r.read()
        finally: c.close()
    D0 = {'X_Pandora_Session': S[0]}; time.sleep(1.1); a = kopf(**D0); b = kopf(**D0, Accept_Encoding='gzip, deflate')
    soll(a[0] == b[0] == 200 and a[2] is None and b[2] == 'deflate' and a[1] == b[1] and json.loads(zlib.decompress(b[3]))['pages'] == json.loads(a[3])['pages'], f'compressed: the same menu, {len(a[3])} -> {len(b[3])} bytes')
    time.sleep(1.1); b = kopf(**D0, X_Menu_Have=a[1] or '-'); soll(b[0] == 200 and json.loads(b[3]) == {'api': 1, 'unchanged': True} and b[1] == a[1], 'nothing changed: one line')
    vrx('arm 1'); time.sleep(1.1); b = kopf(**D0, X_Menu_Have=a[1] or '-'); soll(json.loads(b[3]).get('arm') == 'armed' and b[1] != a[1], 'armed: the whole menu again'); vrx('arm 0'); time.sleep(1.1)
    for w, b in (('without', kopf(Accept_Encoding='deflate', X_Menu_Have=a[1] or '-')), ('wrong', kopf(X_Pandora_Session='0' * 32, Accept_Encoding='deflate', X_Menu_Have=a[1] or '-'))): soll(b[0] == 401 and b[1] is b[2] is None and json.loads(b[3]) == {'error': 'login'}, f'{w} session: the short 401 as it was {b}')
    for m, q in (('PUT', '/api/menu'), ('GET', '/api/menu/logout'), ('GET', '/api/menu/x'), ('GET', '/api/menux'), ('POST', '/api/menu/logout')): gleich(m + ' ' + q, m, q, **D)
    gleich('after it', 'GET', '/api/menu', **D)
    for n in range(5): gleich(f'wrong {n + 1}', 'POST', '/api/menu/login', X_Pandora_Code=falsch(mc))
    a = [roh(h, 'POST', '/api/menu/login', **C) for h in H]; soll(all(x[0] == 429 and 50 < x[1]['wait_s'] <= 60 for x in a), f'same: locked for the right one too {a}')
    time.sleep(61)
    for n in range(5): gleich(f'a minute later, wrong {n + 1}', 'POST', '/api/menu/login', X_Pandora_Code=falsch(mc))
finally:
    for x in (pt, nb, vrx.p):
        if x and x.poll() is None: x.terminate(); x.wait()
    shutil.rmtree(heim, ignore_errors=True); shutil.rmtree(vdir, ignore_errors=True)
print(f'{zahl} checks, errors: {fehler}'); sys.exit(1 if fehler else 0)
