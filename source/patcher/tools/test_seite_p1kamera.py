#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_p1kamera.py - P1 Air Unit: die Kameraprüfung vor und nach dem Installieren. Von BETAFPV, PandoraOS, fpvOS und OpenIPC aus, Pakete nur für
die SC231AI und für beide, als .pandora-p1 und als fertige .fwu. Echte Seite im Chromium, Programm, Gerät und Flasher sind nachgestellt, die Zeit läuft 40-fach."""
import functools, http.server, json, os, re, sys, threading
from playwright.sync_api import sync_playwright
B = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W = os.path.join(B, 'web')
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
def ersatz(datei, namen, neu):
    t = open(f'{W}/fpvos/{datei}', encoding='utf-8').read()
    for n in namen:
        k = [x for x in (f'export async function {n}(', f'export function {n}(', f'export class {n} ') if x in t]; assert len(k) == 1, (datei, n, k); t = t.replace(k[0], k[0][7:].replace(n, 'echt_' + n))
    return t + neu
FL = ersatz('flasher.js', ('flashFirmware', 'prepareFirmware', 'evaluateSelection'), """
export const evaluateSelection = () => ({ canFlash: true, issues: [] });
export const prepareFirmware = async (file) => ({ file, name: file.name, bytes: new Uint8Array(1), md5: '', parsed: { profileId: 'fpvos-p1-air', unit: null, versionText: 'PandoraOS Test', errors: [], warnings: [], sections: [{ name: 'rootfs.cpio.gz' }] } });
export async function flashFirmware(session, p, i, { info, progress }) { window.TUN.push('flash'); window.T0 = Date.now(); progress({ stage: 'done', frac: 1, text: 'done' }); }""")
WS = ersatz('transports/web-serial.js', ('WebSerialLink',), "\nexport class WebSerialLink { constructor() { this.closed = new Promise((r) => { this.zu = r; }); this.port = { getInfo: () => ({ usbVendorId: 0x1d6b, usbProductId: 0x0104 }) }; } async open() { this.writer = 1; } async close() { this.writer = null; this.zu(); } }\n")
AS = open(W + '/fpvos/transports/ascent.js', encoding='utf-8').read()
a = "createSession: (link, log, settings) => new Session(link, log, settings)"; assert AS.count(a) == 1
AS = AS.replace(a, "createSession: (link) => ({ link, deviceInfo: async () => ({ name: 'fpvOS updater', hardware: 'P1_SKY', serial: 'fpvos-p1-air', status: 0, detail: 'normal mode', firmware: 'x', tree: '' }) })")
INIT = """(() => { const echt = Date.now.bind(Date), t0 = echt(), st = setTimeout; Date.now = () => t0 + (echt() - t0) * 40; window.setTimeout = (f, t = 0, ...a) => st(f, t > 100 ? t / 40 : t, ...a); window.TUN = [];
 Object.defineProperty(navigator, 'serial', { value: { getPorts: async () => [{ getInfo: () => ({ usbVendorId: 0x1d6b, usbProductId: 0x0104 }) }], requestPort: async () => null, addEventListener() {} } }); })();"""
NEIN = re.search(r'return no\("(Diese Air Unit hat die Kamera NT99235[^"]*)"\)', open(B + '/p1openipc.go', encoding='utf-8').read())[1]
SPRACHEN = ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'); NUR, BEIDE = None, ['sc231ai', 'nt99235']; schlecht = 0
FREI = {'PandoraOS', 'BETAFPV', 'OpenIPC', 'fpvOS', 'SMX-231', 'M25007', 'PandoraOS Test', 'BETAFPV P1 Air Unit', 'SC231AI', 'NT99235'}
def soll(ok, was, *mehr):
    global schlecht; schlecht += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else [str(x)[:700] for x in mehr]), flush=True)

def lauf(von, cams, davor='', danach=None, art='fwu', antwort=True, lang='de', alt=False, haekchen=True):
    """von: stock, pandora, fpvos, other. davor/danach: was die Air Unit sagt ('' = nichts, None = antwortet nicht). alt: nach dem Installieren antwortet noch das alte System."""
    g = b.new_page(); fehler = []; fragen = []; kam = {'danach': 0, 'rumpf': []}; job = {'finished': True, 'kind': 'download', 'text': 'x', 'result': ''}
    Z = {'version': '2.1-test', 'beta': True, 'release': {'tag': 'v2.0'}, 'options': {}, 'writing': {}, 'job': job}
    g.on('pageerror', lambda e: fehler.append(str(e))); g.add_init_script(INIT); drauf = lambda: 'flash' in g.evaluate('TUN')
    def api(r):
        u = r.request.url.split('/api/')[1]; p = u.split('?')[0]; o = {}; kopf = {}; rumpf = r.request.post_data_json if r.request.method == 'POST' and p.startswith('p1/') and p != 'p1/cameras' and r.request.post_data else {}
        if p == 'p1/detect': o = {'state': g.evaluate('window.LAGE'), 'sure': True}
        elif p == 'p1/prepare': g.evaluate("TUN.push('prepare'); window.LAGE = 'fpvos'")
        elif p == 'p1/cameras': o = {'cameras': cams}; kam['datei'] = u, len(r.request.post_data_buffer or b'')
        elif p == 'p1/firmware': return r.fulfill(body=b'x', headers={'X-File-Name': 'PandoraOS-9-P1-Air.fwu', **({'X-Cameras': ','.join(cams)} if cams else {})}, content_type='application/octet-stream')
        elif p == 'p1/openipc':
            kam['rumpf'].append(rumpf); job.pop('error', None)
            if davor and davor not in rumpf['cameras']: job['error'] = NEIN
            elif rumpf['go']: g.evaluate("TUN.push('openipc weg'); window.LAGE = 'none'; setTimeout(() => { window.LAGE = 'stock'; }, 3000)"); job['result'] = '{}'
            else: job['result'] = json.dumps({'stock': '2.1.2', 'why': '', 'file': '', 'switched': False, 'camera': davor or ''})
        elif p == 'p1/camera':
            if not drauf(): kam['vorher'] = kam.get('vorher', 0) + 1; kam['stock'] = rumpf.get('stock', False); c, up = davor, 500
            else: kam['danach'] += 1; c, up = danach, g.evaluate('(Date.now() - window.T0) / 1000') * (1 if not alt else 0) + (500 if alt else -1)
            if c == 'kaputt': return r.fulfill(status=500, body='{"error": "x"}', content_type='application/json')
            o = {'there': c is not None, 'camera': c or '', 'up': up if c is not None else 0}
        elif p == 'state': o = Z
        elif p == 'disks': o = []
        r.fulfill(body=json.dumps(o), headers=kopf, content_type='application/json')
    g.route('**/api/**', api)
    for n, t in (('flasher.js', FL), ('transports/web-serial.js', WS), ('transports/ascent.js', AS)): g.route('**/fpvos/' + n, functools.partial(lambda t, r: r.fulfill(body=t, content_type='text/javascript'), t))
    g.goto(f'http://127.0.0.1:{s.server_port}/?lang={lang}#t=x&token=x'); g.wait_for_timeout(300); g.evaluate('(x) => { window.LAGE = x; }', 'fpvos' if von == 'pandora' else von)
    g.select_option('#air-model', 'p1a'); g.evaluate("document.querySelectorAll('details').forEach(d=>{d.open=true})")
    g.set_input_files('#p1a-file', files=[{'name': 'x.fwu' if art == 'fwu' else 'x.pandora-p1', 'mimeType': 'application/octet-stream', 'buffer': b'x'}])
    for _ in range(100):
        g.wait_for_timeout(50)
        if g.is_enabled('#p1a-go') and 'PandoraOS Test' in g.inner_text('#p1a-fw'): break
    g.click('#p1a-go'); t = ''; ohne = None
    for _ in range(800):
        g.wait_for_timeout(25)
        if g.evaluate("document.querySelector('#ask').open"):
            f = g.inner_text('#ask'); fragen.append(f); ist_kamera = len(fragen) == 1 and g.locator('#ask li').count() == 3 and 'M25007' in f and 'PandoraOS Test' not in f
            if ist_kamera: ohne = g.is_enabled('#ask-yes')
            g.evaluate("([h, ja]) => { if (h) for (const c of document.querySelectorAll('#ask input[type=checkbox]')) { c.checked = true; c.onchange?.({ target: c }); } document.querySelector(ja ? '#ask-yes' : '#ask-no').click(); }", [haekchen, antwort or not ist_kamera]); continue
        t = g.inner_text('#p1a-status')
        if g.is_enabled('#p1a-go') and t: t = g.inner_text('#p1a-status'); break # noch einmal: der letzte Satz kann gerade erst gekommen sein
    r = {'tun': g.evaluate('TUN'), 'ende': t, 'fragen': fragen, 'kam': kam, 'fehler': fehler, 'ohne': ohne, 'kamerafrage': ohne is not None}; g.close(); return r

def pruefe(name, r, tun, ende, frage, hinweis=None, kamera=None, danach=None):
    f = r['fragen'][-1] if r['fragen'] else ''
    gut = r['tun'] == tun and all(x in r['ende'] for x in ende) and r['kamerafrage'] == frage and not r['fehler'] and (not frage or r['ohne'] is False)
    if hinweis is not None: gut = gut and ('kann beide Kameras' in f) == hinweis
    if kamera is not None: gut = gut and (f'Kamera: {kamera}' in f if kamera else 'Kamera: ' not in f)
    if danach is not None: gut = gut and (r['kam']['danach'] > 0) == danach
    soll(gut, name, r)

with sync_playwright() as w:
    b = w.chromium.launch(args=['--mute-audio']); FERTIG = '✔ PandoraOS ist installiert'
    WEGE = {'stock': ['prepare', 'flash'], 'pandora': ['flash'], 'fpvos': ['flash'], 'other': ['openipc weg', 'prepare', 'flash']}
    NAME = {'stock': 'BETAFPV', 'pandora': 'PandoraOS', 'fpvos': 'fpvOS', 'other': 'OpenIPC'}
    for von, tun in WEGE.items():
        n = f'von {NAME[von]}: '
        # Paket nur für die SC231AI, das nichts über Kameras sagt: wie alle bisherigen
        r = lauf(von, NUR); pruefe(n + 'unklar, altes Paket: Häkchen ist Pflicht, danach keine Abfrage', r, tun, [FERTIG], True, False, '', False)
        soll('SMX-231' in r['fragen'][0] and 'kleinen Platine hinten an der Kamera' in r['fragen'][0], n + 'die Frage sagt, wo der Aufdruck sitzt', r['fragen'])
        pruefe(n + 'unklar, abgebrochen: nichts geschrieben', lauf(von, NUR, antwort=False), [], ['Abgebrochen'], True, danach=False)
        pruefe(n + 'unklar, Paket für beide: Hinweis, kein Häkchen, danach NT99235', lauf(von, BEIDE, danach='nt99235'), tun, [FERTIG, 'Kamera NT99235 erkannt'], False, True, '', True)
        pruefe(n + 'NT99235, altes Paket: abgelehnt', r := lauf(von, NUR, davor='nt99235'), [], ['✖', 'kann nur die SC231AI'], False, danach=False); soll(not r['fragen'], n + 'NT99235 abgelehnt ohne Frage', r)
        pruefe(n + 'SC231AI, altes Paket', lauf(von, NUR, davor='sc231ai'), tun, [FERTIG], False, False, 'SC231AI', False)
        if von == 'stock': continue # Paket für beide: dort wird nicht gefragt, steht oben
        pruefe(n + 'NT99235, Paket für beide', lauf(von, BEIDE, davor='nt99235', danach='nt99235'), tun, [FERTIG, 'Kamera NT99235 erkannt'], False, False, 'NT99235', True)
    r = lauf('stock', BEIDE, danach='sc231ai'); soll(r['kam']['datei'] == ('p1/cameras?board=p1-air', 1) and not r['kam'].get('vorher'), 'die .fwu wird dem Programm gezeigt, Paket für beide: BETAFPV nicht befragt, keine Windows-Frage', r['kam'])
    for x, was in ((None, 'keine Verbindung oder abgelehnt'), ('', 'nicht erkannt'), ('kaputt', 'Programm meldet einen Fehler')):
        r = lauf('stock', NUR, davor=x); pruefe(f'von BETAFPV: {was}: Häkchen, kein Abbruch', r, WEGE['stock'], [FERTIG], True, False, '', False); soll(r['kam'].get('vorher') == 1 and r['kam']['stock'] is True, f'von BETAFPV: {was}: genau einmal gefragt', r['kam'])
    r = lauf('fpvos', NUR, davor='sc231ai'); soll(r['kam']['stock'] is False, 'von fpvOS aus der bisherige Weg', r['kam'])
    for art in ('fwu', 'pandora-p1'):
        n = f'.{art}: danach '
        pruefe(n + 'SC231AI', lauf('fpvos', BEIDE, davor='sc231ai', danach='sc231ai', art=art), ['flash'], [FERTIG, 'Kamera SC231AI erkannt'], False, False, 'SC231AI', True)
        pruefe(n + 'keine Kamera', r := lauf('fpvos', BEIDE, danach='none', art=art), ['flash'], ['⚠ PandoraOS ist installiert, aber das Gerät erkennt keine Kamera', 'Diagnose speichern', 'Zurück auf BETAFPV-Firmware'], False, danach=True); soll(r['kam']['danach'] > 20, n + 'none: bis zum Ende der Zeit gesucht', r['kam'])
        pruefe(n + 'keine Antwort', lauf('fpvos', BEIDE, danach=None, art=art), ['flash'], [FERTIG, 'ließ sich nicht ablesen'], False, danach=True)
        pruefe(n + 'antwortet, sagt aber nichts', lauf('fpvos', BEIDE, danach='', art=art), ['flash'], [FERTIG, 'ließ sich nicht ablesen'], False, danach=True)
        pruefe(n + 'antwortet nur das alte System: zählt nicht', lauf('fpvos', BEIDE, davor='sc231ai', danach='sc231ai', art=art, alt=True), ['flash'], [FERTIG, 'ließ sich nicht ablesen'], False, danach=True)
        pruefe(n + 'NT99235 mit Paket nur für SC231AI', lauf('fpvos', ['sc231ai'], danach='nt99235', art=art), ['flash'], ['⚠', 'kann die Kamera NT99235 nicht', 'Zurück auf BETAFPV-Firmware'], True, danach=True)
        pruefe(n + 'altes Paket lehnt NT99235 ab', lauf('fpvos', NUR, davor='nt99235', art=art), [], ['kann nur die SC231AI'], False)
    r = lauf('other', BEIDE, davor='nt99235', danach='nt99235'); soll([x.get('cameras') for x in r['kam']['rumpf']] == [BEIDE, BEIDE], 'OpenIPC: das Programm erfährt die Kameras des Pakets', r['kam'])
    r = lauf('other', NUR); soll([x.get('cameras') for x in r['kam']['rumpf']] == [['sc231ai']] * 2, 'OpenIPC: altes Paket nur SC231AI', r['kam'])
    # Alle Sprachen: Kein Satz bleibt deutsch.
    DEUTSCH = re.compile(r'\b(ist|nicht|keine?|Gerät|Kamera|und|Platine|bitte|Strom|kann|Dieses|erkannt|Aufdruck)\b')
    for name, x in {'Häkchen': dict(cams=NUR), 'beide': dict(cams=BEIDE, danach='nt99235'), 'none': dict(cams=BEIDE, danach='none'), 'stumm': dict(cams=BEIDE), 'falsches Paket': dict(cams=['sc231ai'], danach='nt99235'), 'abgelehnt': dict(cams=NUR, davor='nt99235'), 'OpenIPC abgelehnt': dict(von='other', cams=NUR, davor='nt99235')}.items():
        enden = set()
        for l in SPRACHEN:
            r = lauf(**{'von': 'fpvos', **x}, lang=l); enden.add(r['ende']); text = '\n'.join(r['fragen'] + [r['ende']])
            soll(bool(r['ende']) and not r['fehler'] and (l == 'de' or not DEUTSCH.search(text)), f'{l}: {name}', DEUTSCH.findall(text), text)
        soll(len(enden) == 7, f'{name}: jede Sprache mit eigenem Text', enden)
    b.close()
s.shutdown(); print('BESTANDEN' if not schlecht else f'NICHT BESTANDEN: {schlecht}'); sys.exit(bool(schlecht))
