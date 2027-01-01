#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_nurpruefen.py [BILDERORDNER] - „Nur prüfen“ (Ascent Goggles) auf der echten Seite im Chromium ohne Fenster, mit der Brille aus
pruefbrille.mjs, in allen sieben Sprachen: jedes Ergebnis, Aus- und Einschalten danach (gemeldet und ungemeldet), mehrere Prüfungen hintereinander,
Seriennummer nirgends ganz, kein deutscher Rest, nie ein Befehl zum Installieren."""
import functools, http.server, json, os, re, sys, threading
from playwright.sync_api import sync_playwright
B = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W = B + '/web'; BILDER = sys.argv[1] if len(sys.argv) > 1 else None
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=W)); threading.Thread(target=s.serve_forever, daemon=True).start()
Z = {'version': '1.13-test1', 'beta': False, 'release': {'tag': 'v1.12.0'}, 'options': {'avrx': [], 'cx10': [], 'sd': [{'tag': 'v1.12.0'}], 'air': []}, 'writing': {}}
SN = 'GEHEIM4711'; fehl = 0; TRENN = '=' * 40
def melde(l, fall, ok, was=''):
    global fehl; fehl += not ok; print(l, fall, 'gut' if ok else 'SCHLECHT ' + str(was), flush=True)
def seite(b, l, art='{}'):
    g = b.new_page(viewport={'width': 1280, 'height': 1500}); g.fehler = []; g.on('pageerror', lambda e: g.fehler.append(str(e)))
    g.route('**/api/**', lambda r: r.fulfill(body=json.dumps(Z if '/state' in r.request.url else [] if 'disk' in r.request.url else {}), content_type='application/json'))
    g.route('**/pruefbrille.mjs', lambda r: r.fulfill(body=open(B + '/tools/pruefbrille.mjs').read(), content_type='text/javascript'))
    g.add_init_script("""window.HOER=[];Object.defineProperty(navigator,'serial',{configurable:true,value:{getPorts:async()=>window.G?.port?[G.port]:[],
      requestPort:async()=>{window.WAHL=(window.WAHL||0)+1;while(!G.port)await new Promise(r=>setTimeout(r,20));return G.port},addEventListener(n,f){if(n==='disconnect')HOER.push(f)}}});
      Object.defineProperty(navigator,'clipboard',{value:{writeText:async t=>{window.kopie=t}},configurable:true});""")
    g.goto(f'http://127.0.0.1:{s.server_port}/?lang={l}#t=x&token=x'); g.wait_for_timeout(600)
    g.evaluate("async(art)=>{const m=await import('/pruefbrille.mjs'),a=await import('/fpvos/transports/ascent.js');window.M=m;window.G=new m.Pruefbrille(a,eval('('+art+')'))}", art)
    g.select_option('#vrx-model', 'cx10'); g.wait_for_timeout(150); return g
def pruefe(g, bis=30000):
    """Ein Klick auf „Nur prüfen“ bis zum Ergebnis; zurück: der neue Text (alles, was im Feld steht)."""
    n = g.evaluate("document.querySelector('#cx10-result').textContent.length"); g.click('#cx10-check'); g.wait_for_selector('#ask[open]', timeout=8000); g.frage = g.inner_text('#ask'); g.click('#ask-yes')
    g.wait_for_selector('#vrx-reselect:not([hidden])', timeout=20000); g.click('#vrx-reselect'); g.wait_for_function(f"document.querySelector('#cx10-result').textContent.length>{n}", timeout=bis); g.wait_for_timeout(200)
    g.click('#cx10-copy'); return g.evaluate('window.kopie')
def neustart(g, melden=True):
    """Brille aus und wieder an; ungemeldet: weder das Ereignis noch das Ende des Lesestroms kommt an."""
    g.evaluate("""(m)=>{const p=G.port;if(m){G.neu('caddx');setTimeout(()=>HOER.forEach(f=>f({target:p})),30)}
      else{p.tot=true;const w=p.writable;G.an('caddx');p.g={FrameParser:p.g.FrameParser,antwort(){throw new Error('The device has been lost.')}}}}""", melden); g.wait_for_timeout(700)
def allgemein(g, l, *texte):
    alles = '\n'.join(texte) + g.inner_text('#vrx-status') + g.inner_text('#vrx-unit') + g.evaluate("document.querySelector('#log').textContent") + g.evaluate('document.body.innerText')
    if g.fehler: return g.fehler
    if SN in alles: return 'Seriennummer: ' + alles[max(0, alles.index(SN) - 60):][:90]
    if '…711' not in alles: return 'keine gekürzte Seriennummer'
    if l != 'de' and (w := [w for w in ('Prüf', 'Rückweg', 'Brille', 'Ergebnis', 'nicht', 'Einbau', 'Zurück') if w in '\n'.join(texte) + g.inner_text('#vrx-status') + g.inner_text('#vrx-unit')]): return w
    if n := g.evaluate("G.befehle.filter(b=>b.cmd===0x75||b.an==='programm'&&![60,203,3].includes(b.cmd)).length"): return f'{n} Einbaubefehle'
    return None
def marken(t): return ''.join(z[0] for z in t.split(TRENN)[0].splitlines() if z[:2] in ('✔ ', '✖ ', '– '))   # Board mtdparts GPT Flash Caddx-System Einbau Zurück
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage'])
    for l in os.environ.get('SPRACHEN', 'de en es fr it ja zh').split():
        for fall, art, soll, klasse in (('gut', '{}', '✔✔✔✔✔✔✔', 'done'), ('fremdes Caddx-System', '{bericht:M.BERICHT_FREMD}', '✔✔✔✔✖✖✔', 'err'), ('Caddx-System nicht lesbar', '{bericht:M.BERICHT_UNLESBAR}', '✔✔✔✔✖✖✔', 'err'), ('ready', '{bericht:M.BERICHT_BESETZT}', '✔✔✔✔–✖✔', 'err'), ('mtdparts', '{bericht:M.BERICHT_ANDERE}', '✔✖✔✔–✖✔', 'err'),
                                        ('schlechter Block', '{bericht:M.BERICHT_BLOCK}', '✔✔✔✖–✖✔', 'err'), ('schlechter Block, altes Programm', '{bericht:M.BERICHT_BLOCK_ALT}', '✔✔✔✖–✖✔', 'err'),
                                        ('ohne GPT', '{bericht:M.BERICHT_OHNE_GPT}', '✔✔✖––✖✔', 'err'), ('abgebrochen', '{bericht:M.BERICHT.slice(0,200)}', '–––––––', 'err')):
            g = seite(b, l, '{}'); g.evaluate("(a)=>{Object.assign(G,eval('('+a+')'))}", art); t = pruefe(g, 60000)
            x = allgemein(g, l, t, g.frage) or marken(t) != soll and marken(t) or klasse not in g.get_attribute('#vrx-status', 'class') and 'Status' or ('Caddx-System' in fall) != (len(re.findall('18.21.10', g.inner_text('#vrx-status'))) == 1) and 'Satz zum Rückweg'
            melde(l, fall, not x, f'{x}\n{t}'); BILDER and l in ('de', 'en', 'ja') and g.screenshot(path=f'{BILDER}/{fall.replace(" ", "-")}-{l}.png', full_page=True); g.close()
        # Prüfung, aus und an, noch eine: Die Seite merkt es, der nächste Klick verbindet neu, beide Ergebnisse stehen da
        for wie in (True, False):
            g = seite(b, l); t1 = pruefe(g); offen = g.inner_text('#vrx-connect'); w = g.evaluate('WAHL'); neustart(g, wie); zu = g.inner_text('#vrx-connect'); einheit = g.inner_text('#vrx-unit')
            t2 = pruefe(g); teile = t2.split(TRENN); x = allgemein(g, l, t2)
            if wie and (offen == zu or '18.21.10' in einheit): x = x or f'nicht als getrennt erkannt: {zu} {einheit}'
            if len(teile) != 2 or teile[1].strip() != t1.strip() or marken(t2) != '✔' * 7 or '✖' in t2: x = x or 'Ergebnisse'
            if g.evaluate('WAHL') != w + 2: x = x or f'Auswahl {g.evaluate("WAHL") - w} statt 2'   # einmal verbinden, einmal das Prüfprogramm
            melde(l, 'Neustart ' + ('gemeldet' if wie else 'ungemeldet'), not x, f'{x}\n{t2}')
            if wie:   # und eine, die nicht fertig wird: das gute Ergebnis bleibt darunter
                g.evaluate("G.bericht='kaputt'"); t3 = pruefe(g); teile = t3.split(TRENN); x = allgemein(g, l, t3) or not (len(teile) == 3 and teile[1].strip() == t2.split(TRENN)[0].strip() and marken(t3) == '–' * 7) and t3
                melde(l, 'danach eine unfertige', not x, x); BILDER and l in ('de', 'en') and g.screenshot(path=f'{BILDER}/drei-{l}.png', full_page=True)
            g.close()
    # Brille kommt nicht zurück (Frist 2 min und länger, deshalb nur einmal): bestanden, und „unbekannt“ statt ✖
    g = seite(b, 'en', '{zurueck:false}'); t = pruefe(g, 400000); melde('en', 'nicht zurück', 'Result: passed' in t and 'Back on the Caddx firmware: unknown' in t and marken(t) == '✔✔✔✔✔✔–' and not allgemein(g, 'en', t), t); g.close()
s.shutdown(); print('schlecht:', fehl); sys.exit(bool(fehl))
