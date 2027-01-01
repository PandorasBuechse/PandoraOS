#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_zuschauermodus.py [BILD.png] - Ascent Goggles, der Zuschauermodus unter „Weitere Möglichkeiten“: Der Punkt ist nur da, wenn das Paket da ist, und nur bei den Goggles.
Er steht nie in der Versionsliste, geht nur auf eine Brille mit PandoraOS und nur, wenn das Paket wirklich der Zuschauermodus ist; die Fragen sagen in sieben Sprachen, was er ist.
Der normale Weg nimmt ihn nie. Gerät, Schreiben und die Antworten des Programms sind nachgestellt (test_seite_abriss.py). BILD.png: ein Foto des Punkts und der Frage dazu."""
import json, os, re, sys
FOTO = sys.argv[1] if len(sys.argv) > 1 else ''
B = os.path.dirname(os.path.abspath(__file__)); q = open(B + '/test_seite_abriss.py').read(); q = q[:q.index('with sync_playwright()')].replace("sys.argv[1] if len(sys.argv) > 1 else ''", "''").replace('?lang=en#', '?lang={SP}#').replace('document.querySelector(c).textContent==="Disconnect"', '/PandoraOS 2|18.21.10/.test(document.querySelector("#vrx-unit").textContent)')
exec(compile(q, B + '/test_seite_abriss.py', 'exec'), globals())
BRILLE = dict(name='fpvOS updater', fw='x', sn='fpvos-ascent-f401', hw='Gnd401', sdk='PandoraOS 2.0.1', detail='normal mode', usb=[0x1d6b, 0x0104])
opt = lambda n: {'tag': 'v2.1', 'file': f'PandoraOS-2.1-AscentGoggles{n}.pandora-p1', 'size': 1}
ZM, NORMAL = 'PandoraOS 2.1 Spectator', 'PandoraOS 2.1'
def seite(sp='de', text=ZM, da=True, brille=BRILLE, modell='cx10', datei=None):
    global SP; SP = sp; Z['options']['cx10'] = [opt('')]; Z['options'].pop('cx10-watch', None)
    if da: Z['options']['cx10-watch'] = [opt('-Spectator')]
    a = (VR, modell, brille, {**AB['cx10 einbauen'][3], 'versionText': text}, datei, *AB['cx10 einbauen'][5:9], {'x': 1})
    g = oeffnen(b, a); g.bau = []
    g.on('request', lambda r: g.bau.append(json.loads(r.post_data)) if r.url.endswith('/api/p1/build') else g.bau.append(r.url.split('?')[1]) if '/api/p1/firmware' in r.url else None); return g
def fragen(g, knopf, ja=2):
    g.click(knopf); t = []
    for i in range(ja):
        try: g.wait_for_selector('#ask[open]', timeout=4000)
        except Exception: break
        g.wait_for_timeout(150); t.append(g.evaluate("document.querySelector('#ask').innerText"))
        if FOTO and SP == 'de' and i == 1 and knopf == '#cx10-watch-go' and not os.path.exists(FOTO + '.frage.png'): g.screenshot(path=FOTO + '.frage.png')
        g.evaluate(f'()=>{{({JA})()}}'); g.wait_for_timeout(500)
    g.wait_for_timeout(1500); return t
def pruefe(name, f):
    try: x = f() or ''
    except Exception as e: x = str(e)[:300]
    melde(name, x)
def soll(*l): return '; '.join(str(w) for ok, w in l if not ok)
GO = '#cx10-watch-go'
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage'])
    def da():
        g = seite(); v = g.evaluate("[...document.querySelectorAll('#vrx-ver option')].map(o=>o.textContent)")
        if FOTO: g.locator('#avrx').screenshot(path=FOTO)
        x = soll((g.is_visible(GO), 'Knopf fehlt'), (len(v) == 1 and 'Spectator' not in v[0], v), ('2.1' in g.inner_text('#cx10-watch-ver'), 'Version fehlt'), (not g.fehler, g.fehler)); g.close(); return x
    pruefe('Paket im Release: Punkt da, nicht in der Versionsliste', da)
    def weg(**k):
        g = seite(**k); x = soll((g.is_hidden('#cx10-watch'), 'Punkt da'), (not g.fehler, g.fehler)); g.close(); return x
    pruefe('kein Paket: kein Wort davon', lambda: weg(da=False))
    def anderes():
        g = seite(); g.evaluate("document.querySelector('#vrx-connect').click()"); g.wait_for_timeout(300); g.evaluate("()=>{const s=document.querySelector('#vrx-model');s.value='pro';s.dispatchEvent(new Event('change',{bubbles:true}))}"); g.wait_for_timeout(300)
        x = soll((not g.is_visible('#cx10-watch'), 'beim VRX Pro da')); g.close(); return x
    pruefe('anderes Gerät: Punkt weg', anderes)
    DE = []
    for sp in ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'):
        def ein():
            g = seite(sp); kasten = g.inner_text('#cx10-watch'); t = fragen(g, GO); z = zustand(g); zeilen = [y.strip() for x in [kasten, *t] for y in x.split('\n') if len(y.strip()) > 25]
            if sp == 'de': DE.extend(zeilen)
            alles = '\n'.join(t); x = soll((len(t) == 2, f'{len(t)} Fragen'), (ZM in alles, 'Version nicht genannt'), (g.bau[:1] == [{'board': 'cx10', 'tag': 'v2.1', 'file': opt('-Spectator')['file'], 'watch': True}] and 'watch=1' in g.bau[-1], g.bau),
                ('done' in z['klasse'], z['s']), (sp == 'de' or not set(zeilen) & set(DE), f'deutscher Rest {set(zeilen) & set(DE)}'), (not re.search(r'Ascent VRX|\bVRX\b', alles + kasten), 'nennt den VRX'), (sp != 'de' or all(w in alles for w in ('nicht selbst fliegen', 'einverstanden', 'normale Version', 'Lüfter')), alles),
                (g.evaluate("document.querySelector('#vrx-ver').value") == 'v2.1' and 'Spectator' not in g.inner_text('#vrx-fw'), 'danach noch gewählt'), (not g.fehler, g.fehler)); g.close(); return x
        pruefe(f'einbauen, {sp}', ein)
    def nein(brille, wort, vorher=None):
        g = seite(brille=brille)
        if vorher: g.evaluate(vorher)
        t = fragen(g, GO); z = zustand(g); x = soll((not t, f'{len(t)} Fragen'), (wort in z['s'], z['s']), (not g.bau, g.bau)); g.close(); return x
    pruefe('Brille mit Caddx-Firmware: abgelehnt, nichts geladen', lambda: nein(AB['cx10 einbauen'][2], 'PandoraOS schon läuft'))
    def halb():
        Z['writing'] = {'cx10': True}
        try: return nein(BRILLE, 'nicht fertig geworden')
        finally: Z['writing'] = {}
    pruefe('Installation war angefangen: erst die normale Version', halb)
    def falsch(knopf, text):
        g = seite(text=text); t = fragen(g, knopf); z = zustand(g); x = soll((len(t) == 1, f'{len(t)} Fragen'), ('nicht die gewählte Version' in z['s'], z['s'])); g.close(); return x
    pruefe('Knopf Zuschauermodus, im Paket die normale Version: nichts installiert', lambda: falsch(GO, NORMAL))
    pruefe('normales Update, im Paket der Zuschauermodus: nichts installiert', lambda: falsch('#vrx-go', ZM))
    def zurueck():
        g = seite(text=NORMAL, brille={**BRILLE, 'sdk': ZM}); t = fragen(g, '#vrx-go'); z = zustand(g)
        x = soll((len(t) == 2 and 'wieder selbst fliegen' in t[1], t), ('done' in z['klasse'], z['s']), (g.bau[0].get('watch') is False and 'watch' not in g.bau[-1], g.bau)); g.close(); return x
    pruefe('zurück: die normale Version über den Zuschauermodus', zurueck)
    def eigene():
        g = seite(datei='#vrx-file', brille=AB['cx10 einbauen'][2]); t = fragen(g, '#vrx-go'); z = zustand(g); x = soll((not t, f'{len(t)} Fragen'), ('PandoraOS schon läuft' in z['s'], z['s'])); g.close(); return x
    pruefe('eigene Datei mit dem Zuschauermodus auf Caddx-Firmware: abgelehnt', eigene)
s.shutdown(); print(f'{n} Fälle, schlecht: {fehl}'); sys.exit(bool(fehl))
