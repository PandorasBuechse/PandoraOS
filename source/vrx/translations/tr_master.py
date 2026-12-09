import json
A=json.load(open('/home/claude/tr_de.json'))
A[143][0]=A[143][0].replace('1.1.5','1.2.1').replace('PandoraOS 1.2 ','PandoraOS 1.2.1 '); A[143][1]=A[143][1].replace('1.1.5','1.2.1').replace('PandoraOS 1.2 ','PandoraOS 1.2.1 ')
B=[("Language","Sprache"),
("The language of the goggle: menu, HUD, cards and the start screen.","Die Sprache der Brille: Menü, HUD, Karten und Startbildschirm."),
("Pilot Name","Pilotenname"),
("Your name on the start screen. Up/Down: the letter, Left/Right: the place, OK: save, BACK: cancel. Or type it on a phone, on the VRX's web page.","Dein Name im Startbildschirm. Hoch/Runter: der Buchstabe, Links/Rechts: die Stelle, OK: speichern, BACK: abbrechen. Oder am Handy auf der Webseite der Brille eintippen."),
("ENTER: EDIT","OK: BEARBEITEN"),
("Animations","Animationen"),
("How much moves in the menu, the cards and the start screen. FULL, LIGHT (no shine, no glitch) or OFF. In flight nothing moves but the warnings.","Wie viel sich in Menü, Karten und Startbildschirm bewegt. VOLL, DEZENT (ohne Glanz und Glitch) oder AUS. Im Flug bewegt sich nichts außer den Warnungen."),
("LIGHT","DEZENT"),("< LIGHT >","DEZENT"),("< OFF >","AUS"),("< ON >","AN"),
("Up/Down: choose · OK: confirm","Hoch/Runter: wählen · OK: bestätigen"),
("PILOT NAME","PILOTENNAME"),("max. 16 characters","max. 16 Zeichen"),("PREVIEW","VORSCHAU STARTBILD"),
("Up/Down: letter · Left/Right: place · OK: save · BACK: cancel","Hoch/Runter: Buchstabe · Links/Rechts: Stelle · OK: speichern · BACK: abbrechen"),
("Easier on a phone: join the goggle's WiFi, open its page, SETTINGS.","Bequemer am Handy: mit dem WLAN der Brille verbinden, Brillenseite öffnen, EINSTELLUNGEN."),
]
C=[("AKKU 3,6 V – BALD HEIMFLIEGEN","BATTERY 3.6 V – HEAD HOME SOON"),("AKKU NIEDRIG – LANDEN","BATTERY LOW – LAND"),
("AKKU","BATTERY"),("ANTENNEN-CHECK","ANTENNA CHECK"),("Antenne A","Antenna A"),("Antenne B","Antenna B"),
("Bilder verloren","Pictures lost"),("Bildhänger","Freezes"),("Bitrate · Latenz","Bitrate · Latency"),
("DROHNENFINDER","DRONE FINDER"),("Dann losgehen - der Pfeil zeigt, ob die Entfernung kleiner wird.","Then walk - the arrow shows whether the distance is getting smaller."),
("Distanz max","Max distance"),("ENTFERNT SICH","MOVING AWAY"),("ENTFERNUNG","DISTANCE"),("FLUGBERICHT","FLIGHT REPORT"),
("FUNK","LINK"),("GLEICH","SAME"),("GUT","GOOD"),("HEISS","HOT"),("KALT","COLD"),("KEIN BILD","NO PICTURE"),
("Langsam einmal im Kreis drehen: wo HEISS steht, liegt die Drohne.","Turn slowly once around: where it says HOT, that is where the quad lies."),
("MITTEL","FAIR"),("NÄHER","CLOSER"),("PEILUNG","BEARING"),("Pakete fehlerhaft","Packets with errors"),
("SCHLECHT","POOR"),("SEHR GUT","VERY GOOD"),("SEHR SCHLECHT","VERY POOR"),("SIGNAL über den Flug","SIGNAL over the flight"),
("SIGNALNOTE","SIGNAL GRADE"),("Signal min · Ø","Signal min · avg"),("Strom max · Ø","Current max · avg"),
("V/ZELLE","V/CELL"),("WARM","WARM"),("Zahl = Verstärkung, weniger ist besser","Number = gain, lower is better"),
("Zelle Start / Ende","Cell start / end"),("Zelle minimal (Last)","Cell lowest (load)"),("Verbraucht","Used"),
("Höhe max","Max height"),("Tempo max","Max speed"),("keine Daten vom FC","no data from the FC"),
("gehen und beobachten","walk and watch"),("grau: Distanz","grey: distance"),("jede Taste schließt","any key closes"),
("keine Verbindung","no link"),("umdrehen","turn around"),("weiter so","keep going"),
("beide etwa gleich (Unterschied %d)","both about the same (difference %d)"),
("Antenne %s empfängt stärker (%d Stufen)","Antenna %s receives stronger (%d steps)"),
("kein Signal seit %u s","no signal for %u s"),("Flugzeit %u:%02u min","Flight time %u:%02u min"),("Profil %s","Profile %s"),
("SD-Karte · %.0f GB frei","SD card · %.0f GB free"),("SD-Karte · keine","SD card · none"),
("Funk · AR8030","Radio · AR8030"),("Decoder · bereit","Decoder · ready"),
("Suche Air Unit …","Searching for air unit …"),("Suche Air Unit","Searching for air unit"),
("Air Unit · verbunden","Air unit · connected"),("VERBUNDEN","CONNECTED"),
("Video","Video"),("Link","Link"),("HUD","HUD"),("Display","Display"),("Aufnahme","Recording"),("System","System"),("Info","Info"),("Serial","Serial"),
("Bereich","Section"),("öffnen","open"),("schließen","close"),("Zeile","Row"),("ändern","change"),("zurück","back"),
("Wert","Value"),("übernehmen","apply"),("abbrechen","cancel"),
("Geändert: %s -> %s. OK übernimmt.","Changed: %s -> %s. OK applies."),
("%.1f dB \u00b7 bester Wert %.1f dB","%.1f dB \u00b7 best %.1f dB"),
]
master={}
for i,(e,g) in enumerate(A): master[f"a{i}"]={"key":e,"de":g,"en":e}
for i,(e,g) in enumerate(B): master[f"b{i}"]={"key":e,"de":g,"en":e}
for i,(g,e) in enumerate(C): master[f"c{i}"]={"key":g,"de":g,"en":e}
json.dump(master,open('/home/claude/tr_master.json','w'),ensure_ascii=False,indent=0)
if __name__=='__main__':
    for k,v in master.items():
        if k[0]!='a': print(k, v['en'])
