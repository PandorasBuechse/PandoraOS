#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_freigabe.py --anderes PAKET [WURZEL] - der Patcher mit Beta-Schalter aus und an: das echte Programm mit der echten Seite, daran ein GitHub auf diesem PC
und ein Gerät zum Testen am USB. WURZEL: ein anderer Stand zur Gegenprobe (fällt durch).
Nachgestellt: USB-Liste, fpvOS' Hilfsprogramm, die serielle Verbindung, das Schreiben selbst und die Antwort auf „welches Gerät ist es“ (Netz).
Ob der P1 freigegeben oder Beta ist, steht in web/freigabe.js; geprüft wird die Fassung, die dort gilt. --anderes (oder P1_ANDERES): ein .pandora-p1 für den P1 HD VRX in einer anderen Version als P1_PAKET, für den Wechsel hin und zurück.
NUR=eigene geht auch mit zwei Paketen für die VR04 HD oder die VR04 HD Pro (P1_PAKET und --anderes, am Dateinamen erkannt).
P1_PAKET, P1_GRUND: ein .pandora-p1 für den P1 HD VRX und der Ordner mit den Grunddateien von fpvOS; VR04_GRUND: fpvOS' Paket der VR04 HD."""
import argparse, hashlib, http.server, json, os, re, shutil, subprocess, sys, tempfile, threading, zipfile
from playwright.sync_api import sync_playwright
ARG = argparse.ArgumentParser(); ARG.add_argument('wurzel', nargs='?'); ARG.add_argument('--anderes', default=os.environ.get('P1_ANDERES')); ARG = ARG.parse_args()
if not ARG.anderes or not os.path.isfile(ARG.anderes): sys.exit(f'--anderes PAKET fehlt oder gibt es nicht: {ARG.anderes}')
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../..')  # der Arbeitsordner
B = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); R = os.path.abspath(ARG.wurzel) if ARG.wurzel else B; H = HAUS + '/work'
PAKET = os.environ.get('P1_PAKET', H + '/bau/beta4-bt/paket/PandoraOS-1.12.6-beta1-P1-HD-VRX.pandora-p1'); GRUND = os.environ.get('P1_GRUND', H + '/p1/base')
ANDERES = os.path.abspath(ARG.anderes)
FREI = bool(re.search(r"(?m)^  'p1-gnd',", open(R + '/web/freigabe.js').read())); LINKS = ['pro', 'cx10', 'p1v', 'vr04'] if FREI else ['pro', 'cx10', 'vr04']
VR04 = os.environ.get('VR04_GRUND', H + '/bau/vr04/base/fpvos-vr04-hd-2026.11.beta1.fwu'); T = tempfile.mkdtemp(prefix='freigabe-'); USB = T + '/usb'
bad = 0; BILDER_ = os.environ.get('BILDER')
def soll(ok, was, *mehr):
    global bad; bad += not ok; print('gut     ' if ok else 'SCHLECHT', was, *([] if ok else mehr), flush=True)

# ---- GitHub auf diesem PC
P = open(PAKET, 'rb').read(); DATEI = {'p1': P, 'x': b'x'}
def rel(tag, pre, *geraete, v=None):  # v: Pakete einer anderen Version, die dieses Release weiterträgt
    v = v or tag[1:]; n = {'sd': f'PandoraOS-{v}-VRXPro.pandora', 'air': 'PandoraOS-Air-1.14.pandora', 'p1': f'PandoraOS-{v}-P1-HD-VRX.pandora-p1', **{g: f'PandoraOS-{v}-{e}.pandora-p1' for g, e in
        (('vr04', 'VR04-HD'), ('vr04p', 'VR04-HD-Pro'), ('avrx', 'AscentVRX'), ('cx10', 'AscentGoggles'), ('aio', 'P1-AIO'), ('p1air', 'P1-Air'))}}
    a = [{'name': n[g], 'size': len(DATEI.get(g, b'x')), 'browser_download_url': f'{URL}/{g if g in DATEI else "x"}'} for g in geraete]
    DATEI['summen-' + tag] = ''.join(f'{hashlib.sha256(DATEI.get(g, b"x")).hexdigest()}  {n[g]}\n' for g in geraete).encode()
    return {'tag_name': tag, 'name': tag, 'prerelease': pre, 'published_at': '2026-12-27T00:00:00Z', 'assets': a + [{'name': 'SHA256SUMS.txt', 'size': 1, 'browser_download_url': f'{URL}/summen-{tag}'}]}
class G(http.server.BaseHTTPRequestHandler):
    def log_message(*a): pass
    def do_GET(s):
        p = s.path.strip('/'); GEHOLT.append(p)
        b = json.dumps(LISTE).encode() if p == 'liste' else DATEI.get(p) or (open(f'{GRUND}/{p}', 'rb').read() if re.fullmatch(r'fpvos-[\w.-]+\.fwu', p) and os.path.exists(f'{GRUND}/{p}') else b'')
        s.send_response(200 if b else 404); s.send_header('Content-Length', str(len(b))); s.end_headers(); s.wfile.write(b)
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), G); URL = f'http://127.0.0.1:{srv.server_port}'; threading.Thread(target=srv.serve_forever, daemon=True).start(); GEHOLT = []
ALLE = ('sd', 'air', 'p1', 'vr04', 'vr04p', 'avrx', 'cx10', 'aio', 'p1air')

# ---- am USB
AUS = ''; STOCK = 'USB\\VID_1D6B&PID_0101\\1\nUSB\\VID_1D6B&PID_0101&MI_00\\6\tUSB\\Class_06\nUSB\\VID_1D6B&PID_0101&MI_01\\6\tUSB\\Class_02\n'; LUFT = STOCK.replace('Class_06', 'Class_E0')
FPVOS = 'USB\\VID_1D6B&PID_0104\\FPVOS-P1-GND\n'
def usb(s): open(USB, 'w').write(s)
open(T + '/helfer', 'w').write(f"#!/bin/sh\necho \"$*\" >> {T}/helfer.log\nprintf 'S\\tVerifying the bootloader\\n' >> \"$3\"; sleep 0.5\nprintf 'USB\\\\VID_1D6B&PID_0104\\\\FPVOS-P1-GND\\n' > {USB}\nprintf 'D\\t0\\n' >> \"$3\"\n")
with zipfile.ZipFile(T + '/helfer.zip', 'w') as z: z.write(T + '/helfer', 'fpvOS Flasher Companion.exe')
SUMME = hashlib.sha256(open(T + '/helfer.zip', 'rb').read()).hexdigest()

