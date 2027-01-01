#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_fpvos12.py - P1 HD VRX, P1 VRX Nano und P1 Air mit fpvOS 2026.12 (nennt seinen Gerätebaum) und ein Paket mit rootfs.cpio.gz:
Die App muss anhalten, bevor sie etwas schreibt oder umschaltet. Echte Seite im Chromium, Gerät und Flasher sind nachgestellt."""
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
    ist = g.evaluate('TUN'); gut = ist == tun and ende in t and not fehler and not g.is_disabled(f'#{k}-go')
    schlecht += not gut; print('gut     ' if gut else 'SCHLECHT', name, '' if gut else (ist, t, fehler, [f[:80] for f in fragen]), flush=True); g.close()
with sync_playwright() as w:
    b = w.chromium.launch(); C, Q = 'rootfs.cpio.gz', 'rootfs.squashfs'
    fall(b, 'P1 HD VRX und Nano, fpvOS 2026.12: Halt vor dem Schreiben', 'neu', C, '', False, ['unit'], 'nur mit dem PandoraOS Patcher am Windows-PC', 'p1v')
    fall(b, 'P1 Air, fpvOS 2026.12: Halt vor dem Schreiben', 'neu', C, '', False, [], 'nur mit dem PandoraOS Patcher am Windows-PC', 'p1a')
    fall(b, 'P1 HD VRX und Nano, fpvOS 2026.11 oder PandoraOS: direkt', 'alt', C, '', False, ['unit', 'flash ohne'], 'PandoraOS ist installiert', 'p1v')
    fall(b, 'P1 Air, fpvOS 2026.11 oder PandoraOS: direkt', 'alt', C, '', False, ['flash ohne'], 'PandoraOS ist installiert', 'p1a')
    fall(b, 'P1 HD VRX, Paket im neuen Format: direkt', 'neu', Q, '', False, ['unit', 'flash betafpv,p1-goggle'], 'PandoraOS ist installiert', 'p1v')
    b.close()
print('KEINE FEHLER' if not schlecht else f'FEHLER {schlecht}'); sys.exit(bool(schlecht))
