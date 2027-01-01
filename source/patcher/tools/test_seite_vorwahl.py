#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_vorwahl.py [WURZEL] - die Version, die in der Liste schon ausgewählt ist, gilt ohne erneutes Wählen (Meldung eines Testers mit 1.12.7).
Echte Seite, nachgestelltes Programm und nachgestellte Air Unit. Ascent Lite und Lite+: verbinden genügt, dann wird geholt und geprüft; der Brick-Schutz
sperrt weiter; falsche, zu alte und schreibende Geräte lösen nichts aus. P1 Air, P1 AIO, P1, VR04, Nexus, Ascent VRX, Goggles, VRX Pro: der Knopf nimmt die Vorauswahl, bei Geräten in CHECK_ONLY ist er gesperrt.
WURZEL: ein anderer Stand zur Gegenprobe (09f2ad3 fällt bei Lite und Lite+ mit Beta durch)."""
import functools, http.server, json, os, re, sys, threading, time
from playwright.sync_api import sync_playwright
B = os.path.abspath(sys.argv[1]) if len(sys.argv) > 1 else os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W = B + '/web'; bad = 0
NUR_PRUEFEN = re.findall(r"'([\w-]+)'", re.search(r'CHECK_ONLY = \[(.*?)\]', open(W + '/freigabe.js', encoding='utf-8').read())[1])   # diese Geräte bleiben gesperrt
def soll(ok, was, *mehr):
    global bad; bad += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else [str(x)[:400] for x in mehr]), flush=True)
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
FL = open(W + '/fpvos/flasher.js').read()
for n in ('prepareFirmware', 'evaluateSelection'):
    assert re.search(rf'export (async )?function {n}\(', FL), n
    FL = re.sub(rf'export (async )?function {n}\(', lambda m: f'{m[1] or ""}function echt_{n}(', FL)
FL += """
export const evaluateSelection = ({ profile, image }) => ({ canFlash: profile?.meta.id === 'ascent-air' && !!image, issues: [] });
export const prepareFirmware = async (file) => ({ file, name: file.name, bytes: new Uint8Array(1), md5: 'x', parsed: { profileId: 'ascent-air', version: [18, 21, 17], versionText: 'Test', errors: [], warnings: [], sections: [] } });
"""
JS = """const PORT = { readable: null, writable: null, getInfo: () => ({ usbVendorId: G_.v ?? 0x1d76, usbProductId: 0x0101 }), addEventListener() {}, removeEventListener() {}, async setSignals() {}, async forget() {},
  async open() { const a = window.A_, ein = new a.FrameParser(); let c; this.readable = new ReadableStream({ start(x) { c = x; } });
    const t = (s, n) => { const b = new Uint8Array(n); b.set(new TextEncoder().encode(s)); return b; }, i = (v) => { const b = new Uint8Array(4); new DataView(b.buffer).setInt32(0, v, true); return b; }, cat = (l) => Uint8Array.from(l.flatMap((x) => [...x]));
    this.writable = new WritableStream({ write(d) { for (const f of ein.push(d)) { if (f.cmd !== 60) continue; const p = cat([i(65536), t(G_.sdk ?? 'sdk', 32), t(G_.name, 64), i(3), t(G_.fw, 64), t('TEST1', 32), t(G_.hw, 32), i(0), t(G_.d ?? 'OK', 64)]);
      setTimeout(() => c.enqueue(a.encodeFrame({ cmd: 60, seq: f.seq, payload: p, type: 2 })), 1); } } }); }, async close() { this.readable = this.writable = null; } };