# ---- das Gerät am seriellen Anschluss; geschrieben wird nur zum Schein
JS = """window.S_ = []; window.G_ = 'p1';
const PORT = { readable: null, writable: null, getInfo: () => G_ === 'lite' ? { usbVendorId: 0x1d76, usbProductId: 0x0101 } : { usbVendorId: 0x1d6b, usbProductId: 0x0104 }, addEventListener() {}, removeEventListener() {}, async setSignals() {}, async forget() {},
  async open() { const a = window.A_, ein = new a.FrameParser(); let c; this.readable = new ReadableStream({ start(x) { c = x; } });
    const t = (s, n) => { const b = new Uint8Array(n); b.set(new TextEncoder().encode(s)); return b; }, i = (v) => { const b = new Uint8Array(4); new DataView(b.buffer).setInt32(0, v, true); return b; }, cat = (l) => Uint8Array.from(l.flatMap((x) => [...x]));
    const wer = () => G_ === 'lite' ? cat([i(65536), t('sdk', 32), t('Ascent_H_Sky', 64), i(3), t('Ascent_H_Sky_18_21_10', 64), t('TEST1', 32), t('FPV-Ascent-Sky-401-V1.1-1.0', 32), i(0), t('OK', 64)])
      : cat([i(65536), t('2026.11.beta1', 32), t('fpvOS updater', 64), i(0x50314744), t('x', 64), t(window.AIO_ ? 'fpvos-p1-aio' : 'fpvos-p1-gnd', 32), t(window.AIO_ ? 'P1_AIO' : 'P1_GND', 32), i(0), t('normal mode', 64)]);
    this.writable = new WritableStream({ write(d) { for (const f of ein.push(d)) { if (f.cmd !== 60) S_.push('Befehl ' + f.cmd + ' ' + new TextDecoder().decode(f.payload).replace(/[^\\x20-\\x7e]/g, '')); if (G_ === 'lite' && f.cmd !== 60) continue; const p = f.cmd === 60 ? wer() : cat([i(0), t('OK', 64)]); setTimeout(() => c.enqueue(a.encodeFrame({ cmd: f.cmd, seq: f.seq, payload: p, type: 2 })), 1); } } }); },
  async close() { this.readable = this.writable = null; } };
Object.defineProperty(navigator, 'serial', { configurable: true, value: { getPorts: async () => [PORT], requestPort: async () => PORT, addEventListener() {}, removeEventListener() {} } });"""
FL = open(R + '/web/fpvos/flasher.js').read(); assert 'export async function flashFirmware(' in FL
FL = FL.replace('export async function flashFirmware(', 'async function echt(') + """
export async function flashFirmware(session, profile, image, o) { S_.push(`GESCHRIEBEN ${profile.meta.id} ${image.parsed.unit?.id ?? ''} ${image.parsed.versionText ?? ''} ${image.bytes.length}`); o.progress({ stage: 'done', frac: 1 }); return null; }
"""
LFL = FL.replace('export const prepareFirmware', 'const echt2').replace('export async function prepareFirmware(', 'async function echt2(').replace('export function evaluateSelection(', 'function echt3(').replace('export const evaluateSelection', 'const echt3') + """
export const evaluateSelection = () => ({ canFlash: true, issues: [] });
export const prepareFirmware = async (file) => ({ file, name: file.name, bytes: new Uint8Array(1), md5: 'x', parsed: { profileId: 'ascent-air', versionText: 'Test', errors: [], warnings: [], sections: [] } });
"""

subprocess.run(['go', 'build', '-ldflags', '-X main.p1HelperSHA=' + SUMME, '-o', T + '/patcher', '.'], cwd=R, check=True)
class Patcher:
    """Ein Start des Programms mit dieser Liste auf GitHub."""
    def __init__(s, *liste, beta=False):
        global LISTE; LISTE = list(liste); s.h = tempfile.mkdtemp(dir=T); c = s.h + '/.config/PandoraOS-Patcher'; os.makedirs(c); os.makedirs(s.h + '/neben'); shutil.copy(T + '/helfer.zip', s.h + '/neben/fpvOS-Flasher-Companion-win.zip')
        if beta: open(c + '/beta', 'w').write('1')
        e = dict(os.environ, HOME=s.h, TMPDIR=s.h, XDG_CONFIG_HOME=s.h + '/.config', XDG_CACHE_HOME=s.h + '/.cache', PATCHER_BESIDE=s.h + '/neben', PATCHER_NO_CADDX_DOWNLOAD='1', PATCHER_RELEASES_API=URL + '/liste', PATCHER_RELEASE_API=URL + '/letzte',
                 PATCHER_FPVOS_BASE=URL + '/', PATCHER_P1_USB=USB, PATCHER_P1_ANYOS='1')
        fertig = [x for x in LISTE if not x['prerelease']]; DATEI['letzte'] = json.dumps(fertig[0]).encode() if fertig else b''
        s.p = subprocess.Popen([T + '/patcher'], env=e, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, cwd=s.h); s.log = []
        for l in s.p.stdout:
            s.log.append(l)
            if m := re.search(r'http://\S+', l): s.url = m[0]; break
        threading.Thread(target=lambda: [s.log.append(l) for l in s.p.stdout], daemon=True).start()
    def seite(s, lang='de', lite=False, route=()):
        g = b.new_page(); g.on('pageerror', lambda e: soll(False, 'Seitenfehler', str(e))); g.add_init_script(JS)
        g.route('**/fpvos/flasher.js', lambda r: r.fulfill(body=LFL if lite else FL, content_type='text/javascript'))
        g.route('**/api/p1/unit', lambda r: r.fulfill(body='{"sure":true}', content_type='application/json'))
        for u, f in route: g.route(u, f)
        g.goto(re.sub(r'lang=\w+', 'lang=' + lang, s.url)); g.evaluate("async()=>{window.A_=await import('/fpvos/transports/ascent.js')}")
        g.wait_for_function("document.querySelector('#ver').textContent && !document.querySelector('#rel').textContent.includes('…')", timeout=20000); g.wait_for_timeout(300); return g
    def ende(s): s.p.kill(); s.p.wait()
