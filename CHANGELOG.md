# Changelog

## 2.1 (1. Januar 2027)
Erschienen am 1. Januar 2027. 2.1 erscheint für fünf Empfänger: Caddx Ascent VRX Pro und Ascent Goggles, BETAFPV P1 HD VRX, P1 VRX Nano und VR04 HD. Analogempfang gibt es jetzt auf allen fünf. Der VRX Pro kommt von 2.0, P1 und Ascent Goggles von 2.0.1, VR04 HD von 1.12.6. Die Air Units bleiben auf Air 1.14. Ascent VRX ohne Pro, SteadyDigital, Draco VRX und VR04 HD Pro bleiben auf 1.12.6. Vieles davon lief erst am PC und noch auf keinem echten Gerät, das steht jeweils dabei.

### Analog auf allen fünf Empfängern

- **Neu dabei:** Ascent Goggles und VR04 HD. Auf den Ascent Goggles und der VR04 HD lief Analog mit früheren Testversionen auf echten Geräten.
- **Feste Antenne:** Mit Antenne A oder B statt AUTO sprang das Bild seitlich und zeigte falsche Farben. Der Fehler steckt auch in 2.0 und 2.0.1. Lass die Antenne dort auf AUTO, bis du 2.1 installiert hast. (bisher nur am PC geprüft)
- **Weiße Schrift** (neu, ab Werk aus): Soll den Schnee auf weißen OSD-Buchstaben verringern. Du findest sie im Menü unter „VIDEO SYSTEM“ bei Analog. (nur am PC geprüft)
- **Einzelne schwarze und weiße Punkte** bei gutem Signal sollen fast weg sein. In der Messung waren es bei PAL noch 4 statt 34 je Halbbild. Bei schwachem Signal gibt es sie weiter. (gemessen nur am PC; im Flug mit einer Testversion auf den Ascent Goggles sah Wandwuff weniger davon)
- **PAL:** Weiße Schrift hat weniger Schnee. Bei NTSC ändert dieser Schritt nichts. (nur am PC geprüft)
- **PAL auf dem VRX Pro** hat Arrrghmage am 31. Dezember 2026 als Erster bestätigt, noch mit 2.0.1.
- **Aufnehmen** geht in Analog auf dem VRX Pro und den Ascent Goggles. P1 HD VRX, P1 VRX Nano und VR04 HD nehmen nur digital auf.
- **Spannung der Drohne:** Kam sie 3 Sekunden lang nicht an, zeigte das HUD stattdessen die Spannung vom VRX, und die Kurven im Stil TELEMETRY fingen neu an. Jetzt bleibt der letzte Wert bis zu 10 Sekunden mit einem „?“ stehen, danach steht dort „-.--“. (nur am PC geprüft)
- **Umschalten auf Analog:** Klappt es auch beim zweiten Versuch nicht, geht der VRX mit einer Meldung zurück zu HD. (nur am PC geprüft)
- **Drei Fehler** im Zusammenspiel von Programmteilen sind behoben. Damit ist auch ein Absturz weg, der im Test auftrat. (nur am PC geprüft)

### VRX Pro

- **Breakup Style GLITCH:** Der Stil ließ in der Air Unit zu viele Daten warten, dadurch konnte das Bild verzögert ankommen. Jetzt lässt er mehr Luft und geht bei schwächerem Funk sofort zurück. Im Flug selbst getestet.
- **VRX-Menü am PC:** Die Event-Zentrale im Windows-Patcher kann einen Teil der VRX-Einstellungen lesen und ändern. Am VRX unter INFOS//WLAN „Fernmenü“ einschalten, der Code steht darunter. Ab Werk ist es aus. Ändern geht nur, solange die Drohne nicht scharf ist. Schalte Fernmenü und WLAN vor dem Flug wieder aus, wenn du sie nicht brauchst. Einen früheren Stand habe ich selbst getestet: Einmal stockte er und verlor die Verbindung, beim zweiten Mal ging es.
- **Schwaches WLAN:** Reicht die Verbindung nicht für das Livebild, pausiert das Bild und das Menü geht vor. Hängt der VRX trotz gutem Signal auf der langsamsten Stufe, verbindet er sich am Boden neu. (nur am PC geprüft)
- **Analog:** Automatische Aufnahme geht jetzt auch ohne Flugzeit im OSD, der VRX liest am Bild ab, ob die Drohne scharf ist. Bei gleichmäßig schwachem Signal bleibt mehr Detail im Bild. Den Ton eines Videosenders mit Mikrofon kannst du über HDMI hören und aufnehmen, ab Werk ist er aus. (nur am PC geprüft)
- **Analog, nur Empfang:** Der VRX sendet in Analog nichts mehr. Vorher konnte er einer digitalen Air Unit in der Nähe auf ihrem Startkanal antworten. (nur am PC geprüft)
- **AR-Spiele:** Die Objektwarnung ruht, solange ein AR-Spiel läuft. Selbst getestet.
- **AR-Strecken:** Die Starthöhe lässt sich wählen (AUTO, 1, 2 oder 3 m). Eine gespeicherte Strecke und ihre beste Runde bleiben nach dem Ausschalten erhalten. (nur am PC geprüft)

### P1 HD VRX und P1 VRX Nano

- **Analog:** weniger Schnee auf weißen Buchstaben. In den ersten Sekunden nach dem Umschalten sollen weniger Funkdaten fehlen. (nur am PC geprüft)
- **Digital:** Der VRX bleibt bei höchstens 20 MHz Bandbreite, bis die Air Unit gezeigt hat, dass sie 40 MHz kann. (nur am PC geprüft)
- **Menü:** Das neue Menü vom VRX Pro gibt es jetzt auch hier und auf VR04 HD und Ascent Goggles, ANALOG steht auf der Seite FUNK. Was das Gerät nicht kann, steht nicht mehr im Menü. Menü und Galerie brauchen weniger Rechenzeit. (nur am PC geprüft)

### Auf allen fünf Empfängern

- **HUD-Stil TORONTOFPV:** Ein neuer Stil ersetzt den alten, näher an dem, was TorontoFPV selbst fliegt. Der Akku ist jetzt eine Pille oben in der Mitte mit kleinen Blitzen ab der Warnung, über dem Link steht der RSSI-Wert der Fernsteuerung. (nur am PC geprüft)
- **UI Scaling** geht jetzt nur noch bis 1,5, darüber war für zu viele Werte kein Platz. Bis 1,5 läuft in den HUD-Stilen nichts mehr aus dem Bild oder übereinander. (nur am PC geprüft)
- **Akkuwarnung des VRX:** Sie steht jetzt in jedem HUD-Stil im Bild, bei ARENA und ARENA FULL kam bisher nur der Ton. Weiße Schrift auf Rot und schwarze auf Gelb, damit man sie besser lesen kann. (nur am PC geprüft)
- **VRX-Akku:** Du kannst die Zellenzahl fest einstellen (2S, 3S, 4S, 6S) oder auf AUTO lassen, dazu LiPo oder Li-Ion. 2S und 3S habe ich auf dem VRX Pro selbst getestet. Für die VR04 HD ist Akkuanzeige und Warnung nicht bestätigt.
- **Bild:** Beschädigte Bildteile gehen nicht mehr in den Decoder. Nach einem Abriss kommt das Bild nach rund 1,5 Sekunden wieder, auch wenn es ungleichmäßig ankommt. (nur am PC geprüft)
- **Flugbericht:** Direkt nach dem Armen übernimmt er keine falsche Entfernung mehr. (nur am PC geprüft)
- **Funk-Einstellungen**, die den Funk neu starten, sind im Flug und während einer Aufnahme gesperrt. (nur am PC geprüft)

### Patcher

- **Installation übersteht kurze Aussetzer:** Antwortet das Programm der Seite einmal nicht, bricht die Installation nicht mehr ab. Ist das Programm wirklich zu, steht das jetzt verständlich da, statt „Failed to fetch“. Skippy31 hat den Fehler gemeldet. (nur am PC geprüft)

### Wer Analog zuerst am Laufen hatte

- **VRX Pro:** Zedsispeho, 26. Dezember 2026
- **P1 VRX Nano:** MarioFPV, 26. Dezember 2026, im Flug am 28. Dezember
- **P1 HD VRX:** NYTROPUKE, 30. Dezember 2026
- **Ascent Goggles:** Wandwuff, 31. Dezember 2026, mit der Testversion 2.0.2-g1
- **VR04 HD:** ShadowM3, 31. Dezember 2026, im Flug, mit der Testversion 2.0.3-h1

### BETAFPV P1 AIO mit fpvOS am VRX Pro

- Ein P1 AIO mit aktuellem fpvOS läuft mit PandoraOS auf dem VRX Pro: Bild flüssig, Farben richtig, OSD da. Bestätigt von Arrrghmage am 31. Dezember 2026, mit 2.0.1 auf dem VRX Pro.
- Das ist kein PandoraOS auf dem AIO. PandoraOS lief noch auf keinem P1 AIO, und das Installieren bleibt im Patcher gesperrt.

### Bekannt und bitte beachten

- **Spannung in Analog:** Auf dem VRX Pro zeigt unser HUD die Akkuspannung der Drohne in Analog oft nicht und stattdessen `-.--`. Das Akkufeld kann dabei auch Zahlen im Bild der Drohne verdecken. Achte auf das OSD deiner Drohne.
- **P1 VRX Nano V2.3:** Auf einem Nano dieser Ausführung bleibt der Bildschirm mit unseren letzten Testversionen schwarz, auf einem anderen Nano läuft PandoraOS. Die Ursache suchen wir noch. Bleibt es bei dir schwarz, kannst du mit dem P1 Maintenance Tool zurück zu BETAFPV.
- **Ascent VRX ohne Pro:** bleibt auf 1.12.6, weil uns Tests von 2.x auf einem echten Gerät fehlen. Hast du einen und willst testen, melde dich auf Discord.
- **Fast leerer VRX-Akku beim Einschalten:** Mit Zellenzahl AUTO kann die Warnung dann später kommen als früher. Stell die Zellenzahl deines Akkus fest ein.
- **Nexus X5/X5S:** Das alte Paket ist entfernt. Auf einem echten X5S ließ es sich installieren, bekam aber nie eine Verbindung zum VRX. Eine neue Version wird gerade getestet.
- **Analog auf der VR04 HD:** Im Testflug mit NTSC zeigte die Brille nur 30 statt 60 Halbbilder pro Sekunde, Bewegungen sind dort weniger flüssig. Auch Übergänge von hell nach dunkel sahen schlecht aus.
- **Analog auf den Ascent Goggles:** Auch hier kamen in den Tests mit NTSC nur 30 statt 60 Halbbilder pro Sekunde an. Bei starker Störung ruckelt es noch etwas.
- **Strom beim Aufspielen:** Er darf nicht ausfallen, sonst startet das Gerät vielleicht nie mehr. Nimm einen vollen Akku oder ein Netzteil und lass Strom und USB dran, bis der Patcher fertig ist.
- **Ascent Goggles:** Außen ist kein USB-Anschluss. Du musst die Brille öffnen und einen anbringen. Zum ersten Aufspielen muss genau Caddx 18.21.10 laufen.
- **Lüfter:** Stell beim Aufspielen und Testen am Tisch einen Lüfter vor den VRX und die Air Unit, sie werden sonst sehr heiß. Ascent Goggles und VR04 HD haben einen eingebauten, lass die Luftöffnungen frei.

## 2.0.1
- Analog auf dem P1 HD VRX und P1 VRX Nano verbessert.
- Ascent Goggles ohne Beta-Schalter.

## 2.0: Analogempfang, AR-Spiele, Heim-WLAN und neue Menüs
Neu sind vor allem Analogempfang, 13 AR-Spiele, Heim-WLAN und neue Menüs. Das meiste davon gibt es nur auf dem VRX Pro. Auf dem P1 HD VRX und P1 VRX Nano kommt der Analogempfang dazu.

### Digitales HUD im analogen Modus

Auf dem **VRX Pro** liegen die HUD-Stile von PandoraOS auch über dem analogen Bild. Der VRX liest dafür das Betaflight-OSD, das der Flugcontroller ins Bild schreibt. Den Horizont zeichnet der HUD-Stil aus dem Balken im OSD selbst, der Balken verschwindet.

- Im Betaflight Configurator muss unter OSD der künstliche Horizont eingeschaltet sein.
- Ist der Balken gerade nicht sicher zu lesen, steht er wieder im Bild. Mit „Horizont“ auf BILD bleibt er immer stehen.
- Dass die Drohne scharf ist, erkennt der VRX im ANALOG-Betrieb nur an einer Flugzeit im OSD.

### Analogempfang *(experimentell)*

