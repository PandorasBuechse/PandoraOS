#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_trennen.py - nach einer Installation auf den Ascent VRX (Schreiben vorgetäuscht, Neustart und neue Verbindung echt): Wird das Gerät
danach ausgeschaltet, zeigt die Seite es als getrennt, ohne dass der Browser es extra meldet, und der nächste Klick verbindet neu."""
import functools, http.server, json, os, sys, threading
from playwright.sync_api import sync_playwright
B = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W = B + '/web'
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
Z = {'version': '1.13-test1', 'beta': True, 'release': {'tag': 'v1.12.0'}, 'options': {'avrx': [], 'sd': [{'tag': 'v1.12.0'}], 'air': [{'tag': 'v1.12.0'}]}, 'writing': {}}
T = open(W + '/fpvos/flasher.js').read()
for n in ('flashFirmware', 'prepareFirmware', 'evaluateSelection'):
    assert any(f'export {a}function {n}(' in T for a in ('', 'async ')), n
    for a in ('', 'async '): T = T.replace(f'export {a}function {n}(', f'{a}function echt_{n}(')
T += """
export const evaluateSelection = () => ({ canFlash: true, issues: [] });
export const prepareFirmware = async (file) => ({ file, bytes: new Uint8Array(1), md5: '', parsed: { profileId: 'fpvos-ar9311', kind: 0, versionText: 'PandoraOS Test', boardName: 'Gnd485', errors: [], warnings: [], sections: [] } });
export async function flashFirmware(session, profile) {
  G.neu('caddx'); await session.link.closed; session.reset(); await session.link.reopen({ timeoutMs: 20000, acceptDevice: async () => { session.reset(); session.attach(session.link); return !!await session.deviceInfo({ timeoutMs: 3000 }); } });
  session.attach(session.link); return session.deviceInfo({ timeoutMs: 3000 });
}
"""
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage']); g = b.new_page(); err = []; g.on('pageerror', lambda e: err.append(str(e)))
    g.route('**/api/**', lambda r: r.fulfill(body=json.dumps(Z if '/state' in r.request.url else [] if 'disk' in r.request.url else {}), content_type='application/json'))
    g.route('**/fpvos/flasher.js', lambda r: r.fulfill(body=T, content_type='text/javascript')); g.route('**/pruefbrille.mjs', lambda r: r.fulfill(body=open(B + '/tools/pruefbrille.mjs').read(), content_type='text/javascript'))
    g.add_init_script("Object.defineProperty(navigator,'serial',{configurable:true,value:{getPorts:async()=>window.G?.port?[G.port]:[],requestPort:async()=>{window.WAHL=(window.WAHL||0)+1;return G.port},addEventListener(){}}})")
    g.goto(f'http://127.0.0.1:{s.server_port}/?lang=en#t=x&token=x'); g.wait_for_timeout(600)
    g.evaluate("""async()=>{const m=await import('/pruefbrille.mjs'),a=await import('/fpvos/transports/ascent.js');window.G=new m.Pruefbrille(a,{firmware:'Ascent_G_Gnd_18_21_10'});
      const alt=G.info.bind(G),t=(s,n)=>{const b=new Uint8Array(n);b.set(new TextEncoder().encode(s));return b};G.info=()=>{const b=alt();b.set(t('Ascent_VRX',64),36);b.set(t('FPV-Ascent-Gnd-485-V1.0-1.0',32),200);return b};
      const an=G.an.bind(G);G.an=(w)=>{an(w);if(G.port)G.port.i={usbVendorId:0x1d75,usbProductId:0x0101}};G.an('caddx')}""")
    g.select_option('#vrx-model', 'avrx'); g.set_input_files('#vrx-file', files=[{'name': 'x.fwu', 'mimeType': 'application/octet-stream', 'buffer': b'x'}]); g.wait_for_timeout(300)
    g.click('#vrx-go'); g.wait_for_selector('#vrx-ok', timeout=8000); g.check('#vrx-ok'); g.click('#ask-yes'); g.wait_for_selector('#vrx-status.done', timeout=40000)
    an = g.inner_text('#vrx-unit'), g.inner_text('#vrx-connect'); g.evaluate("G.neu('caddx')"); g.wait_for_timeout(800); aus = g.inner_text('#vrx-unit'), g.inner_text('#vrx-connect'); w = g.evaluate('WAHL')
    g.click('#vrx-connect'); g.wait_for_timeout(1000); wieder = g.inner_text('#vrx-unit'); ok = '18.21.10' in an[0] and 'Not connected' in aus[0] and an[1] != aus[1] and '18.21.10' in wieder and g.evaluate('WAHL') == w + 1 and not err
s.shutdown(); print('gut' if ok else 'SCHLECHT', an, aus, wieder, err); sys.exit(not ok)