OPT = """(id) => [...document.getElementById(id).options].filter((o) => !o.hidden && !o.disabled).map((o) => [o.value, o.textContent])"""
API = """async ([p, body]) => { const t = new URLSearchParams(location.hash.slice(1)).get('t') ?? location.hash.slice(1); const r = await fetch(p, { method: 'POST', headers: { 'X-Token': window.TOK_ ?? t }, body }); return [r.status, await r.text()]; }"""
frage = lambda g: g.locator('#ask-yes').evaluate("e => (e.closest('dialog') ?? document.getElementById('ask')).innerHTML")
def warte_ende(g, k, sek=60):
    try: g.wait_for_function(f"/^[✔✖]/.test(document.getElementById('{k}-status').innerText.trim())", timeout=sek * 1000)
    except Exception: pass
    return g.inner_text(f'#{k}-status')
def klick(g, k, was='go'): g.evaluate(f"document.getElementById('{k}-{was}').closest('details')?.setAttribute('open','')"); g.click(f'#{k}-{was}')
def schalter(g, an):
    g.evaluate("(an) => { const b = document.getElementById('beta-on'); b.checked = an; b.dispatchEvent(new Event('change', { bubbles: true })); }", an)
    if an: g.wait_for_selector('#ask-yes', state='visible'); g.click('#ask-yes')
    g.wait_for_function(f"document.querySelector('#beta-badge').hidden === {str(not an).lower()}"); g.wait_for_timeout(1200)
BETA = (() if FREI else ('p1v',)) + ('avrx', 'vr04p', 'sky', 'draco', 'p1a', 'p1o', 'nexus'); BOARDS = (() if FREI else ('p1-gnd',)) + ('avrx', 'vr04-pro', 'steadydigital', 'draco', 'p1-air', 'p1-aio', 'nexus')

