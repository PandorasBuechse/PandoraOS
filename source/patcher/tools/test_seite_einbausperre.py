#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_einbausperre.py - Ascent Goggles: Eingebaut wird nur auf Caddx 18.21.10 und nur, wenn genau diese Brille mit diesem Patcher die Prüfung
bestanden hat, seit die Seite offen ist. Gezählt wird, wie oft das Schreiben (flasher.js, vorgetäuscht) beginnt. Benutzt die Seite aus test_seite_abriss.py."""
import os, sys
B = os.path.dirname(os.path.abspath(__file__)); q = open(B + '/test_seite_abriss.py').read(); q = q[:q.index('with sync_playwright()')].replace("sys.argv[1] if len(sys.argv) > 1 else ''", "''").replace("async function flash(session, profile, image, { progress }) {", "async function flash(session, profile, image, { progress }) { window.GESCHRIEBEN = (window.GESCHRIEBEN ?? 0) + 1;")
exec(compile(q, B + '/test_seite_abriss.py', 'exec'), globals())
EIN, PR = AB['cx10 einbauen'], AB['prüfen']; NIE = (*EIN[:9], {'x': 1})   # NIE: dieselbe Seite, ohne die Prüfung vorweg
def pruefen(g, bericht): g.evaluate(f"async()=>{{const m=await import('/pruefbrille.mjs');G.bericht=m.{bericht}}}"); g.a = PR; ablauf(g); g.a = EIN
def einbauen(g): k = ablauf(g); return k, g.evaluate('window.GESCHRIEBEN??0'), zustand(g)['s']
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio', '--disable-dev-shm-usage']); SPERRE = 'First check:'
    def pruefe(titel, soll, mach, text=SPERRE):
        g = oeffnen(b, NIE); g.a = EIN
        try: mach(g); k, n, t = einbauen(g); melde(titel, None if n == soll and (soll or k == 0 and text in t) and not g.fehler else f'{k} Fragen, {n}-mal geschrieben: {t} {g.fehler}')
        except Exception as e: melde(titel, str(e)[:300])
        g.close()
    pruefe('ohne Prüfung', 0, lambda g: None)
    pruefe('Prüfung bestanden', 1, lambda g: pruefen(g, 'BERICHT'))
    for x in ('BERICHT_FREMD', 'BERICHT_UNLESBAR', 'BERICHT_BLOCK', 'BERICHT_BLOCK_ALT', 'BERICHT_ANDERE', 'BERICHT_BESETZT', 'BERICHT_OHNE_GPT'): pruefe('nicht bestanden: ' + x, 0, lambda g: pruefen(g, x))
    pruefe('erst bestanden, dann nicht', 0, lambda g: (pruefen(g, 'BERICHT'), pruefen(g, 'BERICHT_BLOCK')))
    def nicht_zurueck(g): g.evaluate("G.zurueck=false"); pruefen(g, 'BERICHT'); g.evaluate("G.zurueck=true;G.an('caddx')")
    pruefe('bestanden, Brille kam nicht zurück', 0, nicht_zurueck)
    def abgerissen(g): pruefen(g, 'BERICHT'); g.a = PR; ablauf(g, ('cmd', 10)); g.a = EIN; g.evaluate("window.SCHNITT_CMD=-1;G.an('caddx')")
    pruefe('bestanden, die nächste abgerissen', 0, abgerissen)
    def tausch(g, was):
        pruefen(g, 'BERICHT'); g.evaluate("([o,t])=>{const alt=G.info.bind(G);G.info=()=>{const b=alt();if(G.was==='caddx')b.set(new TextEncoder().encode(t),o);return b};window.ART='weg';weg();G.an('caddx')}", was); g.wait_for_timeout(200)
    pruefe('andere Brille angesteckt (Seriennummer)', 0, lambda g: tausch(g, [168, 'ANDERE4711']))
    pruefe('andere Hardware', 0, lambda g: tausch(g, [200, 'FPV-Ascent-Gnd-401-V1.2-1.0']))
    pruefe('andere Caddx-Version', 0, lambda g: tausch(g, [104, 'Ascent_L_Gnd_18_21_17']), '18.21.10')
    def aus_an(g): pruefen(g, 'BERICHT'); g.evaluate("window.ART='kurz';weg()"); g.wait_for_timeout(300)
    pruefe('bestanden, dieselbe Brille aus und wieder an', 1, aus_an)
    # während der Fragen getauscht
    g = oeffnen(b, NIE); pruefen(g, 'BERICHT'); g.a = EIN; g.click('#vrx-go'); g.wait_for_selector('#ask[open]'); tausch2 = "()=>{const alt=G.info.bind(G);G.info=()=>{const b=alt();b.set(new TextEncoder().encode('ANDERE4711'),168);return b}}"; g.evaluate(tausch2)
    k = ablauf(g, klick=False); n_ = g.evaluate('window.GESCHRIEBEN??0'); melde('Brille während der Frage getauscht', None if n_ == 0 and 'err' in zustand(g)['klasse'] else f'{n_} {zustand(g)}'); g.close()
s.shutdown(); print(f'{n} Fälle, schlecht: {fehl}'); sys.exit(bool(fehl))
