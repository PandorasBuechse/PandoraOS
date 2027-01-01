#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_fpvos12.py - VR04 HD, auf der fpvOS 2026.12 läuft (nennt seinen Gerätebaum), und ein Paket mit rootfs.cpio.gz: Die Seite muss selbst
über die BETAFPV-Firmware gehen, vor dem Umschalten fragen, und sonst direkt installieren. Echte Seite im Chromium, Gerät und Flasher sind nachgestellt."""
import functools, http.server, json, os, sys, threading
from playwright.sync_api import sync_playwright
W = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'web')
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
def ersatz(datei, namen, neu):
    t = open(f'{W}/fpvos/{datei}').read()
    for n in namen:
        k = [x for x in (f'export async function {n}(', f'export function {n}(', f'export class {n} ') if x in t]; assert len(k) == 1, (datei, n, k); t = t.replace(k[0], k[0][7:].replace(n, 'echt_' + n))
    return t + neu
FL = ersatz('flasher.js', ('flashFirmware', 'prepareFirmware', 'evaluateSelection'), """
export const evaluateSelection = () => ({ canFlash: true, issues: [] });
export const prepareFirmware = async (file) => ({ file, name: file.name, bytes: new Uint8Array(1), md5: '', parsed: { profileId: window.GERAET === 'p1a' ? 'fpvos-p1-air' : 'fpvos-p1-gnd', unit: window.GERAET === 'p1a' ? null : { id: window.GERAET === 'p1v' ? 'vrx' : 'goggles' }, versionText: 'PandoraOS Test', errors: [], warnings: [], sections: [{ name: window.WURZEL }] } });
export async function flashFirmware(session, p, i, { info, progress }) { window.TUN.push('flash ' + (info.tree || 'ohne')); progress({ stage: 'done', frac: 1, text: 'done' }); }""")
WS = ersatz('transports/web-serial.js', ('WebSerialLink',), "\nexport class WebSerialLink { constructor() { this.closed = new Promise((r) => { this.zu = r; }); this.port = { getInfo: () => ({ usbVendorId: 0x1d6b, usbProductId: 0x0104 }) }; } async open() { this.writer = 1; } async close() { this.writer = null; this.zu(); } }\n")
AS = open(W + '/fpvos/transports/ascent.js').read()
for a, b in (("createSession: (link, log, settings) => new Session(link, log, settings)", "createSession: (link) => ({ link, deviceInfo: async () => ({ name: 'fpvOS updater', hardware: window.GERAET === 'p1a' ? 'P1_SKY' : 'P1_GND', serial: window.GERAET === 'p1a' ? 'fpvos-p1-air' : 'fpvos-p1-gnd', status: 0, detail: 'normal mode', firmware: 'x', tree: window.LAGE === 'neu' ? 'betafpv,p1-goggle' : '' }) })"),
             ("deviceMode: async (session, name) => {", "deviceMode: async (session, name) => { window.TUN.push(name); if (window.STOCK === 'riss') throw new LinkLostError('weg'); if (window.STOCK === 'nein') return { status: 5, detail: 'x' }; window.LAGE = 'weg'; setTimeout(() => { window.LAGE = window.STOCK === 'falsch' ? 'neu' : window.STOCK === 'still' ? 'weg' : 'stock'; }, 60); return { status: 0, detail: '' };")):
    assert AS.count(a) == 1, a; AS = AS.replace(a, b)
INIT = """(() => { const echt = Date.now.bind(Date), t0 = echt(), st = setTimeout; Date.now = () => t0 + (echt() - t0) * 40; window.setTimeout = (f, t = 0, ...a) => st(f, t > 100 ? t / 40 : t, ...a); window.TUN = [];
 Object.defineProperty(navigator, 'serial', { value: { getPorts: async () => [{ getInfo: () => ({ usbVendorId: 0x1d6b, usbProductId: 0x0104 }) }], requestPort: async () => null, addEventListener() {} } }); })();"""
Z = {'version': '1.13-test1', 'beta': True, 'release': {'tag': 'v1.12.0'}, 'options': {}, 'writing': {}, 'job': {'finished': True, 'kind': 'download', 'text': 'x', 'result': ''}}
schlecht = 0
def fall(b, name, lage, wurzel, stock, nein, tun, ende, k='vr04'):
    global schlecht
    g = b.new_page(); fehler = []; g.on('pageerror', lambda e: fehler.append(str(e))); g.add_init_script(INIT)
    def api(r):
        p = r.request.url.split('/api/')[1].split('?')[0]
        if p == 'p1/detect': l = g.evaluate('window.LAGE'); o = {'state': {'neu': 'fpvos', 'alt': 'fpvos', 'stock': 'stock', 'weg': 'none'}[l], 'sure': True}
        elif p == 'p1/prepare': g.evaluate("TUN.push('prepare'); window.LAGE = 'alt'"); o = {}
        elif p == 'p1/unit': g.evaluate("TUN.push('unit')"); o = {'sure': True}
        else: o = Z if p == 'state' else [] if p == 'disks' else {}
        r.fulfill(body=json.dumps(o), content_type='application/json')
    g.route('**/api/**', api)
    for n, t in (('flasher.js', FL), ('transports/web-serial.js', WS), ('transports/ascent.js', AS)): g.route('**/fpvos/' + n, functools.partial(lambda t, r: r.fulfill(body=t, content_type='text/javascript'), t))
    g.goto(f'http://127.0.0.1:{s.server_port}/?lang=de#t=x&token=x'); g.wait_for_timeout(300); g.evaluate('(x)=>Object.assign(window,x)', {'GERAET': k, 'LAGE': lage, 'WURZEL': wurzel, 'STOCK': stock})
    g.select_option('#air-model' if k == 'p1a' else '#vrx-model', k); g.evaluate("document.querySelectorAll('details').forEach(d=>{d.open=true})"); g.set_input_files(f'#{k}-file', files=[{'name': 'x.fwu', 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(200); g.click(f'#{k}-go')
    fragen = []; t = ''
    for _ in range(600):
        g.wait_for_timeout(25)
        if g.evaluate("document.querySelector('#ask').open"):
            f = g.inner_text('#ask'); fragen.append(f); g.evaluate("(n)=>{for(const c of document.querySelectorAll('#ask input[type=checkbox]')){c.checked=true;c.onchange?.({target:c})}document.querySelector(n?'#ask-no':'#ask-yes').click()}", nein and 'neueres fpvOS' in f); continue
        t = g.inner_text(f'#{k}-status')
        if t[:1] in '✔✖' and t[:1] or t.startswith('Abgebrochen'): break
    ist = g.evaluate('TUN'); gut = ist == tun and ende in t and not fehler and not g.is_disabled(f'#{k}-go') and sum('neueres fpvOS' in f for f in fragen) == (lage == 'neu' and 'cpio' in wurzel)
    schlecht += not gut; print('gut     ' if gut else 'SCHLECHT', name, '' if gut else (ist, t, fehler, [f[:80] for f in fragen]), flush=True); g.close()
def fragen(b, k, lage):
    """Alle Fragen vor dem Installieren in 7 Sprachen: Kein Satz bleibt deutsch. Die letzte wird verneint, es wird nichts geschrieben."""
    global schlecht
    texte = {}
    for l in ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'):
        g = b.new_page(); fehler = []; g.on('pageerror', lambda e: fehler.append(str(e))); g.add_init_script(INIT)
        def api(r):
            p = r.request.url.split('/api/')[1].split('?')[0]
            o = {'state': 'fpvos' if lage == 'neu' else 'stock', 'sure': True} if p == 'p1/detect' else {'sure': True} if p in ('p1/unit', 'p1/sky-original') else Z if p == 'state' else [] if p == 'disks' else {}
            r.fulfill(body=json.dumps(o), content_type='application/json')
        g.route('**/api/**', api)
        fl = FL.replace("window.GERAET === 'p1a' ? 'fpvos-p1-air' : 'fpvos-p1-gnd'", 'window.PROFIL').replace("window.GERAET === 'p1a' ? null :", 'window.EINHEIT ? { id: window.EINHEIT } :'); assert 'window.PROFIL' in fl and 'window.EINHEIT' in fl
        for n, t in (('flasher.js', fl), ('transports/web-serial.js', WS), ('transports/ascent.js', AS)): g.route('**/fpvos/' + n, functools.partial(lambda t, r: r.fulfill(body=t, content_type='text/javascript'), t))
        g.goto(f'http://127.0.0.1:{s.server_port}/?lang={l}#t=x&token=x'); g.wait_for_timeout(300)
        g.evaluate("async ([k, lage]) => { const { P1_DEVICES } = await import('/p1.js'); const d = P1_DEVICES[k]; Object.assign(window, { GERAET: k, LAGE: lage, WURZEL: 'rootfs.cpio.gz', STOCK: '', PROFIL: d.profile, EINHEIT: d.unit }); }", [k, lage])
        g.select_option('#air-model' if k == 'p1a' else '#vrx-model', k); g.evaluate("document.querySelectorAll('details').forEach(d=>{d.open=true})"); g.set_input_files(f'#{k}-file', files=[{'name': 'x.fwu', 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(200); g.click(f'#{k}-go')
        alle, ende = [], ''
        for _ in range(400):
            g.wait_for_timeout(25)
            if g.evaluate("document.querySelector('#ask').open"):
                t = g.evaluate("(() => { const a = [], w = document.createTreeWalker(document.querySelector('#ask'), NodeFilter.SHOW_TEXT); while (w.nextNode()) { const x = w.currentNode.data.trim(); if (/[A-Za-z]{3}/.test(x)) a.push(x); } return a; })()"); alle.append(t)
                g.evaluate("(n)=>{for(const c of document.querySelectorAll('#ask input[type=checkbox]')){c.checked=true;c.onchange?.({target:c})}document.querySelector(n?'#ask-no':'#ask-yes').click()}", len(alle) == len(texte.get('de', [])) or l == 'de' and any(('Wird installiert' in x) if lage == 'stock' else ('neueres' in x) for x in t)); continue
            ende = g.inner_text(f'#{k}-status')
            if ende[:1] in ('✔', '✖') or alle and not g.is_disabled(f'#{k}-go'): break
        texte[l] = alle; de = {x for t in texte['de'] for x in t}
        namen = {n for n in g.evaluate("import('/p1.js').then((m) => Object.values(m.P1_DEVICES).map((d) => d.name))")}
        rest = [x for t in alle for x in t if l != 'de' and x in de and x not in namen and x not in ('PandoraOS', 'BETAFPV', 'PandoraOS Test', 'fpvOS', 'SMX-231', 'M25007')]
        gut = bool(alle) and len(alle) == len(texte['de']) and not rest and not fehler and 'flash' not in ' '.join(g.evaluate('TUN')) and 'stock' not in g.evaluate('TUN')
        schlecht += not gut; print('gut     ' if gut else 'SCHLECHT', 'Fragen', k, lage, l, len(alle), 'Fragen', sum(map(len, alle)), 'Sätze', '' if gut else (rest, fehler, ende, len(texte['de'])), flush=True)
        if os.environ.get('FRAGEN'): print('\n'.join('    ' + x for t in alle for x in t))
        g.close()
with sync_playwright() as w:
    b = w.chromium.launch(); C, Q = 'rootfs.cpio.gz', 'rootfs.squashfs'
    fall(b, 'fpvOS 2026.12: über BETAFPV', 'neu', C, '', False, ['unit', 'stock', 'prepare', 'unit', 'flash ohne'], 'PandoraOS ist installiert')
    fall(b, 'fpvOS 2026.12, Frage verneint: nichts geschrieben', 'neu', C, '', True, ['unit'], 'Abgebrochen')
    fall(b, 'Gerät lehnt das Umschalten ab', 'neu', C, 'nein', False, ['unit', 'stock'], 'Das Gerät lehnt ab')
    fall(b, 'Verbindung reißt beim Umschalten', 'neu', C, 'riss', False, ['unit', 'stock'], 'nicht sicher')
    fall(b, 'danach startet nicht BETAFPV', 'neu', C, 'falsch', False, ['unit', 'stock'], 'läuft nicht die BETAFPV-Firmware')
    fall(b, 'kommt nach dem Umschalten nicht wieder', 'neu', C, 'still', False, ['unit', 'stock'], 'nicht wieder am USB aufgetaucht')
    fall(b, 'älteres fpvOS oder PandoraOS: direkt', 'alt', C, '', False, ['unit', 'flash ohne'], 'PandoraOS ist installiert')
    fall(b, 'BETAFPV: wie bisher', 'stock', C, '', False, ['prepare', 'unit', 'flash ohne'], 'PandoraOS ist installiert')
    fall(b, 'Paket im neuen Format: direkt', 'neu', Q, '', False, ['unit', 'flash betafpv,p1-goggle'], 'PandoraOS ist installiert')
    fall(b, 'P1 HD VRX und Nano mit fpvOS 2026.11: direkt', 'alt', C, '', False, ['unit', 'flash ohne'], 'PandoraOS ist installiert', 'p1v')
    fall(b, 'P1 Air mit fpvOS 2026.11: direkt', 'alt', C, '', False, ['flash ohne'], 'PandoraOS ist installiert', 'p1a')
    for l in ('en', 'es', 'fr', 'it', 'ja', 'zh'):   # die Überschrift der Nachfrage, für jedes Gerät
        g = b.new_page(); g.route('**/api/**', lambda r: r.fulfill(body='{}', content_type='application/json')); g.goto(f'http://127.0.0.1:{s.server_port}/?lang={l}#t=x&token=x')
        d = g.evaluate("async () => { const { T } = await import('/i18n.js'), { P1_DEVICES } = await import('/p1.js'); return Object.values(P1_DEVICES).map((d) => T(`PandoraOS auf ${d.name}?`)).filter((t) => t.includes(' auf ')); }"); schlecht += bool(d); print('gut     ' if not d else 'SCHLECHT', 'Überschrift', l, d or '', flush=True); g.close()
    for k in ('vr04', 'vr04p', 'p1v', 'p1a', 'sky', 'draco'): fragen(b, k, 'stock')
    for k in ('vr04', 'p1v', 'p1a'): fragen(b, k, 'neu')
    b.close()
print('KEINE FEHLER' if not schlecht else f'FEHLER {schlecht}'); sys.exit(bool(schlecht))