def aus():
    usb(AUS); p = Patcher(rel('v1.12.7-beta1', True, 'p1'), rel('v1.12.6', False, *ALLE), rel('v1.12.5', False, 'sd', 'air')); g = p.seite(); tok = {}
    g.on('request', lambda r: tok.update(t=r.headers['x-token']) if 'x-token' in r.headers else None); g.wait_for_timeout(4500); g.evaluate('(t) => { window.TOK_ = t; }', tok['t'])
    l, r = g.evaluate(OPT, 'vrx-model'), g.evaluate(OPT, 'air-model')
    soll([x[0] for x in l] == LINKS and [x[0] for x in r] == ['ascent'], 'aus: nur freigegebene Geräte in den Listen', l, r); soll(g.input_value('#vrx-model') == 'pro', 'aus: der VRX Pro ist voreingestellt')
    soll(r[0][1].strip() == 'Caddx Ascent Lite / Lite+', 'aus: Name der Air Unit', r); soll(not any(re.search(r'B[EÊ]TA(?!FPV)', x[1], re.I) for x in l + r), 'aus: kein BETA an den Namen', l, r)
    for d in BOARDS:
        n = [g.evaluate(API, [f'/api/p1/{w}', json.dumps({'board': d, 'tag': 'v1.12.6'})]) for w in ('detect', 'build', 'prepare', 'openipc')] + [g.evaluate(API, [f'/api/upload?what=p1&board={d}&name=x.pandora-p1', 'x']), g.evaluate(API, [f'/api/p1/firmware?board={d}', ''])]
        soll(all(s == 400 and 'noch Beta' in t for s, t in n), f'aus: {d} über die Schnittstelle gesperrt', n)
    if not FREI: soll(not g.is_visible('#p1-note'), 'aus: kein Hinweis zu Herstellerdateien des P1'); g.close(); p.ende(); return
    n = [g.evaluate(API, [w, '{"board":"p1-gnd"}']) for w in ('/api/p1/aio/install', '/api/p1/aio/select', '/api/p1/sky', '/api/caddx/vrx', '/api/vrx/caddx-file')]; soll(all(s == 400 and 'noch Beta' in t for s, t in n), 'aus: Wege der Beta-Geräte gesperrt', n)
    s, t = g.evaluate(API, ['/api/p1/build', '{"board":"p1-gnd","tag":"v1.12.7-beta1"}']); soll(s == 400 and 'fehlt im Release' in t, 'aus: keine Vorabversion über die Schnittstelle', s, t)
    if 'p1v' not in [x[0] for x in l]: soll(False, 'aus: P1 wählbar, Rest entfällt'); p.ende(); g.close(); return
    # VR04 HD: ohne Schalter da, 1.12.6 vorgewählt, die Verwechslung mit der Pro bleibt gesagt
    g.select_option('#vrx-model', 'vr04'); g.wait_for_timeout(400); v = [x[1] for x in g.evaluate(OPT, 'vr04-ver')]; t = g.inner_text('#box-vr04')
    soll(g.is_hidden('#left-beta') and len(v) == 1 and '1.12.6' in v[0] and 'Beta' not in v[0], 'aus: VR04 HD ohne Beta-Schild, 1.12.6 vorgewählt', v); soll('ohne Pro' in t and 'Bildschirm schwarz' in t, 'aus: VR04 HD warnt vor der Pro', t); BILDER_ and g.screenshot(path=f'{BILDER_}/vr04-aus.png')
    # Ascent Goggles: ohne Schalter mit Einbau, Prüfung und Rückweg, die Hinweise bleiben; der Ascent VRX in demselben Feld bleibt gesperrt
    g.select_option('#vrx-model', 'cx10'); g.wait_for_timeout(400); g.evaluate("document.querySelectorAll('#avrx details').forEach(d=>{d.open=true})"); v = [x[1] for x in g.evaluate(OPT, 'vrx-ver')]; t = g.inner_text('#avrx')
    soll(g.is_hidden('#left-beta') and g.is_hidden('#cx10-lock') and all(g.is_visible(x) for x in ('#vrx-go', '#vrx-connect', '#cx10-check', '#vrx-stock', '#vrx-own')) and g.is_enabled('#vrx-go') and g.is_enabled('#cx10-check') and len(v) == 1 and '1.12.6' in v[0] and 'Beta' not in v[0], 'aus: Goggles ohne Beta-Schild, mit Einbau, Prüfung und Rückweg', v)
    soll(all(x in t for x in ('zwei echten Ascent Goggles', 'auf einer echten Brille gelungen', 'externem Strom', '18.21.10', 'Nur prüfen, nichts installieren', '0,2 bis 0,3 V', 'keinen Ton')) and 'BETA' not in t, 'aus: Goggles, Hinweise vollständig', t); BILDER_ and g.locator('#sd').screenshot(path=f'{BILDER_}/goggles-frei.png')
    n = [g.evaluate(API, [w, '']) for w in ('/api/caddx/vrx', '/api/vrx/caddx-file', '/api/caddx/vrx?unit=avrx', '/api/vrx/caddx-file?unit=avrx')]; soll(all(s == 400 and 'noch Beta' in t for s, t in n), 'aus: Rückweg des Ascent VRX gesperrt', n)
    s, t = g.evaluate(API, ['/api/vrx/caddx-file?unit=cx10', '']); soll(s == 400 and 'noch nicht geladen' in t, 'aus: Rückweg der Goggles offen', s, t)
    # Installation ab BETAFPV
    g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(500); soll(g.is_hidden('#left-beta') and g.is_visible('#p1-note'), 'aus: P1 ohne Beta-Schild, Hinweis zu den Herstellerdateien da')
    ver = [x[1] for x in g.evaluate(OPT, 'p1v-ver')]; soll(len(ver) == 1 and '1.12.6' in ver[0] and 'Beta' not in ver[0], 'aus: nur das fertige Release', ver); soll('externem Strom' in g.inner_text('#box-p1v'), 'aus: Hinweis auf externen Strom')
    usb(STOCK); GEHOLT.clear(); klick(g, 'p1v'); g.wait_for_selector('#ask-yes', state='visible', timeout=120000); f = frage(g)
    soll('class="beta"' not in f and 'Brick' not in f and 'eigenes Risiko' not in f and g.text_content('#ask-yes') == 'PandoraOS installieren', 'aus: Frage ohne Beta- und Brick-Warnung', f)
    soll(all(x in f for x in ('nicht abziehen', '2.0.8 oder 2.1.4', 'Nicht für die VR04-Brillen', 'USB-Treiber')), 'aus: Strom, Version, VR04 und Treiber bleiben in der Frage', f)
    g.click('#ask-yes'); t = warte_ende(g, 'p1v'); s = g.evaluate('S_'); soll(t.startswith('✔ PandoraOS ist installiert') and len(s) == 1 and s[0].startswith('GESCHRIEBEN fpvos-p1-gnd vrx PandoraOS '), 'aus: Installation ab BETAFPV bis zum Ende', t, s)
    soll('--board p1-gnd' in open(T + '/helfer.log').read() and 'p1' in GEHOLT and 'fpvos-p1-hd-vrx-2026.11.beta1.fwu' in GEHOLT, 'aus: Paket aus dem Release, Grunddatei von fpvOS', GEHOLT)
    # Update und Rückweg
    g.evaluate('S_.length = 0'); klick(g, 'p1v'); g.wait_for_selector('#ask-yes', state='visible'); g.click('#ask-yes'); g.wait_for_timeout(500); t = warte_ende(g, 'p1v'); s = g.evaluate('S_'); soll(t.startswith('✔ PandoraOS ist installiert') and len(s) == 1, 'aus: Update', t, s)
    for name, was in (('ab PandoraOS', FPVOS), ('ab BETAFPV', STOCK)):
        usb(was); g.evaluate('S_.length = 0'); klick(g, 'p1v', 'stock'); g.wait_for_selector('#ask-yes', state='visible'); soll(g.text_content('#ask-yes') == 'Umschalten', f'Rückweg {name}: Frage'); g.click('#ask-yes'); g.wait_for_timeout(500); t = warte_ende(g, 'p1v'); s = g.evaluate('S_')
        soll(t.startswith('✔ Das Gerät startet jetzt die BETAFPV') and len(s) == 1 and 'stock' in s[0], f'Rückweg {name}', t, s)
    # ein anderes Gerät
    for name, was in (('P1 Air Unit mit BETAFPV', LUFT), ('P1 Air Unit mit fpvOS', FPVOS.replace('GND', 'AIR')), ('P1 AIO mit fpvOS', FPVOS.replace('GND', 'AIO'))):
        usb(was); g.evaluate('S_.length = 0'); klick(g, 'p1v'); g.wait_for_timeout(500); t = warte_ende(g, 'p1v'); soll(t.startswith('✖') and 'noch Beta' in t and 'Es wurde nichts verändert' in t and not g.evaluate('S_') and not g.is_visible('#ask-yes'), f'aus: {name} statt P1 HD VRX', t)
    usb(FPVOS); g.unroute('**/api/p1/unit'); g.route('**/api/p1/unit', lambda r: r.fulfill(status=400, body=json.dumps({'error': 'Das ist eine VR04 HD Pro. PandoraOS für dieses Gerät ist noch Beta: unter „Weitere Optionen“ die „Beta-Versionen“ einschalten.'}), content_type='application/json'))
    klick(g, 'p1v'); g.wait_for_selector('#ask-yes', state='visible'); g.click('#ask-yes'); g.wait_for_timeout(500); t = warte_ende(g, 'p1v'); soll(t.startswith('✖ Das ist eine VR04 HD Pro.') and not g.evaluate('S_'), 'aus: VR04 statt P1 HD VRX, nichts geschrieben', t, g.evaluate('S_'))
    g.set_input_files('#p1v-file', files=[{'name': 'PandoraOS-9-P1-HD-VRX.fwu', 'mimeType': 'application/octet-stream', 'buffer': open(VR04, 'rb').read()}]); g.wait_for_timeout(2500); t = g.inner_text('#p1v-status'); soll('nicht für BETAFPV P1 HD VRX' in t, 'aus: Datei der VR04 abgelehnt', t); g.close()
    # Sprachen: Auswahl, Hinweise und Frage ohne deutsche Reste
    usb(FPVOS)
    for lang in ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'):
        g = p.seite(lang); l = g.evaluate(OPT, 'vrx-model'); g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(300); t = g.inner_text('#box-p1v') + g.inner_text('#p1-note'); klick(g, 'p1v'); g.wait_for_selector('#ask-yes', state='visible', timeout=60000); t += g.text_content('#ask-yes') + frage(g)
        soll([x[0] for x in l] == LINKS and not any(re.search(r'B[EÊ]TA(?!FPV)', x[1], re.I) for x in l) and 'class="beta"' not in t and (lang == 'de' or not re.search(r'\b(Gerät|nicht|installieren|wird|und|der)\b', re.sub('<[^>]+>', ' ', t))), f'Sprache {lang}', l, t[:1500]); g.click('#ask-no'); g.close()
    p.ende()