Object.defineProperty(navigator, 'serial', { configurable: true, value: { getPorts: async () => [PORT], requestPort: async () => PORT, addEventListener() {}, removeEventListener() {} } });
setInterval(() => { const d = document.querySelector('#ask[open]'), y = document.querySelector('#ask-yes'); if (!d || !window.JA_) return; for (const c of d.querySelectorAll('input[type=checkbox]')) if (!c.checked) c.click(); if (!y.disabled) y.click(); }, 50);"""
PLUS = dict(name='Ascent_H_Sky', fw='Ascent_H_Sky_18_21_10', hw='FPV-Ascent-Sky-472-V1.1-1.0'); LITE = dict(PLUS, hw='FPV-Ascent-Sky-401-V1.1-1.0')
NEXUS = dict(name='Ascent_Nexus_X5', fw='Ascent_H_Sky_18_21_17', hw='FPV-Ascent-Sky-X5A-V1.3-1.0'); VRX = dict(v=0x1d75, name='Ascent_VRX', fw='Ascent_G_Gnd_18_21_10', hw='FPV-Ascent-Gnd-485-V1.0-1.0')
WAHL = ['sd', 'air', 'nexus', 'avrx', 'cx10', 'p1-gnd', 'p1-air', 'p1-aio', 'vr04', 'vr04-pro', 'steadydigital', 'draco']
class Seite:
    """Eine Seite mit eigenem Programm dahinter; dauer: so viele Sekunden braucht ein Download."""
    def __init__(z, beta, geraet, dauer=0, gut=True, vrx='', lang='de', ohne=()):
        z.rufe = []; z.gut = gut; z.dauer = dauer; z.ende = 0; z.tag = ''; z.err = []
        o = lambda w: [{'tag': t, 'file': f'PandoraOS-{"Air-1.14" if w == "air" else w}-{t}', 'size': 5e6, 'beta': t != 'v1.12.0' and t != 'v1.11.0'} for t in (['v1.13.0-beta1'] if beta else []) + ['v1.12.0', 'v1.11.0']]
        z.Z = {'version': '1.13-test1', 'beta': beta, 'release': {'tag': 'v1.12.0'}, 'options': {w: [] if w in ohne else o(w) for w in WAHL}, 'writing': {}}
        g = z.g = b.new_page(viewport={'width': 1280, 'height': 1000}); g.on('pageerror', lambda e: z.err.append(str(e))); g.add_init_script(f'window.G_ = {json.dumps(geraet)};' + JS)
        g.route('**/fpvos/flasher.js', lambda r: r.fulfill(body=FL, content_type='text/javascript')); g.route('**/api/**', z.antwort)
        g.goto(f'http://127.0.0.1:{s.server_port}/?lang={lang}#t'); g.evaluate("async()=>{window.A_=await import('/fpvos/transports/ascent.js')}"); g.wait_for_timeout(500)
        if vrx: g.select_option('#vrx-model', vrx); g.wait_for_timeout(300)
    def antwort(z, r):
        u = r.request.url.split('/api/')[1]; x = {'ok': True}
        if r.request.method == 'POST': z.rufe.append((u, r.request.post_data or ''))
        if u == 'state':
            if z.tag and time.time() >= z.ende: z.Z['job']['finished'] = True; z.Z['air'] = {'from': 'github', 'tag': z.tag, 'name': 'Air'}; z.tag = ''
            x = z.Z
        elif u.startswith('use?what=air'): z.tag = u.split('tag=')[1]; z.ende = time.time() + z.dauer; z.Z['job'] = {'kind': 'download', 'text': 'Lade', 'finished': False}
        elif u.startswith(('use', 'p1/build', 'nexus/build')): z.Z['job'] = {'kind': 'x', 'text': '', 'finished': True, 'error': 'TESTENDE'}
        elif u == 'stop' and z.tag: z.tag = ''; z.Z['job'].update(finished=True, error='Abgebrochen.')
        elif u == 'air/new': z.Z['airNew'] = json.loads(r.request.post_data)['on']
        elif u == 'beta': z.Z['beta'] = json.loads(r.request.post_data)['on']
        elif u.startswith('upload'): z.Z['air'] = {'from': 'file', 'name': 'eigen.img'}
        elif u == 'air/check': z.rufe.append(('check', '')); x = {'ok': z.gut, 'app': 'PandoraOS Air 1.14', 'md5': 'x', 'checks': [{'ok': z.gut, 'name': 'Probe', 'text': 't'}]}
        elif u == 'air/file': return r.fulfill(body=b'x', headers={'X-File-Name': 'Ascent_H_Sky_18_21_10.img'})
        elif u == 'disks': x = [dict(number=2, name='SD Card', size=64e9, bus='USB', serial='x', letters=['F'], card=True)]
        elif 'detect' in u: x = {'state': 'stock', 'sure': True}
        elif 'list' in u: x = []
        r.fulfill(body=json.dumps(x), content_type='application/json')
    def geholt(z, was='use?what=air'): return [u.split('tag=')[1] for u, _ in z.rufe if u.startswith(was)]
    def verbinde(z, warte=2200): z.g.click('#connect'); z.g.wait_for_function("!document.querySelector('#connect').disabled && !document.querySelector('#air-status').innerText.startsWith('Verbinde') && ['Trennen', 'DISCONNECT', 'Disconnect'].includes(document.querySelector('#connect').textContent)", timeout=15000); z.g.wait_for_timeout(warte)
    def bereit(z): return z.g.is_enabled('#air-go'), z.g.inner_text('#air-status'), z.g.inner_text('#air-checks'), z.geholt()
    def zu(z, was): soll(not z.err, was + ': keine Seitenfehler', z.err); z.g.close()
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio'])
    for name, ger in (('Lite+', PLUS), ('Lite', LITE)):
        for beta, vrx in ((True, ''), (True, 'p1v'), (False, ''), (False, 'p1v')):
            w = f'{name}, Beta {"an" if beta else "aus"}, links {vrx or "VRX Pro"}: '; z = Seite(beta, ger, vrx=vrx); vor = z.geholt()
            soll(not (beta and vor), w + 'mit Beta vorher nichts geholt', vor); z.verbinde(); r = z.bereit()
            soll(r[0] and '✔' in r[2] and r[3] and r[3][-1] == ('v1.13.0-beta1' if beta else 'v1.12.0'), w + 'verbinden genügt', r); z.zu(w[:-2])
    z = Seite(True, PLUS, gut=False); z.verbinde(); r = z.bereit(); soll(not r[0] and 'GESPERRT' in r[2] and 'Brick-Schutz' in r[1], 'Brick-Schutz sperrt weiter', r); z.zu('gesperrt')
    for w, ger in (('Nexus am Knopf des Ascent', NEXUS), ('zu alte Caddx-Firmware', dict(PLUS, fw='Ascent_H_Sky_16_1_33')), ('Air Unit schreibt noch', dict(PLUS, d='writing kernel')), ('neuere Caddx-Firmware vor dem Häkchen', dict(PLUS, fw='Ascent_H_Sky_18_21_17'))):
        z = Seite(True, ger); z.verbinde(); r = z.bereit(); soll(not r[0] and not r[3], w + ': gesperrt, nichts geholt', r)
        if 'Häkchen' in w: soll(z.g.is_visible('#air-new-ok'), w + ': Häkchen zu sehen'); z.g.check('#air-new-ok'); z.g.wait_for_timeout(1500); soll(z.bereit()[0], w + ': danach frei', z.bereit())
        z.zu(w)
    for lang, da, weg in (('de', 'noch nicht verfügbar', 'zurück auf die Caddx-Firmware'), ('en', 'not available yet', 'way back to the Caddx firmware')):   # beta.go, deadNexus: für den Nexus gibt es keine Version
        w = f'Nexus ohne Version, Beta aus, {lang}: '; z = Seite(False, dict(NEXUS, d='normal mode', sdk='PandoraOS Air 1.14'), lang=lang, ohne=('nexus',)); z.verbinde(); g = z.g; t = g.inner_text('#air-new-x')
        soll(da in t and weg in t and 'GitHub' not in t and g.is_hidden('#air-new-l'), w + 'der Hinweis sagt es, kein Häkchen', t)
        g.select_option('#air-model', 'nexus'); g.wait_for_timeout(500); g.click('#nexus-connect'); g.wait_for_timeout(1500)
        soll(not g.is_enabled('#nexus-go') and g.locator('#nexus-stock').is_enabled() and g.locator('#nexus-rescue').is_enabled(), w + 'einbauen gesperrt, der Rückweg ist frei', g.inner_text('#box-nexus')); z.zu(w[:-2])
    z = Seite(True, PLUS, dauer=60); z.verbinde(1500); soll(z.g.is_disabled('#air-go') and len(z.geholt()) == 1, 'während des Downloads gesperrt', z.bereit()); z.dauer = 0; z.g.select_option('#air-ver', 'v1.11.0'); z.g.wait_for_timeout(2500); r = z.bereit(); soll(r[0] and r[3][-1] == 'v1.11.0', 'andere Version während des Downloads', r)
    z.g.select_option('#air-ver', 'v1.12.0'); z.g.wait_for_timeout(2000); r = z.bereit(); soll(r[0] and r[3][-1] == 'v1.12.0', 'andere Version danach', r); z.zu('andere Version')
    z = Seite(True, PLUS, dauer=60); z.verbinde(1500); z.g.set_input_files('#air-file', files=[{'name': 'eigen.img', 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); z.g.wait_for_timeout(2000); r = z.bereit(); soll(r[0] and any(u.startswith('upload') for u, _ in z.rufe) and z.g.get_attribute('#air-own', 'class').endswith('on'), 'eigene Datei während des Downloads', r); z.zu('eigene Datei')
    z = Seite(True, PLUS, dauer=60, vrx='p1v'); z.verbinde(1500); z.g.click('#connect'); z.g.wait_for_timeout(1500); r = z.bereit(); soll(not r[0] and ('stop', '') in z.rufe and z.g.is_enabled('#p1v-go') and 'verbinden' in r[1], 'getrennt: der Download hält das P1 nicht auf', r, z.rufe); z.zu('getrennt')
    z = Seite(False, PLUS); z.verbinde(); z.g.evaluate("window.JA_ = 1; const e = document.getElementById('beta-on'); e.checked = true; e.dispatchEvent(new Event('change', { bubbles: true }))"); z.Z['options']['air'].insert(0, {'tag': 'v1.13.0-beta1', 'file': 'PandoraOS-Air-1.14-x', 'size': 5e6, 'beta': True}); z.g.wait_for_timeout(3000); r = z.bereit(); soll(r[0] and r[3][-1] == 'v1.13.0-beta1', 'Beta-Schalter bei verbundener Air Unit: neue Vorauswahl gilt', r); z.zu('Schalter')
    for k, seite, board in (('p1a', 'air-model', 'p1-air'), ('p1o', 'air-model', 'p1-aio'), ('p1v', 'vrx-model', 'p1-gnd'), ('vr04', 'vrx-model', 'vr04'), ('sky', 'vrx-model', 'steadydigital'), ('nexus', 'air-model', 'nexus'), ('avrx', 'vrx-model', 'avrx'), ('sd', '', 'sd')):
        z = Seite(True, dict(NEXUS, d='normal mode', sdk='PandoraOS Air 1.13') if k == 'nexus' else VRX, lang='de'); g = z.g
        if seite: g.select_option('#' + seite, k); g.wait_for_timeout(300)
        g.evaluate('window.JA_ = 1')
        if k == 'nexus': g.click('#nexus-connect'); g.wait_for_timeout(1500)
        kn = {'avrx': '#vrx-go'}.get(k, f'#{k}-go'); frei = g.is_enabled(kn)
        if board in NUR_PRUEFEN: soll(not frei, f'{k}: nur prüfen, einbauen gesperrt', frei); continue
        if frei: g.click(kn); g.wait_for_timeout(5000)
        t = [(u, d) for u, d in z.rufe if u.startswith(('p1/build', 'nexus/build', 'use?what=sd'))]; soll(frei and t and all('v1.13.0-beta1' in u + d for u, d in t[:1]), f'{k}: der Knopf nimmt die Vorauswahl', frei, t, g.inner_text({'avrx': '#vrx-status'}.get(k, f'#{k}-status'))); z.zu(k)
    b.close()
s.shutdown(); print('BESTANDEN' if not bad else f'NICHT BESTANDEN: {bad}'); sys.exit(bool(bad))