Der **VRX Pro**, der **P1 HD VRX** und der **P1 VRX Nano** empfangen jetzt normales analoges 5,8-GHz-Video, ohne Zusatzhardware. Du wählst es im Menü. Der Empfang baut auf [AnalogAscention](https://github.com/abdukir/AnalogAscention) von abdukir auf.

- **Einschalten am VRX Pro:** Menü, Seite FUNK, ANALOG, OK und noch einmal OK. Am P1 steht die Wahl im Reiter VIDEO SYSTEM. Beim Umschalten ist rund 15 Sekunden kein Bild da.
- **Band und Kanal stellst du selbst ein.** Einen Kanalsuchlauf gibt es nicht. Ohne Sender siehst du Schnee.
- **Der VRX startet danach immer in ANALOG**, auch nach dem Aus- und Einschalten.
- **Zurück zu Digital:** im Menü, oder BACK 5 Sekunden halten (geht auch ohne Bild), oder BACK beim Einschalten halten.
- **Funkwerte im ANALOG-Betrieb geändert?** Dann starte den VRX danach neu.

**Was noch nicht perfekt ist:** Auf dem P1 VRX Nano meldet ein Tester einzelne Punkte auf kräftigem Blau und kurzen Schnee, wenn das Signal einbricht. Vom VRX Pro und vom P1 HD VRX gibt es zum Analogempfang noch keine Rückmeldung von einem echten Gerät.

### 13 AR-Spiele ohne GPS

Die Spiele werden ins Livebild gezeichnet, mit 8-Bit-Tönen und Bestwerten. Es gibt sie nur auf dem **VRX Pro** und nur im digitalen Betrieb mit einer Ascent Air Unit. Sie sind neu und noch wenig geflogen.

PANDORA’S BOX, LID RUSH, DROP A BOX, NEON TWIN, WINGMATE, LOCKPICK, MOTHERSHIP, BOX STACK, LIGHT LASSO, SNAP LIDS, KEY RING, SHOW OFF und RADIO WEATHER.

- **So startest du:** Seite SPIELE//RENNEN//TRICKS, „AR-Spiele“, Spiel wählen. **Erst danach armen**, dann mindestens einen halben Meter steigen.
- Warst du schon scharf, disarme und arme noch einmal.
- Die Spiele wissen nicht, wo Bäume und Wände sind. Such dir freie Fläche.

### Neue Menüs mit 7 Seiten

Auf dem **VRX Pro** hat das Menü jetzt sieben Seiten: FUNK, VIDEO, HUD//WARNUNGEN, ANZEIGE//LOOK, AUFNAHME, SPIELE//RENNEN//TRICKS und INFOS//WLAN. Eine kleine Drohne fliegt an der gewählten Zeile mit.

**Auf allen anderen Empfängern ist das Menü noch das alte.** Dort heißen die Reiter so: RADIO (jetzt FUNK), HUD und DISPLAY (jetzt HUD//WARNUNGEN und ANZEIGE//LOOK), DVR (jetzt AUFNAHME), TRICKS & RENNEN (jetzt SPIELE//RENNEN//TRICKS), SYSTEM und INFO (jetzt überwiegend INFOS//WLAN).

### Heim-WLAN

Der **VRX Pro** kann sich mit einem vorhandenen WLAN oder dem Hotspot deines Handys verbinden. Das Livebild, Aufnahmen und Flugberichte öffnest du dann im Browser, geschützt mit einem Code. Es geht nur 2,4 GHz, 5-GHz-Netze sieht der VRX nicht.

> **⚠ Nur mit externer WLAN-Antenne.** Schraub den VRX auf und steck eine kleine 2,4-GHz-Antenne mit U.FL-Stecker an den kleinen grünen WLAN-Chip, bevor du WLAN einschaltest. Die Antennen außen am Gehäuse sind nur für das Videobild. Ohne eigene Antenne kann der WLAN-Chip kaputtgehen.

> **⚠ „WLAN im Flug“ ist ab Werk AUS.** Schalte es ein, wenn andere dir beim Fliegen zusehen sollen, sonst geht WLAN beim Armen aus. WLAN und ELRS mit 2,4 GHz nutzen dasselbe Band. Bei mir gab es im Flug keine Probleme, prüfe deine Steuerung trotzdem zuerst am Boden.

- **Einschalten:** Seite INFOS//WLAN, „WLAN“ auf HEIM-WLAN, Netz wählen, Kennwort eingeben. Der VRX zeigt dann seine Adresse und den Code.
- Nach jedem Start des VRX ist WLAN aus.
- Mit „WLAN im Flug“ AUS verlieren Zuschauer das Bild, sobald du armst.
- Fliegst du ANALOG, lass WLAN aus.

### Event-Zentrale im Patcher

Ein PC im selben Netz holt das Livebild einmal vom VRX und gibt es an Zuschauer weiter. Sie öffnen es im Browser mit einem eigenen Code.

- VRX Pro ins Heim-WLAN bringen, im Patcher auf EVENT-ZENTRALE klicken, Adresse und Code des VRX eintragen, starten.
- Schließ den PC am besten per Kabel an den Router an.
- Bei schwachem WLAN kam im Test nur alle paar Sekunden ein Bild. 2.0 sendet dann weniger, das ist bisher nur am PC geprüft.

### HUD-Editor für jeden Stil und zwei neue Cockpits

Beides gibt es auf dem **VRX Pro**:

- **HUD-Editor:** Die Teile jedes HUD-Stils lassen sich verschieben und ausblenden, jeder Stil merkt sich sein eigenes Layout. Instrumente in einem Cockpit bleiben an ihrem Platz.
- **REALISTIC CHOPPER** und **REALISTIC CHOPPER WIDE**: zwei weitere Hubschrauber-Cockpits. Mit CHOPPER, CHOPPER SLIM und FIGHTER JET sind es jetzt fünf.

### Patcher und Handy-App

- **Nexus X5 oder X5S erkennen:** Das klappt jetzt auch, wenn der Beschleunigungssensor in Betaflight ausgeschaltet ist. Vorher brach der Patcher mit einer Fehlermeldung ab.
- **Android-App 2.0:** Sie schreibt PandoraOS 2.0 für den VRX Pro auf die Karte, mit denselben Einstellungen wie der Windows-Patcher. Die Event-Zentrale gibt es nur im Windows-Patcher. Die App 2.0 ist bisher nur am PC geprüft.

### Bekannte Fehler und was getestet ist

- **Flugbericht:** Direkt nach dem Armen kann er eine zu große Entfernung übernehmen.
- **Getestet auf dem VRX Pro:** zwei kurze Flüge mit der Testversion, aus der 2.0 entstand, und einer Ascent Lite+ (Air 1.14), 0 von 4180 Bildern verloren. Heim-WLAN und ein AR-Spiel liefen damit auch.
- **Getestet auf dem P1 VRX Nano:** Der Analogempfang lief bei einem Tester am Tisch, mit der Testversion, aus der 2.0 dort entstand. 2.0 nimmt für Digital die Funkfirmware der 1.12.6. Beides zusammen lief noch auf keinem echten P1.
- **BETAFPV VR04 HD (ohne Pro):** ist keine Beta mehr und bekommt die 1.12.6. Lief schon auf einer echten Brille: Einbau, Neustart, Menüs, Tasten, Helligkeit, Kopplung mit einer Ascent Lite, flüssiges Livebild und Aufnahme. Die Aufnahmen ließen sich im Browser ansehen und herunterladen, mit Telemetrie, und am PC von der SD-Karte lesen. Rund 10 Minuten ohne Absturz. Aufnahmen in der Brille abspielen geht nicht, dafür reicht ihr Speicher nicht. Zum Fliegen und zum Rückweg auf die Original-Firmware gibt es noch keine Rückmeldung.
- **Andere Geräte:** Die Empfänger in der Beta bekommen weiter 1.12.6 (die Ascent Goggles eine eigene Testversion), die Air Units Air 1.14.

### Danke

**MarioFPV** ist ein herausragender Tester. Ohne die vielen Tests, Aufnahmen und Logs vom P1 VRX Nano gäbe es den Analogempfang dort nicht.

Danke auch an Phosporite für gute Ideen, an gehee für [fpvOS](https://github.com/gehee/fpvOS), an abdukir für [AnalogAscention](https://github.com/abdukir/AnalogAscention) und an mh1412 und gehee für Open8030.

### Caddx Ascent Goggles: öffentliche Beta (v2.0-beta1)

**⚠ Ascent Goggles: Der Strom darf beim Einbau nicht ausfallen.** Sonst können die Goggles unbrauchbar werden. Der Rückweg zur Caddx-Firmware ist nur an nachgebauten Geräten geprüft, nie an echten Goggles. Du brauchst Caddx 18.21.10 oder neuer, den Patcher für Windows, eine USB-Verbindung (ab Werk ist außen kein USB-Anschluss) und externen Strom. Schalte im Patcher unter „Weitere Optionen“ den Beta-Schalter ein. Die Datei liegt in einem eigenen Vorab-Release: [v2.0-beta1](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.0-beta1).

## 1.12.8.1: nur die Handy-App ist neu (29.12.2026)
Bitte aktualisieren, wenn du mit der App Karten formatierst. Wurde die Karte gewechselt, während die Sicherheitsfrage offen war, konnte die App das falsche Laufwerk treffen. Jetzt bricht sie ab und bittet dich, die Karte neu auszuwählen. Kann sie die Dateien auf einer Karte nicht lesen, sagt sie das jetzt, statt eine leere Karte zu melden. Firmware und Windows-Patcher bleiben gleich.

## 1.12.8: Patcher 1.12.8, Firmware 1.12.6 und Air 1.14 unverändert
1.12.8 ist eine kleine Version. Neu ist nur der Patcher, für Windows und als Handy-App:

- **Das BETAFPV P1 AIO lässt sich vorerst nicht mehr installieren.** Bei der bisherigen Beta wird PandoraOS dort fest eingestellt, bevor jemand den Rückweg auf einem echten Board ausprobiert hat. Eine Version mit besserem Schutz ist in Arbeit. Das Installieren kommt wieder, wenn der Rückweg auf einem echten Board funktioniert hat.
- **Zurück auf die BETAFPV-Firmware geht weiter**, falls PandoraOS schon auf deinem P1 AIO läuft.
- Nimm für das P1 AIO bitte keinen älteren Patcher, der würde PandoraOS noch installieren.
- **Handy-App:** Die Korrektur aus der App 1.12.7.1 ist mit drin. Mit manchen Kartenlesern (NS1081) brach die App 1.12.7 beim Prüfen der Karte ab.

**Alle anderen Geräte sind nicht betroffen.** Die Firmware ist unverändert die 1.12.6, die Air Unit bleibt auf Air 1.14. Unter SYSTEM › Version steht deshalb weiter `1.12.6`. Hast du die schon drauf, musst du auf dem Gerät nichts neu installieren.

## Handy-App 1.12.7.1 (28.12.2026)

- **Behoben:** Mit manchen Kartenlesern (NS1081) brach die App nach dem Schreiben beim Prüfen der Karte ab, mit „Lesefehler bei 0 MB (Fehler 00/00/00)“.
- Bei einem Tester hat sie auf einem echten Handy eine SD-Karte für den VRX Pro geschrieben und ohne Fehler geprüft (Pixel 10a, Kartenleser mit NS1081). Andere Handys und Kartenleser sind noch nicht ausprobiert.
- Neu ist nur die App. Windows-Patcher und Firmware bleiben gleich.

## 1.12.7: Patcher 1.12.7, Firmware 1.12.6 und Air 1.14 unverändert
1.12.7 ist eine kleine Version. Neu ist nur der Patcher, für Windows und als Handy-App:

- **BETAFPV P1 HD VRX und P1 VRX Nano sind keine Beta mehr.** Sie stehen jetzt ohne Beta-Schalter in der Liste.
- Die Versionsliste nennt die Firmware und das Release, wenn die Nummern verschieden sind: `1.12.6 (v1.12.7)` ist die Firmware 1.12.6 aus dem Release 1.12.7.

**Die Firmware ist unverändert die 1.12.6**, die Air Unit bleibt auf Air 1.14. Unter SYSTEM › Version steht deshalb weiter `1.12.6`. Hast du die schon drauf, musst du auf dem Gerät nichts neu installieren.

**Was auf dem P1 geprüft ist:** Zedsispeho hat die 1.12.6 auf einem echten P1 VRX Nano am Tisch getestet: Installation mit dem Patcher, dann rund 10 Minuten Livebild in 1080p60 mit einer Ascent Lite+ bei 25 mW. Laut Log kamen 35.199 Bilder an, im Decoder ging keins verloren, und die Aufnahmen sind in Ordnung. Der Chip wurde dabei bis 84,5 °C warm, sorg also für Luft am VRX. Am 28. Dezember hat derselbe Tester einen Flug mit einer Curve 16 gemeldet (welche Version lief, steht nicht im Log): flüssig, bei wenig Licht etwas verrauscht. Laut Log ging im Flug kein Bild verloren.

Der P1 HD VRX bekommt dasselbe Paket, der Patcher kann die beiden nicht unterscheiden. **Von einem P1 HD VRX habe ich noch keine Rückmeldung.** In den Texten zur 1.12.7 stand das falsch: Der Test dort lief auf einem Nano. Auf dem Nano von MarioFPV liefen die 1.12.5 Beta 1 und Beta 3, mit der Beta 3 auch ein Testflug.

**Weiter Beta:** Ascent VRX ohne Pro, SteadyDigital, Draco VRX, VR04 HD, VR04 HD Pro, P1 Air Unit, P1 AIO und Nexus X5 / X5S. Für die Ascent Goggles gibt es weiter nur „Nur prüfen“. HDZero und Analog sind nicht enthalten.

## 1.12.6 (VRX) + Air 1.14 (Ascent Lite und Lite+) + Patcher 1.12.6
1.12.6 ist die neue normale Version für den **VRX Pro** und die Air Units **Ascent Lite+** und **Ascent Lite**. Den Beta-Schalter brauchst du dafür nicht. Die Air Unit bleibt auf Air 1.14.

Pakete für P1 HD VRX, P1 VRX Nano, Ascent VRX ohne Pro, SteadyDigital, Draco VRX, VR04 HD und VR04 HD Pro liegen auch im Release. Diese Geräte sind noch Beta. Sie erscheinen im Patcher erst, wenn du unter „Weitere Optionen“ den Beta-Schalter einschaltest. Für die Ascent Goggles gibt es kein Paket, dort geht nur „Nur prüfen“.

**Was geprüft ist:** 1.12.6 habe ich auf dem VRX Pro mit der Ascent Lite+ am Tisch und auf einem kurzen Flug getestet (31 s, bis 15 m weit), beides lief gut. Alles andere ist bisher nur am PC geprüft, in nachgebauten Geräten.

**INAV:** Alle Versionen von 1.8.1 bis 1.12.5 Beta 3 können das Armen sperren, wenn das OSD im VRX aus ist. Seit der normalen 1.12.5 und der 1.12.6 Beta 1 passiert das nicht mehr. Was du tun musst, steht im [Hinweis bei 1.12.5](README.md#neu1125).

### Neu seit der 1.12.6 Beta 1

- **Drei Cockpits als HUD-Stil** (HUD › HUD-Stil): Das Bild sieht aus, als säßest du im Cockpit. Die Farben sind fest. Ohne GPS stehen dort Strom und Temperatur statt Tempo und Höhe.
  - **HUBSCHRAUBER SCHMAL**: Instrumente am unteren Rand. Geht auf jedem VRX.
  - **HUBSCHRAUBER**: das ganze Instrumentenbrett mit Fensterstreben. Verdeckt etwa ein Drittel des Bildes. Nur auf dem VRX Pro.
  - **JAGDFLUGZEUG**: Verdeckt etwas mehr als ein Viertel des Bildes. Nur auf dem VRX Pro.
- **Aufnahme mit HUD bei 720p100 und 864p120**: Sie soll jetzt 60 Bilder pro Sekunde haben. Vorher fehlten dabei Bilder, am meisten bei 864p120. Hängt die Aufnahme, bricht nur sie ab, und im HUD steht AUFNAHMEFEHLER.
- **Hinweise zur SD-Karte**: Ist die Karte voll oder defekt oder läuft kein Log, steht das jetzt in jedem HUD-Stil: KARTE VOLL, KARTENFEHLER oder KEIN LOG.
- **Karte erst später einstecken** (alle außer dem VRX Pro): Steckst du die SD-Karte erst nach dem Einschalten ein, starten Log und Aufnahme trotzdem. Solange sie fehlt, steht KEINE KARTE im HUD. Der VRX Pro startet PandoraOS von der Karte, bei ihm muss sie vorher drin sein.
- **HUD**: Es wird nur noch neu gezeichnet, wenn sich etwas ändert. Das spart Rechenzeit.
- **Flimmern bei Lampenlicht**: Hängt der VRX an einem Bildschirm mit fest 120 Hz, weist das Menü auf 864p120 hin. In Ländern mit 60-Hz-Netz kann das Bild bei 720p100 flimmern.
- **P1 HD VRX, P1 VRX Nano und Ascent VRX ohne Pro**
  - Verbinden nach dem Einschalten: Im Modell blieb der VRX manchmal bei der Suche nach der Air Unit hängen. Das ist jetzt auch hier behoben.
  - Das Profil RANGE nimmt die Funkeinstellung von BALANCED. Die eigene hat der Funk dieser Geräte abgelehnt.
  - Es gibt nur noch die Farbeffekte, mit denen der Prozessor sicher mithält. Die anderen sind im Menü grau.
- **Patcher**
  - Er startet in der Sprache von Windows.
  - Geht die Verbindung zum Gerät weg, sagt er es und lässt dich neu anfangen.
  - Fehlt im neuesten fertigen Release das Paket für dein Gerät, sagt er das. Eine Vorabversion nimmt er dann nicht von allein.
  - Die Ascent Lite steht jetzt ohne Beta-Schalter in der Liste, zusammen mit der Lite+. Sie nimmt dasselbe Paket, höchstens 100 mW.
  - Ascent Goggles: Das Installieren ist noch gesperrt. PandoraOS startet auf der ersten echten Brille. Mit einer Testversion hat sie seit dem 27.12. auch ein Livebild: Koppeln ging, dazu ein kurzer Flug im Zimmer. Getestet ist das kaum. Das Menü ruckelt, und nach dem Ausschalten der Air Unit ging es nicht auf. „Nur prüfen“ schaut nach, ob es gehen würde, und ändert nichts. Wer die Beta 1 schon drauf hat, kann weiter zurück zur Caddx-Firmware. Auf einer echten Brille lief dieser Rückweg noch nie.
  - Nexus X5 / X5S: Er installiert nur auf den Ausführungen V1.3-1.0 und V1.3-1.1, alle anderen lehnt er ab.
  - Eine beschädigte PandoraOS-Datei führt zu einer Fehlermeldung, der Patcher stürzt dabei nicht mehr ab.
- **Handy-App**: Sie startet in der Sprache des Handys und kann Highscores hochladen. Auf einem echten Handy lief sie noch nie.

### Neu gegenüber der 1.12.5

Alles von oben und alles, was unter [1.12.6 Beta 1](#1126-beta-1-vrx--patcher-1126-beta-1) steht, vor allem die korrigierten Funkprofile auf allen VRX und INAV, Aufnahmen über USB, Air-Update über Funk und gespeicherte Highscores auf P1 HD VRX, P1 VRX Nano und Ascent VRX ohne Pro.

**Zurück zu 1.12.5:** Stell vorher einen HUD-Stil ein, den es in der 1.12.5 gibt, falls du eins der neuen Cockpits benutzt. Dann im Patcher unter „Weitere Optionen“ den Beta-Schalter einschalten, links 1.12.5 wählen und die Karte neu patchen. Die Air Unit bleibt, wie sie ist. Die 1.12.5 gibt es nur für den VRX Pro.

**Bekannt:** OFF bei den Wiederholungen unter CUSTOM behandelt die Air Unit weiter als 4. Bei einem Tester reagierte der P1 VRX Nano nach dem Trennen der Air Unit einige Minuten lang nicht mehr. Das war mit einer früheren Testversion, die Ursache ist unbekannt. Hast du das auch, schick mir bitte das Log. Im Flugbericht ist „MCS min“ um 2 zu hoch, das wird später behoben. Die größte Höhe im Flugbericht kann zu hoch sein, auch das wird später behoben.

## 1.12.6 Beta 1 (VRX) + Patcher 1.12.6 Beta 1
Vorabversion, die normale Version war damals 1.12.5. Installieren und zurück: siehe [Beta-Bereich der README](README.md#beta).

Diese Beta ist für den P1 und den Ascent VRX ohne Pro, vor allem mit INAV. Auf dem VRX Pro sind gegenüber der 1.12.5 nur die Funkprofile neu. Wer einfach fliegen will, bleibt bei der normalen Version [1.12.5](README.md#neu1125).

**Die 1.12.6 Beta 1 ist bisher nur am PC geprüft, in nachgebauten Geräten.**

**INAV:** Alle Versionen von 1.8.1 bis 1.12.5 Beta 3 können das Armen sperren, wenn das OSD im VRX aus ist. Die 1.12.5 und die 1.12.6 Beta 1 machen das nicht mehr. Was du tun musst, steht im [Hinweis bei 1.12.5](README.md#neu1125).

### Neu auf P1 HD VRX, P1 VRX Nano und Ascent VRX ohne Pro

Die ersten vier hat der VRX Pro schon seit der 1.12.5.

- **OSD von INAV**: Der VRX kennt jetzt INAVs eigene Symbole und alle vier Rastergrößen. In INAV `osd_video_system = AVATAR` setzen, im VRX HUD › Flight-Controller-OSD einschalten. HDZERO, DJIWTF, BF43COMPAT und BFHDCOMPAT gehen auch. Das Raster erkennt der VRX selbst. Stehen Zeichen an der falschen Stelle, wähl es unter HUD › INAV-Raster. INAVs Flugmodi und sein offenes Menü heißen jetzt richtig.
- **Betaflight OSD heißt jetzt Flight-Controller-OSD**, weil es auch für INAV da ist. Deine Einstellung bleibt.
- **Doppelte Werte** (HUD): AUSBLENDEN lässt im OSD des Flight Controllers die Werte weg, die dein HUD-Stil schon zeigt, zum Beispiel Spannung, Strom, Flugmodus und Flugzeit. Vorgabe ist ZEIGEN, von allein ändert sich also nichts.
- **OSD-Datei neben der Aufnahme** (wenn das FPV-Bild ohne HUD aufgenommen wird): Das OSD des Flight Controllers wird als `.osd`-Datei neben dem Video gespeichert. Ein PC-Programm kann es über das Video legen. Abschalten geht unter Aufnahme › OSD-Datei, Vorgabe ist AN. So benutzt du sie:
  1. Die `.mp4`, die `.osd` und die `.srt` mit demselben Namen in einen Ordner kopieren.
  2. Im kostenlosen [Walksnail OSD Tool](https://github.com/avsaase/walksnail-osd-tool) öffnen (Windows, macOS).
  3. Dazu eine Schriftdatei wählen, passend zum Flight Controller eine für Betaflight oder für INAV. Woher du sie bekommst, steht auf der Seite des Programms. Mit BFHDCOMPAT und BF43COMPAT in INAV ist es die für Betaflight.
  - INAVs Raster `DJIWTF` (60x22) passt nicht in dieses Format. Die Datei ist dann für [hd_fpv_video_tool](https://github.com/shellixyz/hd_fpv_video_tool) geschrieben (Kommandozeile). Mit `AVATAR` ist es einfacher.
  - Zeigt dein OSD Koordinaten, stehen sie in der Datei. Denk daran, bevor du sie weitergibst.
  - Die Datei ist nach dem Quelltext dieser Programme gebaut und am PC mit einem eigenen Test zurückgelesen. In den Programmen selbst habe ich noch keine geöffnet.
- **Aufnahmen über USB** (P1 HD VRX, P1 VRX Nano, Ascent VRX ohne Pro): den VRX an den Computer stecken und im Browser `http://192.168.3.1` öffnen. Dort kannst du deine Aufnahmen herunterladen. Beim Armen und beim Aufnehmen pausiert das, neben dem Livebild ist es auf rund 1 MB/s begrenzt.
- **Air-Update über Funk** (P1 HD VRX, P1 VRX Nano, Ascent VRX ohne Pro): Diese VRX haben jetzt Air 1.14 dabei und bieten es einer Ascent Lite oder Lite+ ab Air 1.12 an. P1 Air, P1 AIO und Nexus X5 / X5S bekommen es nicht, dort geht es weiter nur mit dem Patcher.
- **Tricks und Highscores am P1 und Ascent VRX ohne Pro**: Bis zur 1.12.5 Beta 3 haben diese VRX sie nicht gespeichert. Highscores waren nach einem Neustart weg, und Flugdateien für die Online-Bestenliste gab es keine. Jetzt liegen sie auf der Karte im Ordner `PandoraOS`, wie beim VRX Pro. Die alten lassen sich nicht zurückholen.
- **Eigene Rennstrecken dort**: Der VRX hat in einem anderen Ordner gesucht als dem, in den der Patcher schreibt (`PandoraOS/Tracks`). Jetzt ist es derselbe. Strecken und Bestzeiten aus dem alten Ordner ziehen von selbst um.
- **Tasten am P1**: Verliert der VRX seine Tasten, sucht er sie wieder. Eine hängende LINK-Taste sperrt die anderen nicht mehr.
- **HDMI am P1 und Ascent VRX ohne Pro**: Nach einer kurzen Bildlücke ändert sich der Bildtakt langsamer. Der Bildschirm sollte dann nicht mehr kurz schwarz werden.
- **Bild nach dem Verbinden** (alle außer dem VRX Pro) behoben: Das Bild konnte nach dem Verbinden bis zu 2 Sekunden später kommen, weil den ersten Bilddaten der Kopf fehlte. Im Modell trat das vorher in 12 von 14 Läufen auf, jetzt in keinem von 11. Auf echten Geräten ist es noch nicht geprüft.
- **Ascent VRX ohne Pro zurück zu Caddx** behoben: Bei manchen Versionen von Caddx hätte der VRX das Paket abgelehnt, das der Patcher für den Rückweg baut. Der Patcher baut es jetzt richtig. Mit der Version 18.21.10 ging es auch vorher.

### Neu auf allen VRX

- **Funkprofile** (BALANCED, QUALITY, RANGE, LATENCY) geprüft und korrigiert. Starte nach dem Update einmal die Air Unit neu, das Menü sagt es an.
  - **QUALITY** verliert bei gutem Signal keine Bilder mehr. Vorher waren es rund 1,6 %.
  - **BALANCED** und **QUALITY** fordern verlorene Funkpakete öfter nach: 6-mal statt 3-mal (BALANCED) oder 2-mal (QUALITY).
  - **RANGE** läuft auf dem VRX Pro jetzt wirklich schmaler, mit 20 MHz. Sein Funk hat die eingestellten 10 MHz bisher abgelehnt und lief deshalb ohne Begrenzung. Das Menü zeigt die Breite, die wirklich läuft.
  - **LATENCY** zeigt bei den Wiederholungen nicht mehr OFF, sondern 3. OFF war nie aus, die Air Unit hat es als 4 behandelt.
  - Werte, die du selbst eingestellt hast (CUSTOM), bleiben.
  - Alles davon ist nur in nachgebauten Geräten gemessen, nicht im Flug. Melde dich bitte, falls sich BALANCED am Rand der Reichweite verzögert anfühlt.

### Neue Geräte, noch nie auf einem echten ausprobiert

> **⚠ Stand der Beta 1: PandoraOS lief noch nie auf einem echten Skyzone SteadyDigital, HGLRC Draco VRX, BETAFPV VR04 HD, VR04 HD Pro oder auf echten Caddx Ascent Goggles.** Ich habe keins davon. Alles ist nur am PC geprüft, in nachgebauten Geräten. Dein Gerät kann dabei für immer kaputtgehen. Du machst das auf eigenes Risiko. Kannst du dir das nicht leisten, warte, bis andere berichtet haben.
>
> Lass das Gerät die ganze Zeit an externem Strom, nicht an einem fast leeren Akku, und zieh nichts ab. Fällt der Strom genau dann aus, wenn das Gerät auf die andere Firmware umschaltet, startet es vielleicht nie wieder.

- **Skyzone SteadyDigital**: Installiert wird über USB, die Original-Firmware bleibt an einer zweiten Stelle auf dem Gerät. Es hat nur einen Startdatensatz, und jedes Umschalten schreibt ihn neu: einmal beim Einbau, einmal beim Rückweg, zweimal bei jedem Update. Fällt genau dann der Strom aus, ist das Gerät tot, und auch der Patcher bekommt es nicht zurück.
- **HGLRC Draco VRX**: wie der SteadyDigital, mit derselben Schwachstelle. Auch fpvOS lief nur auf einem, von dem wir wissen, mit der Original-Firmware `HGLRC_VRXPro_V2.0.0B07`. Von einem Versuch mit einer anderen Fassung wissen wir nichts.
- **SteadyDigital und Draco sehen für den PC gleich aus**, solange die Original-Firmware drauf ist. Achte im Patcher darauf, dass du das richtige Gerät gewählt hast. HDMI geht mit 720p oder 1080p bei 50 oder 60 Hz. Steck die SD-Karte vor dem Einschalten ein, später wird sie nicht erkannt.
- **Bekannter Fehler bei SteadyDigital und Draco**: Kommt das System im Paket beschädigt an, startet das Gerät in seine USB-Rettung, die lehnt aber jedes neue Paket ab. Geh von dort mit dem Patcher zurück auf die Original-Firmware und installiere neu.
- **BETAFPV VR04 HD**: fpvOS lief auf echten, PandoraOS nicht. Die Helligkeit des Bildschirms steht im Menü. Vor leerem Akku warnt die Brille nicht.
- **BETAFPV VR04 HD Pro**: riskanter als die VR04 HD. Von der Original-Firmware aus wird in zwei Schritten installiert, dazwischen bleibt der Bildschirm schwarz. Zieh sie dann nicht ab, der Patcher macht von selbst weiter. Bleibt er dort stehen, starte die Installation nochmal. Vor leerem Akku warnt auch sie nicht.
- **Wähl die richtige VR04.** Mit dem Paket der anderen bleibt der Bildschirm schwarz.
- **Caddx Ascent Goggles**: Zur Zeit der Beta 1 lief PandoraOS noch nie auf einer echten Brille. Fällt beim Einbau oder auf dem Rückweg im falschen Moment der Strom aus, startet die Brille vielleicht nie mehr. Es geht nur, wenn auf der Brille die Caddx-Version 18.21.10 läuft. Steck sie zuerst per USB an den PC. Meldet sie sich dort nicht, geht der Einbau nicht. Die Farben im Bild können falsch sein, das zeigt erst eine echte Brille. Für den Rückweg zu Caddx braucht der Patcher die Caddx-Firmware 18.21.10.
- **Zurück zur Original-Firmware** (alle außer den Ascent Goggles): das Gerät per USB anstecken, im Patcher auswählen und den Rückweg zur Original-Firmware nehmen. Der Patcher startet die Fassung, die noch auf dem Gerät liegt. Ist die beschädigt, gibt es keinen Rückweg.

Neu sind die Pakete für die VRX und der Patcher. Die Pakete für die Air Units bleiben gleich: Air 1.14 für Lite und Lite+ kommt aus der [1.12.5](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5), die für P1 Air Unit, P1 AIO und Nexus aus der [1.12.5 Beta 2](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2).

**Bekannt:** OFF bei den Wiederholungen unter CUSTOM behandelt die Air Unit weiter als 4. Der P1 HD VRX übernimmt das Funkprofil von RANGE nicht, die übrigen Einstellungen von RANGE schon.

## 1.12.5 (VRX Pro) + Air 1.14 (Ascent Lite+) + Patcher 1.12.5
Neue normale Version für den VRX Pro und die Ascent Lite+, löst die 1.12.3 ab. Den Beta-Schalter brauchst du dafür nicht. Die SD-Karte mit dem Patcher 1.12.5 neu patchen, danach die Air Unit auf Air 1.14 aktualisieren. Alle anderen Geräte bleiben Beta (siehe [Beta-Bereich der README](README.md#beta)).

> **⚠ INAV: Armen gesperrt in allen Versionen ab 1.8.1, auch in der 1.12.3.** Ist das OSD im VRX aus (HUD › Betaflight OSD = AUS, das ist die Vorgabe), lässt der VRX am Flight Controller einen Modus dauernd eingeschaltet. Bei INAV ist das **PREARM**, und die Drohne lässt sich nicht armen („NO PREARM“), außer du hast selbst einen Prearm-Schalter eingerichtet. Das geht aus dem Quelltext von INAV 9.1 hervor, an einer echten Drohne ist es nicht ausprobiert. Die 1.12.5 macht das bei INAV nicht mehr. Zieh nach dem Update den Akku der Drohne einmal ab. Hast du am Flight Controller etwas gespeichert, während die Air Unit lief, schau im Modes-Tab nach einem PREARM-Bereich auf CH5 von 900 bis 2100 und lösche ihn, wenn er nicht von dir ist.

- **Ruckler**: Nach kurzen Funkstörungen hat die Air Unit das Bild zu früh angehalten, es stand dann 70 bis 250 ms. Das ist in der Air Unit behoben, du brauchst dafür also Air 1.14. Es kann weitere Ursachen geben.
- **Verbinden nach dem Einschalten**: Im Modell blieb der VRX manchmal bei der Suche nach der Air Unit hängen. Das ist behoben. Außerdem konnte die Air Unit gleich nach dem Verbinden den Kanal wechseln und die Verbindung wieder verlieren. Dafür musst du Air 1.14 per USB flashen.
- **Air 1.14 für die Ascent Lite+**: Sie geht auch auf Geräte mit Caddx 18.21.17 oder 18.21.18, die Air 1.12 ablehnen. Beim Flashen lässt sie den Bootloader in Ruhe. Im Modell startet die Air Unit nach einem Stromausfall beim Flashen wieder.
- **OSD von INAV**: Der VRX kennt INAVs eigene Symbole und alle vier Rastergrößen. In INAV `osd_video_system = AVATAR` setzen, im VRX HUD › Flight-Controller-OSD einschalten. So heißt jetzt das Betaflight OSD, deine Einstellung bleibt.
- **Doppelte Werte** (HUD): AUSBLENDEN lässt im OSD des Flight Controllers die Werte weg, die dein HUD-Stil schon zeigt. Vorgabe ist ZEIGEN.
- **OSD-Datei neben der Aufnahme**: Nimmst du das FPV-Bild ohne HUD auf (AUFNAHME › Quelle = FPV), wird das OSD des Flight Controllers als `.osd`-Datei neben dem Video gespeichert. Das kostenlose [Walksnail OSD Tool](https://github.com/avsaase/walksnail-osd-tool) legt es am PC über das Video. Es braucht die `.mp4`, die `.osd`, die `.srt` und eine Schriftdatei für Betaflight oder INAV. INAVs Raster 60x22 (`DJIWTF`) wird stattdessen für [hd_fpv_video_tool](https://github.com/shellixyz/hd_fpv_video_tool) geschrieben. Zeigt dein OSD Koordinaten, stehen sie in der Datei. In den Programmen selbst habe ich noch keine solche Datei geöffnet, nur mit einem eigenen Test zurückgelesen.
- **HUD-Stil TORONTOFPV** im Comic-Look, mit Herzen für den Akku, und das Farbschema **EXPLODING HEART**. Die Idee und die Farben kamen von TorontoFPV.
- **Temperatur in jedem HUD-Stil**.
- **Sieben Sprachen**: Französisch ist dazugekommen. Auch die Untertitel der Aufnahmen (.srt) kommen in deiner Sprache.
- **Glättung RUHIG** (LINK › Glättung, Profil EIGENE), experimentell: weniger Sprünge im Bild, dafür etwa 7 ms mehr Latenz.
- **Nur ein Spiel gleichzeitig**: Trick-Zähler und Rennen laufen nicht mehr zusammen.
- **Behoben**: Über eine Menüzeile zu gehen verstellt nichts mehr, und eine beschädigte Aufnahme bringt den VRX nicht mehr zum Absturz.
- **Patcher**: in sieben Sprachen. Unser Paket ist nur noch 30 MB groß. Beim ersten Mal lädt der Patcher dazu rund 66 MB von fpvOS und rund 350 MB von Caddx. Für die Air Unit sind es rund 16 MB.
- **Patcher fürs Android-Handy**, als Anhang im Release. Er ist nur im Modell am PC getestet und lief noch auf keinem echten Handy. [Was du brauchst und was damit geht](README.md#handy-app).

**Was geprüft ist:** Am 26. Dezember habe ich meine Ascent Lite+ mit dem VRX Pro über Funk von Air 1.12 auf 1.14 aktualisiert und bin danach zweimal geflogen, 18 und 36 Sekunden, bis 19 m weit. Laut Log ging kein Bild verloren und die Verbindung riss nie ab. Während das Update gesendet wird, ruckelt das Bild, das ist normal. Diese Version unterscheidet sich davon nur in einer Zeile im Log. Noch nicht auf echter Hardware geprüft: große Entfernung, lange Flüge und Air 1.14 mit diesem Patcher per USB. Abriss und Wiederverbinden sowie Air 1.12 und 1.13 sind in nachgebauten Geräten am PC geprüft. Erst ohne Propeller testen, mit einem Lüfter auf der Air Unit, danach nah und niedrig fliegen.

**Zurück zu 1.12.3:** Das geht über die Liste im Patcher nicht mehr. Für den VRX Pro reicht sie bis 1.12.5 zurück, für die Air Unit bietet sie nur noch Air 1.14 an.

## 1.12.5 Beta 3 (VRX), 25.12.2026
Vorabversion, die normale Version bleibt 1.12.3. Wer die Beta 2 auf dem P1 HD VRX oder dem Ascent VRX ohne Pro hat, sollte vor dem nächsten Flug auf die Beta 3 gehen. Neu sind nur die Pakete für die VRX. Patcher, Handy-App und die Pakete für die Air Units bleiben die aus der [Beta 2](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2). Die Korrektur ist am PC geprüft, auf einem echten P1 noch nicht. Installieren und zurück: siehe [Beta-Bereich der README](README.md#beta).
- **Absturz des VRX über die Galerie**: Wer im Livebild auf Zurück drückt, öffnet die Galerie. Sie braucht rund 40 MB Speicher, der P1 HD VRX hat beim Livebild aber nur etwa 15 MB frei. In den Logs eines Testers endete das VRX-Programm danach dreimal, einmal blieb das Bild stehen. Sehr wahrscheinlich war das die Ursache. Jetzt prüft der VRX vorher den Speicher. Reicht er nicht, bleibt das Livebild da, und unten steht kurz „GALERIE: ZU WENIG SPEICHER“. Für das Crash-Replay gilt das auch. Auf dem P1 HD VRX geht die Galerie damit praktisch nicht mehr auf, auch ohne Livebild. Deine Aufnahmen kannst du am PC von der Karte ansehen. Der Ascent VRX ohne Pro bekommt denselben Schutz. Auf dem VRX Pro ist genug Speicher frei, dort öffnet die Galerie wie bisher.
- **Temperatur in jedem HUD-Stil**: ARENA, ARENA FULL, JET, ANALOG und SQUAD zeigen sie jetzt auch. Manche Stile zeigen nur das heißeste Teil, also Air Unit, VRX oder Flight Controller.
- **ARENA auf dem P1**: Latenz und Balken stimmen jetzt. Bisher stand dort keine Zahl, und der Balken war immer voll.

## 1.12.5 Beta 2 (VRX Pro) + Air 1.14 (Ascent Lite+) + Patcher 1.12.5 Beta 2, 25.12.2026
Vorabversion auf Grundlage der 1.12.5 Beta 1, die normale Version bleibt 1.12.3. P1 AIO und Nexus X5/X5S liefen noch nie auf einem echten Gerät, sie können dabei kaputtgehen. Installieren und zurück: siehe [Beta-Bereich der README](README.md#beta).
- **Air 1.14 für die Ascent Lite+**: Sie baut auf der Caddx-Firmware 18.21.17 auf und geht deshalb auch auf eine Lite+ mit Caddx 18.21.17 oder 18.21.18. Solche Geräte lehnen Air 1.12 und 1.13 ab. Von Caddx lädt der Patcher dafür nur noch rund 16 MB statt rund 350 MB, beim VRX Pro bleibt es bei rund 350 MB. Ist die Caddx-Firmware auf der Air Unit älter als 16.4.4, lehnt der Patcher ab: Dann zuerst mit dem PC Tool von Caddx aktualisieren.
- **Stromausfall beim Schreiben der Air Unit**: Air 1.12 und 1.13 schreiben beim Flashen auch den Bootloader. Fällt genau dann der Strom aus, startet die Air Unit nicht mehr. Air 1.14 lässt den Bootloader in Ruhe, und im Modell am PC startet die Air Unit nach einem Stromausfall wieder. Auf einem echten Gerät hat das noch niemand ausprobiert, also trotzdem nichts abziehen.
- **Ascent Lite ohne Plus**: Das Paket für die Lite+ ist auch für sie gedacht. Auf einer echten Lite lief PandoraOS noch nie.
- **Air-Update über Funk**: Läuft auf der Ascent Lite+ oder Lite schon Air 1.12 oder 1.13, bietet der VRX Pro Air 1.14 selbst an. Über Funk kommt aber nur das Air-Programm. Die neue Funkfirmware und den neuen Updater bekommst du nur per USB. Der Patcher zeigt nach einem Funk-Update weiter die alte Version an, zum Beispiel „Air 1.13“. P1 HD VRX und Ascent VRX ohne Pro bieten das Update nicht an, und beim Nexus geht es nur per USB.
- **Verbinden nach dem Einschalten**: Im Modell blieb der VRX Pro manchmal bei der Suche nach der Air Unit hängen und verband sich nicht mehr. Das ist behoben. Für Ascent Lite+ und Lite mit Air 1.14 per USB ist ein zweiter Fehler behoben: Die Air Unit konnte gleich nach dem Verbinden den Kanal wechseln, und die Verbindung riss wieder ab. Beides ist bisher nur im Modell geprüft. P1 HD VRX und Ascent VRX ohne Pro behalten die bisherige Funkfirmware und der Nexus die von Caddx, für sie gilt das nicht.
- **BETAFPV P1 AIO**: Die erste Version für dieses Board. Sie braucht die BETAFPV-Firmware 2.1.2, mit einer anderen bricht der Patcher ab. Er meldet sich selbst auf dem Board an und fragt nur nach einem Kennwort, wenn das Board die Anmeldung ablehnt. Die Original-Firmware bleibt auf dem Board, und der Patcher startet PandoraOS erst einmal zur Probe, bevor er es fest einstellt.
- **Caddx Nexus X5/X5S**: Die erste Version für dieses AIO, mit einem eigenen Paket von Air 1.14. Sie braucht die Caddx-Firmware 18.21.17 oder 18.21.18. Beschrieben wird nur der Videosender, die Flugsteuerung liest der Patcher nur aus. Betaflight und deine Einstellungen dort bleiben, wie sie sind.
- **VRX Pro, kleineres Paket**: Unser Paket ist nur noch 30 MB groß. Den Kernel und die freien Programme lädt der Patcher beim ersten Mal direkt vom öffentlichen Release von fpvOS (rund 66 MB, einmalig) und vergleicht die Prüfsumme. Dafür brauchst du den Patcher der Beta 2, ältere lehnen das Paket ab.
- **P1 HD VRX und Ascent VRX ohne Pro**: Bricht die Verbindung nach einem Livebild ab, steht jetzt „Suche Air Unit …“ im Bild. Bisher blieb der Schirm schwarz. Im Log steht mehr für die Fehlersuche.
- **Sichereres Update für den Ascent VRX ohne Pro**: Kernel und Gerätebaum gibt es auf ihm nur einmal. Bisher hat jedes Update beide neu geschrieben, und ein Stromausfall dabei konnte ihn unbrauchbar machen. Jetzt bleiben sie stehen, wenn sich nichts geändert hat. Bei der ersten Installation, beim Rückweg und beim Update von Beta 1 werden sie weiter geschrieben, da darf der Strom nicht ausfallen.
- **Schutz bei OpenIPC**: Läuft OpenIPC auf einer Air Unit von Caddx oder dem P1 AIO, schreiben Patcher und Handy-App nichts. Geh dann zuerst mit dem Werkzeug von OpenIPC zurück auf die Original-Firmware. Sonst könnte die Original-Firmware überschrieben werden, die noch auf dem Gerät liegt.
- **Nur ein Spiel gleichzeitig**: Trick-Zähler und Rennen laufen nicht mehr zusammen. Schaltest du eins ein, geht das andere aus, und der VRX sagt es dir im Bild.
- **Behoben aus Beta 1**: Die Animation beim Armen liegt nicht mehr über Uhr, Aufnahme-Anzeige und Warnungen. Steht schon eine Warnung im Bild, kommt sie gar nicht. Wechselst du bei TORONTOFPV die Akzentfarbe, bereitet der VRX die Bilder des Stils nach und nach vor statt auf einmal. Im Modell blieb die Ascent Lite+ nach der Installation selten ohne Neustart stehen, das ist behoben.
- **Game-Boy-Emulator**: Er ist wegen einer Lizenz neu gebaut und lief noch auf keinem VRX.
- **Quelltexte**: Die Quelltexte der freien Programme liegen dem Release bei.
- **Kleiner Bonus: Patcher fürs Android-Handy**: Er ist nur im Modell am PC getestet und lief noch auf keinem echten Handy. Die Datei heißt [PandoraOS-Patcher-Android-1.12.5-beta2.apk](https://github.com/PandorasBuechse/PandoraOS/releases/download/v1.12.5-beta2/PandoraOS-Patcher-Android-1.12.5-beta2.apk) (rund 5,1 MB). Du brauchst Android 8.0 oder neuer mit 64 Bit, ein USB-Datenkabel oder einen OTG-Adapter und mindestens 25 % Akku oder das Ladegerät. Für die Karte des VRX Pro brauchst du außerdem einen USB-Kartenleser, der Kartenschacht im Handy geht dafür nicht, dazu rund 2 GB freien Speicher und beim ersten Mal etwa 450 MB Download. Neue Versionen meldet die App, installieren musst du sie selbst. Er beschreibt die Karte des VRX Pro und kann Einbau, Update und Rückweg bei Ascent Lite+, Lite, Ascent VRX ohne Pro und Nexus X5/X5S. P1 HD VRX, P1 Air Unit und P1 AIO kann er nur updaten und zurücksetzen, die erste Installation geht dort nur am PC.
- **Bekannter Fehler, noch offen**: Bei einem Tester ging mit dem P1 VRX Nano nach dem Trennen der Air Unit einige Minuten lang nichts mehr, auch das Menü nicht. Danach startete der VRX neu. Das war mit einer früheren Testversion. Die Ursache ist unbekannt, es kann also auch mit der Beta 2 passieren. Hast du das auch, schick mir bitte das Log.

## 1.12.5 Beta 1 (VRX Pro) + Patcher 1.12.5 Beta 1, Air 1.13 unverändert
Kleine Vorabversion auf Grundlage der 1.12.4 Beta, die normale Version bleibt 1.12.3. Installieren: siehe [Release-Seite](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta1).
- **HUD-Stil TORONTOFPV**: Comic-Look in Weiß, Grau, Schwarz und Pink, der Akku wird mit Herzen angezeigt. Beim Armen platzt ein Herz und ARMED! springt heraus. Der Stil stellt die Akzentfarbe auf EXPLODING HEART, beim Wechsel zu einem anderen Stil kommt die alte Farbe zurück. Auch für P1 HD VRX und Ascent VRX ohne Pro. Bisher nur am PC geprüft.
- **HUD auf P1 und Ascent VRX**: Das Zeichnen braucht weniger Rechenzeit, auch bei den anderen Stilen.
- **Patcher**: Die Funkwerte von Caddx stecken nicht mehr im Download für den VRX Pro. Der Patcher holt sie auf deinem PC aus der Original-Firmware von Caddx, das fertige Image bleibt gleich.

## 1.12.4 Beta (VRX Pro) + Air 1.13 (Ascent Lite+) + Patcher 1.12.4
Vorabversion zum Testen, die normale Version bleibt 1.12.3. Gegen die Ruckler gehören VRX und Air Unit zusammen aktualisiert. Installieren und zurück: siehe [Release-Seite](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.4-beta).
- **Ruckler**: Eine Ursache ist gefunden und behoben: Die Air Unit hat das Bild nach kurzen Funkstörungen zu früh angehalten, es stand dann 70 bis 250 ms. Bisher ist das nur am PC geprüft. Damit es wirkt, brauchst du die Beta auf dem VRX und Air 1.13 auf der Air Unit.
- **Neue Air-Version über Funk**: Air 1.13 steckt in der Beta des VRX. Läuft auf deiner Ascent Lite+ schon Air 1.12, bietet der VRX das Update nach dem Verbinden selbst an. Von Air 1.10.1 oder älter und von der Caddx-Firmware aus geht es einmal per USB mit dem Patcher.
- **Sieben Sprachen**: Französisch ist dazugekommen. Beim ersten Start fragt der VRX nach der Sprache, Englisch ist vorausgewählt. Hast du schon eine Sprache gewählt, bleibt sie. Auch die Untertitel der Aufnahmen (.srt) kommen jetzt in deiner Sprache.
- **Farbschema EXPLODING HEART**: Pink, Weiß, Grau und Schwarz, unter DISPLAY › Akzentfarbe. Gewünscht von TorontoFPV.
- **Patcher in sieben Sprachen**: Umschalten oben rechts, Standard ist Englisch.
- **Beta-Schalter im Patcher**: Unter „Weitere Optionen“. Er zeigt Vorabversionen und Geräte, die noch getestet werden, ab Werk ist er aus.
- **Neue Geräte, nur als Beta**: BETAFPV P1 HD VRX (Standard und Nano), BETAFPV P1 Air Unit und Caddx Ascent VRX ohne Pro. Diese Geräte können dabei kaputtgehen.
- **Glättung RUHIG**: Eine dritte Einstellung unter LINK › Glättung (Profil EIGENE), noch experimentell: weniger Sprünge im Bild, dafür etwa 7 ms mehr Latenz. Standard bleibt AN.
- **Menü**: Über eine Zeile zu gehen verstellt nichts mehr. Bisher konnte dabei die Sendeleistung in der Anzeige von 25 auf 500 mW springen und wurde mit dem nächsten OK auch so eingestellt (bei Air Units mit Caddx-Firmware oder alter Air-Version). Die Kamera-Neigung verlor ihr AUTO.
- **Aufnahmen**: Eine beschädigte Aufnahme bringt das Programm nicht mehr zum Absturz.
- **Profil vom Handy**: Stellt jetzt auch die Funk-Wiederholungen mit um.
- **JET-HUD**: Der Trick-Zähler liegt nicht mehr auf der Aufnahme-Anzeige.
- **Air 1.13**: Nach einem Abriss kommt das Bild ohne die halbe Sekunde Wartezeit zurück. Bleibt die Kamera stehen, startet die Air Unit sie selbst neu. Ein einzelner falscher Temperaturwert löst keinen Neustart mehr aus. Im Dunkeln belichtet die Kamera kürzer, damit schnelle Bewegungen schärfer bleiben. Alles bisher nur am PC geprüft.

## 1.12.3 (VRX Pro) + Patcher 1.12.3, Air 1.12 unverändert
Dein Handy oder PC kann den VRX jetzt als Webcam sehen, die Renntore sind besser zu erkennen und bei vollen HV-LiPos stimmt die Spannung. Dafür die SD-Karte mit dem Patcher 1.12.3 neu patchen, die Air Unit bleibt auf Air 1.12.
- **USB-Kamera**: Der VRX meldet sich am USB-C-Anschluss als Webcam und zeigt dort das Bild mit HUD, zum Beispiel für die App USB Camera auf Android oder OBS am PC. 720p mit bis zu 60 oder 1080p mit bis zu 30 Bildern pro Sekunde, ohne Ton. Du brauchst ein USB-C-Datenkabel, ein reines Ladekabel reicht nicht. Einschalten unter AUFNAHME › USB-Kamera, ab Werk ist sie aus. Läuft gleichzeitig eine Aufnahme in einer anderen Größe, kommen über USB nur etwa 5 Bilder pro Sekunde.
- **Renntore**: Das nächste Tor hebt sich jetzt klar ab: dunkler Rand, Lichtstreifen, Pfeile in die Öffnung und richtige Beine. Den Weg dorthin zeigen Pfeile statt eines Balkens.
- **HV-LiPos**: Volle HV-Akkus mit 1 oder 2 Zellen zeigt der VRX jetzt mit der richtigen Spannung je Zelle und warnt nicht mehr zu früh. Ab 3 Zellen lässt sich das nicht sicher erkennen, dort in der Betaflight-CLI `set vbat_max_cell_voltage = 440` eingeben, danach `save`.
- **Crash-Replay**: Zeigt das ganze Bild, auch wenn die Bildgröße unter 100 % steht.
- **Trick-Zähler**: Sagt jetzt, wenn vom Flugcontroller keine Gyro-Daten kommen, statt stumm auf 0 zu bleiben.
- **Air-Update**: Der Hinweis auf ein Update der Air Unit kommt nur noch bei der Ascent Lite+.

## 1.12.2 (VRX Pro) + Patcher 1.12.2, Air 1.12 unverändert
Nach einem Crash siehst du die letzten 10 Sekunden noch einmal klein im Bild. Dazu eine Animation beim Armen, Ansagen auf dem Handy und viele behobene Fehler. Dafür die SD-Karte mit dem Patcher 1.12.2 neu patchen, die Air Unit bleibt auf Air 1.12.
- **Crash-Replay**: Nach einem Crash laufen die letzten 10 Sekunden davor klein im Bild in Schleife, bis du wieder armst. Jedes HUD hat dafür einen eigenen Rahmen. Verschieben oder ausblenden kannst du es im HUD-Editor.
- **Animation beim Armen**: Jedes HUD hat jetzt seine eigene. Sie kommt einmal pro Akku, beim ersten Armen.
- **Ansagen auf dem Handy**: Die Ansagen und Warntöne des VRX laufen jetzt auch über die Handyseite. Das ist für Brillen gedacht, die über HDMI keinen Ton ausgeben. Auf der Seite einmal auf den Ton-Knopf tippen.
- **Turtle und neue Flugmodi**: Das HUD zeigt, wenn der Turtle-Modus an ist, und kennt die Flugmodi ab Betaflight 2025.12.
- **Auto-Aufnahme AUS nimmt nichts mehr auf**: Bisher hat der VRX für den Crash-Assistenten trotzdem jeden Flug aufgenommen. Dafür gibt es jetzt einen eigenen Schalter unter SYSTEM › EXTRAS › Crash-Aufnahme, ab Werk aus.
- **Trick-Zähler**: Zählt jetzt auch mit Flugcontrollern, deren Sensor bis 32 g misst (z. B. IIM-42653). Bisher blieb er dort auf 0. Das ist am PC getestet. Ist der Zähler aus, steht im HUD auch nichts mehr davon.
- **Aufnahmen**: Halten einen Stromausfall besser aus. Zieht man mitten in der Aufnahme den Strom ab, ist die Datei danach lesbar.
- **Rennen**: Laufen bei einem Verbindungsabriss bis zu 10 Sekunden weiter.
- **Texte**: Rund 130 fehlende Texte auf Spanisch, Italienisch, Chinesisch und Japanisch ergänzt, lange Hilfetexte und Gründe fürs Nicht-Armen werden nicht mehr abgeschnitten.
- **Patcher 1.12.2**: Bricht die Windows-Frage ab, ob die Karte formatiert werden soll, und das Explorer-Fenster für die Karte bleibt zu.
- Bekannt: Bei HV-LiPos (4,35 V je Zelle) kann Betaflight frisch geladen eine Zelle zu viel zählen. Dann stimmt die Spannung je Zelle nicht und der VRX warnt zu früh. Abhilfe in der Betaflight-CLI: `set vbat_max_cell_voltage = 440`, danach `save`. Der VRX soll das mit dem nächsten Update selbst erkennen.

## 1.12.1 (VRX Pro), Air 1.12 und Patcher 1.12 unverändert
Ein ruhigeres Bild und eine Kamera-Neigung, die stimmt. Dafür reicht es, die SD-Karte neu zu patchen.
- **Kein Ruckeln mehr durch die Bildauswertung**: Seit 1.12 lief die Auswertung für Höhe und Geschwindigkeit in jedem Flug mit, auch wenn das HUD diese Werte gar nicht zeigt. Der VRX hat dadurch doppelt so viele Bilder ausgelassen wie mit 1.11, und das Bild kam etwa 7 ms später. Jetzt läuft sie nur noch beim JET-, ANALOG- und TAKTIK-HUD und bei Rennen, und nur noch 20-mal pro Sekunde. Im Test ist das Bild wieder so ruhig wie mit 1.11 (etwa 27 ms), auch mit dem JET-HUD.
- **Kamera-Neigung AUTO misst richtig**: Bei schnellen, tiefen Flügen über freier Fläche kam der Winkel bisher viel zu groß heraus (am PC nachgestellt: 13 bis 32° statt 8°). Jetzt rechnet der VRX die Bewegung der Drohne heraus. Im Flug: 8,2 bis 8,7° bei einer Kamera mit 8°.
- **Mehr Bilder mit Boden**: Ein Baum oder eine Kante vor dem Himmel kostet keine Bodenpunkte mehr. Das hilft Höhe und Geschwindigkeit im Garten und im Park.
- Bekannt: Nach dem Patchen kann Windows noch ein Explorer-Fenster für die Karte öffnen. Das kannst du einfach schließen, daran arbeite ich.

## 1.12 (VRX Pro) + Air 1.12 (Ascent Lite+) + Patcher 1.12
Virtuelle Rennstrecken im Bild, ganz ohne GPS. Dazu ein repariertes JET-HUD, eine flüssigere KI-Erkennung und Air-Updates über Funk.

**Neu in 1.12 (VRX Pro)**
- **Virtuelle Rennstrecken (frühes Stadium)**: Tore im Bild, Rundenzeiten, Zwischenzeiten, Abstand zur besten Runde und eine Linie zum nächsten Tor. Ohne GPS: Die Strecke beginnt dort, wo die Drohne beim Armen steht, in ihrer Blickrichtung. Wo die Drohne ist, rechnet der VRX aus Gyro, Beschleunigung und dem Bild.
  - Fünf Strecken sind eingebaut: ERSTE RUNDE, ACHT, SLALOM + DIVE, SPRINT und WHOOP-KREIS, jede in 100, 75, 50, 35, 25 und 15 % Größe.
  - **Eigene Strecken aus Uncrashed**: Der Patcher holt Rennen aus Uncrashed auf die Karte. Das geht mit Community-Maps aus dem Steam Workshop genauso wie mit Maps, die du selbst im Editor von Uncrashed baust.
  - Die besten Zeiten jeder Strecke und Größe stehen auf der Karte. Rennzeiten auf der Online-Bestenliste kommen mit einem späteren Update (nur bei 100 %).
  - **Noch früh:** Die Position verschiebt sich mit der Zeit um ein paar Meter, Wind verfälscht sie, und das Dive-Tor bei SLALOM + DIVE wird noch nicht zuverlässig gezählt. Die Strecke weiß nicht, wo bei dir Bäume oder Wände stehen: Such dir eine freie Fläche und eine passende Größe. Am besten fängst du mit WHOOP-KREIS (6 × 4 m) an.
  - So geht's: **TRICKS & RENNEN › Rennstrecken**, Strecke wählen, Drohne auf den Startplatz, armen. Der Rennmodus muss jedes Mal von Hand eingeschaltet werden. Braucht PandoraOS Air 1.12.
- **Höhe und Geschwindigkeit aus dem Bild**: Aus der Bewegung des Bodens im Bild und dem Beschleunigungssensor rechnet der VRX Höhe über dem Boden und Geschwindigkeit, ohne GPS. Das JET-HUD zeigt beides, die Rennstrecken nutzen die Geschwindigkeit.
- **Kamera-Neigung**: Beim ersten JET-HUD oder Rennen fragt der VRX, wie weit die Kamera nach oben geneigt ist. Ab Werk steht sie auf AUTO, dann misst der VRX sie im Flug selbst. Ändern unter **HUD › Kamera-Neigung**.
- **JET-HUD repariert**: Der Horizont kommt jetzt direkt aus der Lage von Betaflight, ohne Pitch- und Roll-Elemente im Betaflight-OSD. Er steht richtig herum (ein Sturzflug sah vorher wie ein Steigflug aus), läuft flüssig mit, steht schon am Boden und passt zur echten Linse. Kompass, Geschwindigkeit und Höhe gehen ohne GPS.
- **KI-Erkennung flüssiger**: bis 40 statt 20 Bilder pro Sekunde. Jeder Kasten wird verfolgt und gleitet mit, statt zu springen. Im Test mit Kurven lag ein Kasten im Schnitt 2,0 % der Bildbreite neben dem Objekt (vorher 5,9 %) und war in 95 % der Bilder zu sehen (vorher 84 %).
- **Air Unit veraltet?** Nach dem Verbinden vergleicht der VRX die Version der Air Unit mit der, die er dabeihat. Ist sie älter, bietet er das Update über Funk an, nie im Flug.
- **Feiertagsgruß im Startbild**: Weihnachten, Neujahr, Ostern, Halloween, 4th of July und Thanksgiving, von Drohnen geschrieben. Abschalten unter SYSTEM › Feiertagsgruß.
- **Eigener Menüpunkt TRICKS & RENNEN**: Trick-Zähler, Highlight-Clips, Highscores und Rennstrecken stehen jetzt dort statt unter SYSTEM › EXTRAS.

**Air 1.12 (Ascent Lite+)**
- **Updates über Funk, ohne Kabel**: Air 1.12 einmal mit dem Patcher per USB aufspielen. Danach bringt der VRX neue Air-Versionen selbst über Funk auf die Air Unit (INFO › Air-Update, oder die Abfrage nach dem Verbinden). Bis Air 1.10.1 hat das Update über Funk jedes echte Programm abgelehnt, darum braucht es dieses eine Mal das Kabel.
- Liest Gyro und Lage vom Flugcontroller öfter (beides 43-mal pro Sekunde, vorher 28- und 5-mal), für die Rennstrecken, und die Lage auch am Boden, für den JET-Horizont.

**Patcher 1.12**
- **Rennstrecken aus Uncrashed**: Der Patcher sucht Uncrashed-Maps auf dem PC (Steam Workshop und eigene), zeigt sie mit Vorschaubild und kopiert die gewählten als Strecke auf die Karte. Maps ohne Rennen sind ausgegraut.
- Die Karte ist direkt nach dem Patchen am PC nutzbar: Der Patcher legt den Bereich für die Aufnahmen gleich selbst an.
- Das leere Explorer-Fenster nach dem Patchen geht von selbst wieder zu.
- Patcher 1.11 bietet das Update beim Start selbst an.

## 1.11 (VRX Pro) + Patcher 1.11, Air 1.10.1 (Ascent Lite+) unverändert
Die Online-Bestenliste für den Trick-Zähler, und der VRX wertet Flüge jetzt genauso wie sie. Dafür reicht es, die SD-Karte neu zu patchen.
- **Online-Bestenliste** ([pandorasbuechse.github.io/PandoraOS/highscores](https://pandorasbuechse.github.io/PandoraOS/highscores/)): den Ordner `PandoraOS/Flights` von der SD-Karte hochladen, die Liste zeigt die beste Minute jedes Piloten. Ein Klick auf einen Flug zeigt jeden Trick mit Zeit, Punkten, Combo und Abzug. Dazu Listen für den besten Trick, die längste Combo und die meisten verschiedenen Tricks, jeweils für alle Zeit und für diese Woche.
- **Neue Wertung, auf dem VRX und online gleich:**
  - Die Wertung eines Flugs ist seine **beste Minute**: die meisten Punkte innerhalb von 60 Sekunden, gezählt ab einem Trick. Ein großer Akku bringt so keinen Vorteil. Der Flugbericht zeigt sie als BESTE MINUTE, daneben „gesamt“ mit allen Punkten des Flugs, wenn es mehr sind.
  - **Wiederholungen**: Derselbe Trick innerhalb einer Minute bringt 100, 75, 50, danach 25 %.
  - Die Combo bleibt: Jeder weitere Trick innerhalb von 2,5 s bringt 25 % mehr, bis zum Doppelten. Ein Crash zählt weiter nicht.
  - Die Erkennung selbst ist dieselbe wie in 1.10.1 (in 300 Testflügen 3990 von 3990 Tricks gleich).
  - Die Highscore-Liste auf der Karte sortiert nach der besten Minute. Die alte Liste wird beim ersten Start in `highscores-bis-1.10.txt` umbenannt.
- **Flugdateien** (`PandoraOS/Flights/PF-….pflight`): Jeder Flug mit Tricks wird mit den Gyro-Daten gespeichert und mit einem eigenen Schlüssel des VRX unterschrieben (Ed25519 mit Monocypher; der Schlüssel `PandoraOS/pilot.key` entsteht beim ersten Flug). Der Name kommt aus SYSTEM › Pilotenname. Der erste VRX, der einen Namen hochlädt, behält ihn. Darum `pilot.key` nicht löschen und an niemanden weitergeben, bei einer neuen Karte einfach mitkopieren. Ins Internet geht nur, was du selbst hochlädst: Name, Versionen, die Gyro-Daten des Flugs und der öffentliche Teil deines Schlüssels, keine GPS-Daten.
- **So prüft der Server**: die Unterschrift, die Reihenfolge der Flugdateien, die Gyro-Daten (Takt, eingefrorene Werte, Drehraten) und die Versionen (VRX 1.11, Air 1.9 oder neuer). Dann rechnet er den Flug mit dem Code des VRX neu. Flüge in den Top 10 brauchen zusätzlich ihren Highlight-Clip: Die Seite verkleinert ihn im Browser auf 320 Pixel Breite, ein Programm auf GitHub vergleicht die Bewegung im Bild mit den Gyro-Daten.
- **Patcher 1.11**: wie 1.10.1, neue Versionsnummer, jetzt auch in den Windows-Dateieigenschaften. Patcher 1.10.1 bietet das Update beim Start selbst an.

## 1.10.1 (VRX Pro) + Air 1.10.1 (Ascent Lite+) + Patcher 1.10.1
Neuer HUD-Stil SQUADDING QUADS mit eigenen Sprachansagen, Spiele im VRX, Temperaturen im TELEMETRIE-HUD und ein feinerer Kamera-Sync. Für den feineren Kamera-Sync braucht die Air Unit Air 1.10.1, alles andere geht mit neu gepatchter SD-Karte.
- **HUD-Stil SQUADDING QUADS** (HUD › HUD-Stil, auch im Patcher): Comic-Look, gemacht für den YouTube-Kanal [Squadding Quads](https://www.youtube.com/@squaddingquads).
  - Beim Armen springt „SEND IT!“ ins Bild, beim Disarmen „DISARMED“. Bei niedrigem Akku kommt „HEAD HOME?!“, bei kritischem „LAND NOW!“, das nach ein paar Sekunden klein unter die Flugzeit rutscht. Die normale Akku-Warnung entfällt in diesem Stil.
  - Tricks erscheinen als Comic-Sterne rechts neben der Bildmitte, mit Punkten, Combo und „NEW!“ beim ersten Mal.
  - Mit SYSTEM › Sprachansagen spricht der Stil eigene englische Ansagen (Stimme John, mit Piper erzeugt): „Send it!“ beim Armen und „That's a wrap!“ beim Disarmen schon bei WICHTIGES, dazu jeder Trick, „Combo!“, „New trick!“, „Battery low! Head home!“ und mehr. Die anderen Stile behalten die normalen Ansagen in der Menüsprache.
- **Spiele** (SYSTEM › EXTRAS › Spiele): DOOM mit Freedoom, die PandoraOS Arcade (BLOCKS, SNAKE, BRICKS, PADDLE, DRONE RUN) und eigene NES- und Game-Boy-Spiele. Die `.nes`-, `.gb`-, `.gbc`- oder `.zip`-Dateien von Spielen, die du besitzt, kommen in `PandoraOS/Games` auf die Karte, eine eigene `DOOM.WAD` oder `DOOM2.WAD` nach `PandoraOS/Doom`. Ton über HDMI. Nur solange die Drohne nicht scharf ist: Armen beendet ein Spiel, BACK zwei Sekunden halten auch.
- **TELEMETRIE**: Die Temperaturen von VRX, VTX und FC laufen als Verlauf in einer Karte, dort wo bisher die SNR-Kurve war. Im Akku-Block steht die Spannung pro Zelle des VRX-Akkus.
- **Kamera-Sync** stellt die Kamera in Hundertstel-Zeilen nach statt in ganzen Zeilen und kann die Bilder auch kürzer machen, nicht nur länger. Braucht Air 1.10.1.
- **Aufnahmegröße** (DVR › Aufnahmegröße, auch im Patcher): BILDSCHIRM (wie bisher, an der BoxPro+ 1080p) oder 720p. Bei 720p wird die Aufnahme auf 1280 Pixel Breite verkleinert: kleinere Dateien, etwa halb so viel Arbeit für den VRX, das HUD etwas weniger scharf.
- **Highlight-Clips**: Ein Stück wird nie länger als eine Minute, auch wenn viele Tricks dicht hintereinander kommen. Clips aus Aufnahmen in H.264 brachen ab und gehen jetzt. Ein Trick, dessen Schlüsselbild mehr als 10 s davor liegt, bleibt draußen, sonst wäre der Clip nur der Anfang der Aufnahme.
- **Prüfseite** auf der WLAN-Seite des VRX unter `/test`: Livebild, Status, Versionen und Log. Tasten und Neustart gehen dort nur, wenn die Drohne sicher nicht scharf ist.
- Der VRX schreibt alle 5 s ins Log, womit er beschäftigt ist (Kerne, Takt, GPU, Speicher, Temperaturen). Das hilft bei Fehlersuche.
- **Air 1.10.1**: Bei 100 fps nutzt die Kamera den 120-fps-Modus des Sensors (1856 × 1044, 97 % des Bildfelds) und liest jedes Bild in etwa 7,8 statt 8,3 ms aus. Dazu der feinere Kamera-Sync. Der VRX bietet das Update auch über Funk an (INFO › Air-Update).
- **Patcher 1.10.1**: wie 1.10, neue Versionsnummer. Patcher 1.10 bietet das Update beim Start selbst an.

## 1.10 (VRX Pro) + Patcher 1.10, Air 1.9 (Ascent Lite+) unverändert
Sprachansagen, Highlight-Clips und „Warum armt sie nicht?“. Dafür reicht es, die SD-Karte neu zu patchen.
- **Sprachansagen** (SYSTEM › Sprachansagen, Standard AUS): Der VRX sagt Dinge über den HDMI-Ton der Brille an, auf Deutsch oder Englisch, je nach Menüsprache.
  - **WICHTIGES**: Akku niedrig und kritisch, VRX-Akku niedrig, Signal schwach, Bild weg und wieder da, Aufnahme an und aus, keine Daten vom Flugcontroller, Armen gesperrt.
  - **ERWEITERT**: dazu Armed und Disarmed, jeder Trick (ein einfacher Roll nur beim ersten Mal, „Neu!“ beim ersten Mal eines Tricks), Crash (ein harter Schlag über 6 g im Flug), neuer Highscore und jede Flugminute.
  - Der Ton bleibt für mehrere Ansagen hintereinander offen, mit kurzer Stille davor und danach. Sonst verschluckt die Brille kurze Ansagen oder schneidet das Ende ab. Im Test kamen alle Ansagen vollständig, etwa 0,3 s nach dem Ereignis.
  - Geht nur, wenn die Brille HDMI-Ton ausgibt. Die Ansagen sind vorab mit Piper erzeugt (Stimmen Thorsten, CC0, und LJ Speech, gemeinfrei) und liegen als WAV-Dateien auf dem VRX.
- **Highlight-Clips** (SYSTEM › EXTRAS › Highlight-Clips, Standard AN, braucht den Trick-Zähler): Nach einer Aufnahme mit Tricks entsteht daneben ein kurzer Clip nur mit den Tricks (`…_highlights.mp4`, auch in der Galerie).
  - Ab dem Schlüsselbild vor jedem Trick (2,5 s davor) bis 1,6 s danach, nahe Stücke zusammengelegt, höchstens eine Minute. Bild und Ton werden nur kopiert, nicht neu kodiert.
  - Unten im Bild steht, wie weit der Clip ist, danach „fertig“. Bei einem langen Flug in 1080p dauert das rund 20 s. Läuft eine neue Aufnahme, wartet der Clip.
  - Wird der VRX vorher ausgeschaltet, macht er den Clip beim nächsten Start fertig. Die Trick-Zeiten stehen dafür in `PandoraOS/highlights-pending.txt` auf der Karte.
- **Warum armt sie nicht?**: Sperrt Betaflight das Armen und man legt den Arm-Schalter um, zeigt eine Karte bis zu drei Gründe in Klartext und was zu tun ist, z. B. „Gas ganz runter“ oder „Prearm fehlt“.
- **TELEMETRIE** ist der Standard-HUD-Stil bei einer neuen Installation. Wer schon einen Stil gewählt hat, behält ihn.
- **Klemmende Taste**: Eine Taste am VRX, die 10 Sekunden am Stück gedrückt erscheint (klemmt, das Gehäuse drückt drauf, Feuchtigkeit), wird ignoriert, bis sie losgelassen wird. Das Menü läuft dann nicht mehr von selbst, und Sticks oder Handyseite gehen weiter. Gilt für VRX Pro und Ascent VRX.
- **Startbild**: Das Hintergrundvideo hinter dem Startbild wird nicht mehr dekodiert, das Leuchten hinter der Box ist eine statt sieben Flächen, und die Bilder kommen im Takt der Brille. Das Startbild sieht gleich aus.
- **Patcher 1.10**: Auf der Einstellungsseite stehen die Sprachansagen (Gruppe HUD) und die Highlight-Clips (Gruppe Extras). Patcher 1.9 bietet das Update beim Start selbst an.

## 1.9 (VRX Pro) + Air 1.9 (Ascent Lite+) + Patcher 1.9
Trick-Zähler, Signal-Kompass, Crash-Assistent und ein neues Startbild. Für alles Neue müssen SD-Karte und Air Unit neu gepatcht werden.
- **Trick-Zähler** (SYSTEM › EXTRAS › Trick-Zähler, Standard AUS): Der VRX erkennt Tricks am Gyro des Flugcontrollers und gibt Punkte. Erkannt werden Front und Back Flip, Double und Triple Flip, Roll, Double und Triple Roll, Power Loop, Split-S, Matty Flip, Juicy Flip, Corkscrew, Rubik's Cube, Yaw Spin, Double Yaw Spin und Tornado. Folgt ein Trick innerhalb von 2,5 s auf den nächsten, ist es eine Combo: Jeder weitere Trick bringt 25 % mehr Punkte, bis zum Doppelten. Ein Absturz zählt nicht.
  - Jeder Trick erscheint kurz im Bild, in jedem der 17 HUD-Stile im eigenen Look. Klappt ein Trick zum ersten Mal, steht **NEU!** dabei.
  - Der Flugbericht zeigt die Punkte des Flugs, den besten Trick und jeden Trick mit Anzahl.
  - Die zehn besten Flüge kommen auf die Highscore-Liste auf der SD-Karte (SYSTEM › EXTRAS › Highscores, Datei `PandoraOS/highscores.txt`). Neu patchen lässt sie stehen. Der Patcher löscht sie nur, wenn man auf der Einstellungsseite **Highscores zurücksetzen** ankreuzt. Dann fängt auch die NEU!-Liste von vorn an.
  - In Betaflight ist nichts einzustellen. Der VRX nimmt den Gyro so, wie ihn die Firmware schickt (ältere Betaflight-Versionen in Grad pro Sekunde, neuere als Rohwerte des Sensors), und merkt selbst, welche Einheit es ist.
  - Im Testflug hat der VRX Rolls, Double Roll, Power Loops und einen Yaw Spin richtig erkannt.
- **Signal-Kompass** (SYSTEM › EXTRAS › Signal-Kompass, Standard AN): Wird das Bild im Flug schwach, zeigt ein Pfeil zurück dorthin, wo das Signal zuletzt gut war, und wie weit man drehen muss. Mit GPS zeigt er auf diese Stelle, ohne GPS den Weg zurück, den man gekommen ist.
- **Crash-Assistent** (SYSTEM › EXTRAS › Crash-Assistent, Standard AN): Ist das Bild im Flug weg, zeigt der VRX nach dem Wiederverbinden, was die Drohne danach gemacht hat: wie lange sie noch geflogen ist, Aufprall, wie sie liegt, Sticks, Drehung, verlorene Höhe und die letzte GPS-Position. Das kommt aus der Black Box der Air Unit, die immer die letzten 30 s mitschreibt (mit Air 1.9). OK spielt die letzten Sekunden in Zeitlupe ab, RECHTS öffnet den Drohnenfinder. Bei Auto-Aufnahme AUS nimmt der VRX dafür jeden Flug auf und löscht die Aufnahme wieder, wenn nichts passiert ist.
- **Air-Update über Funk** (INFO › Air-Update): Ab Air 1.9 kann der VRX das Programm der Air Unit über Funk aufspielen, ohne Kabel und ohne Patcher. Das geht nur, wenn die Drohne nicht scharf ist. Das neue Programm wird geprüft und bleibt nur, wenn der VRX danach ein Bild bekommt. Sonst startet die Air Unit wieder mit dem alten, und das alte bleibt zum Zurückgehen auf der Air Unit. Das erste Mal muss Air 1.9 mit dem Patcher drauf. Richtig nützlich wird das erst mit der nächsten Air-Version.
- **Betaflight-Menü**: Das Stick-Menü des VRX konnte nebenbei das OSD-Menü von Betaflight öffnen (Yaw links und Pitch hoch). Mit ausgeblendetem Betaflight-OSD sah man das nicht, und die Drohne ließ sich nicht mehr armen.
  - Geht das Betaflight-Menü auf, schließt sich jetzt das VRX-Menü, das Betaflight-Menü ist zu sehen, und ein Hinweis sagt, dass Armen gesperrt ist und wie man es schließt.
  - Bei **HUD › Betaflight OSD AUS** sperrt die Air Unit (Air 1.9) die Stick-Befehle von Betaflight. Das steht nur im Arbeitsspeicher des Flugcontrollers und wird nie gespeichert. Der Arm-Schalter geht weiter. Macht man die Geste trotzdem, kommt 5 s lang BETAFLIGHT-MENÜ GESPERRT. Wer mit den Sticks armt, bei dem bleibt alles wie bisher.
- **Neues Startbild** in 3D: Die Kamera schwenkt um die Box, Drohnen fliegen heraus und durch ein Bando dahinter, mit Flips, Rolls, Rubik's Cube, Juicy Flip, Power Loop und Chimney Dive. Das Starten dauert nicht länger als vorher.
- **Air 1.9** liest im Flug den Gyro des Flugcontrollers 28-mal pro Sekunde (vorher 20) und seine Lage 5-mal pro Sekunde (für Kompass und Black Box). Dafür fragt sie im Flug die Kanäle der Funke, GPS und Höhe etwas seltener ab. Am Boden bleibt alles wie bisher.
- **Patcher 1.9**: neue Gruppe **Extras** auf der Einstellungsseite (Trick-Zähler, Signal-Kompass, Crash-Assistent, Highscores zurücksetzen). Patcher 1.8 bietet das Update beim Start selbst an.
- Mit Air 1.8 läuft VRX 1.9 auch, dann aber ohne Black Box, ohne Air-Update über Funk und ohne Sperre des Betaflight-Menüs. Der Trick-Zähler erkennt dann etwas weniger, weil Air 1.8 den Gyro seltener liest.

## 1.8 (VRX Pro) + Air 1.8 (Ascent Lite+) + Patcher 1.8
Neue Optik fürs HUD. Dafür reicht es, die SD-Karte neu zu patchen. Air 1.8 ist dieselbe Air-Firmware wie 1.7.3, nur mit neuer Versionsnummer: Wer Air 1.7.3 hat, muss die Air Unit nicht neu patchen.
- **14 neue HUD-Stile** (HUD › HUD-Stil): JET, MINIMAL, RACE, KINO, RAND, COCKPIT, ANALOG, ARCADE, MECHA, DASHBOARD, TICKER, STICKER, TAKTIK und TELEMETRIE, dazu wie bisher GLAS, ARENA, ARENA FULL und AUS. Jeder Stil zeigt Akku, Link, Flugzeit, Flugmodus, Temperaturen und Aufnahme auf seine Art. Warnungen, Flugbericht und Drohnenfinder sehen in allen Stilen gleich aus. Die Farben kommen aus DISPLAY › Akzentfarbe, jedes Farbschema passt also zu jedem Stil.
  - JET zeigt Horizont, Tempo, Höhe, Steigrate und Kurs. Der Horizont braucht im Betaflight-OSD die Elemente Pitch Angle und Roll Angle, Tempo und Kurs brauchen GPS.
  - TELEMETRIE zeigt Latenz, SNR, Akku und Link als Karten mit dem Verlauf der letzten 30 s.
  - Der HUD-Editor verschiebt weiterhin nur die Blöcke von GLAS.
- **20 Farbeffekte** (DISPLAY › Farbeffekt): PULS, NEON-ATMEN, HERZSCHLAG, REGENBOGEN, REGENBOGEN-WELLE, VERLAUF, GLANZ, SCANLINE, NEONRÖHRE, GLITCH, LAUFLICHT, FEUER, AURORA, SYNTHWAVE, DISCO, AKKU-AMPEL, SIGNAL-PULS, GAS-GLÜHEN, ZEITFARBE und ARM-WELLE. Sie gehen mit jedem Stil und ändern nur die Akzentfarbe und die zweite Neonfarbe. Weiße Zahlen, Grautöne und das Gelb und Rot der Warnungen bleiben, wie sie sind. AKKU-AMPEL, SIGNAL-PULS, GAS-GLÜHEN und ZEITFARBE folgen Akku, Link, Strom und Flugzeit, ARM-WELLE läuft beim Armen und Disarmen einmal durchs HUD.
  - **Effekt-Tempo**: LANGSAM / MITTEL / SCHNELL.
  - **Effekt im Flug**: LÄUFT, oder RUHIG: Dann blendet der Effekt beim Armen aus und beim Disarmen wieder ein.
  - Solange ein Effekt läuft, zeichnet der VRX das HUD 30-mal pro Sekunde neu. Im Test lagen Latenz und verlorene Bilder auf dem Stand von 1.7.3.
- **Neue Schriften** für einige Stile: VT323, Press Start 2P, Bangers und Black Ops One (alle SIL Open Font License).
- **Patcher 1.8**: Auf der Einstellungsseite stehen bei **HUD-Stil** alle neuen Stile. Patcher 1.7.3 bietet das Update beim Start selbst an.
- VRX 1.8 läuft mit Air 1.7.3 genauso wie mit Air 1.8.

## 1.7.3 (VRX Pro) + Air 1.7.3 (Ascent Lite+) + Patcher 1.7.3
Kleines Update fürs Bild. Für die höhere Bitrate muss die Air Unit neu gepatcht werden.
- **Bitrate bis 25 statt 20 Mbit** (mit Air 1.7.3): So viel, wie Caddx selbst als Maximum der Lite+ angibt. Wir hatten das bisher vorsichtshalber auf 20 begrenzt. Im Test lief die Air Unit 60 s lang mit knapp 26 Mbit, ohne Verluste, ohne Neustart und unter 60 °C. Mehr als 20 Mbit gibt es nur bei 40 MHz und gutem Signal. Bei 20 MHz reicht der Funk dafür nicht. Das Video nutzt weiter höchstens 65 % des Funks, damit Platz für Wiederholungen bleibt.
- **Kamera-Schärfe AUTO als Standard**: Im Bildtest sah AUTO am besten aus (die Kamera regelt die Schärfe selbst). Hohe feste Stufen wirken im Stand schärfer, brauchen aber mehr Bitrate, und im Flug gibt es mehr Klötzchen. Der Patcher hat dafür auf der Einstellungsseite in der Gruppe **Bild** die neue Zeile **Kamera-Schärfe** (Standard AUTO). Der VRX schickt den Wert beim ersten Verbinden nach dem Patchen einmal an die Air Unit, danach gilt wieder das Menü **VIDEO › Schärfe**. Wer seine Schärfe behalten will, wählt dort „nicht ändern“. Das geht mit jeder Air-Version.
- **Patcher: Bildsynchronisation**: Patcher 1.7.2 zeigte auf der Einstellungsseite noch AUS als Standard, KAMERA fehlte. Der VRX hat trotzdem einmal auf KAMERA umgestellt. Jetzt steht im Patcher KAMERA als Standard, wie im VRX, und wer dort AUS wählt, behält AUS.
- Mit Air 1.7.2 läuft VRX 1.7.3 wie 1.7.2 (bis 20 Mbit). Air 1.7.3 bringt die 25 Mbit auch mit einem VRX auf 1.7.2. Patcher 1.7.2 bietet das Update beim Start selbst an.

## 1.7.2 (VRX Pro) + Air 1.7.2 (Ascent Lite+) + Patcher 1.7.2
Kleines Update: weniger Latenz durch Kamera-Sync. Für den Kamera-Sync müssen VRX und Air Unit neu gepatcht werden.
- **Kamera-Sync** (mit Air 1.7.2): Die Kamera der Lite+ macht 100,13 Bilder pro Sekunde, der Bildschirm 100,00. Jedes Bild kam deshalb irgendwann zwischen zwei Bildwechseln an und wartete im Schnitt eine halbe Bildwiederholung. Jetzt misst der VRX, wann die Bilder ankommen, und sagt der Air Unit, um wie viele Sensorzeilen sie ihre Bilder länger machen soll (eine Zeile sind je nach Sensor etwa 4 bis 8 µs). So kommt jedes Bild kurz vor dem Bildwechsel an. Der VRX passt das höchstens alle 0,3 bis 0,5 s um eine Zeile an. Das HDMI-Signal zu den Goggles bleibt unverändert.
- **DISPLAY › Bildsynchronisation**: neue Stufe **KAMERA**, jetzt Standard. Wer bisher AUS hatte, wird einmal auf KAMERA umgestellt. AUS geht weiterhin. NUDGE und FOLLOW bleiben wie bisher (sie verändern das HDMI-Timing). Ohne Air 1.7.2 oder wenn Bildschirm und Kamera nicht beide 100 Hz haben, bleibt KAMERA von selbst aus.
- **Glättung**: Solange der Kamera-Sync hält, holt sie nach einem verspäteten Bild nach 30 ms auf statt nach 250 ms.
- **Gemessen** mit VRX Pro an der BoxPro+, 720p100, Drohne in der Hand geschwenkt: bisher 29–31 ms von der Kamera bis zum Bild in den Goggles, mit Kamera-Sync ca. 26 ms, ohne sichtbares Ruckeln. Mit Kamera-Sync und Glättung AUS ca. 25 ms, dafür gehen etwa 3 statt 1 Bild pro Sekunde verloren. Ohne Kamera-Sync und ohne Glättung ruckelt es sichtbar.
- **Startbild**: zeigt unten links die richtige Version (stand seit 1.2.3 fest auf v1.2.3).
- **Patcher 1.7.2**: Der Ascent VRX (ohne Pro) ist schon zu sehen, aber noch ausgegraut („MOMENTAN IM TEST“), solange ihn Tester ausprobieren. Patcher 1.7.1 bietet das Update beim Start selbst an.
- Mit Air 1.7 läuft VRX 1.7.2 wie 1.7.1, nur ohne Kamera-Sync. Air 1.7.2 läuft auch mit einem VRX auf 1.7.1.

## 1.7.1 (VRX Pro) + Patcher 1.7.1 · Air 1.7 unverändert
Kleines Update für die Handyseite des VRX. Die Air Unit muss nicht neu gepatcht werden.
- **Livebild am Handy hängt nicht mehr**: Sobald die Drohne verbunden war, blieb das Livebild auf dem letzten Bild ohne Video stehen (meist das Menü), bis der Akku ab war. Der VRX hat das Bild für die Handyseite bei laufendem Video jedes Mal als „zu spät“ verworfen. Behoben.
- **Handyseite im PandoraOS-Look**: PANDORA//OS-Logo, abgeschrägte Ecken, Zahlen in der Schrift der Webseite, Farben aus dem Farbschema des VRX. Die Seite öffnet gleich in den richtigen Farben (vorher kurz im alten fpvOS-Look).
- **Sprache der Handyseite** folgt der Menüsprache des VRX (alle 6 Sprachen), auch die Flugberichte.
- **Statuszeile**: Akku pro Zelle und gesamt, Temperaturen von VRX, Air Unit und Flugcontroller, freier Platz auf der SD-Karte, Versionen, laufende Aufnahme. Gelb oder rot bei schwachem Akku und hohen Temperaturen.
- **Schnelleinstellungen am Handy**: Aufnahme starten und stoppen, Nachtmodus (AUS / NORMAL / STARK / S/W) und Profil (nur wenn die Drohne nicht scharf ist).
- **Flugbericht → Video**: Gibt es zu einem Flug eine Aufnahme, spielt der Knopf VIDEO sie direkt ab.
- **SRT, GPX und Gyroflow** lassen sich jetzt auch direkt unter dem Video im Player laden.
- **Patcher 1.7.1**: nur die neue Versionsnummer, damit das Selbst-Update zum Release passt.

## 1.7 (VRX Pro) + Air 1.7 (Ascent Lite+) + Patcher 1.7
Die Funke als Fernbedienung und ein ruhigerer Nachtmodus. Für beides müssen VRX und Air Unit neu gepatcht werden.
- **SYSTEM › FUNKE** (mit Air 1.7): Die Air Unit fragt beim Flugcontroller auch die Kanäle der Funke ab (MSP_RC) und schickt sie zum VRX. Kein Backpack nötig, in Betaflight ist nichts einzustellen.
  - **Nachtmodus-Schalter** (AUS / AUX1–AUX12, Standard AUS): Schalter oben S/W, unten AUS.
  - **Aufnahme-Schalter** (AUS / AUX1–AUX12, Standard AUS): Schalter oben startet die Aufnahme, unten stoppt sie.
  - Neben dem gewählten Kanal zeigt das Menü seinen aktuellen Wert, so findet man den richtigen Schalter sofort.
  - **Menü mit Sticks** (AN / AUS, Standard AN): Drohne nicht scharf, Gas in der Mitte, Yaw rechts und Pitch hoch eine Sekunde halten öffnet das Menü. Dann sind die Sticks die Tasten des VRX: rechter Stick hoch, runter, links, rechts, Yaw rechts OK, Yaw links ZURÜCK. Im offenen Menü ist das Gas egal, nur ganz oben nicht (dort liegen Stick-Befehle von Betaflight). Hält man einen Stick in einer Richtung, wiederholt sich die Taste. Galerie und Sprachauswahl reagieren nicht auf die Sticks.
  - Am Boden fragt die Air Unit die Kanäle etwa 20-mal pro Sekunde ab, im Flug 8–10-mal.
- **Nachtmodus in der Kamera** (mit Air 1.7): Die Air Unit filtert das Rauschen, bevor das Bild komprimiert wird. Der Rauschfilter des Bildsensors arbeitet stärker, und der zeitliche Filter glättet ruhige Flächen über mehrere Bilder. Kanten, die sich bewegen, bleiben ungefiltert. Im Test mit S/W und gleicher Szene war das Bild etwa 60 % weniger körnig und flackerte etwa 45 % weniger als mit 1.6. Bildrate und Bitrate bleiben gleich.
- **HUD: Temperaturen** von VRX, Air Unit und Flugcontroller oben rechts. Die Temperatur des Flugcontrollers kommt ab Betaflight 4.5 aus dem Status, bei älteren Versionen aus dem OSD-Element „Core Temperature“.
- **HUD: VRX-Akku pro Zelle** klein über dem Akku, mit Warnung bei 3,6 V und 3,5 V. Beide neuen Blöcke lassen sich im HUD-Editor ausblenden und verschieben.
- **Patcher 1.7**: schaut beim Start, ob es eine neue Version gibt, und aktualisiert sich auf Klick selbst (die alte Version schließt sich danach von allein). Neue Gruppe **Funke** in den Einstellungen vorab (Menü mit Sticks, Standard AN).
- Mit Air 1.6 läuft VRX 1.7 wie 1.6, nur ohne Funke-Steuerung und ohne den neuen Rauschfilter. Air 1.7 läuft auch mit einem VRX auf 1.6.

## 1.6 (VRX Pro) + Air 1.6 (Ascent Lite+) + Patcher 1.6
Ton in der Aufnahme. Für den Ton müssen VRX und Air Unit neu gepatcht werden.
- **Aufnahme mit Ton** (mit Air 1.6): Das Mikrofon der Lite+ wird mit dem Bild aufgenommen, als AAC-Spur im Video (8 kHz, mono, 32 kbit/s). Menü **AUFNAHME › Ton** (AN / AUS, Standard AN), gilt ab der nächsten Aufnahme.
- **Synchron zum Bild**: Jeder Tonblock trägt seine Aufnahmezeit und wird danach neben das Bild gelegt. Im Test mit Klatschen vor der Kamera lagen Bild und Ton höchstens 20 ms auseinander, im Flug kamen alle Tonblöcke in der Aufnahme an. Die Caddx-Firmware lag im selben Test etwa 0,4 s hinterher.
- Fällt der Funk kurz aus oder startet die Aufnahme vor der Verbindung, füllt der VRX die Lücke mit Stille. Der Ton verrutscht dadurch nicht. Abgebrochene Aufnahmen repariert der VRX samt Ton.
- **Air 1.6**: startet den Audio-Teil der Caddx-App (`pandora-audio.so`) und schickt den Ton als IMA-ADPCM zwischen den Bildstreifen mit, nur solange der VRX Ton haben will. Das Mikrofon ist leiser eingestellt als ab Werk (14 statt 30 dB), sonst übersteuern die Propeller. Sonst wie Air 1.4.1.
- Mit Air 1.4.1 läuft 1.6 wie 1.5.3, nur ohne Ton. Air 1.6 läuft auch mit einem VRX auf 1.5.3, schickt dann aber keinen Ton.
- **Patcher 1.6**: neue Taste **Karte für Original-VRX formatieren** unter Werkzeuge. Sie löscht die ganze Karte samt PandoraOS und macht eine leere exFAT-Karte in voller Größe daraus. Danach startet der VRX die Caddx-Firmware und nimmt auf die Karte auf. Normales Formatieren in Windows reicht dafür nicht.
- **Patcher 1.6: Zurück auf Caddx** geht jetzt auch, wenn auf der Air Unit keine Caddx-Firmware mehr liegt. Der Patcher nimmt sie dann aus der Caddx-ZIP (lädt sie wenn nötig von Caddx), prüft sie und flasht sie.
- Patcher: Das Fenster „Einstellungen vorab“ wurde auch im geschlossenen Zustand angezeigt. Behoben. Neue Texte des Patchers gibt es auch auf Englisch.

## 1.5.3 (VRX Pro) + Air 1.4.1 (Ascent Lite+) · Patcher 1.5 unverändert
Kleines Update. Für die neuen Wiederholungswerte müssen VRX und Air Unit neu gepatcht werden.
- **RADIO › Profil lässt sich wieder umstellen**: Seit 1.5 hat OK in der Zeile „Profil“ sofort BALANCED übernommen, ein anderes Profil war nicht wählbar. Jetzt: OK, mit Hoch/Runter wählen, OK.
- **Funk-Wiederholungen 3, 6 und 12** (mit Air 1.4.1): zur Auswahl stehen AUS (0), WENIG (2), 3, 6, 12 und NORMAL (100). **BALANCED nutzt jetzt 3** statt 2. Im Testflug war das Bild damit spürbar ruhiger, eine Wiederholung kostet nur ein paar Millisekunden, und nur wenn wirklich ein Paket verloren geht. LATENZ bleibt bei 0, QUALITÄT bei 2, REICHWEITE und CADDX ORIGINAL bei 100. 6 und 12 gibt es unter EIGENE.
- Wer bisher BALANCED mit WENIG hatte, wird einmal automatisch auf 3 umgestellt (auch beim Zurückspielen einer alten Einstellungs-Sicherung).
- Mit Air 1.4 läuft 1.5.3 wie bisher: das Menü zeigt dann nur 0, 2 und 100, BALANCED nutzt 2.
- **Air 1.4.1**: kennt die neuen Werte, speichert sie in `radio_retx_n` (die alte Datei wird für ältere Versionen mitgeschrieben). Ohne gespeicherten Wert startet sie mit 3. Das Sicherheitsnetz bei AUS geht jetzt auf 3 zurück.

## 1.5.2 (VRX Pro) · Air 1.4 und Patcher 1.5 unverändert
Kleines Update mit Fehlerbehebungen. Die Air Unit muss nicht neu gepatcht werden.
- **Heilung ohne Ruckler**: Ab und zu brauchte eine Reparatur 6–30 ms statt 1–4 ms, das war als kurzer Ruckler zu sehen. Das kam von der Reparatur-Art mit Bewegung aus den letzten Bildern. Die Heilung startet jetzt mit „vorheriges Bild wie es ist“ (etwa 0,5 ms pro Streifen) und prüft vor jedem Streifen, ob die 4 ms um sind. Im Testflug lag die langsamste Reparatur bei 2,6 ms. Die Variante mit Bewegung nimmt der Selbsttest nur noch, wenn sie klar besser ist.
- **Focus Mode „Aus“ ist jetzt wirklich aus**: Der VRX schickte bei „Aus“ den Wert für „Automatisch“. Die Air Unit hat den Focus Mode dann bei ganz schwachem Funk selbst eingeschaltet, und die Bildränder wurden grob.

## 1.5.1 (VRX Pro) · Air 1.4 und Patcher 1.5 unverändert
Kleines Update mit Fehlerbehebungen. Die Air Unit muss nicht neu gepatcht werden.
- **Aufnahme beim Armen in voller Bildrate**: Die Auto-Aufnahme lief nur auf einem Prozessorkern, den sich schon Bildschirm und Menü teilen. Ein Bild brauchte etwa 40 ms statt 12 ms, das Video war ruckelig (etwa 10 Bilder pro Sekunde). Jetzt nutzt die Aufnahme alle vier Kerne, egal wie sie gestartet wird. Damit ist auch der kurze Hänger des Live-Bilds nach dem Stopp der Aufnahme weg.
- **1080p und andere Bildmodi**: Nach einem Wechsel des Bildmodus fordert der VRX ein vollständiges Bild an. Vorher blieb das Bild nach dem Wechsel kaputt.
- **Sendeleistung nach dem Disarmen**: Die Air Unit bleibt nach dem Disarmen noch 15 Sekunden auf voller Leistung, erst dann geht sie auf Standby-Leistung. Das gilt auch, wenn der Flugcontroller verstummt (z. B. nach einem Crash). Wird in den 15 s wieder gearmt, bleibt die Leistung oben.
- **HUD zeigt den Bildmodus der Kamera** (z. B. `720p100`) statt der gezählten Bilder der letzten Sekunde, die zwischen 100 und 99 sprangen. Fehlen wirklich Bilder, steht der gemessene Wert in Gelb da.
- **Heilung**: Reicht die Zeit für eine Reparatur nicht, werden die restlichen Streifen aus dem vorigen Bild übernommen statt kaputt stehen zu bleiben. Der Selbsttest wechselt die Methode erst bei einem deutlichen Vorteil (1,5 dB), dadurch weniger Bildversatz bei gutem Empfang.
- **Glättung**: Ein seltener Fall, in dem ein schon altes Bild noch einmal gezeigt wurde (kurzer Sprung zurück), ist behoben.
- **DISPLAY › Betaflight-Warnungen** (AN): zeigt, warum der Flugcontroller nicht armt (aus den Arming-Flags von Betaflight), und FAILSAFE / RX LOSS / CRASH im Flug. Rote Warnung, wenn die Air Unit verbunden ist, der Flugcontroller aber nichts mehr sendet.
- **Objektwarnung ruhiger**: Ein Objekt wird erst nach 3 Treffern gezeigt und kurz gehalten, Rahmen werden geglättet, sehr kleine und sehr große Rahmen ignoriert.
- Aufnahme: ein ausgelassener Bildschirm-Refresh wird nicht mehr für einen Wechsel der Bildrate gehalten.

## 1.5 (VRX Pro) · Air 1.4 unverändert · Patcher 1.5
- **DISPLAY › Objektwarnung** (AUS / PERSONEN / ALLE, Standard ALLE): Der KI-Chip des VRX (Rockchip-NPU) sucht in etwa 18 Bildern pro Sekunde nach Personen und Fahrzeugen (YOLOv8n, 512×288, INT8). Rahmen in Orange (Person) und Gelb (Fahrzeug), oben PERSON / FAHRZEUG. Anzeige ab 0,40 (Personen) bzw. 0,30 (Fahrzeuge), wenn das Objekt in 2 von 3 Bildern gefunden wurde. Rechenzeit 15 ms, mit Bildvorbereitung 25 ms, die Bildlatenz ändert sich nicht. Im Log alle 30 s die besten Werte.
- **RADIO › Profil**: LATENZ, BALANCED (Standard), QUALITÄT, REICHWEITE, CADDX ORIGINAL setzen Link-Profil, Bandbreite, Funk-Frame, Encoder-Profil, Heil-Tempo, Funk-Wiederholungen, Glättung und Fehlende Streifen zusammen. EIGENE zeigt alle Einzelzeilen.
- **RADIO › Glättung**: Zwei Bilder in einem Refresh werden nacheinander gezeigt statt eins zu verwerfen. Nie gezeigte Bilder von 8–10 % auf etwa 1 %, Latenz im Schnitt etwa +3 ms, Aufholen nach höchstens 250 ms.
- **Aufnahme**: Wechselt der Bildschirm während einer Aufnahme die Bildrate (z. B. 120 → 100 Hz beim Verbinden), zählt die Aufnahme nach echter Zeit weiter. Vorher lief so ein Video etwa 12 % zu schnell. 1080p-Bildschirmaufnahme wieder mit voller Bildrate (das Bild wird vor dem Skalieren 1:1 kopiert).
- **Heilung schneller**: Die Cache-Abgleiche betreffen nur noch die reparierten Zeilen (90 Zeilen: 0,6–2 ms statt etwa 3,4 ms).
- **Patcher 1.5**: Profil-Auswahl vor dem Schreiben, Einzelwerte werden vom Profil gesetzt. Lädt die NPU-Laufzeit von Rockchip (airockchip/rknn-toolkit2 v2.5.0) und schreibt sie mit dem Modell ins System. Ohne Internet wird ohne Objektwarnung geschrieben.

## 1.4 (VRX Pro) + Air 1.4 (Ascent Lite+) · Patcher 1.3.1
Fehlende Bildstreifen werden repariert statt übermalt, mehr Bild am Rand der Reichweite, und der Patcher fragt die Einstellungen vorab ab.
- **VIDEO › Fehlende Streifen: REPARIEREN** (neuer Standard, „Heilung“): Ein verlorener Streifen wird im dekodierten Bild aus dem vorigen Bild rekonstruiert, verschoben um die Bewegung, die der VRX aus den beiden Bildern davor misst. Nichts wird überdeckt, das Bild bleibt ganz. Alle 500 Bilder prüft sich der VRX selbst (ein Streifen wird probeweise repariert und mit dem echten Bild verglichen) und wählt die beste von drei Methoden: voriges Bild stehen lassen, voriges Bild mit Bewegung, Basis-Schicht der Air Unit mit Bewegung. Flugtests 09./10.12.2026 (Lite+, BoxPro+ 720p100): reparierte Streifen im Schnitt 32,0 dB gegen 31,0 dB fürs stehende Vorbild, bei Bewegung bis +6,4 dB, in keiner Messung schlechter. Ein Streifen braucht 3–9 ms auf drei Kernen, mehr als 4 ms pro Bild werden nicht aufgewendet. Latenz-Median 21–27 ms. RAUSCHEN, GRAU und BILD bleiben wählbar.
- **Decoder-Bildspeicher im CPU-Cache** (System-DMA-Heap statt ungecachter DRM-Puffer): die Reparatur liest das vorige Bild 10-mal schneller, das Bild läuft spürbar flüssiger.
- **Basis-Schicht (Air 1.4):** Die Air Unit sendet bei REPARIEREN zusätzlich ein grobes 256×144-Bild (ca. 2 % der Bitrate, Bitrate folgt dem Hauptencoder, 150–1500 kbit/s), das der VRX als dritte Reparatur-Variante prüft. Auf der Hardware kommt es 20–30 ms nach seinem Bild an und wird deshalb vom Selbsttest meist nicht gewählt; es bleibt als Messgröße (`baselate=` im Log).
- **LINK › Link-Profil REICHWEITE** (viertes Profil in `open8030.json`): senkt die Datenrate erst nach vielen Fehlern, hält einen schmalen Link am längsten (höchstens MCS 6). Live umschaltbar. Neuer Standard: REICHWEITE lief bei gutem Signal weiter auf MCS 8 / 40 MHz, Latenz-Median 24–26 ms.
- **LINK › Encoder-Profil** (Air 1.4): STANDARD / DETAIL / REICHWEITE. REICHWEITE (neuer Standard): bei dünnem Link wird der Bildrand nur etwas gröber statt flach grau. DETAIL: feinere Blockentscheidungen bei gutem Link. Nur im RAM der Air Unit, der VRX schickt den Wert nach jedem Einschalten neu.
- **LINK › Heil-Tempo** (Air 1.4): wie viele Spalten der Encoder je Bild mit Intra-Blöcken auffrischt – NORMAL 4, SCHNELL 6, SCHNELLSTE 8 (neuer Standard, ca. 10 % mehr Bitrate, Breakups heilen in ~16 statt ~32 Bildern).
- **LINK › Preset**: STANDARD / REICHWEITE / DETAIL setzt Link-Profil, Bandbreite, Funk-Frame und Encoder-Profil in einem Schritt.
- **RADIO › Max. Bandbreite** (40 / 20 / 10 MHz) und **RADIO › Funk-Frame** (SHORT / STANDARD: +3 dB für den Uplink, kostet ein paar Millisekunden).
- **HUD › HUD-Editor**: jeden Block (Modus, Pilot/Zeit, VRX, Akku, Link, Warnung) ein-/ausblenden oder mit den Pfeiltasten verschieben; „Reset Layout“ setzt zurück. Zum Platzieren zeigt der Editor das HUD mit Beispielwerten, auch ohne Air Unit.
- **HUD: Hitzeschutz der Air Unit**: Deckelt die Air Unit ab 95 °C auf 100 mW, zeigt der Link-Block gelb „HEISS 100 mW“.
- **SYSTEM › Einstellungs-Sicherung** (AN): nach jeder Änderung eine Kopie aller Einstellungen auf die SD-Karte (`PandoraOS/settings-backup.yaml`); nach einem frischen Flashen nimmt der VRX sie beim ersten Start zurück.
- **SYSTEM › Version** zeigt das Build-Label (`PandoraOS-1.4`).
- Betaflight-OSD im Image jetzt wirklich AUS (die Datei im 1.3-Image hatte noch `bf_osd: 1`).
- Statistikzeile im Log mit `base=…` und `baselate=…`, Reparaturen mit Dauer und Bewegung im Log.
- **Air 1.4**: Befehle 0x4B (Basis-Schicht) und 0x4C (Encoder-Profil, Heil-Tempo) vom VRX, Bestätigung an den VRX, Meldung `thermal=`/`txdbm=`; Basis-Schicht 256×144 mit mitlaufender Bitrate.

## PandoraOS Patcher 1.3.1 (Windows)
- **Einstellungen vorab**: Vor dem Schreiben der SD-Karte eine Seite mit allen wichtigen Einstellungen (Bild / Bildschirm / Funk und Link / Aufnahme, Töne, System), je Zeile Standardwert, Auswahl, Kennzeichen (EMPFOHLEN / NICHT EMPFOHLEN / EXPERIMENTELL) und Beschreibung. Die Auswahl landet nur im 16-KiB-Block der Einstellungsdatei, das Image bleibt sonst das geprüfte. Die Liste (`settings-catalog.json`) steckt im Rezept und liegt dem Release bei.
- Kommandozeile: `PandoraOS-Patcher.exe -assemble REZEPT.pandora Ascent_V18.21.10.zip AUSGABE.img` baut das Image ohne Oberfläche.
- 1.3.1: Der Brick-Schutz prüft die Größe des Air-Images an der Tabelle im Image-Kopf statt an einer Liste bekannter Größen.

## 1.3 (VRX Pro) · Air 1.1.6 unverändert
- **VIDEO › Fehlende Streifen: RAUSCHEN** (neuer Standard): Ein verlorener Bildstreifen wird für genau dieses Bild mit bewegtem Rauschen gefüllt, wie bei analog, und zwar unter dem HUD. GRAU und BILD bleiben wählbar.
- **LINK › Link-Profil LOW LATENCY** wird nach einem Einbruch sofort wieder scharf: Eine Funkstufe mit Fehlern ist 2,5 s statt 10 s gesperrt (höchstens 15 s statt 80 s). Im Testflug: zurück auf MCS 8 sofort statt nach über 12 s, bei gleich wenig Bildfehlern. Geändert in der Konfiguration der Funk-Firmware Open8030 (`/lib/firmware/open8030.json`).
- **AUFNAHME › Auto-Aufnahme: BEI ARM**: startet beim Armen, stoppt 5 s nach dem Disarmen (Standard AUS).
- **Begleitdateien** neben jeder Aufnahme: `.srt`-Untertitel (Akku, Höhe, Tempo, GPS, SNR, MCS, Bitrate, 5 Hz, „KEIN SIGNAL“ bei Abriss) und `.gpx`-GPS-Spur. Alle 2 s fest auf die Karte geschrieben, beim Löschen der Aufnahme mit gelöscht.
- **Drohnenfinder mit GPS**: letzte Position als QR-Code, mit Koordinaten, Alter und Satelliten, auch aus der letzten Sitzung.
- **Keyframe-Wächter**: gelber Hinweis im HUD, wenn der Encoder der Air Unit ganze Bilder am laufenden Band sendet.
- **WLAN-Warnfenster**: vor dem Einschalten des WLANs der Hinweis auf die Antenne am WLAN-Modul.
- **Betaflight-OSD** standardmäßig aus (eine gespeicherte Wahl bleibt).
- Experimentell, noch nicht auf echter Hardware erprobt: **Warntöne** über den HDMI-Ton (Standard AUS) und Download der Begleitdateien auf der WLAN-Seite.
- Die Air Unit bleibt auf PandoraOS Air 1.1.6.

## PandoraOS Patcher 1.1 (Windows)
- **Keine Caddx-Firmware mehr im Release.** Im Release liegen nur noch die Teile von PandoraOS (`.pandora`-Dateien). Der Patcher lädt die Original-Firmware von Caddx (`Ascent_V18.21.10.zip`, direkt von Caddx) und baut daraus die Images auf dem PC zusammen. Das Ergebnis wird Bit für Bit gegen das geprüfte Image verglichen, sonst wird nichts geschrieben. Klappt der Download nicht, kann man die ZIP selbst wählen.
- **Notfall-Rettungsdateien** für eine Air Unit, die nicht mehr startet, erstellt der Patcher jetzt selbst (ersetzt `AirUnit-Rettung.zip`).
- Oberfläche auch auf Englisch.
- Behoben: Nach der Wahl einer eigenen Datei für die SD-Karte blieb „Neuestes Release“ ausgewählt.
- PandoraOS Air 1.1.6 neu gebaut (gleiche Funktionen; HiSilicon-Bibliotheken unverändert im Original, zlib 1.3). Das VRX-Image ist unverändert PandoraOS 1.2.4.
- Die balenaEtcher-/fpvOS-Flasher-Anleitung entfällt, installiert wird mit dem Patcher.

## PandoraOS Patcher 1.0 (Windows)
- Ein Programm für die SD-Karte des VRX Pro und die Ascent Lite+ Air Unit.
- Lädt das neueste Release von GitHub und prüft die SHA256-Prüfsummen, eigene Dateien gehen auch.
- Sichert auf Wunsch die Dateien der alten Karte, schreibt die Karte und prüft sie danach.
- Brick-Schutz für die Air Unit: Größe, CRC, UBI und Space-Fixup-Flag werden vor dem Flashen geprüft.
- Flasht die Air Unit mit dem Code des fpvOS Flashers (GPL v3), Knopf „Zurück auf Caddx“.

## 1.2.4 (VRX Pro) + Air 1.1.6 (Ascent Lite+)
Am Reichweitenrand wird das Bild kaputt statt verzögert.
- **LINK › Funk-Wiederholungen** (neu, braucht Air 1.1.6): wie oft die Air Unit ein verlorenes Videopaket neu sendet. NORMAL (100) = Original, **WENIG (2) = neuer Standard**, AUS (0) = experimentell. Am Rand gemessen: ca. 600 ms Verzögerung mit NORMAL, ca. 25 ms mit WENIG.
  - Aktiv erst nach Aus- und Einschalten der Air Unit. Der VRX zeigt bis dahin ein rotes Fenster, einen Hinweis in der Zeile und ein blinkendes Banner.
  - Sicherheitsnetz: Findet die Air Unit mit AUS 2 Minuten keinen VRX, stellt sie auf WENIG zurück (gelbes Banner im VRX). Kommt ihr Funkchip mit dem neuen Wert nicht hoch, startet sie mit der Original-Konfiguration. Die Originaldateien der Air Unit werden nie verändert, nur eine Kopie im Arbeitsspeicher.
- **VIDEO › Fehlende Streifen** (neu): GRAU (Standard) deckt einen verlorenen Bildstreifen für genau dieses eine Bild grau ab, statt alte Bildteile stehen zu lassen. Mit GRAU sendet die Air Unit auch bei SOFT kleinere Streifen. BILD = wie bisher.
- Kein falscher „Air Unit neu gestartet“-Alarm mehr durch kaputte Zeitstempel.
- Alle Texte in allen Sprachen: VRX statt Brille.

## 1.2.2 (VRX Pro) + Air 1.1.2 / 1.1.3
- **VIDEO › Bild bei Störung GLITCH** (experimentell): 85 % statt 65 % des Links, Bitrate 300 ms gehalten, 8 kleine Streifen pro Bild, nach einem Abriss sofort wieder Bild (Reparatur in ca. 0,1 s). Kleine Streifen werden gebündelt an das Funkmodul gegeben.
- Pilotenname von der VRX-Webseite geht nicht mehr verloren.
- Aufnahmen und Logs heißen `PandoraOS_…`, Webseite mit Titel PandoraOS, weitere Übersetzungen.

## 1.2.1 (VRX Pro)
- Bootbildschirm im Neon-Look: die geschlossene Box auf dem Gitter, PANDORA//OS und ein Neon-Ladebalken. Er geht nahtlos in den animierten Startbildschirm über.
- Hintergrundbild und -video des VRX ersetzt.

## 1.2 (VRX Pro)
- Neon-Look: neue Schriften, Panels mit abgeschrägten Ecken, Türkis und Magenta.
- Animierter Startbildschirm: Die Büchse öffnet sich, Drohnen fliegen mit Flips und Rolls heraus, dazu Pilotenname, Systemchecks und Radar.
- Menü-Animationen (SYSTEM › Animationen: Voll / Dezent / Aus).
- Flugbericht: Die Zahlen zählen hoch, die Note erscheint als Stempel.
- LINK › Drohnenfinder.
- SYSTEM › Pilotenname, auch über die VRX-Webseite.
- SYSTEM › Sprache: Deutsch, English, Español, Italiano, 中文, 日本語. Die Auswahl kommt beim allerersten Start.

## 1.1.5 (VRX Pro)
- Schneller wieder Bild nach einem Verbindungsabbruch (Intra-Refresh-Air-Units: kein Warten auf ein Keyframe mehr).
- 3D DNR wird einmalig auf Auto zurückgesetzt.
- LINK › Antennen-Check.
- Flugbericht mit max. Distanz, Link-Profil und Signalkurve. Jeder Bericht wird auf SD gespeichert und ist auf der VRX-Webseite unter FLÜGE abrufbar.

## 1.1.4 / 1.1.3 (VRX Pro)
- Flugbericht nach dem Disarmen: Funk (Pakete, Bilder, Hänger, Signal, Bitrate, Latenz) und Akku (Zellspannung, Strom, mAh, Höhe), dazu eine Signalnote.

## 1.1.2 (VRX Pro)
- Videobitrate auf 65 % der gemessenen Linkkapazität begrenzt.
- Nachtmodus: längere Belichtung (6/8 ms).
- Scheibchenweises Dekodieren: Decoder unter 1 ms statt ca. 5 ms.

## 1.1.1 (VRX Pro + Air Unit)
- Fix für „kein Bild“ nach einem Abbruch mit GLITCH.
- Nachtmodus S/W (braucht die Air Unit 1.1.1).