def umschalten():
    usb(AUS); p = Patcher(rel('v1.12.7-beta1', True, 'p1'), rel('v1.12.6', False, *ALLE)); g = p.seite()
    for runde in (1, 2):
        schalter(g, True); l, r = g.evaluate(OPT, 'vrx-model'), g.evaluate(OPT, 'air-model'); da = [x[0] for x in l + r]
        soll(all(k in da for k in ('pro', 'cx10', 'p1v', 'ascent') + BETA), f'an ({runde}): alle Geräte da', da); soll(bool(re.search('BETA(?!FPV)', dict(l)['p1v'])) != FREI and all('· BETA' in dict(l + r)[k] for k in BETA), f'an ({runde}): BETA nur an den Beta-Geräten', l, r)
        g.select_option('#vrx-model', 'vr04'); soll(g.is_hidden('#left-beta'), f'an ({runde}): kein Beta-Schild an der VR04 HD'); g.select_option('#vrx-model', 'vr04p'); soll(g.is_visible('#left-beta'), f'an ({runde}): Beta-Schild an der VR04 HD Pro'); g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(300); ver = [x[1] for x in g.evaluate(OPT, 'p1v-ver')]
        soll(len(ver) == 2 and 'Vorabversion' in ver[0] and '1.12.6' in ver[1] and g.is_hidden('#left-beta') == FREI, f'an ({runde}): Vorabversion und stabile Version zur Wahl', ver)
        for tag, warnt in (('v1.12.7-beta1', True), ('v1.12.6', False)):
            usb(FPVOS); g.select_option('#p1v-ver', tag); klick(g, 'p1v'); g.wait_for_selector('#ask-yes', state='visible', timeout=60000); f = frage(g); soll(('⚠ Vorabversion' in f) == warnt and 'Brick' not in f if FREI else 'class="beta"' in f and 'Brick' in f, f'an ({runde}): {tag} ' + (f'{"mit" if warnt else "ohne"} Warnung vor der Vorabversion' if FREI else 'mit der Warnung für Beta-Geräte'), f); g.click('#ask-no'); g.wait_for_timeout(500)
        g.select_option('#p1v-ver', 'v1.12.7-beta1'); usb(AUS); schalter(g, False); ver = [x[1] for x in g.evaluate(OPT, 'p1v-ver')]; soll(g.input_value('#vrx-model') == 'p1v' and len(ver) == 1 and '1.12.6' in ver[0] if FREI else g.input_value('#vrx-model') == 'pro', f'wieder aus ({runde}): ' + ('P1 bleibt gewählt, nur das fertige Release' if FREI else 'P1 fällt auf den VRX Pro zurück'), ver)
        schalter(g, True); g.select_option('#vrx-model', 'avrx'); g.select_option('#air-model', 'p1o'); schalter(g, False); soll(g.input_value('#vrx-model') == 'pro' and g.input_value('#air-model') == 'ascent' and [x[0] for x in g.evaluate(OPT, 'vrx-model')] == LINKS, f'wieder aus ({runde}): ein Beta-Gerät fällt auf VRX Pro und Ascent Lite zurück')
    g.close(); p.ende()

