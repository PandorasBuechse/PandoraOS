#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_abriss.py [FILTER] - Die Verbindung geht weg: vor, während und nach jeder Frage und in jedem Schritt, bei Brille, VRX, Air Unit,
Nexus und P1, auf der echten Seite im Chromium ohne Fenster. Immer muss die Seite mit einer Meldung enden, die Knöpfe freigeben, das Gerät als
getrennt zeigen, kein altes ✔ stehen lassen und beim nächsten Mal wieder gehen. Geschrieben wird nichts Echtes (flasher.js ist ersetzt),
„Nur prüfen“ läuft mit dem echten Code gegen pruefbrille.mjs. SEITE=ORDNER prüft eine andere Fassung (Ordner mit web/)."""
import functools, http.server, json, os, sys, threading, time
from playwright.sync_api import sync_playwright
B = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W = os.environ.get('SEITE', B) + '/web'; FILTER = sys.argv[1] if len(sys.argv) > 1 else ''
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
Z = {'version': '1.13-test1', 'beta': True, 'release': {'tag': 'v1.12.0'}, 'options': {k: [{'tag': 'v1.12.0', 'file': 'PandoraOS-Air-1.14.x', 'size': 1}] for k in ('sd', 'air', 'nexus')} | {'avrx': [], 'cx10': []},
     'air': {'from': 'file', 'name': 'x', 'path': 'x'}, 'writing': {}, 'job': {'finished': True, 'kind': 'download', 'text': 'x'}}
API = {'/api/disks': [], '/api/air/check': {'ok': True, 'app': 'PandoraOS Air 1.14', 'md5': '', 'checks': []}, '/api/nexus/check': {'ok': True, 'app': 'PandoraOS Air 1.14', 'md5': '', 'checks': []},
       '/api/p1/detect': {'state': 'fpvos', 'sure': True}, '/api/p1/unit': {'sure': False}, '/api/state': Z}
F = open(W + '/fpvos/flasher.js').read()
for n in ('flashFirmware', 'prepareFirmware', 'evaluateSelection'):
    assert f'function {n}(' in F, n
    for a in ('', 'async '): F = F.replace(f'export {a}function {n}(', f'{a}function echt_{n}(')
F += """
export const evaluateSelection = () => ({ canFlash: true, issues: [] });
export const prepareFirmware = async (file) => ({ file, name: file.name, bytes: new Uint8Array(1), md5: '', parsed: { kind: 0, versionText: 'PandoraOS Test', version: [18, 21, 18], remoteName: 'Ascent_H_Sky_18_21_18.img', boardName: 'x', errors: [], warnings: [], sections: [], ...BILD, profileId: /img$/.test(file.name) ? BILD.img : BILD.profileId } });
// wie das echte: Geht es schief, ist die Verbindung danach zu
export async function flashFirmware(session, ...a) { try { return await flash(session, ...a); } catch (e) { await session.link.close(); throw e; } }
async function flash(session, profile, image, { progress }) {
  for (const [stage, frac] of [['clean', 0.1], ['upload', 0.5], ['upload', 0.9], ['install', 0.95]]) { progress({ stage, frac, text: stage }); if (window.SCHNITT_FLASH === frac) weg(); await session.deviceInfo({ timeoutMs: 6000 }); }
  if (G.d?.nach) Object.assign(G.d, G.d.nach);
  G.neu('caddx'); await session.link.closed; session.reset(); await session.link.reopen({ timeoutMs: 20000, acceptDevice: async () => { session.reset(); session.attach(session.link); return !!await session.deviceInfo({ timeoutMs: 3000 }); } });
  session.attach(session.link); progress({ stage: 'done', frac: 1, text: 'done' }); return session.deviceInfo({ timeoutMs: 3000 });
}
"""
R = """
export const VRX_STOCK_ROOTS = {};
export async function unitStockRoot(session) { await session.deviceInfo({ timeoutMs: 6000 }); return 'a'.repeat(64); }
export async function vrxStockRestore() { window.MAL = (window.MAL ?? 0) + 1; return { fingerprint: (window.FALSCH && MAL === 1 ? 'b' : 'a').repeat(64), version: '18.21.10', bundle: new Uint8Array(1) }; }
"""
INIT = """(() => {
  // schnellere Uhr: TEMPO-mal; Fristen von Minuten dauern dann Sekunden
  const echt = Date.now.bind(Date), st = window.setTimeout.bind(window); let v = echt(), l = v; window.TEMPO = 1;
  Date.now = () => { const n = echt(); v += (n - l) * TEMPO; l = n; return v; }; window.setTimeout = (f, t = 0, ...a) => st(f, t > 100 ? t / TEMPO : t, ...a);
  window.HOER = []; Object.defineProperty(navigator, 'serial', { configurable: true, value: { getPorts: async () => (window.G?.port ? [G.port] : []), addEventListener(n, f) { if (n === 'disconnect') HOER.push(f); },
    requestPort: async () => { window.WAHL = (window.WAHL || 0) + 1; window.OFFEN = true; try { for (let i = 0; !window.WAHL_ZU && i < 100; i++) { if (G.port) return G.port; await new Promise((r) => st(r, 20)); } throw new DOMException('No port selected by the user.', 'NotFoundError'); } finally { window.OFFEN = false; } } } });
  // Abriss: art 'weg' bleibt weg, 'kurz' ist gleich wieder da, 'still' sagt niemandem etwas; bei beiden ersten meldet es auch der Browser
  window.weg = (art = window.ART) => { const p = G.port; if (!p) return; window.WEG = true;
    if (art === 'still') { p.tot = true; G.an('aus'); p.g = { FrameParser: p.g.FrameParser, antwort() { throw new Error('The device has been lost.'); } }; return; }
    G.was = 'aus'; G.port = null; p.weg(); HOER.forEach((f) => f({ target: p })); if (art === 'kurz') st(() => G.an('caddx'), 60); };
  const holen = window.fetch.bind(window); window.fetch = async (u, ...a) => { if (window.SCHNITT_API && String(u).includes(SCHNITT_API)) { window.SCHNITT_API = ''; weg(); } return holen(u, ...a); };
})();"""
GERAET = """async ([d]) => {
  const m = await import('/pruefbrille.mjs'), a = await import('/fpvos/transports/ascent.js');
  const enc = (o) => a.encodeFrame(o.cmd === a.CMD.STOCK_ROOT ? { ...o, cmd: 0 } : o);
  window.G = new m.Pruefbrille({ ...a, encodeFrame: enc }); window.BEFEHL = 0;
  if (d) {
    G.d = d;
    const t = (s, n) => { const b = new Uint8Array(n); b.set(new TextEncoder().encode(s)); return b; }, alt = G.info.bind(G);
    G.info = () => { const b = alt(); for (const [o, s, n] of [[4, d.sdk ?? 'sdk', 32], [36, d.name, 32], [68, d.tree ?? '', 32], [104, d.fw ?? '', 64], [168, d.sn, 32], [200, d.hw, 32], [236, d.detail ?? 'OK', 64]]) b.set(t(s, n), o); return b; };
    const an = G.an.bind(G); G.an = (w) => { an(w); if (G.port) G.port.i = { usbVendorId: d.usb[0], usbProductId: d.usb[1] }; }; G.an('caddx');
  }
  const antw = G.antwort.bind(G); G.antwort = (f) => { const k = ++window.BEFEHL; if (window.SCHNITT_CMD === k) { weg(); return new Uint8Array(0); } const r = antw(f); if (window.SCHNITT_NACH === k) setTimeout(() => weg(), 3); return r; };
}"""
AVRX = dict(name='Ascent_VRX', fw='Ascent_G_Gnd_18_21_10', sn='AB12345', hw='FPV-Ascent-Gnd-485-V1.0-1.0', usb=[0x1d75, 0x0101])
AVRX_P = dict(name='fpvOS updater', fw='x', sn='fpvos-ar9311', hw='Gnd485', sdk='PandoraOS 1.12', detail='normal mode', usb=[0x1d6b, 0x0104])
CX10_P = AVRX_P | dict(sn='fpvos-ascent-f401', hw='Gnd401')
AIR = dict(name='Ascent_Lite+', fw='Ascent_H_Sky_18_21_10', sn='1_AB12345', hw='FPV-Ascent-Sky-472-V1.0-1.0', usb=[0x1d76, 0x0101], nach=dict(sdk='PandoraOS Air 1.14', detail='normal mode'))
AIR_P = AIR | dict(sdk='PandoraOS Air 1.14', detail='normal mode'); AIR_B = AIR | dict(sdk='2026.11.beta1', detail='normal mode')
NEX = AIR | dict(name='Ascent_Nexus_X5', hw='FPV-Ascent-Sky-X5A-V1.3-1.0', fw='Ascent_H_Sky_18_21_18', sdk='PandoraOS Air 1.14', detail='normal mode')
VR04 = dict(name='fpvOS updater', fw='x', sn='fpvos-p1-gnd', hw='P1_GND', tree='x', sdk='PandoraOS 1.12', detail='normal mode', usb=[0x1d6b, 0x0104])
VRXB = {'profileId': 'fpvos-ar9311', 'img': 'ascent-vrx'}; VR = ('#vrx-model', 'vrx', '#vrx-unit', '#vrx-connect'); AI = ('#air-model', 'air', '#unit', '#connect'); NE = ('#air-model', 'nexus', '#nexus-unit', '#nexus-connect')
# Ablauf: Seite, Modell, Gerät, Bild, eigene Datei in, Knopf, Zahl der Fragen, Programmaufrufe, bei denen es reißen soll, Schritte des Schreibens, sonst
AB = {
    'prüfen': (VR, 'cx10', None, {}, None, '#cx10-check', 1, (), (), {}),
    'cx10 einbauen': (VR, 'cx10', None, {'profileId': 'fpvos-f401', 'img': 'ascent-goggles'}, '#vrx-file', '#vrx-go', 2, ('/api/writing',), (0.1, 0.9), {}),
    'cx10 zurück': (VR, 'cx10', CX10_P, {'profileId': 'fpvos-f401', 'img': 'ascent-goggles'}, None, '#vrx-stock', 2, ('/api/caddx/vrx', '/api/vrx/caddx-file'), (0.1, 0.9), {}),
    'vrx einbauen': (VR, 'avrx', AVRX, VRXB, '#vrx-file', '#vrx-go', 1, ('/api/writing',), (0.1, 0.5, 0.9, 0.95), {}),
    'vrx zurück': (VR, 'avrx', AVRX_P, VRXB, None, '#vrx-stock', 2, ('/api/caddx/vrx', '/api/state', '/api/vrx/caddx-file'), (0.1, 0.9), {}),
    'vrx andere Version': (VR, 'avrx', AVRX_P, VRXB, None, '#vrx-stock', 3, (), (), {'FALSCH': True}),
    'air einbauen': (AI, 'ascent', AIR, {'profileId': 'ascent-air'}, '#air-file', '#air-go', 1, ('/api/writing',), (0.1, 0.5, 0.9, 0.95), {}),
    'air umschalten': (AI, 'ascent', AIR_B, {'profileId': 'ascent-air'}, None, '#stock', 1, (), (), {}),
    'air zurück': (AI, 'ascent', AIR_P, {'profileId': 'ascent-air'}, None, '#stock', 2, ('/api/caddx/air', '/api/air/check', '/api/air/file'), (0.1, 0.9), {}),
    'nexus einbauen': (NE, 'nexus', NEX, {'profileId': 'ascent-nexus', 'img': 'ascent-nexus'}, None, '#nexus-go', 1, ('/api/nexus/build', '/api/nexus/check', '/api/writing'), (0.1, 0.9), {}),
    'nexus retten': (NE, 'nexus', NEX, {'profileId': 'ascent-nexus', 'img': 'ascent-nexus'}, None, '#nexus-rescue', 1, ('/api/nexus/build', '/api/nexus/firmware'), (0.9,), {}),
    'nexus zurück': (NE, 'nexus', NEX, {'profileId': 'ascent-nexus', 'img': 'ascent-nexus'}, None, '#nexus-stock', 1, (), (), {}),
    'vr04 einbauen': (('#vrx-model', 'vr04', None, None), 'vr04', VR04, {'profileId': 'fpvos-p1-gnd', 'unit': {'id': 'goggles'}}, '#vr04-file', '#vr04-go', 2, ('/api/p1/unit',), (0.1, 0.9), {}),
}
fehl = n = 0; ALT = '✔ FRUEHERES ERGEBNIS'
def melde(fall, x, g=None):
    global fehl, n; n += 1; fehl += bool(x); print(('SCHLECHT ' if x else 'gut      ') + fall + (f': {x}' if x else ''), flush=True)
def antwort(r):
    p = '/' + r.request.url.split('/', 3)[3].split('?')[0]
    if p == '/api/writing' and r.request.post_data: r.fulfill(body='{}', content_type='application/json'); return
    if p.rsplit('/', 1)[-1] in ('file', 'firmware', 'caddx-file'): r.fulfill(body=b'x', headers={'X-File-Name': 'x.fwu' if 'p1' in p else 'x.img', 'Access-Control-Expose-Headers': '*'}); return
    r.fulfill(body=json.dumps(API.get(p, {})), content_type='application/json')
AIR = Z['options']['air']
def oeffnen(b, a):
    (sel, was, unit, con), modell, geraet, bild, datei, knopf, fragen, apis, stufen, extra = a
    Z['beta'] = modell != 'cx10'   # die Goggles gehen ohne den Beta-Schalter, die übrigen Geräte nur mit
    Z['options']['air'] = AIR if Z['beta'] else []   # ohne Schalter lädt die Seite sonst von selbst die Air-Firmware
    g = b.new_page(viewport={'width': 1280, 'height': 1400}); g.fehler = []; g.on('pageerror', lambda e: g.fehler.append(str(e))); g.a = a; g.was = was
    g.route('**/api/**', antwort); g.route('**/fpvos/flasher.js', lambda r: r.fulfill(body=F, content_type='text/javascript')); g.route('**/vrx-stock-restore.js', lambda r: r.fulfill(body=R, content_type='text/javascript'))
    g.route('**/pruefbrille.mjs', lambda r: r.fulfill(body=open(B + '/tools/pruefbrille.mjs').read(), content_type='text/javascript')); g.add_init_script(INIT)
    g.goto(f'http://127.0.0.1:{s.server_port}/?lang=en#t=x&token=x'); g.wait_for_timeout(300); g.evaluate('(x)=>{Object.assign(window,x);window.TEMPO=20}', {'BILD': bild, **extra}); g.evaluate(GERAET, [geraet])
    g.select_option(sel, modell); g.evaluate("document.querySelectorAll('details').forEach(d=>{d.open=true})"); g.wait_for_timeout(80)
    if datei: g.set_input_files(datei, files=[{'name': 'x.fwu', 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(150)
    if con: verbinden(g)
    if a is AB['cx10 einbauen']:   # der Einbau geht nur nach einer bestandenen Prüfung
        g.a = AB['prüfen']; ablauf(g); g.a = a
        if 'done' not in zustand(g)['klasse']: raise RuntimeError('Prüfung vorher: ' + zustand(g)['s'])
    return g
def verbinden(g):
    con = g.a[0][3]; g.click(con); g.wait_for_function('(c)=>document.querySelector(c).textContent==="Disconnect"&&!document.querySelector(c).disabled', arg=con, timeout=8000); g.wait_for_timeout(120)
def altes(g):   # ein Ergebnis von früher
    g.evaluate("([w,t])=>{const e=document.querySelector('#'+w+'-status');e.className='status done';e.innerHTML=t}", [g.was, ALT])
def zustand(g):
    return g.evaluate("""([w,k,u,c])=>({frage:document.querySelector('#ask').open,wahl:!!document.querySelector('#'+({air:'',vrx:'vrx-',nexus:'nexus-'}[w]??w+'-')+'reselect:not([hidden])'),
      fest:document.querySelector(c??k).disabled||!!window.OFFEN,s:document.querySelector('#'+w+'-status').textContent,klasse:document.querySelector('#'+w+'-status').className,unit:u?document.querySelector(u).textContent:'',con:c?document.querySelector(c).textContent:'',weg:!!window.WEG,da:!!G.port})""", [g.was, g.a[5], g.a[0][2], g.a[0][3]])
JA = "()=>{const d=document.querySelector('#ask');for(const c of d.querySelectorAll('input[type=checkbox]')){c.checked=true;c.onchange?.({target:c})}document.querySelector('#ask-yes').click()}"
def ablauf(g, schnitt=(), nein=0, klick=True, bis=45):
    """Knopf drücken, alles bejahen (nein=k: Frage k verneinen), am Schnitt reißt es; zurück: die Zahl der Fragen, oder was falsch war."""
    was, wo = (schnitt + (None, None))[:2]; k = 0; ruhe = 0; ende = time.time() + bis
    if was == 'api': g.evaluate('(x)=>{window.SCHNITT_API=x}', wo)
    if was == 'flash': g.evaluate('(x)=>{window.SCHNITT_FLASH=x}', wo)
    if was in ('cmd', 'nach_cmd'): g.evaluate('([a,x])=>{window[a]=window.BEFEHL+x}', ['SCHNITT_CMD' if was == 'cmd' else 'SCHNITT_NACH', wo])
    if klick: g.click(g.a[5], timeout=4000)
    while time.time() < ende:
        z = zustand(g)
        if z['frage']:
            ruhe = 0; k += 1
            if ALT in z['s']: return 'altes ✔ während der Frage'
            if was == 'frage' and wo == k: g.evaluate('weg()'); g.wait_for_timeout(150)
            if nein == k: g.evaluate("document.querySelector('#ask-no').click()")
            else:
                with_file = k == 2 and g.evaluate('!!window.FALSCH')
                if with_file:
                    try:
                        with g.expect_file_chooser(timeout=3000) as fc: g.click('#ask-yes')
                        if was == 'datei': g.evaluate('weg()'); g.wait_for_timeout(100)
                        fc.value.set_files(files=[{'name': 'y.img', 'mimeType': 'application/octet-stream', 'buffer': b'y'}])
                    except Exception as e: return 'Dateiwahl: ' + str(e)[:80]
                else: g.evaluate(f'()=>{{({JA})();{"weg()" if was == "antwort" and wo == k else ""}}}')
                if with_file and was == 'antwort' and wo == k: g.evaluate('weg()')
        elif z['wahl'] and z['da']: ruhe = 0; g.evaluate("(w)=>document.querySelector('#'+({air:'',vrx:'vrx-',nexus:'nexus-'}[w]??w+'-')+'reselect').click()", g.was)
        elif not z['fest']:
            ruhe += 1
            if ruhe > 5: return k
        else: ruhe = 0
        g.wait_for_timeout(50)
    return f'hängt: {zustand(g)}'
def urteil(g, k, fertig=False):
    z = zustand(g)
    if isinstance(k, str): return k + f' {g.fehler}'
    if g.fehler: return g.fehler
    if ALT in z['s'] or not z['s'].strip(): return 'Meldung: ' + (z['s'] or 'leer')
    if 'done' in z['klasse'] and not fertig: return '✔ trotz Abriss: ' + z['s']
    if 'went wrong in the patcher' in z['s'] or 'null' in z['s'] or 'undefined' in z['s']: return 'unverständlich: ' + z['s']
    if z['weg'] and not fertig and g.a[0][2] and (z['con'] != 'Connect' or 'Not connected' not in z['unit'] and 'not connected' not in z['unit']) and not z['da']: return f"gilt noch als verbunden: {z['unit']} {z['con']}"
    return None
def nochmal(g, prüfen):
    """Danach muss alles wieder gehen: Gerät an, verbinden, ganzer Durchgang."""
    g.evaluate("()=>{window.SCHNITT_API='';window.SCHNITT_FLASH=window.SCHNITT_CMD=window.SCHNITT_NACH=-1;window.WEG=false;window.WAHL_ZU=false;window.FALSCH=false;if(!G.port||G.was!=='caddx'||G.port.tot)G.an('caddx')}")
    if g.a[0][3] and g.inner_text(g.a[0][3]).strip().lower() == 'connect': verbinden(g)
    k = ablauf(g); z = zustand(g)
    if isinstance(k, str) or 'done' not in z['klasse'] or g.fehler: return f'zweiter Versuch: {k} {z["s"]} {g.fehler}'
def fall(b, name, titel, schnitt=(), art='weg', alt=True, vorher=False, nein=0, still_ok=False):
    if FILTER not in f'{name} {titel}': return
    a = AB[name]; g = None; titel = f'{name}: {titel}'
    try:
        g = oeffnen(b, a); g.evaluate('(x)=>{window.ART=x}', art)
        if vorher:
            k = ablauf(g); z = zustand(g)
            if 'done' not in z['klasse']: melde(titel, f'erste Prüfung: {k} {z["s"]}'); return
            g.evaluate("()=>{window.WEG=false}")
        n0 = g.evaluate("document.querySelector('#cx10-result').textContent.split('='.repeat(40)).filter(x=>x.trim()).length")
        if alt: altes(g)
        if schnitt[:1] == ('vor',):
            g.evaluate('weg()'); g.wait_for_timeout(200); z = zustand(g)
            if art != 'still' and a[0][3] and z['con'] != 'Connect': melde(titel, f'Abriss vor dem Klick nicht bemerkt: {z}'); return
            if g.is_disabled(a[5]): x = nochmal(g, False); melde(titel, x); return
            if schnitt[1:] == ('zu',): g.evaluate('window.WAHL_ZU=true')
            else: g.evaluate("setTimeout(()=>{if(!G.port||G.port.tot)G.an('caddx')},2000)")
            k = ablauf(g); fertig = schnitt[1:] != ('zu',); ohne = not fertig
        else:
            k = ablauf(g, schnitt, nein); fertig = not g.evaluate('!!window.WEG')
            # Befehl 1 fragt noch vor der Frage nach, ob die Brille da ist: dann verbindet die Seite neu. Nach dem Bericht (letzte zwei Befehle) ist sie ohnehin auf dem Rückweg.
            if name == 'prüfen' and schnitt[:1] == ('cmd',) and art == 'kurz' and (schnitt[1] == 1 or schnitt[1] > len(bef) - 2): fertig = True
            ohne = name == 'prüfen' and schnitt == ('cmd', 1) and art == 'weg'   # nichts zum Verbinden da: abgebrochen, kein Ergebnis
            if ohne and 'ancelled' not in zustand(g)['s']: melde(titel, zustand(g)['s']); return
        x = urteil(g, k, fertig and not nein)
        if not x and nein and 'ancelled' not in zustand(g)['s'] and (name, nein) != ('vrx andere Version', 2) and not (name.startswith('nexus') and schnitt and 'no longer connected' in zustand(g)['s']): x = 'nach „Nein“: ' + zustand(g)['s']
        if not x and schnitt and schnitt[0] not in ('vor',) and not g.evaluate('!!window.WEG'): x = 'es ist nichts abgerissen'
        text = zustand(g)['s']
        if not x and name == 'prüfen' and not nein and not ohne:
            t = g.evaluate("document.querySelector('#cx10-result').textContent.split('='.repeat(40)).filter(x=>x.trim())")
            if len(t) != n0 + 1 or not fertig and 'Result: passed' in t[0] and '– Back on the Caddx' not in t[0]: x = f'Ergebnisse: {n0} -> {len(t)}: {t[0][:200]}'
        if not x: x = nochmal(g, name == 'prüfen')
        melde(titel + (f'   [{text[:110]}]' if not x else ''), x)
    except Exception as e: melde(titel, f'{type(e).__name__}: {str(e)[:300]} {g and g.fehler}')
    finally: g and g.close()
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage'])
    # so viele Befehle hat eine ganze Prüfung
    g = oeffnen(b, AB['prüfen']); v = g.evaluate('BEFEHL'); k = ablauf(g); bef = g.evaluate('G.befehle.map(x=>x.cmd)')[v:]; melde('prüfen: ohne Abriss', urteil(g, k, True)); g.close()
    stellen = [i + 1 for i, c in enumerate(bef) if c != 0x74 or i == 0 or bef[i - 1] != 0x74 or bef[i + 1] != 0x74]; print('Befehle', len(bef), 'davon geprüft', len(stellen), flush=True)
    for vorher in (False, True):
        w = 'nach früherer Prüfung, ' if vorher else 'erste Prüfung, '; o = dict(vorher=vorher, alt=False)
        for art in ('weg', 'kurz', 'still'):
            for sch, t in ((('vor',), 'vor dem Klick'), (('frage', 1), 'bei offener Frage'), (('antwort', 1), 'gleich nach der Antwort')): fall(b, 'prüfen', f'{w}{t}, {art}', sch, art, **o)
        fall(b, 'prüfen', f'{w}vor dem Klick, dann nichts gewählt', ('vor', 'zu'), **o); fall(b, 'prüfen', f'{w}Frage verneint', nein=1, **o); fall(b, 'prüfen', f'{w}Abriss bei offener Frage und verneint', ('frage', 1), nein=1, **o)
        for i in stellen:
            for art in ('weg', 'kurz'): fall(b, 'prüfen', f'{w}bei Befehl {i} ({bef[i - 1]:#x}), {art}', ('cmd', i), art, **o)
        for i in (stellen[-3], stellen[-1]): fall(b, 'prüfen', f'{w}nach Befehl {i} ({bef[i - 1]:#x})', ('nach_cmd', i), **o)
    for name, a in AB.items():
        if name == 'prüfen' or name == 'cx10 einbauen' and "CHECK_ONLY = ['cx10'" in open(W + '/freigabe.js').read(): continue   # gesperrt
        fall(b, name, 'ohne Abriss')
        if a[0][3]:
            for art in ('weg', 'still'): fall(b, name, f'vor dem Klick, {art}', ('vor',), art)
        for i in range(1, a[6] + 1):
            fall(b, name, f'Frage {i} verneint', nein=i)
            if name == 'vr04 einbauen' and i < 2: continue   # da ist es noch nicht verbunden
            for art in ('weg', 'kurz', 'still'): fall(b, name, f'bei offener Frage {i}, {art}', ('frage', i), art)
            fall(b, name, f'gleich nach Antwort {i}', ('antwort', i)); fall(b, name, f'Abriss bei Frage {i} und verneint', ('frage', i), nein=i)
        if a[9].get('FALSCH'): fall(b, name, 'bei offener Dateiwahl', ('datei', 1))
        for x in a[7]: fall(b, name, f'bei {x}', ('api', x))
        for x in a[8]: fall(b, name, f'beim Schreiben {x}', ('flash', x))
    # Ein Fehler, an den niemand gedacht hat: Meldung, Knöpfe frei
    if not FILTER or 'unerwartet' in FILTER:
        for name in ('prüfen', 'vrx einbauen', 'vrx zurück', 'air einbauen', 'air umschalten'):
            g = oeffnen(b, AB[name]); altes(g); g.evaluate("()=>{const d=document.querySelector('#ask');d.showModal=()=>{throw new TypeError('kaputt')}}"); k = ablauf(g); z = zustand(g)
            melde(f'{name}: unerwarteter Fehler', None if k == 0 and 'went wrong in the patcher' in z['s'] and 'err' in z['klasse'] and not g.fehler else f'{k} {z} {g.fehler}'); g.close()
s.shutdown(); print(f'{n} Fälle, schlecht: {fehl}'); sys.exit(bool(fehl))
