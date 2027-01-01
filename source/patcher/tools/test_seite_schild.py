#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""test_seite_schild.py - die Schilder der Drohnen (web/schild.js): SD-Karte oder USB-Kabel zu jedem Gerät, und der Hinweis,
wenn ein anderes Gerät am Kabel steckt als gewählt (USB-Liste des Programms) oder am falschen Knopf antwortet. Kein Fehlalarm beim richtigen Gerät."""
import os
HIER = os.path.dirname(os.path.abspath(__file__))
sys_argv = __import__('sys').argv; del sys_argv[1:]
exec(open(HIER + '/test_seite_vorwahl.py', encoding='utf-8').read().split('with sync_playwright() as p:')[0])  # its page, program and units
WHO = []; alt = Seite.antwort
def antwort(z, r):
    if r.request.url.endswith('/usb/who'): return r.fulfill(body=json.dumps({'devices': WHO}), content_type='application/json')
    return alt(z, r)
Seite.antwort = antwort
GOGG = dict(v=0x1d6e, name='Ascent_google', fw='Ascent_L_Gnd_18_21_10', hw='FPV-Ascent-Gnd-401-V1.1-1.0')
da = lambda z: z.g.is_visible('#falsch')
text = lambda z: z.g.inner_text('#falsch-schild')
def warte(z, soll_da):
    try: z.g.wait_for_function(f"document.querySelector('#falsch').hidden === {'false' if soll_da else 'true'}", timeout=6000); return True
    except Exception: return False
with sync_playwright() as p:
    b = p.chromium.launch(channel='chromium', args=['--mute-audio'])
    # each device its sign
    z = Seite(True, PLUS); art = lambda s: z.g.get_attribute(f'#{s}-weg', 'data-art')
    for sel, side in (('vrx-model', 'left'), ('air-model', 'right')):
        for v in z.g.eval_on_selector_all(f'#{sel} option', 'l=>l.map(o=>o.value)'):
            z.g.select_option('#' + sel, v); z.g.wait_for_timeout(60); soll(art(side) == ('sd' if v == 'pro' else 'usb'), f'{v}: Schild', art(side))
    a = z.g.evaluate("document.querySelector('#right-weg canvas').toDataURL()"); z.g.wait_for_timeout(300)
    soll(a != z.g.evaluate("document.querySelector('#right-weg canvas').toDataURL()"), 'die Drohnen fliegen'); z.zu('Schilder')
    # the right device plugged in: silence
    for who, left, right in (('air', '', ''), ('cx10', 'cx10', ''), ('avrx', 'avrx', ''), ('p1-gnd', 'p1v', ''), ('p1-gnd', 'vr04', ''), ('p1-air', '', 'p1o'), ('air', '', 'nexus'), ('pro', '', '')):
        WHO[:] = [who]; z = Seite(True, PLUS, vrx=left)
        if right: z.g.select_option('#air-model', right)
        z.g.wait_for_timeout(3400); soll(not da(z), f'{who} bei {left or "pro"}/{right or "ascent"}: kein Fehlalarm'); z.zu(who)
    # beta on: the button goes there at once; unplugged it leaves
    WHO[:] = ['cx10']; z = Seite(True, PLUS); soll(warte(z, True) and 'Caddx Ascent Goggles' in text(z), 'Goggles erkannt', text(z))
    z.g.click('#falsch-hin'); z.g.wait_for_timeout(500); soll(z.g.input_value('#vrx-model') == 'cx10' and not da(z), 'Knopf führt zu den Goggles'); z.zu('hin')
    WHO[:] = ['p1-air']; z = Seite(True, PLUS); warte(z, True); z.g.click('#falsch-hin'); z.g.wait_for_timeout(500); soll(z.g.input_value('#air-model') == 'p1a', 'rechte Seite auch'); z.zu('rechts')
    WHO[:] = ['cx10']; z = Seite(True, PLUS); warte(z, True); WHO[:] = []; soll(warte(z, False), 'abgezogen: Hinweis weg'); z.zu('ab')
    # closed by hand stays closed until it is unplugged
    WHO[:] = ['cx10']; z = Seite(True, PLUS); warte(z, True); z.g.click('#falsch-x'); z.g.wait_for_timeout(3600); soll(not da(z), 'geschlossen bleibt zu')
    WHO[:] = []; z.g.wait_for_timeout(3300); WHO[:] = ['cx10']; soll(warte(z, True), 'neu angesteckt: wieder da'); z.zu('zu')
    # beta off: a question first; no: nothing happens; yes: there
    WHO[:] = ['cx10']; z = Seite(False, PLUS); soll(warte(z, True) and 'Beta' not in text(z), 'Beta aus, Goggles: kein Wort von Beta', text(z))
    z.g.click('#falsch-hin'); z.g.wait_for_timeout(500); soll(z.g.input_value('#vrx-model') == 'cx10' and not z.Z['beta'] and not z.g.is_visible('#ask') and not da(z), 'Beta aus: Knopf führt ohne Frage zu den Goggles'); z.zu('Goggles ohne Beta')
    WHO[:] = ['avrx']; z = Seite(False, PLUS); soll(warte(z, True) and 'Beta' in text(z), 'Beta aus: Hinweis sagt es', text(z))
    z.g.click('#falsch-hin'); z.g.wait_for_selector('#ask[open]'); z.g.click('#ask-no'); z.g.wait_for_timeout(300); soll(z.g.input_value('#vrx-model') == 'pro' and not z.Z['beta'], 'Nein: nichts umgestellt')
    z.g.click('#falsch-hin'); z.g.wait_for_selector('#ask[open]'); z.g.evaluate("document.querySelectorAll('#ask input[type=checkbox]').forEach(c=>{if(!c.checked)c.click()})"); z.g.click('#ask-yes'); z.g.wait_for_timeout(2500)
    soll(z.Z['beta'] and z.g.input_value('#vrx-model') == 'avrx' and not da(z), 'Ja: Beta an und beim Ascent VRX', z.g.input_value('#vrx-model')); z.zu('Beta')
    # it answers at the wrong button
    WHO[:] = []; z = Seite(True, GOGG); z.g.click('#connect'); soll(warte(z, True) and 'Goggles' in text(z), 'Goggles am Knopf der Air Unit', text(z), z.g.inner_text('#air-status'))
    z.g.click('#falsch-hin'); z.g.wait_for_timeout(500); soll(z.g.input_value('#vrx-model') == 'cx10' and z.g.inner_text('#unit') == 'Nicht verbunden.', 'getrennt und hingeführt'); z.zu('Air-Knopf')
    z = Seite(True, PLUS, vrx='cx10'); z.g.click('#vrx-connect'); soll(warte(z, True) and 'Lite' in text(z), 'Air Unit am Knopf der Brille', text(z), z.g.inner_text('#vrx-status')); z.zu('Brillen-Knopf')
    # every language: the words stand inside the sign, the page is not wider than the window
    for l in ('en', 'es', 'it', 'fr', 'zh', 'ja'):
        WHO[:] = ['avrx']; z = Seite(False, PLUS, lang=l); warte(z, True); t = text(z) + z.g.inner_text('#left-weg') + z.g.inner_text('#right-weg')
        soll(not any(w in t for w in ('Karte', 'Knopf', 'Kabel', 'Erkannt')), l + ': übersetzt', t)
        for w in (1280, 1000, 700, 390):
            z.g.set_viewport_size({'width': w, 'height': 900}); z.g.wait_for_timeout(60)
            soll(z.g.evaluate("[...document.querySelectorAll('.schild,#falsch')].every(e=>e.scrollWidth<=e.clientWidth+1)"), f'{l} {w} px: nichts läuft heraus')
        z.zu(l)
    b.close()
print('ALLES GUT' if not bad else f'{bad} SCHLECHT'); sys.exit(bool(bad))