def brille():
    """Ascent Goggles: nur prüfen und der Rückweg; kein Paket, auch nicht das veröffentlichte der Beta 1 und kein eigenes. Der Ascent VRX daneben wie immer."""
    if "CHECK_ONLY = ['cx10'" not in open(R + '/web/freigabe.js').read(): return
    usb(AUS); p = Patcher(rel('v1.12.6-beta1', True, 'cx10', 'avrx', 'sd', 'air'), rel('v1.12.6', False, 'sd', 'air', 'avrx')); g = p.seite(); tok = {}; g.on('request', lambda r: tok.update(t=r.headers['x-token']) if 'x-token' in r.headers else None)
    schalter(g, True); g.wait_for_timeout(3000); g.evaluate('(t) => { window.TOK_ = t; }', tok['t']); auf = "document.querySelectorAll('#avrx details').forEach(d=>{d.open=true})"
    g.select_option('#vrx-model', 'cx10'); g.wait_for_timeout(400); g.evaluate(auf); GEHOLT.clear(); GEB = 'gibt es in dieser Version nur die Prüfung'
    soll(GEB in g.inner_text('#cx10-lock') and g.is_visible('#cx10-check') and g.is_visible('#vrx-stock') and not any(g.is_visible(x) for x in ('#vrx-go', '#vrx-own', '#vrx-ver', '#cx10-intro', '#cx10-warn')), 'Ascent Goggles: nur prüfen und zurück, kein Einbau', g.inner_text('#avrx'))
    for w, k in (('/api/p1/build', '{"board":"cx10","tag":"v1.12.6-beta1"}'), ('/api/p1/build', '{"board":"cx10","file":"PandoraOS-1.12.6-beta1-AscentGoggles.pandora-p1"}'), ('/api/upload?what=p1&board=cx10&name=x.pandora-p1', 'x'), ('/api/p1/firmware?board=cx10', '')):
        s, t = g.evaluate(API, [w, k]); soll(s == 400 and GEB in t, f'Ascent Goggles: {w} an der Seite vorbei abgelehnt', s, t)
    for n in ('PandoraOS-1.12.6-beta1-AscentGoggles.pandora-p1', 'x.fwu'):
        g.evaluate("document.getElementById('vrx-status').textContent=''"); g.set_input_files('#vrx-file', files=[{'name': n, 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(500); t = g.inner_text('#vrx-status'); soll(t.startswith('✖') and GEB in t, f'Ascent Goggles: eigene Datei {n} abgelehnt', t)
    g.evaluate("document.getElementById('vrx-status').textContent='';document.getElementById('vrx-go').click()"); g.wait_for_timeout(500); t = g.inner_text('#vrx-status'); soll(t.startswith('✖') and GEB in t and not g.evaluate('S_') and not GEHOLT, 'Ascent Goggles: Klick auf den versteckten Knopf abgelehnt, nichts geholt', t, GEHOLT)
    g.select_option('#vrx-model', 'avrx'); g.wait_for_timeout(400); soll(all(g.is_visible(x) for x in ('#vrx-go', '#vrx-own', '#vrx-ver', '#vrx-stock')) and not g.is_visible('#cx10-lock') and not g.is_visible('#cx10-check') and len(g.evaluate(OPT, 'vrx-ver')) == 1, 'Ascent VRX: Einbau wie immer', g.evaluate(OPT, 'vrx-ver')); g.close()
    for lang in ('en', 'es', 'fr', 'it', 'ja', 'zh'):
        g = p.seite(lang)
        if g.is_hidden('#beta-badge'): schalter(g, True)
        g.select_option('#vrx-model', 'cx10'); g.wait_for_timeout(300); t = g.inner_text('#cx10-lock'); g.set_input_files('#vrx-file', files=[{'name': 'x.fwu', 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(300); t += g.inner_text('#vrx-status')
        soll(len(t) > 100 and not re.search(r'\b(Brille|nicht|nur|wird|und|der|Prüfung)\b', t), f'Ascent Goggles: Hinweis auf {lang}', t); BILDER_ and g.locator('#avrx').screenshot(path=f'{BILDER_}/brille-{lang}.png'); g.close()
    p.ende()

def aio():
    """P1 AIO: kein Einbau auf keinem Weg, auch nicht das veröffentlichte Paket der 1.12.5 Beta 2; der Rückweg geht. Die P1 Air Unit daneben wie immer."""
    if "'p1-aio'" not in re.search(r'^export const CHECK_ONLY = .*', open(R + '/web/freigabe.js').read(), re.M)[0]: return
    AIO = FPVOS.replace('GND', 'AIO'); usb(AIO); p = Patcher(rel('v1.12.5-beta2', True, 'aio', 'p1air', 'sd', 'air'), rel('v1.12.4', False, 'sd', 'air')); g = p.seite(); tok = {}; g.on('request', lambda r: tok.update(t=r.headers['x-token']) if 'x-token' in r.headers else None)
    schalter(g, True); g.wait_for_timeout(3000); g.evaluate('(t) => { window.TOK_ = t; }', tok['t']); GEB = 'mit dieser Version nicht installieren'; GEHOLT.clear()
    g.select_option('#air-model', 'p1o'); g.wait_for_timeout(400); g.evaluate("document.querySelectorAll('#box-p1o details').forEach(d=>{d.open=true})")
    soll(GEB in g.inner_text('#box-p1o') and all(g.is_disabled(f'#p1o-{x}') for x in ('go', 'own', 'ver')) and g.is_enabled('#p1o-stock') and g.is_visible('#p1o-stock'), 'P1 AIO: Einbau gesperrt, Rückweg offen', g.inner_text('#box-p1o')); BILDER_ and g.locator('#box-p1o').screenshot(path=f'{BILDER_}/aio-de.png')
    for w, k in (('/api/p1/build', '{"board":"p1-aio","tag":"v1.12.5-beta2"}'), ('/api/upload?what=p1&board=p1-aio&name=x.pandora-p1', 'x'), ('/api/p1/firmware?board=p1-aio', ''), ('/api/p1/aio/install', '{}'), ('/api/p1/aio/select', '{}')):
        s, t = g.evaluate(API, [w, k]); soll(s == 400 and GEB in t, f'P1 AIO: {w} an der Seite vorbei abgelehnt', s, t)
    for n in ('PandoraOS-1.12.5-beta2-P1-AIO.pandora-p1', 'x.fwu'):
        g.evaluate("document.getElementById('p1o-status').textContent=''"); g.set_input_files('#p1o-file', files=[{'name': n, 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(500); t = g.inner_text('#p1o-status'); soll(t.startswith('✖') and GEB in t, f'P1 AIO: eigene Datei {n} abgelehnt', t)
    g.evaluate("document.getElementById('p1o-status').textContent='';const b=document.getElementById('p1o-go');b.disabled=false;b.click()"); g.wait_for_timeout(500); t = g.inner_text('#p1o-status'); soll(t.startswith('✖') and GEB in t and not g.evaluate('S_') and not GEHOLT and not g.is_visible('#ask-yes'), 'P1 AIO: Klick auf den gesperrten Knopf abgelehnt, nichts geholt', t, GEHOLT)
    g.evaluate('S_.length = 0; window.AIO_ = true'); klick(g, 'p1o', 'stock'); g.wait_for_selector('#ask-yes', state='visible'); g.click('#ask-yes'); g.wait_for_timeout(500); t = warte_ende(g, 'p1o'); s = g.evaluate('S_'); soll(t.startswith('✔ Das Gerät startet jetzt die BETAFPV') and len(s) == 1 and 'stock' in s[0], 'P1 AIO: Rückweg aus PandoraOS geht', t, s)
    s, t = g.evaluate(API, ['/api/p1/aio/rescue', '{}']); soll(GEB not in t, 'P1 AIO: Rettung aus dem Lademodus nicht gesperrt', s, t)
    g.select_option('#air-model', 'p1a'); g.wait_for_timeout(400); soll(GEB not in g.inner_text('#box-p1a') and all(g.is_enabled(f'#p1a-{x}') for x in ('go', 'ver', 'stock')) and len(g.evaluate(OPT, 'p1a-ver')) == 1, 'P1 Air Unit: Einbau wie immer', g.evaluate(OPT, 'p1a-ver')); g.close()
    for lang in ('en', 'es', 'fr', 'it', 'ja', 'zh'):
        g = p.seite(lang)
        if g.is_hidden('#beta-badge'): schalter(g, True)
        g.select_option('#air-model', 'p1o'); g.wait_for_timeout(300); t = g.inner_text('#box-p1o .beta'); BILDER_ and g.locator('#box-p1o').screenshot(path=f'{BILDER_}/aio-{lang}.png')
        soll(len(t) > 60 and not re.search(r'\b(Gerät|nicht|gesperrt|wird|und|der|wieder)\b', t), f'P1 AIO: Hinweis auf {lang}', t); g.close()
    p.ende()

# Endung des Pakets: Feld auf der Seite, Name in rel(), Platine, Kennung, noch nie auf einem echten Gerät (eigene Warnung mit Häkchen zuerst), Zwischenschritt vor dem Paket.
# Steht hier fest und wird nicht aus p1.js gelesen: verschwindet dort die Warnung oder der Zwischenschritt, fällt der Test durch.
EIGENE = {'P1-HD-VRX': ('p1v', 'p1', 'p1-gnd', 'vrx', False, False), 'VR04-HD': ('vr04', 'vr04', 'vr04', 'goggles', False, False), 'VR04-HD-Pro': ('vr04p', 'vr04p', 'vr04-pro', 'goggles-pro', True, True)}
NAME = re.compile(r'PandoraOS-(.+?)-(P1-HD-VRX|VR04-HD-Pro|VR04-HD)\.pandora-p1$')
def eigene():
    """Die Tester vor der Veröffentlichung: auf GitHub ist noch 1.12.5 das fertige Release, das Paket kommt als eigene Datei. Von 1.13-t6 auf dieses Paket und zurück."""
    art = NAME.search(PAKET)[2]; k, rn, platine, kennung, nie, bruecke = EIGENE[art]; DATEI[rn] = P
    if NAME.search(ANDERES)[2] != art: soll(False, 'eigene: beide Pakete für dasselbe Gerät', PAKET, ANDERES); return
    usb(FPVOS); p = Patcher(rel('v1.12.6-beta1', True, rn, 'sd', 'air'), rel('v1.12.5', False, 'sd', 'air')); g = p.seite('en')
    if f"\n  '{platine}'," not in open(R + '/web/freigabe.js').read(): schalter(g, True)
    g.select_option('#vrx-model', k); g.wait_for_timeout(500)
    for name, datei in (('dieses Paket', PAKET), ('Testbau', ANDERES), ('wieder dieses Paket', PAKET)):
        if not os.path.exists(datei): soll(False, f'eigene Datei: {datei} fehlt'); continue
        g.evaluate('S_.length = 0'); GEHOLT.clear(); g.evaluate("(k) => document.getElementById(k + '-own').closest('details')?.setAttribute('open','')", k); soll(g.is_visible(f'#{k}-own'), f'eigene Datei, {name}: Knopf da ({g.inner_text(f"#{k}-own").strip()})')
        g.set_input_files(f'#{k}-file', datei); g.wait_for_timeout(1500); klick(g, k)
        if nie:  # erst die Warnung: ohne Häkchen gesperrt, und bis zum Ja wird nichts geschrieben (die Grunddatei von fpvOS holt schon die Wahl der Datei)
            g.wait_for_selector('#ask-yes', state='visible', timeout=10000); f = frage(g); zu = g.is_disabled('#ask-yes'); g.click(f'#{k}-ok'); auf = g.is_enabled('#ask-yes'); g.click(f'#{k}-ok'); wieder = g.is_disabled('#ask-yes')
            soll('class="beta"' in f and 'brick' in f and 'Never tried on a real device' in f, f'eigene Datei, {name}: Warnung „noch nie ausprobiert“ zuerst', f)
            soll(zu and auf and wieder and not g.evaluate('S_') and g.inner_text(f'#{k}-status').strip() == 'Waiting for your answer', f'eigene Datei, {name}: Weiter nur mit Häkchen, vorher nichts geschrieben', zu, auf, wieder, g.evaluate('S_'), g.inner_text(f'#{k}-status'))
            g.check(f'#{k}-ok'); g.click('#ask-yes')
        try: g.wait_for_selector('#ask-yes', state='visible', timeout=120000)
        except Exception: soll(False, f'eigene Datei, {name}: Frage kommt', g.inner_text(f'#{k}-status')); continue
        v = NAME.search(datei)[1]; f = frage(g); soll(v in f, f'eigene Datei, {name}: die Frage nennt {v}', f)
        g.click('#ask-yes'); g.wait_for_timeout(500); t = warte_ende(g, k); s = g.evaluate('S_')
        soll(t.startswith('✔') and len(s) == 1 + bruecke and all(x.startswith(f'GESCHRIEBEN fpvos-p1-gnd {kennung} ') for x in s) and v in s[-1] and 'bridge' not in s[-1] and (not bruecke or 'PandoraOS bridge' in s[0]) and not {rn, 'x'} & set(GEHOLT),
             f'eigene Datei, {name}: {v} geschrieben{", vorher der Zwischenschritt" if bruecke else ""}, nichts von GitHub', t, s, GEHOLT)
    g.close(); p.ende()

def ohne_paket():
    if not FREI: return
    usb(STOCK); p = Patcher(rel('v1.12.6-beta1', True, 'p1', 'sd', 'air'), rel('v1.12.5', False, 'sd', 'air')); g = p.seite()
    if 'p1v' in [x[0] for x in g.evaluate(OPT, 'vrx-model')]:
        g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(500); t = g.inner_text('#p1v-fw'); GEHOLT.clear(); klick(g, 'p1v'); u = warte_ende(g, 'p1v', 15)
        soll('fertigen Release (1.12.5)' in t and 'noch nicht dabei' in t, 'Release ohne P1-Paket: steht bei der Firmware', t); soll(u.startswith('✖ Im neuesten fertigen Release (1.12.5)') and 'p1' not in GEHOLT and not g.is_visible('#ask-yes'), 'Release ohne P1-Paket: Knopf sagt es, keine Vorabversion geholt', u, GEHOLT)
        g.close(); g = p.seite('en'); g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(500); t = g.inner_text('#p1v-fw'); soll('latest finished release (1.12.5)' in t, 'Release ohne P1-Paket: Englisch', t)
    else: soll(False, 'Release ohne P1-Paket: P1 nicht wählbar')
    g.close(); p.ende()

def weiter():
    """1.12.7 trägt die Pakete der 1.12.6 weiter: Die Liste nennt beide Nummern, 1.12.6 steht nicht doppelt da, und 1.12.5 bleibt als Rückweg."""
    usb(FPVOS); p = Patcher(rel('v1.12.7', False, *ALLE, v='1.12.6'), rel('v1.12.6', False, *ALLE), rel('v1.12.6-beta1', True, 'sd', 'air', 'p1'), rel('v1.12.5', False, 'sd', 'air')); DOPPELT = '1.12.6 (v1.12.7)'
    for lang in ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'):
        g = p.seite(lang)
        if lang == 'de':
            ver = [x[1] for x in g.evaluate(OPT, 'sd-ver')]; soll([x.split(' · ')[0] for x in ver] == [DOPPELT], 'weiter, aus: VRX Pro', ver)
            if FREI: g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(300); ver = [x[1] for x in g.evaluate(OPT, 'p1v-ver')]; soll([x.split(' · ')[0] for x in ver] == [DOPPELT], 'weiter, aus: P1', ver)
        if g.is_hidden('#beta-badge'): schalter(g, True)
        ver = [x[1] for x in g.evaluate(OPT, 'sd-ver')]; soll([x.split(' · ')[0] for x in ver] == [DOPPELT, '1.12.6 Beta 1', '1.12.5'] and (lang == 'de' or 'stabil' not in ver[0] or lang in ('es', 'it')), f'weiter, an ({lang}): VRX Pro mit Rückweg', ver)
        g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(300); ver = [x[1] for x in g.evaluate(OPT, 'p1v-ver')]; soll([x.split(' · ')[0] for x in ver] == [DOPPELT], f'weiter, an ({lang}): P1 (keine fertige darunter, also auch keine alte Beta)', ver)
        g.close()
    g = p.seite(); g.select_option('#vrx-model', 'p1v'); g.wait_for_timeout(300); klick(g, 'p1v'); g.wait_for_selector('#ask-yes', state='visible', timeout=60000); f = frage(g); g.click('#ask-yes'); g.wait_for_timeout(500); t = warte_ende(g, 'p1v'); s = g.evaluate('S_')
    soll('1.12.7' not in f and t.startswith('✔') and len(s) == 1 and 'PandoraOS 1.12.6' in s[0], 'weiter: Installation, Frage und Paket nennen 1.12.6', f, t, s); g.close(); p.ende()

def lite():
    usb(AUS); p = Patcher(rel('v1.12.6', False, *ALLE)); g = None; Z = {}
    def stand(r):
        o = r.fetch(); j = o.json(); j['air'] = {'from': 'github', 'tag': 'v1.12.6', 'name': 'Air'}; r.fulfill(response=o, body=json.dumps(j))
    J = lambda o: (lambda r: r.fulfill(body=json.dumps(o), content_type='application/json'))
    g = p.seite(lite=True, route=[('**/api/state', stand), ('**/api/air/check', J({'ok': True, 'app': 'PandoraOS Air 1.14', 'md5': 'x', 'checks': []})), ('**/api/air/file', lambda r: r.fulfill(body=b'x', headers={'X-File-Name': 'Ascent_H_Sky_18_21_10.img'})), ('**/api/writing*', J({'writing': {}}))])
    g.evaluate("G_ = 'lite'"); g.wait_for_timeout(1500); g.click('#connect'); g.wait_for_timeout(6000); t = g.inner_text('#air-status')
    if not g.is_enabled('#air-go'): soll(False, 'Ascent Lite: Patchen frei', t); g.close(); p.ende(); return
    g.click('#air-go')
    try: g.wait_for_selector('#ask-yes', state='visible', timeout=5000)
    except Exception: soll(False, 'Ascent Lite: Frage kommt', g.inner_text('#air-status')); g.close(); p.ende(); return
    f = frage(g); soll('Caddx Ascent Lite<' in f and 'BETA' not in f and 'Brick' not in f and 'nicht abziehen' in f, 'Ascent Lite ohne Plus: Frage ohne Beta-Warnung', f); g.click('#ask-yes'); g.wait_for_timeout(1500); s = g.evaluate('S_'); soll(any(x.startswith('GESCHRIEBEN ascent-air') for x in s), 'Ascent Lite: wird geschrieben', s); g.close(); p.ende()

try:
    with sync_playwright() as w:
        b = w.chromium.launch(channel='chromium', args=['--mute-audio'])
        print('Fassung:', 'P1 freigegeben' if FREI else 'P1 Beta', flush=True)
        for f in (aus, umschalten, brille, aio, eigene, ohne_paket, weiter, lite):
            if os.environ.get('NUR') and f.__name__ not in os.environ['NUR'].split(','): continue  # NUR=brille,aio: nur diese Teile
            try: f()
            except Exception as e: soll(False, f.__name__, repr(e)[:600])
        b.close()
finally:
    subprocess.run(['pkill', '-f', T + '/patcher']); srv.shutdown(); shutil.rmtree(T, ignore_errors=True)
print('BESTANDEN' if not bad else f'NICHT BESTANDEN: {bad}'); sys.exit(bool(bad))
