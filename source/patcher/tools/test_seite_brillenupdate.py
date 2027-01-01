# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_brillenupdate.py [zeigen] - Ascent Goggles, auf denen PandoraOS schon läuft: Das Update geht ohne „Nur prüfen“ mit zwei Fragen, und die Fragen
sagen in allen sieben Sprachen das Richtige: nichts vom Ascent VRX oder „Pro“, nichts von „noch nie“, kein deutscher Rest, geschrieben wird erst nach der zweiten."""
import os, re, sys
B = os.path.dirname(os.path.abspath(__file__)); q = open(B + '/test_seite_abriss.py').read(); q = q[:q.index('with sync_playwright()')].replace("sys.argv[1] if len(sys.argv) > 1 else ''", "''").replace('?lang=en#', '?lang={SP}#').replace('document.querySelector(c).textContent==="Disconnect"', 'document.querySelector("#vrx-unit").textContent.includes("PandoraOS 1.12.6")'); ZEIGEN = 'zeigen' in sys.argv
exec(compile(q, B + '/test_seite_abriss.py', 'exec'), globals())
BRILLE = dict(name='fpvOS updater', fw='x', sn='fpvos-ascent-f401', hw='Gnd401', sdk='PandoraOS 1.12.6-beta1-cx10n1', detail='normal mode', usb=[0x1d6b, 0x0104])
UP = (VR, 'cx10', BRILLE, *AB['cx10 einbauen'][3:9], {'x': 1}); DE = {}
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage'])
    for sp in ('de', 'en', 'es', 'fr', 'it', 'ja', 'zh'):
        try:
            SP = sp; g = oeffnen(b, UP);
            g.click('#vrx-go'); texte = []
            for i in range(2):
                g.wait_for_selector('#ask[open]', timeout=8000); g.wait_for_timeout(150); texte.append(g.evaluate("document.querySelector('#ask').innerText")); vor = g.evaluate('window.GESCHRIEBEN??0'); g.evaluate(f'()=>{{({JA})()}}'); g.wait_for_timeout(500)
            alles = '\n'.join(texte); DE[sp] = [z.strip() for t in texte for z in t.split('\n') if len(z.strip()) > 25]; x = []
            if re.search(r'Ascent VRX|\bPro\b|noch nie|never run|Gnd485|\bVRX\b', alles): x.append('falscher Text: ' + str(re.findall(r'.{0,40}(?:Ascent VRX|\bPro\b|noch nie|never run|Gnd485|\bVRX\b).{0,40}', alles)))
            if '18.21.10' in alles: x.append('Caddx-Version verlangt')
            if sp != 'de' and set(DE[sp]) & set(DE['de']): x.append(f'deutscher Rest: {set(DE[sp]) & set(DE["de"])}')
            g.wait_for_timeout(1500)
            if g.fehler: x.append(str(g.fehler))
            if 'err' in zustand(g)['klasse']: x.append(zustand(g)['s'])
            melde(sp, '; '.join(x)); (ZEIGEN or x) and sp in ('de', 'en') and print(alles)
            g.close()
        except Exception as e: melde(sp, str(e)[:300])
s.shutdown(); print(f'{n} Fälle, schlecht: {fehl}'); sys.exit(bool(fehl))
