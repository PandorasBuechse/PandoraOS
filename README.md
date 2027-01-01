# PANDORA//OS

**Kostenlose Firmware für Caddx Ascent VRX Pro, BETAFPV P1 HD VRX, P1 VRX Nano und VR04 HD und für die Air Units Ascent Lite und Lite+.** Aufgebaut auf [fpvOS](https://github.com/gehee/fpvOS) von gehee, ohne das es PandoraOS nicht gäbe.

🇬🇧 **[English README](README.en.md)** · 🌐 **[Webseite](https://pandorasbuechse.github.io/PandoraOS/)** · 🪄 **[Patcher für Windows](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe)** · 🐼 **[Statt Kaffee: WWF](https://www.wwf.de/spenden-helfen)**

Aktuell: **Release 2.1** (1. Januar 2027) mit **PandoraOS 2.1** (VRX Pro, Ascent Goggles, P1 HD VRX, P1 VRX Nano, VR04 HD), **PandoraOS Air 1.14** (Ascent Lite und Lite+) und **Patcher 2.1**. Das Neue [als Video](https://youtu.be/PGVS9tNbAO4) (6:31, Englisch mit deutschen Untertiteln).

<a id="beta"></a>
<details>
<summary><picture><img src="docs/media/beta-buechse-de.png" alt="Geschlossene Neonbüchse, zwei Augen schauen unter dem Deckel heraus. Daneben steht: Beta, Büchse zu, vernünftig" width="640"></picture><br><b>Beta: weitere Geräte</b> (zum Aufklappen anklicken)</summary>

Hier liegt alles, was noch getestet wird. VRX Pro, P1 HD VRX, P1 VRX Nano, VR04 HD (ohne Pro), Ascent Goggles, Ascent Lite+ und Ascent Lite gehören zur normalen Version, für die brauchst du die Büchse nicht.

> **⚠ Beta ist noch nicht fertig.** Im schlimmsten Fall startet das Gerät danach nicht mehr und ist unbrauchbar. Du machst das auf eigenes Risiko.

> **⚠ P1 AIO, SteadyDigital, Draco VRX und VR04 HD Pro: PandoraOS lief noch nie auf einem echten Gerät.** Alles ist nur am PC geprüft. Dein Gerät kann dabei für immer kaputtgehen, und dann hilft vielleicht auch kein Rückweg mehr. Installier es nur, wenn du das Gerät abschreiben kannst.

#### Was heißt Beta?

Am PC sind die Pakete für diese Geräte geprüft, auf echten Geräten fehlt der Test noch ganz oder zum Teil. Deshalb zeigt der Patcher sie nur, wenn du den Beta-Schalter einschaltest. Sie haben dieselbe Versionsnummer wie die normale Version. Beta ist das Gerät, nicht die Nummer.

Bei **allen Geräten außer dem VRX Pro** wird der interne Speicher beschrieben. Geht dabei etwas schief, kann das Gerät kaputt sein. Probier es dort nur aus, wenn du ein totes Gerät verschmerzen kannst.

**[⬇ Patcher 2.1](https://github.com/PandorasBuechse/PandoraOS/releases/download/v2.1/PandoraOS-Patcher.exe)** · [Release-Seite](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.1) · [Discord](https://discord.gg/VGj9Cy5uRA)

#### Neue Geräte, noch nie auf einem echten ausprobiert

> **⚠ PandoraOS lief noch nie auf einem echten Skyzone SteadyDigital, HGLRC Draco VRX oder BETAFPV VR04 HD Pro.** Ich habe keins davon. Alles ist nur am PC geprüft, in nachgebauten Geräten. Auf Caddx Ascent Goggles lief es bisher auf zwei echten Brillen und ist dort noch wenig getestet. Dein Gerät kann dabei für immer kaputtgehen. Du machst das auf eigenes Risiko. Kannst du dir das nicht leisten, warte, bis andere berichtet haben.
>
> Lass das Gerät die ganze Zeit an externem Strom, nicht an einem fast leeren Akku, und zieh nichts ab. Fällt der Strom genau dann aus, wenn das Gerät auf die andere Firmware umschaltet, startet es vielleicht nie wieder.

- **Skyzone SteadyDigital**: Installiert wird über USB, die Original-Firmware bleibt an einer zweiten Stelle auf dem Gerät. Es hat nur einen Startdatensatz, und jedes Umschalten schreibt ihn neu: einmal beim Einbau, einmal beim Rückweg, zweimal bei jedem Update. Fällt genau dann der Strom aus, ist das Gerät tot, und auch der Patcher bekommt es nicht zurück.
- **HGLRC Draco VRX**: wie der SteadyDigital, mit derselben Schwachstelle. Auch fpvOS lief nur auf einem, von dem wir wissen, mit der Original-Firmware `HGLRC_VRXPro_V2.0.0B07`. Von einem Versuch mit einer anderen Fassung wissen wir nichts.
- **SteadyDigital und Draco sehen für den PC gleich aus**, solange die Original-Firmware drauf ist. Achte im Patcher darauf, dass du das richtige Gerät gewählt hast. HDMI geht mit 720p oder 1080p bei 50 oder 60 Hz.
- **Bekannter Fehler bei SteadyDigital und Draco**: Kommt das System im Paket beschädigt an, startet das Gerät in seine USB-Rettung, die lehnt aber jedes neue Paket ab. Geh von dort mit dem Patcher zurück auf die Original-Firmware und installiere neu.
- **BETAFPV VR04 HD Pro**: riskanter als die VR04 HD. Von der Original-Firmware aus wird in zwei Schritten installiert, dazwischen bleibt der Bildschirm schwarz. Zieh sie dann nicht ab, der Patcher macht von selbst weiter. Bleibt er dort stehen, starte die Installation nochmal. Vor leerem Akku warnt auch sie nicht.
- **Wähl die richtige VR04.** Die VR04 HD ohne Pro ist keine Beta mehr und steht ohne Beta-Schalter in der Liste. Mit dem Paket der jeweils anderen Brille bleibt der Bildschirm schwarz.
- **Caddx Ascent Goggles**: **⚠ Ascent Goggles: Der Strom darf beim Einbau nicht ausfallen.** Sonst können die Goggles unbrauchbar werden. Der Rückweg zur Caddx-Firmware hat bei einem Tester auf echten Goggles geklappt, sonst ist er nur an nachgebauten Geräten geprüft. Auf den Goggles muss genau Caddx 18.21.10 laufen. Du brauchst den Patcher für Windows, eine USB-Verbindung (außen ist kein USB-Anschluss, du musst die Brille öffnen und einen anbringen) und externen Strom. Einen Beta-Schalter brauchst du dafür seit 2.0.1 nicht mehr.
- **Zurück zur Original-Firmware** (alle außer den Ascent Goggles): das Gerät per USB anstecken, im Patcher auswählen und den Rückweg zur Original-Firmware nehmen. Der Patcher startet die Fassung, die noch auf dem Gerät liegt. Ist die beschädigt, gibt es keinen Rückweg.

Das Paket für die P1 Air Unit kommt weiter aus der [1.12.5 Beta 2](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2). Was in 1.12.6 neu ist, steht [weiter unten](#neu1126).

#### Seit 1.12.5 Beta 3 dabei

- **Absturz des VRX über die Galerie**: Wer im Livebild auf Zurück drückt, öffnet die Galerie. Sie braucht rund 40 MB Speicher, der P1 HD VRX hat beim Livebild aber nur etwa 15 MB frei. In den Logs eines Testers endete das VRX-Programm danach dreimal, einmal blieb das Bild stehen. Sehr wahrscheinlich war das die Ursache. Jetzt prüft der VRX vorher den Speicher. Reicht er nicht, bleibt das Livebild da, und unten steht kurz „GALERIE: ZU WENIG SPEICHER“. Für das Crash-Replay gilt das auch. Auf dem P1 HD VRX geht die Galerie damit praktisch nicht mehr auf, auch ohne Livebild. Deine Aufnahmen kannst du am PC von der Karte ansehen. Der Ascent VRX ohne Pro bekommt denselben Schutz. Auf dem VRX Pro ist genug Speicher frei, dort öffnet die Galerie wie bisher.
- **Temperatur in jedem HUD-Stil**: ARENA, ARENA FULL, JET, ANALOG und SQUAD zeigen sie jetzt auch. Manche Stile zeigen nur das heißeste Teil, also Air Unit, VRX oder Flight Controller.
- **ARENA auf dem P1**: Latenz und Balken stimmen jetzt. Bisher stand dort keine Zahl, und der Balken war immer voll.

Was in den Betas für VRX Pro und Ascent Lite+ neu war, steckt jetzt in der normalen Version [1.12.5](#neu1125). Die Korrektur fürs Verbinden nach dem Einschalten gilt für P1 HD VRX, Ascent VRX ohne Pro und Nexus nicht, sie hatten dort noch ihre bisherige Funkfirmware. Mit 1.12.6 haben sie P1 HD VRX, P1 VRX Nano und Ascent VRX ohne Pro auch.

#### Seit 1.12.5 Beta 2 dabei

- **Ascent Lite ohne Plus**: Das Paket für die Lite+ ist auch für sie gedacht. Zwei Leute sind inzwischen mit einer echten Lite und einem VRX Pro mit PandoraOS geflogen, einer mit Air 1.14, der andere mit der Caddx-Firmware auf der Air Unit.
- **BETAFPV P1 AIO**: **Installieren ist seit 1.12.8 gesperrt**, bis der Rückweg auf einem echten Board getestet ist. Zurück auf BETAFPV geht weiter. Zur bisherigen Beta: Sie braucht die BETAFPV-Firmware 2.1.2, mit einer anderen bricht der Patcher ab. Hast du das Kennwort des Boards geändert, fragt er danach. Die Original-Firmware bleibt auf dem Board, und der Patcher startet PandoraOS erst einmal zur Probe, bevor er es fest einstellt.
- **Caddx Nexus X5/X5S**: Die erste Version für dieses AIO, mit einem eigenen Paket von Air 1.14. Sie braucht die Caddx-Firmware 18.21.17 oder 18.21.18. Beschrieben wird nur der Videosender, die Flugsteuerung liest der Patcher nur aus. Betaflight und deine Einstellungen dort bleiben, wie sie sind. Das Paket ist zurzeit nicht verfügbar. Auf einem echten X5S ließ es sich installieren, bekam aber nie eine Verbindung zum VRX. Eine neue Version wird gerade getestet.
- **P1 HD VRX und Ascent VRX ohne Pro**: Bricht die Verbindung nach einem Livebild ab, steht jetzt „Suche Air Unit …“ im Bild. Bisher blieb der Schirm schwarz. Im Log steht mehr für die Fehlersuche.
- **Sichereres Update für den Ascent VRX ohne Pro**: Kernel und Gerätebaum gibt es auf ihm nur einmal. Bisher hat jedes Update beide neu geschrieben, und ein Stromausfall dabei konnte ihn unbrauchbar machen. Jetzt bleiben sie stehen, wenn sich nichts geändert hat. Bei der ersten Installation, beim Rückweg und beim Update von Beta 1 werden sie weiter geschrieben, da darf der Strom nicht ausfallen.
- **Schutz bei OpenIPC**: Läuft OpenIPC auf einer Air Unit von Caddx oder dem P1 AIO, schreiben Patcher und Handy-App nichts. Geh dann zuerst mit dem Werkzeug von OpenIPC zurück auf die Original-Firmware. Sonst könnte die Original-Firmware überschrieben werden, die noch auf dem Gerät liegt.
- **Nur ein Spiel gleichzeitig**: Trick-Zähler und Rennen laufen nicht mehr zusammen. Schaltest du eins ein, geht das andere aus, und der VRX sagt es dir im Bild.
- **Behoben aus Beta 1**: Die Animation beim Armen liegt nicht mehr über Uhr, Aufnahme-Anzeige und Warnungen. Steht schon eine Warnung im Bild, kommt sie gar nicht. Wechselst du bei TORONTOFPV die Akzentfarbe, bereitet der VRX die Bilder des Stils nach und nach vor statt auf einmal.
- **Game-Boy-Emulator**: Er ist wegen einer Lizenz neu gebaut und lief noch auf keinem VRX.
- **Quelltexte**: Die Quelltexte der freien Programme liegen dem Release bei.

#### Bekannter Fehler

**P1 VRX Nano reagiert nach dem Trennen der Air Unit nicht mehr**: Bei einem Tester ging nach dem Trennen der Air Unit einige Minuten lang nichts mehr, auch das Menü nicht. Danach startete der VRX neu. Das war mit einer früheren Testversion. Die Ursache ist unbekannt, es kann also auch mit dieser Beta passieren. Hast du das auch, schick mir bitte das Log.

#### Seit 1.12.5 Beta 1 dabei

- **HUD-Stil TORONTOFPV**: Comic-Look in Weiß, Grau, Schwarz und Pink, der Akku wird mit Herzen angezeigt. Beim ersten Armen je Akku platzt ein Herz und ARMED! springt heraus. Du findest ihn unter HUD//WARNUNGEN › HUD-Stil und im Patcher. Er stellt die Akzentfarbe auf EXPLODING HEART, beim Wechsel zu einem anderen Stil kommt deine alte Farbe zurück.
- **HUD auf P1 und Ascent VRX**: Das Zeichnen braucht weniger Rechenzeit, auch bei den anderen Stilen.
- **Patcher**: Die Funkwerte für den VRX Pro holt er jetzt auf deinem PC aus der Original-Firmware von Caddx. Am fertigen Image ändert das nichts.

#### Seit der 1.12.4 Beta dabei

- **Ruckler**: Eine Ursache ist gefunden und behoben. Die Air Unit hat das Bild nach kurzen Funkstörungen zu früh angehalten, es stand dann 70 bis 250 ms. Dafür brauchst du die Beta auf dem VRX und Air 1.13 oder neuer auf der Air Unit. Es kann weitere Ursachen geben.
- **Air 1.13**: Nach einem Abriss kommt das Bild ohne die halbe Sekunde Wartezeit zurück, und im Dunkeln belichtet die Kamera kürzer. Das ist auch in Air 1.14 so.
- **Französisch**: VRX und Patcher können jetzt sieben Sprachen. Beim ersten Start fragt der VRX danach, Englisch ist vorausgewählt. Eine schon gewählte Sprache bleibt. Auch die Untertitel der Aufnahmen (.srt) kommen in deiner Sprache.
- **Farbschema EXPLODING HEART**: Pink, Weiß, Grau und Schwarz, unter ANZEIGE//LOOK › Akzentfarbe.
- **Glättung RUHIG**: Eine dritte Einstellung unter FUNK › Glättung (Profil EIGENE), noch experimentell: weniger Sprünge im Bild, dafür etwa 7 ms mehr Latenz. Standard bleibt AN.
- **Menü**: Über eine Zeile zu gehen verstellt nichts mehr. Die Kamera-Neigung verlor dabei bisher ihr AUTO.

Der Rest steht im [Changelog](CHANGELOG.md).

#### Welche Geräte, und was lief schon?

Stand: 1. Januar 2027. Unter „Lief schon“ steht nur, was auf echten Geräten gelaufen ist, bei mir oder bei Testern. Die 1.12.6 selbst lief bisher auf dem VRX Pro, dem P1 VRX Nano und der VR04 HD, für die anderen ist sie nur am PC geprüft. Air 1.14 lief auf mehreren Ascent Lite+ und auf einer Ascent Lite ohne Plus.

| Gerät | Lief schon | Noch offen |
|---|---|---|
| **Caddx Ascent VRX Pro** | Mit der Testversion, aus der 2.0 entstand, zwei kurze Flüge mit einer Ascent Lite+ (Air 1.14), 0 von 4180 Bildern verloren. Mit der 1.12.6 zwei kurze Flüge mit einer Ascent Lite+ (Air 1.14), der längere 31 s und bis 15 m weit. Mit der 1.12.5 ist ein Tester drei Mal geflogen, bis 130 m weit und bis 2:50 Minuten lang. Laut Flugberichten ging in keinem dieser Flüge ein Bild verloren. PAL hat Arrrghmage zuerst bestätigt (31. Dezember 2026). Installation, Aufnahmen und Menü liefen auch | Weiter als 130 m und lange Flüge mit der 1.12.6. |
| **Caddx Ascent Lite+** | Air 1.14 mit dem VRX Pro, dem P1 VRX Nano und den Ascent Goggles. Die Installation per USB hat geklappt, das Update über Funk auch | Große Entfernung und der Rückweg zu Caddx mit Air 1.14. |
| **Caddx Ascent Lite ohne Plus** (seit 1.12.6 ohne Beta-Schalter) | Zwei Leute sind mit ihr geflogen, beide mit einem VRX Pro mit PandoraOS: einer mit Air 1.14, der andere mit der Caddx-Firmware auf der Air Unit. Mit Air 1.14 ging in den Flügen bis 58 s laut Log kein Bild verloren. Sie lief auch mit den Ascent Goggles | Lange Flüge, große Entfernung und der Rückweg zu Caddx. Im Patcher rechts die Ascent Lite+ ausgewählt lassen, das Paket ist dasselbe. Höchstens 100 mW, mehr kann die Lite nicht. |
| **BETAFPV P1 HD VRX** (seit 1.12.7 ohne Beta-Schalter) | Analogempfang lief zuerst bei NYTROPUKE (30. Dezember 2026). Das Paket ist dasselbe wie beim P1 VRX Nano, der Patcher kann die beiden nicht unterscheiden. | Große Entfernung und lange Flüge. |
| **BETAFPV P1 VRX Nano** (seit 1.12.7 ohne Beta-Schalter) | Ein Tester meldet einen Flug: flüssig, bei wenig Licht etwas verrauscht. Mit der 1.12.6 am Tisch: Installation mit dem Patcher, Menü, rund 10 Minuten Livebild in 1080p60 mit einer Ascent Lite+ (Air 1.14) bei 25 mW, 35.199 Bilder, keins davon im Decoder verloren, Aufnahmen in Ordnung. Nach einem Verbindungsabbruch kam das Bild wieder. Ein Tester meldet, dass PandoraOS darauf gut läuft (1.12.5 Beta 1). Mit der 1.12.5 Beta 3 gab es dort laut Meldung einen Testflug mit INAV und einer Ascent Lite+ (Air 1.14), und INAVs OSD war zu sehen (BFHDCOMPAT). Analogempfang lief zuerst bei MarioFPV (26. Dezember 2026), am 28. Dezember auch im Flug. Gemeldet sind einzelne Punkte auf kräftigem Blau und kurzer Schnee, wenn das Signal einbricht | Große Entfernung. Der Chip wurde am Tisch bis 84,5 °C warm. Dazu ein Fehler aus einer früheren Testversion mit unbekannter Ursache: Nach dem Trennen der Air Unit reagierte der VRX einige Minuten lang nicht. |
| **BETAFPV VR04 HD** (seit 2.0 ohne Beta-Schalter) | Mit der 1.12.6 auf einer echten Brille: Einbau, Neustart, Menüs, Tasten, Helligkeit, Kopplung mit einer Ascent Lite, flüssiges Livebild und Aufnahme. Die Aufnahmen ließen sich im Browser ansehen und herunterladen, mit Telemetrie, und am PC von der SD-Karte lesen. Rund 10 Minuten ohne Absturz. Analog lief zuerst bei ShadowM3 (31. Dezember 2026, im Flug, Testversion 2.0.3-h1), mit 30 statt 60 Halbbildern pro Sekunde. | Zum Rückweg auf die Original-Firmware gibt es noch keine Rückmeldung. Die 2.1 selbst lief noch auf keiner. Aufnahmen in der Brille abspielen geht nicht, dafür reicht ihr Speicher nicht. Vor der Installation muss die BETAFPV-Version 2.0.6, 2.0.8 oder 2.1.3 laufen. Nur für die VR04 HD ohne Pro. Mit dem Paket der jeweils anderen Brille bleibt der Bildschirm schwarz. Vor leerem Akku warnt die Brille nicht. |
| **BETAFPV P1 Air Unit** (nur Beta) | Nichts, noch keine Rückmeldung | Alles. Nur mit der Kamera SC231AI (Platine SMX-231). Steht M25007 auf der Platine, nicht installieren. |
| **Caddx Ascent VRX ohne Pro** (nur Beta) | Mit einer Ascent Lite (Air 1.14) rund 7 Minuten in 1080p60, 1 Bild verloren, 68 °C. | Er bleibt auf 1.12.6, weil uns Tests von 2.x auf einem echten Gerät fehlen. Hast du einen und willst testen, melde dich auf Discord. Ob Aufnahmen auf dem Gerät abspielen, ist noch nicht gemeldet. Fällt der Strom bei der ersten Installation, beim Update von Beta 1 oder beim Rückweg aus, startet er vielleicht nicht mehr. |
| **BETAFPV P1 AIO** (nur Beta) | Nichts, noch nie auf einem echten Gerät. Installieren ist seit 1.12.8 gesperrt. | Alles. Gedacht für die Kamera SC231AI, mit der NT99235 hat es noch niemand ausprobiert. |
| **Caddx Nexus X5/X5S** (nur Beta) | Installiert auf einem echten X5S, aber ohne Verbindung | Alles. Zurzeit kein Paket verfügbar, eine neue Version wird getestet. |
| **Skyzone SteadyDigital** (nur Beta) | Nichts, noch nie auf einem echten Gerät | Alles. Fällt der Strom beim Umschalten der Firmware aus, ist das Gerät tot. |
| **HGLRC Draco VRX** (nur Beta) | Nichts, noch nie auf einem echten Gerät | Alles. Dieselbe Schwachstelle wie beim SteadyDigital. |
| **BETAFPV VR04 HD Pro** (nur Beta) | Nichts, noch nie auf einem echten Gerät | Alles. Riskanter als die VR04 HD, weil in zwei Schritten installiert wird. |
| **Caddx Ascent Goggles** | Testversionen auf zwei echten Goggles. Mit einer frühen Testversion flog einer 27-mal mit einer Ascent Lite+ (Air 1.14), 24 Flüge ohne Bildverlust, bis 53 m weit. Mit der Version, aus der 2.0.1 entstand, hat einer den geführten Test gemacht: 5 von 5 Schritten gut, 18.024 Bilder dekodiert, keins verworfen, dazu ein Flug im Zimmer. Analog lief zuerst bei Wandwuff (31. Dezember 2026, Testversion 2.0.2-g1). | **⚠ Ascent Goggles: Der Strom darf beim Einbau nicht ausfallen.** Sonst können die Goggles unbrauchbar werden. Der Rückweg zur Caddx-Firmware hat bei einem Tester auf echten Goggles geklappt, sonst ist er nur an nachgebauten Geräten geprüft. Große Entfernungen. Mit Renntoren zeichnet das HUD langsam, das Livebild läuft weiter. Die Goggles zeigen ihre Akkuspannung rund 0,2 bis 0,3 V zu hoch an, die Warnung kommt also zu spät. |

#### So bekommst du die Beta

1. **Patcher laden:** [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/download/v2.1/PandoraOS-Patcher.exe) laden und starten. SteadyDigital, Draco VRX, VR04 und Ascent Goggles gehen nur mit dem Patcher am PC, nicht mit der Handy-App.
2. **Sprache wählen:** Oben rechts: Englisch, Deutsch, Französisch, Spanisch, Italienisch, Chinesisch oder Japanisch.
3. **Beta-Schalter umlegen:** Der große Schalter liegt unter **Weitere Optionen** und ist ab Werk aus. Geht die Büchse auf, erscheinen die Geräte, die noch getestet werden, und ältere Versionen.
4. **VRX:** Links dein Gerät wählen, dann die Version: 2.1 für VRX Pro, Ascent Goggles, P1 HD VRX, P1 VRX Nano und VR04 HD, 1.12.6 für alle anderen (nur mit Beta-Schalter in der Liste). **P1 HD VRX, P1 VRX Nano, Ascent VRX ohne Pro, SteadyDigital, Draco VRX, VR04 und Ascent Goggles:** per USB installieren, das Gerät dabei die ganze Zeit an externem Strom lassen. **VRX Pro:** SD-Karte patchen. Die Karte wird dabei gelöscht, der Patcher bietet vorher eine Sicherung an.
5. **Air Unit:** **Ascent Lite+ und Lite:** Läuft Air 1.14 schon, musst du nichts tun. Ab Air 1.12 bietet der VRX das Update auf 1.14 über Funk an. Läuft etwas Älteres oder willst du auch die neue Funkfirmware, rechts im Patcher die Version 2.0 wählen, **Version von GitHub** anklicken und per USB flashen. **P1 Air Unit:** rechts auswählen, Version 1.12.5 Beta 2 (in der Liste steht `1.12.4 (v1.12.5-beta2)`), und per USB installieren. Ihr Paket ist dasselbe wie in Beta 1 und heißt deshalb noch PandoraOS-1.12.4-P1-Air. **P1 AIO:** Installieren ist seit 1.12.8 gesperrt. **Nexus X5/X5S:** Zurzeit gibt es kein Paket zum Installieren. Das alte bekam keine Verbindung, eine neue Version wird gerade getestet.
6. **Nachsehen und testen:** In der Zeile „Version“ im Menü steht `2.1` (Ascent VRX ohne Pro, SteadyDigital, Draco VRX und VR04 HD Pro: `1.12.6`), bei Ascent Lite+, Lite und Nexus unter INFO › Air-App `pandora-1.14`. Dann erst ohne Propeller und mit einem Lüfter vor VRX und Air Unit (Ascent Goggles und VR04 HD haben einen eingebauten): Verbindet er sich, ist das Bild da, kommt es nach dem Aus- und Einschalten der Air Unit wieder, gehen Menü und Aufnahme? Lass den Lüfter nicht weg, eine Ascent Lite+ wurde ohne guten Luftstrom 86 °C heiß. Danach nah und niedrig über freier Fläche fliegen.

![Der Beta-Schalter im Patcher: offene Büchse mit Neon-Drohnen](docs/media/beta-schalter-de.jpg)

![Der Patcher mit eingeschalteter Beta: links der VRX, rechts die Air Unit](docs/media/patcher-neu-de.jpg)

#### So kommst du zurück

- **Ascent Lite**: Rechts auf **Zurück auf Caddx-Firmware** klicken. Ist das Caddx 18.21.17 oder neuer, nimmt die Air Unit danach nur noch Air 1.14 an, nicht mehr 1.12 oder 1.13.
- **BETAFPV P1, VR04 HD und VR04 HD Pro**: Unter „Weitere Möglichkeiten“ auf **Zurück auf BETAFPV-Firmware** klicken. Die Original-Firmware bleibt bei der Installation auf dem Gerät. Von einer echten VR04 HD gibt es zu diesem Rückweg noch keine Rückmeldung.
- **BETAFPV P1 AIO**: Wie beim P1 unter „Weitere Möglichkeiten“ auf **Zurück auf BETAFPV-Firmware** klicken. Solange sich das Board über USB meldet, sollte das gehen. Ausprobiert hat es noch niemand.
- **Ascent VRX ohne Pro**: Unter „Weitere Möglichkeiten“ auf **Zurück auf Caddx-Firmware** klicken. Auch dabei darf der Strom nicht ausfallen, und auf einem echten Gerät lief dieser Rückweg noch nie.
- **Caddx Nexus X5/X5S**: Unter „Weitere Möglichkeiten“ auf **Zurück auf Caddx-Firmware** klicken. Klappt das nicht, gibt es dort noch **Retten: Caddx-Firmware neu aufspielen**. Beides braucht die USB-Verbindung und lief noch auf keinem echten Gerät.
- **SteadyDigital und Draco VRX**: Unter „Weitere Möglichkeiten“ auf **Zurück auf die Original-Firmware** klicken. Der Patcher startet die Fassung, die noch auf dem Gerät liegt. Ist sie beschädigt, gibt es keinen Rückweg. Fällt dabei der Strom aus, ist das Gerät tot.
- **Ascent Goggles**: Unter „Weitere Möglichkeiten“ auf **Zurück auf Caddx-Firmware** klicken. Der Patcher braucht dafür die Caddx-Firmware 18.21.10, und der Strom darf nicht ausfallen. Auf einer echten Brille hat das einmal geklappt.

Beta-Schalter wieder aus, und der Patcher zeigt nur noch die normale Version und ihre Geräte.

#### Etwas geht nicht? Oder alles gut?

Schreib mir im [Discord](https://discord.gg/VGj9Cy5uRA), bitte mit Log, auch wenn alles geklappt hat. Im Patcher auf **Logs & Flugberichte holen** klicken, dann die neueste `PandoraOS_<Datum>.log` aus `Dokumente\PandoraOS-Logs` schicken. Gut zu wissen: welches Gerät, welches Profil, wie weit weg, und wann ungefähr etwas war.

In Logs der Beta steht keine GPS-Position. In Logs älterer Versionen kann eine stehen, die Zeile `finder: last GPS position` dann vorher löschen. Flugberichte, .srt und .gpx enthalten Positionen, die brauche ich nicht.

Reagiert ein Gerät nach der Installation nicht mehr: Strom anlassen und im Discord melden.

</details>

<a id="neu1128"></a>
## Neu in 2.1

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

### Danke

**MarioFPV** ist ein herausragender Tester. Ohne die vielen Tests, Aufnahmen und Logs vom P1 VRX Nano gäbe es den Analogempfang dort nicht.

Danke an Zedsispeho, NYTROPUKE, Wandwuff, Skippy31, ShadowM3 und Arrrghmage fürs Testen, an TorontoFPV für den Stil und an Phosporite für Ideen. Der Analogempfang baut auf AnalogAscention von abdukir auf.

## Neu in 2.0

**2.0.1:** Analog auf dem P1 HD VRX und P1 VRX Nano wurde verbessert. Die Ascent Goggles gehen jetzt ohne Beta-Schalter. Für den VRX Pro bleibt es bei 2.0.

<a href="https://youtu.be/PGVS9tNbAO4"><img src="docs/media/promo-20-play.jpg" alt="Video: Das ist neu in PandoraOS 2.0" width="560"></a>

Neu sind vor allem Analogempfang, 13 AR-Spiele, Heim-WLAN und neue Menüs. Das meiste davon gibt es nur auf dem VRX Pro. Auf dem P1 HD VRX und P1 VRX Nano kommt der Analogempfang dazu.

### Digitales HUD im analogen Modus

Auf dem **VRX Pro** liegen die HUD-Stile von PandoraOS auch über dem analogen Bild. Der VRX liest dafür das Betaflight-OSD, das der Flugcontroller ins Bild schreibt. Den Horizont zeichnet der HUD-Stil aus dem Balken im OSD selbst, der Balken verschwindet.

| Vorher: nur das OSD des Flugcontrollers | Nachher: HUD-Stil FIGHTER JET auf dem VRX Pro |
|---|---|
| ![Vorher: nur das OSD des Flugcontrollers](docs/media/analog-vorher.jpg) | ![Nachher: HUD-Stil FIGHTER JET auf dem VRX Pro](docs/media/analog-nachher.jpg) |

Künstliches Testbild vom PC, keine Aufnahme aus einem Flug.

- Im Betaflight Configurator muss unter OSD der künstliche Horizont eingeschaltet sein.
- Ist der Balken gerade nicht sicher zu lesen, steht er wieder im Bild. Mit „Horizont“ auf BILD bleibt er immer stehen.
- Dass die Drohne scharf ist, erkennt der VRX in 2.0 im ANALOG-Betrieb nur an einer Flugzeit im OSD.

### Analogempfang *(experimentell)*

Der **VRX Pro**, der **P1 HD VRX** und der **P1 VRX Nano** empfangen jetzt normales analoges 5,8-GHz-Video, ohne Zusatzhardware. Du wählst es im Menü. Der Empfang baut auf [AnalogAscention](https://github.com/abdukir/AnalogAscention) von abdukir auf.

- **Einschalten am VRX Pro:** Menü, Seite FUNK, ANALOG, OK und noch einmal OK. Am P1 steht die Wahl in 2.0 im Reiter VIDEO SYSTEM, seit 2.1 im neuen Menü wie am VRX Pro. Beim Umschalten ist rund 15 Sekunden kein Bild da.
- **Band und Kanal stellst du selbst ein.** Einen Kanalsuchlauf gibt es nicht. Ohne Sender siehst du Schnee.
- **Der VRX startet danach immer in ANALOG**, auch nach dem Aus- und Einschalten.
- **Zurück zu Digital:** im Menü, oder BACK 5 Sekunden halten (geht auch ohne Bild), oder BACK beim Einschalten halten.
- **Funkwerte im ANALOG-Betrieb geändert?** Dann starte den VRX danach neu.

**Was noch nicht perfekt ist:** Auf dem P1 VRX Nano meldet ein Tester gelegentlich Rauschen und selten kurze Bildfehler. Auf dem VRX Pro lief Analog zuerst bei Zedsispeho (26. Dezember 2026), sehr flüssig. Auf dem P1 HD VRX lief Analog zuerst bei NYTROPUKE (30. Dezember 2026).

### 13 AR-Spiele ohne GPS

Die Spiele erscheinen direkt im Livebild, und du steuerst sie mit deiner Drohne: durch Büchsen fliegen, Neon-Drohnen fangen oder gegen dich selbst ein Rennen fliegen. GPS brauchst du dafür nicht. Dazu gibt es 8-Bit-Töne, und deine Bestwerte bleiben auf der Karte.

Es gibt sie nur auf dem **VRX Pro** und nur im digitalen Betrieb mit einer Ascent Air Unit. Sie sind neu und noch wenig geflogen.

[Die Spiele im Video](https://youtu.be/PGVS9tNbAO4?t=26) (ab 0:26)

#### Alle 13 Spiele

<table>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/box.webp" alt="PANDORA’S BOX" width="100%"><br><b>PANDORA’S BOX</b><br><b>Ziel:</b> Fang alle Drohnen, die aus der Büchse fliegen.<br><br>Flieg zur Büchse, dann geht sie auf und Neon-Drohnen schwärmen aus. Flieg durch sie hindurch, um sie zu fangen. Mehrere kurz hintereinander geben mehr Punkte. Zuletzt kommt die goldene Hoffnung, sie zählt am meisten.<br><br><b>Ende:</b> 90 Sekunden oder alle gefangen</td>
<td width="50%" valign="top"><img src="docs/media/ar/lids.webp" alt="LID RUSH" width="100%"><br><b>LID RUSH</b><br><b>Ziel:</b> Komm durch so viele Büchsen wie möglich.<br><br>Vor dir hängen offene Büchsen, eine hinter der anderen. Flieg durch jede durch. Sie werden enger und die Strecke wird kurviger. Schnell fliegen und lange nichts verpassen gibt mehr Punkte.<br><br><b>Ende:</b> nach drei verpassten Büchsen</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/dropabox.webp" alt="DROP A BOX" width="100%"><br><b>DROP A BOX</b><br><b>Ziel:</b> Bau deine eigene Strecke und flieg die beste Runde.<br><br>Mit OK am VRX oder einem Schalter an der Funke hängst du Büchsen in die Luft, genau dort, wo du gerade fliegst. Ab drei Büchsen schließt ein Flug durch die erste die Strecke. Deine beste Runde fliegt als Neon-Drohne mit.<br><br><b>Ende:</b> nach drei Runden, die schnellste zählt</td>
<td width="50%" valign="top"><img src="docs/media/ar/twin.webp" alt="NEON TWIN" width="100%"><br><b>NEON TWIN</b><br><b>Ziel:</b> Schlag deinen eigenen Zwilling.<br><br>Flieg eine beliebige Runde, die Tore setzen sich von selbst. Kommst du wieder am Start vorbei, hebt dein Zwilling ab und fliegt genau deine Runde nach. Bist du schneller, wird die neue Runde zum Zwilling. Auf höheren Stufen fliegt er etwas schneller, als du es warst.<br><br><b>Ende:</b> nach vier Runden gegen den Zwilling</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/wingmate.webp" alt="WINGMATE" width="100%"><br><b>WINGMATE</b><br><b>Ziel:</b> Bleib dicht hinter der Neon-Drohne.<br><br>Sie fliegt voraus, ein Ring zeigt deinen Platz direkt dahinter. Je genauer du ihn hältst, desto mehr Punkte bekommst du. Sie wird immer schneller. Bist du zu lange weg, fliegt sie allein heim.<br><br><b>Ende:</b> 90 Sekunden oder sie verliert die Lust</td>
<td width="50%" valign="top"><img src="docs/media/ar/lockpick.webp" alt="LOCKPICK" width="100%"><br><b>LOCKPICK</b><br><b>Ziel:</b> Knack 16 Schlösser mit der richtigen Schräglage.<br><br>Jeder Schlitz steht in einem anderen Winkel. Leg die Drohne so schräg, dass sie hindurchpasst. Bis 8 Grad daneben gibt es 150 Punkte, danach immer weniger. Mehrere perfekte hintereinander geben Bonus.<br><br><b>Ende:</b> nach 16 Schlössern</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/mothership.webp" alt="MOTHERSHIP" width="100%"><br><b>MOTHERSHIP</b><br><b>Ziel:</b> Flieg durch eine Drohne, so groß wie ein Haus.<br><br>Es geht durch ihre Propeller, unter ihrem Bauch durch, zwischen ihren Armen hindurch und am Ende von oben in die offene Büchse in der Mitte. Jeder Teil gibt Punkte, anecken kostet 50. Ist ein Schiff geschafft, kommt seine Schwester.<br><br><b>Ende:</b> nach 2 Minuten</td>
<td width="50%" valign="top"><img src="docs/media/ar/stack.webp" alt="BOX STACK" width="100%"><br><b>BOX STACK</b><br><b>Ziel:</b> Triff die offene Büchse, bevor sie zugeht.<br><br>Vor dir steht ein wackliger Stapel aus sechs Büchsen. Nur eine ist offen, und nie lange. Schlüpf hindurch, dann öffnet sich eine andere. Weiter oben gibt es mehr Punkte, schnell sein auch. Anecken kostet 50.<br><br><b>Ende:</b> nach 2 Minuten</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/lasso.webp" alt="LIGHT LASSO" width="100%"><br><b>LIGHT LASSO</b><br><b>Ziel:</b> Fang Neon-Drohnen mit einem Seil aus Licht.<br><br>Du ziehst das Seil hinter dir her. Flieg eine enge Schlinge um die Drohnen. Schließt sie sich, sind alle darin gefangen. Eine gibt 100 Punkte, zwei auf einmal 400, drei 900. Das Seil zu berühren macht nichts.<br><br><b>Ende:</b> nach 90 Sekunden</td>
<td width="50%" valign="top"><img src="docs/media/ar/snap.webp" alt="SNAP LIDS" width="100%"><br><b>SNAP LIDS</b><br><b>Ziel:</b> Sei durch, bevor die Klappen zu sind.<br><br>Um dich herum hängen drei Büchsen, und alle gehen langsam zu. Such dir aus, welche du noch schaffst. Je weiter sie noch offen ist, desto mehr Punkte gibt es. Ohne Fehler steigen die Punkte bis auf das Dreifache.<br><br><b>Ende:</b> nach 75 Sekunden</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/keys.webp" alt="KEY RING" width="100%"><br><b>KEY RING</b><br><b>Ziel:</b> Sammle alle 40 Schlüssel, bevor die Zeit abläuft.<br><br>Die Schlüssel hängen in Reihen zu fünf in der Luft. Jeder bringt Punkte und etwas Zeit, eine ganze Reihe gibt Bonus. Du startest je nach Stufe mit 35, 28 oder 22 Sekunden.<br><br><b>Ende:</b> Zeit um oder alle 40 gefunden</td>
<td width="50%" valign="top"><img src="docs/media/ar/showoff.webp" alt="SHOW OFF" width="100%"><br><b>SHOW OFF</b><br><b>Ziel:</b> Zeig dem Drohnen-Publikum acht Tricks.<br><br>Das Spiel sagt einen Trick an, zum Beispiel Rolle, Flip, Powerloop, Split-S oder einen Sturzflug durch vier Ringe. Der Trick-Zähler im VRX prüft, ob er geklappt hat. An der Station zählt er voll, woanders halb. Schnell sein gibt Bonus.<br><br><b>Ende:</b> nach acht Aufgaben</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/weather.webp" alt="RADIO WEATHER" width="100%"><br><b>RADIO WEATHER</b><br><b>Ziel:</b> Finde heraus, wo dein Empfang gut ist.<br><br>Beim Fliegen malt der VRX die Signalstärke in die Luft, vom heiteren Himmel bis zum Gewitter. Jedes neue Stück Himmel gibt 10 Punkte. So siehst du zum Beispiel, hinter welchem Baum das Signal schwächer wird.<br><br><b>Ende:</b> wenn du fast alles abgeflogen hast oder selbst Schluss machst</td>
</tr>
</table>

*Die Clips zeigen die echten Spiele aus der Firmware über einer gezeichneten Landschaft, geflogen vom Testpiloten am PC. Es sind keine Aufnahmen aus einem Flug.*

#### So startest du

1. Öffne am VRX die Seite **SPIELE//RENNEN//TRICKS** und dort **AR-Spiele**.
2. Wähle ein Spiel. **Platz** (KLEIN, MITTEL, GROSS) passt die Größe an deine Drohne an, **Schwierigkeit** hat drei Stufen.
3. **Arme erst danach.** Warst du schon scharf, disarme und arme noch einmal.
4. Steig mindestens einen halben Meter, dann geht es los.

> ⚠ **Die Spiele sehen keine Bäume, Wände oder Menschen.** Such dir freie Fläche und halte Abstand zu anderen. Bei schwachem Akku oder schwachem Signal endet das Spiel von selbst und dein Ergebnis bleibt gespeichert.

### Neue Menüs mit 7 Seiten

Auf dem **VRX Pro** hat das Menü jetzt sieben Seiten: FUNK, VIDEO, HUD//WARNUNGEN, ANZEIGE//LOOK, AUFNAHME, SPIELE//RENNEN//TRICKS und INFOS//WLAN. Eine kleine Drohne fliegt an der gewählten Zeile mit.

![Die neuen Menüs auf dem VRX Pro](docs/media/menue-20-de.jpg)

**In 2.0 hatten alle anderen Empfänger noch das alte Menü.** Seit 2.1 gibt es das neue auch auf P1 HD VRX, P1 VRX Nano, VR04 HD und Ascent Goggles. Auf den Geräten mit 1.12.6 bleibt das alte. Dort heißen die Reiter so: RADIO (jetzt FUNK), HUD und DISPLAY (jetzt HUD//WARNUNGEN und ANZEIGE//LOOK), DVR (jetzt AUFNAHME), TRICKS & RENNEN (jetzt SPIELE//RENNEN//TRICKS), SYSTEM und INFO (jetzt überwiegend INFOS//WLAN).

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

### Bekannte Fehler und was getestet ist

- **Flugbericht:** Direkt nach dem Armen kann er eine zu große Entfernung übernehmen.
- **Getestet auf dem VRX Pro:** zwei kurze Flüge mit der Testversion, aus der 2.0 entstand, und einer Ascent Lite+ (Air 1.14), 0 von 4180 Bildern verloren. Heim-WLAN und ein AR-Spiel liefen damit auch.
- **Getestet auf dem P1 VRX Nano:** Der Analogempfang lief bei einem Tester am Tisch, mit der Testversion, aus der 2.0 dort entstand. 2.0 nimmt für Digital die Funkfirmware der 1.12.6. Beides zusammen lief noch auf keinem echten P1.
- **BETAFPV VR04 HD (ohne Pro):** ist keine Beta mehr. Mit 2.0 bekam sie noch die 1.12.6, jetzt die 2.1. Lief schon auf einer echten Brille: Einbau, Neustart, Menüs, Tasten, Helligkeit, Kopplung mit einer Ascent Lite, flüssiges Livebild und Aufnahme. Die Aufnahmen ließen sich im Browser ansehen und herunterladen, mit Telemetrie, und am PC von der SD-Karte lesen. Rund 10 Minuten ohne Absturz. Analog lief zuerst bei ShadowM3 (31. Dezember 2026, im Flug, Testversion 2.0.3-h1), mit 30 statt 60 Halbbildern pro Sekunde. Aufnahmen in der Brille abspielen geht nicht, dafür reicht ihr Speicher nicht. Zum Rückweg auf die Original-Firmware gibt es noch keine Rückmeldung. Die 2.1 selbst lief noch auf keiner.
- **Andere Geräte:** Die Empfänger in der Beta bekommen weiter 1.12.6, die Air Units Air 1.14.

### Danke

**MarioFPV** ist ein herausragender Tester. Ohne die vielen Tests, Aufnahmen und Logs vom P1 VRX Nano gäbe es den Analogempfang dort nicht.

Danke auch an Phosporite für gute Ideen, an gehee für [fpvOS](https://github.com/gehee/fpvOS), an abdukir für [AnalogAscention](https://github.com/abdukir/AnalogAscention) und an mh1412 und gehee für Open8030.

## Neu in 1.12.8

1.12.8 ist eine kleine Version. Neu ist nur der Patcher, für Windows und als Handy-App:

- **Das BETAFPV P1 AIO lässt sich vorerst nicht mehr installieren.** Bei der bisherigen Beta wird PandoraOS dort fest eingestellt, bevor jemand den Rückweg auf einem echten Board ausprobiert hat. Eine Version mit besserem Schutz ist in Arbeit. Das Installieren kommt wieder, wenn der Rückweg auf einem echten Board funktioniert hat.
- **Zurück auf die BETAFPV-Firmware geht weiter**, falls PandoraOS schon auf deinem P1 AIO läuft.
- Nimm für das P1 AIO bitte keinen älteren Patcher, der würde PandoraOS noch installieren.
- **Handy-App:** Die Korrektur aus der App 1.12.7.1 ist mit drin. Mit manchen Kartenlesern (NS1081) brach die App 1.12.7 beim Prüfen der Karte ab.
- **Handy-App 2.0:** Sie schreibt PandoraOS 2.0 für den VRX Pro auf die Karte, mit denselben Einstellungen wie der Windows-Patcher. Die Event-Zentrale gibt es nur im Windows-Patcher. Hast du noch eine App vor 1.12.8.1, aktualisiere sie bitte, bevor du Karten formatierst: Wurde die Karte gewechselt, während die Sicherheitsfrage offen war, konnte die alte App das falsche Laufwerk treffen.

**Alle anderen Geräte sind nicht betroffen.** Die Firmware ist unverändert die 1.12.6, die Air Unit bleibt auf Air 1.14. Unter SYSTEM › Version steht deshalb weiter `1.12.6`. Hast du die schon drauf, musst du auf dem Gerät nichts neu installieren.

<a id="neu1127"></a>
## Neu in 1.12.7

1.12.7 ist eine kleine Version. Neu ist nur der Patcher, für Windows und als Handy-App:

- **BETAFPV P1 HD VRX und P1 VRX Nano sind keine Beta mehr.** Sie stehen jetzt ohne Beta-Schalter in der Liste.
- Die Versionsliste nennt die Firmware und das Release, wenn die Nummern verschieden sind: `1.12.6 (v1.12.7)` ist die Firmware 1.12.6 aus dem Release 1.12.7.

**Die Firmware ist unverändert die 1.12.6**, die Air Unit bleibt auf Air 1.14. Unter SYSTEM › Version steht deshalb weiter `1.12.6`. Hast du die schon drauf, musst du auf dem Gerät nichts neu installieren.

**Was auf dem P1 geprüft ist:** Zedsispeho hat die 1.12.6 auf einem echten P1 VRX Nano am Tisch getestet: Installation mit dem Patcher, dann rund 10 Minuten Livebild in 1080p60 mit einer Ascent Lite+ bei 25 mW. Laut Log kamen 35.199 Bilder an, im Decoder ging keins verloren, und die Aufnahmen sind in Ordnung. Der Chip wurde dabei bis 84,5 °C warm, sorg also für Luft am VRX. Am 28. Dezember hat derselbe Tester einen Flug mit einer Curve 16 gemeldet (welche Version lief, steht nicht im Log): flüssig, bei wenig Licht etwas verrauscht. Laut Log ging im Flug kein Bild verloren.

Der P1 HD VRX bekommt dasselbe Paket, der Patcher kann die beiden nicht unterscheiden. **Die erste Rückmeldung von einem P1 HD VRX kam am 30. Dezember 2026 von NYTROPUKE.** In den Texten zur 1.12.7 stand das falsch: Der Test dort lief auf einem Nano. Auf dem Nano von MarioFPV liefen die 1.12.5 Beta 1 und Beta 3, mit der Beta 3 auch ein Testflug.

**Weiter Beta:** Ascent VRX ohne Pro, SteadyDigital, Draco VRX, VR04 HD, VR04 HD Pro, P1 Air Unit, P1 AIO und Nexus X5 / X5S. Für die Ascent Goggles gibt es weiter nur „Nur prüfen“. HDZero und Analog sind nicht enthalten.

### P1 HD VRX und P1 VRX Nano installieren

1. Den VRX an externen Strom hängen und per USB an den PC stecken. Der Strom muss bis zum Ende dranbleiben. Geht etwas schief, startet er im schlimmsten Fall nicht mehr.
2. Im Patcher links „BETAFPV P1 HD VRX (+ Nano)“ wählen und auf **PandoraOS installieren** klicken. Auf dem VRX muss die BETAFPV-Version 2.0.8 oder 2.1.4 laufen. Hast du eine andere, brich ab und melde dich im Discord. Der Patcher sagt jeden Schritt an. Die erste Installation geht nur am PC, nicht mit der Handy-App.
3. Zurück geht es unter „Weitere Möglichkeiten“ mit **Zurück auf BETAFPV-Firmware**. Die Original-Firmware bleibt bei der Installation auf dem Gerät.

**Kein Bild mit Original-Firmware auf der Air Unit?** Läuft auf deiner Ascent Lite oder Lite+ noch die Firmware von Caddx, bricht die Verbindung am P1 wahrscheinlich nach etwa einer Sekunde wieder ab. Bei einem Tester mit den Ascent Goggles war das so, am P1 selbst ist es nicht getestet. Das hilft:

- Spiel PandoraOS Air 1.14 auf die Ascent Lite oder Lite+. So lief der Test mit dem P1 VRX Nano.

Die Einstellung **Link › VRX-Funkfirmware › STOCK** hilft am P1 bisher nicht: Durch einen Fehler hat sie dort keine Wirkung. Das wird behoben. Auch die BETAFPV P1 AIO mit Original-Firmware ließ sich bei einem Tester nicht mit PandoraOS auf dem P1 VRX Nano koppeln.

<a id="neu1126"></a>
## Neu in 1.12.6

![PandoraOS 1.12.6: Neondrohnen tragen die drei Cockpits aus der offenen Büchse](docs/media/release-1.12.6-de.jpg)

1.12.6 ist die neue normale Version für den **VRX Pro** und die Air Units **Ascent Lite+** und **Ascent Lite**. Den Beta-Schalter brauchst du dafür nicht. Die Air Unit bleibt auf Air 1.14.

Pakete für P1 HD VRX, P1 VRX Nano, Ascent VRX ohne Pro, SteadyDigital, Draco VRX, VR04 HD und VR04 HD Pro liegen auch im Release. Diese Geräte waren mit der 1.12.6 noch Beta, P1 HD VRX und P1 VRX Nano sind es seit 1.12.7 nicht mehr, die VR04 HD (ohne Pro) seit 2.0. Die übrigen erscheinen im Patcher erst, wenn du unter „Weitere Optionen“ den Beta-Schalter einschaltest. Für die Ascent Goggles gibt es kein Paket, dort geht nur „Nur prüfen“.

**Was geprüft ist:** 1.12.6 habe ich auf dem VRX Pro mit der Ascent Lite+ am Tisch und auf einem kurzen Flug getestet (31 s, bis 15 m weit), beides lief gut. Auf einem P1 VRX Nano lief sie bei einem Tester am Tisch auch gut. Alles andere ist bisher nur am PC geprüft, in nachgebauten Geräten.

**INAV:** Alle Versionen von 1.8.1 bis 1.12.5 Beta 3 können das Armen sperren, wenn das OSD im VRX aus ist. Seit der normalen 1.12.5 und der 1.12.6 Beta 1 passiert das nicht mehr. Was du tun musst, steht im [Hinweis bei 1.12.5](#neu1125).

### Neu seit der 1.12.6 Beta 1

- **Drei Cockpits als HUD-Stil** (HUD › HUD-Stil): Das Bild sieht aus, als säßest du im Cockpit. Die Farben sind fest. Ohne GPS stehen dort Strom und Temperatur statt Tempo und Höhe.
  - **HUBSCHRAUBER SCHMAL**: Instrumente am unteren Rand. Geht auf jedem VRX.
  - **HUBSCHRAUBER**: das ganze Instrumentenbrett mit Fensterstreben. Verdeckt etwa ein Drittel des Bildes. Nur auf dem VRX Pro.
  - **JAGDFLUGZEUG**: Verdeckt etwas mehr als ein Viertel des Bildes. Nur auf dem VRX Pro.

![HUBSCHRAUBER SCHMAL, HUBSCHRAUBER und JAGDFLUGZEUG nacheinander in einem Flug über eine Neonlandschaft](docs/media/cockpits.gif)

- **Aufnahme mit HUD bei 720p100 und 864p120**: Sie soll jetzt 60 Bilder pro Sekunde haben. Vorher fehlten dabei Bilder, am meisten bei 864p120. Hängt die Aufnahme, bricht nur sie ab, und im HUD steht AUFNAHMEFEHLER.
- **Hinweise zur SD-Karte**: Ist die Karte voll oder defekt oder läuft kein Log, steht das jetzt in jedem HUD-Stil: KARTE VOLL, KARTENFEHLER oder KEIN LOG.
- **Karte erst später einstecken** (alle außer dem VRX Pro): Steckst du die SD-Karte erst nach dem Einschalten ein, starten Log und Aufnahme trotzdem. Solange sie fehlt, steht KEINE KARTE im HUD. Der VRX Pro startet PandoraOS von der Karte, bei ihm muss sie vorher drin sein.

![KARTE VOLL, KARTENFEHLER, KEIN LOG und KEINE KARTE im HUD](docs/media/kartenmeldungen.jpg)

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
- **Handy-App**: Sie startet in der Sprache des Handys und kann Highscores hochladen. Seit der App 1.12.7.1 lief sie auch auf einem echten Handy.

### Schon in der 1.12.6 Beta 1 dabei, neu gegenüber der 1.12.5

**Auf allen VRX**

- **Funkprofile** (BALANCED, QUALITY, RANGE, LATENCY) geprüft und korrigiert. Starte nach dem Update einmal die Air Unit neu, das Menü sagt es an.
  - **QUALITY** verliert bei gutem Signal keine Bilder mehr. Vorher waren es rund 1,6 %.
  - **BALANCED** und **QUALITY** fordern verlorene Funkpakete öfter nach: 6-mal statt 3-mal (BALANCED) oder 2-mal (QUALITY).
  - **RANGE** läuft auf dem VRX Pro jetzt wirklich schmaler, mit 20 MHz. Sein Funk hat die eingestellten 10 MHz bisher abgelehnt und lief deshalb ohne Begrenzung. Das Menü zeigt die Breite, die wirklich läuft.
  - **LATENCY** zeigt bei den Wiederholungen nicht mehr OFF, sondern 3. OFF war nie aus, die Air Unit hat es als 4 behandelt.
  - Werte, die du selbst eingestellt hast (CUSTOM), bleiben.
  - Alles davon ist nur in nachgebauten Geräten gemessen, nicht im Flug. Melde dich bitte, falls sich BALANCED am Rand der Reichweite verzögert anfühlt.

**Auf P1 HD VRX, P1 VRX Nano und Ascent VRX ohne Pro**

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

**Zurück zu 1.12.5:** Stell vorher einen HUD-Stil ein, den es in der 1.12.5 gibt, falls du eins der neuen Cockpits benutzt. Dann im Patcher unter „Weitere Optionen“ den Beta-Schalter einschalten, links 1.12.5 wählen und die Karte neu patchen. Die Air Unit bleibt, wie sie ist. Die 1.12.5 gibt es nur für den VRX Pro.

**Bekannt:** OFF bei den Wiederholungen unter CUSTOM behandelt die Air Unit weiter als 4. Bei einem Tester reagierte der P1 VRX Nano nach dem Trennen der Air Unit einige Minuten lang nicht mehr. Das war mit einer früheren Testversion, die Ursache ist unbekannt. Hast du das auch, schick mir bitte das Log. Im Flugbericht ist „MCS min“ um 2 zu hoch, das wird später behoben. Die größte Höhe im Flugbericht kann zu hoch sein, auch das wird später behoben.

<a id="neu1125"></a>
## Neu in 1.12.5

Das war neu in der 1.12.5 für VRX Pro und Ascent Lite+. In der 1.12.6 ist alles davon dabei.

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
- **Patcher fürs Android-Handy**, als Anhang im Release. Er lief bisher auf zwei echten Handys. [Was du brauchst und was damit geht](#handy-app).

**Was geprüft ist:** Am 26. Dezember habe ich meine Ascent Lite+ mit dem VRX Pro über Funk von Air 1.12 auf 1.14 aktualisiert und bin danach zweimal geflogen, 18 und 36 Sekunden, bis 19 m weit. Laut Log ging kein Bild verloren und die Verbindung riss nie ab. Während das Update gesendet wird, ruckelt das Bild, das ist normal. Diese Version unterscheidet sich davon nur in einer Zeile im Log. Noch nicht auf echter Hardware geprüft: große Entfernung, lange Flüge und Air 1.14 mit diesem Patcher per USB. Abriss und Wiederverbinden sowie Air 1.12 und 1.13 sind in nachgebauten Geräten am PC geprüft. Erst ohne Propeller testen, mit einem Lüfter auf der Air Unit, danach nah und niedrig fliegen.

**Zurück zu 1.12.3:** Das geht über die Liste im Patcher nicht mehr. Für den VRX Pro reicht sie bis 1.12.5 zurück, für die Air Unit bietet sie nur noch Air 1.14 an.

**Neu in 1.12.3:** Dein Handy oder PC kann den VRX jetzt als Webcam sehen, die Renntore sind besser zu erkennen und bei vollen HV-LiPos stimmt die Spannung. Dafür die SD-Karte mit dem Patcher 1.12.3 neu patchen, die Air Unit bleibt auf Air 1.12.
- **USB-Kamera**: Der VRX meldet sich am USB-C-Anschluss als Webcam und zeigt dort das Bild mit HUD, zum Beispiel für die App USB Camera auf Android oder OBS am PC. 720p mit bis zu 60 oder 1080p mit bis zu 30 Bildern pro Sekunde, ohne Ton. Du brauchst ein USB-C-Datenkabel, ein reines Ladekabel reicht nicht. Einschalten unter AUFNAHME › USB-Kamera, ab Werk ist sie aus. Läuft gleichzeitig eine Aufnahme in einer anderen Größe, kommen über USB nur etwa 5 Bilder pro Sekunde.
- **Renntore**: Das nächste Tor hebt sich jetzt klar ab: dunkler Rand, Lichtstreifen, Pfeile in die Öffnung und richtige Beine. Den Weg dorthin zeigen Pfeile statt eines Balkens.
- **HV-LiPos**: Volle HV-Akkus mit 1 oder 2 Zellen zeigt der VRX jetzt mit der richtigen Spannung je Zelle und warnt nicht mehr zu früh. Ab 3 Zellen lässt sich das nicht sicher erkennen, dort in der Betaflight-CLI `set vbat_max_cell_voltage = 440` eingeben, danach `save`.
- **Crash-Replay**: Zeigt das ganze Bild, auch wenn die Bildgröße unter 100 % steht.
- **Trick-Zähler**: Sagt jetzt, wenn vom Flugcontroller keine Gyro-Daten kommen, statt stumm auf 0 zu bleiben.
- **Air-Update**: Der Hinweis auf ein Update der Air Unit kommt nur noch bei der Ascent Lite+.

**Neu in 1.12.2:** nach einem Crash siehst du die letzten 10 Sekunden noch einmal klein im Bild. Dazu eine Animation beim Armen, Ansagen auf dem Handy und viele behobene Fehler.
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

| Crash-Replay | Animation beim Armen |
|---|---|
| ![Crash-Replay](docs/media/crash-replay.gif) | ![Animation beim Armen](docs/media/arming-animationen.gif) |

Das HUD kommt aus PandoraOS, der Flug dahinter ist am PC simuliert. Alle 17 Stile als Video gibt es auf der [Webseite](https://pandorasbuechse.github.io/PandoraOS/#hudstile).

<a id="neu112"></a>
## 🏁 Rennstrecken im Bild *(frühes Stadium)*

Virtuelle Tore, Rundenzeiten und eine Linie zum nächsten Tor, direkt im FPV-Bild. Ohne GPS: Die Strecke beginnt dort, wo deine Drohne beim Armen steht.

![Ein virtuelles Tor im FPV-Bild über einer Wiese, oben die Rundenzeit](docs/media/rennstrecke.jpg)

- **Fünf Strecken eingebaut**: ERSTE RUNDE, ACHT, SLALOM + DIVE, SPRINT und WHOOP-KREIS, jede in sechs Größen von 100 bis 15 %. Zum Anfangen: WHOOP-KREIS (6 × 4 m).
- **Eigene Strecken aus Uncrashed**: Der Patcher holt Rennen aus Uncrashed auf die Karte, Community-Maps aus dem Steam Workshop genauso wie Maps, die du selbst im Editor von Uncrashed baust.
- **Runden- und Zwischenzeiten**, der Abstand zur besten Runde und die besten Zeiten jeder Strecke auf der Karte. Online-Rennzeiten auf der Bestenliste kommen mit einem späteren Update.
- **Noch früh**: Die Position kommt aus Gyro, Beschleunigung und dem Bild und verschiebt sich mit der Zeit um ein paar Meter. Wind verfälscht sie, und das Dive-Tor bei SLALOM + DIVE wird noch nicht zuverlässig gezählt. Die Strecke weiß nicht, wo bei dir Bäume oder Wände stehen: Such dir eine freie Fläche.

**So geht's:** SD-Karte auf 1.12 patchen und die Air Unit einmal per USB auf Air 1.12. Am VRX **SPIELE//RENNEN//TRICKS › Rennstrecken** öffnen, Strecke wählen, Drohne auf den Startplatz stellen und armen. Der Rennmodus muss jedes Mal von Hand eingeschaltet werden.

**Außerdem neu in 1.12:**
- **JET-HUD repariert**: Der Horizont kommt direkt aus der Lage von Betaflight, ohne Elemente im Betaflight-OSD. Er steht richtig herum, läuft flüssig mit, steht schon am Boden und passt zur echten Linse. Kompass, Geschwindigkeit und Höhe gehen ohne GPS.
- **Höhe und Geschwindigkeit aus dem Bild**: Aus der Bewegung des Bodens im Bild und dem Beschleunigungssensor, ohne GPS. Die Neigung der Kamera fragt der VRX beim ersten Mal ab, AUTO misst sie im Flug (**HUD//WARNUNGEN › Kamera-Neigung**).
- **KI-Erkennung flüssiger**: bis 40 statt 20 Bilder pro Sekunde, die Kästen gleiten mit, statt zu springen.
- **Air-Updates über Funk**: Air 1.12 einmal per USB aufspielen, danach bringt der VRX neue Air-Versionen selbst auf die Air Unit, ohne Kabel. Ist die Air Unit älter, fragt der VRX nach dem Verbinden nach.
- **Feiertagsgruß im Startbild** und ein eigener Menüpunkt **SPIELE//RENNEN//TRICKS** für Trick-Zähler, Highlight-Clips, Highscores und Rennstrecken.

Alles im [CHANGELOG](CHANGELOG.md).

<a id="neu111"></a>
## 🏆 Neu in 1.11: Online-Bestenliste

**[Zur Bestenliste](https://pandorasbuechse.github.io/PandoraOS/highscores/)**: Vergleich deine Tricks mit anderen Piloten. Jeder Flug wird online noch einmal gewertet, mit genau dem Code, der auch im VRX läuft.

[![Die Online-Bestenliste mit einem geöffneten Flug](docs/media/bestenliste.jpg)](https://pandorasbuechse.github.io/PandoraOS/highscores/)

- **Die beste Minute zählt**: Gewertet werden die stärksten 60 Sekunden eines Flugs. Ein großer Akku bringt keinen Vorteil.
- **Wiederholungen zählen weniger**: Derselbe Trick innerhalb einer Minute bringt 100, 75, 50, danach 25 %. Tricks direkt hintereinander zählen wie bisher mehr. Der VRX rechnet seit 1.11 genauso, die Punkte im Flugbericht und online sind gleich.
- **Nur echte Flüge**: Jede Flugdatei ist mit dem Schlüssel deines VRX unterschrieben (`PandoraOS/pilot.key`). Der Server prüft die Unterschrift und die Gyro-Daten und rechnet alles nach. Wer in die Top 10 kommt, braucht dazu den Highlight-Clip des Flugs, den ein Programm mit den Gyro-Daten abgleicht.
- **Klick auf einen Flug** zeigt jeden Trick mit Zeit, Punkten, Combo und Abzug. Daneben gibt es Listen für den besten Trick, die längste Combo und die meisten verschiedenen Tricks, für alle Zeit und für diese Woche.

**So geht's:** SD-Karte mit dem Patcher auf 1.11 oder neuer bringen, am VRX **SPIELE//RENNEN//TRICKS › Trick-Zähler** einschalten und unter **INFOS//WLAN › Pilotenname** deinen Namen setzen, fliegen. Danach die Karte in den PC und auf der [Bestenliste](https://pandorasbuechse.github.io/PandoraOS/highscores/) den Ordner `PandoraOS/Flights` hochladen. Die Datei `pilot.key` ist dein Ausweis: nicht löschen und an niemanden weitergeben, bei einer neuen Karte einfach mitkopieren.

> ⚠️ Gebaut und getestet für **Caddx Ascent VRX Pro + Ascent Lite+**. Andere Kombinationen sind weniger oder gar nicht getestet. Nutzung auf eigene Gefahr, Hobbyprojekt ohne Garantie.

![Startbildschirm](docs/media/start-newyear-2027.gif)

<a id="uebersicht"></a>
## Was ändert sich gegenüber der Caddx-Firmware?

1. [**Rennstrecken im Bild**](#neu112): Tore, Runden- und Zwischenzeiten ohne GPS, eigene Strecken aus Uncrashed. Noch in einem frühen Stadium. *(neu in 1.12)*
2. [**Online-Bestenliste**](#neu111): Lade deine Flüge hoch und vergleich deine beste Trick-Minute mit anderen Piloten. Jeder Flug wird mit dem Code des VRX nachgerechnet. *(neu in 1.11)*
3. [**SQUADDING QUADS und Spiele**](#neu1101): Ein Comic-HUD mit „SEND IT!“ und eigenen Sprachansagen, dazu DOOM, Arcade-Spiele und eigene NES- und Game-Boy-Spiele im VRX. *(neu in 1.10.1)*
4. [**Sprachansagen und Highlight-Clips**](#sprache): Der VRX sagt Akku, Signal, Aufnahme und Tricks über den HDMI-Ton an, und nach dem Flug gibt es einen kurzen Clip nur mit den Tricks. *(neu in 1.10)*
5. [**Trick-Zähler**](#tricks): Der VRX erkennt Flips, Rolls, Power Loops und mehr, gibt Punkte und führt eine Highscore-Liste. Das Aussehen hängt vom HUD-Stil ab. *(neu in 1.9)*
6. [**Signal-Kompass und Crash-Assistent**](#assistenten): Ein Pfeil zurück zum guten Signal, und nach einem Bildverlust zeigt der VRX, was die Drohne danach gemacht hat. *(neu in 1.9)*
7. [**HUD-Stile und Farbeffekte**](#hudstile): 14 neue HUD-Stile vom Kampfjet bis zur Pixelschrift, dazu 20 bewegte Farben wie Regenbogen, Puls oder Feuer. *(neu in 1.8)*
8. [**Kamera-Sync**](#kamerasync): Die Kamera der Air Unit läuft im Takt des Bildschirms: ca. 4 ms weniger Latenz, ohne am HDMI-Signal zu drehen. *(neu in 1.7.2)*
9. [**Funke als Fernbedienung**](#funke): Nachtmodus und Aufnahme per Schalter, das VRX-Menü mit den Sticks. Ohne Backpack. *(neu in 1.7)*
10. [**Nachtmodus mit Rauschfilter**](#nacht): Die Kamera filtert das Rauschen, bevor das Bild komprimiert wird. S/W ist deutlich ruhiger. *(neu in 1.7)*
11. [**Objektwarnung**](#objektwarnung): Der KI-Chip im VRX, den Caddx nicht nutzt, rahmt Personen und Fahrzeuge ein. *(neu in 1.5)*
12. [**Am Rand aktuell**](#rand): 6 Wiederholungen statt bis zu 100: Das Bild bleibt in Echtzeit, statt eine halbe Sekunde hinterherzuhängen.
13. [**Heilung**](#heilung): Verlorene Bildstreifen werden aus dem Bild davor ergänzt.
14. [**Profile**](#profile): Fünf Profile statt drei Modi, jedes stellt Funk, Encoder und Bildreparatur zusammen ein. *(neu in 1.5)*
15. [**Glättung**](#glaettung): Kommen zwei Bilder kurz nacheinander, zeigt der VRX beide statt nur das neuere. *(neu in 1.5)*
16. [**Flugbericht, Drohnenfinder mit GPS-QR-Code, Antennen-Check**](#werkzeuge): Direkt im VRX. Nach dem Disarmen sendet die Air Unit noch 15 s mit voller Leistung. *(neu in 1.5.1)*
17. [**Aufnahme mit Ton**](#aufnahme): Ton vom Mikrofon der Air Unit, synchron zum Bild. Dazu GPS-Spur (.gpx) und das HUD im Video. *(Ton neu in 1.6)*
18. [**7 Sprachen statt 2**](#bedienung): HUD frei anordnen, jetzt mit Temperaturen von VRX, Air Unit und Flugcontroller. *(Temperaturen neu in 1.7, Französisch neu in 1.12.5)*
19. [**Von der SD-Karte**](#patcher): Ohne Karte startet der VRX die Original-Firmware. Der Patcher macht Karte und Air Unit in einem Programm und bringt beides auch wieder auf Caddx zurück.

---

<a id="neu1101"></a>
### SQUADDING QUADS und Spiele

**HUD-Stil SQUADDING QUADS** (HUD › HUD-Stil, auch im Patcher): ein Comic-Look, gemacht für den YouTube-Kanal [Squadding Quads](https://www.youtube.com/@squaddingquads). Beim Armen springt „SEND IT!“ ins Bild, Tricks erscheinen als Comic-Sterne mit Punkten, und beim Akku kommen „HEAD HOME?!“ und „LAND NOW!“. Mit INFOS//WLAN › Sprachansagen spricht der Stil eigene englische Ansagen: „Send it!“ beim Armen, „That's a wrap!“ beim Disarmen, jeder Trick, „Combo!“ und mehr.

**Spiele** (HUD//WARNUNGEN › Spiele): DOOM mit Freedoom, die PandoraOS Arcade (BLOCKS, SNAKE, BRICKS, PADDLE, DRONE RUN) und eigene NES- und Game-Boy-Spiele. Die Dateien von Spielen, die du besitzt (`.nes`, `.gb`, `.gbc` oder `.zip`), kommen in `PandoraOS/Games` auf die Karte. Ton über HDMI. Nur solange die Drohne nicht scharf ist: Armen beendet ein Spiel.

Außerdem neu in 1.10.1: TELEMETRIE zeigt die Temperaturen von VRX, VTX und FC und die Spannung pro Zelle des VRX-Akkus, der [Kamera-Sync](#kamerasync) arbeitet in Hundertstel-Zeilen (mit Air 1.10.1), und unter **AUFNAHME › Aufnahmegröße** kannst du in 720p statt in Bildschirmgröße aufnehmen.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="sprache"></a>
### Sprachansagen und Highlight-Clips

**Sprachansagen** (INFOS//WLAN › Sprachansagen, Standard AUS): Der VRX sagt Dinge über den HDMI-Ton der Brille an, auf Deutsch oder Englisch, je nach Menüsprache. **WICHTIGES** sagt Akku niedrig und kritisch, Signal schwach, Bild weg und wieder da, Aufnahme an und aus, keine Daten vom Flugcontroller und Armen gesperrt. **ERWEITERT** sagt dazu Armed und Disarmed, jeden Trick (einen einfachen Roll nur beim ersten Mal), Crash, neuen Highscore und jede Flugminute. Das geht nur, wenn deine Brille HDMI-Ton ausgibt.

**Highlight-Clips** (SPIELE//RENNEN//TRICKS › Highlight-Clips, Standard AN): Nach einer Aufnahme mit Tricks entsteht daneben ein kurzer Clip nur mit den Tricks (`…_highlights.mp4`, auch in der Galerie): ein paar Sekunden vor jedem Trick bis kurz danach, höchstens eine Minute. Das Bild wird nur kopiert, nicht neu kodiert. Unten im Bild steht, wie weit er ist. Schaltest du den VRX vorher aus, macht er den Clip beim nächsten Start fertig. Braucht den Trick-Zähler.

**Warum armt sie nicht?**: Sperrt Betaflight das Armen und du legst den Arm-Schalter um, zeigt eine Karte bis zu drei Gründe in Klartext und was zu tun ist, z. B. „Gas ganz runter“ oder „Prearm fehlt“.

Außerdem neu in 1.10: TELEMETRIE ist der Standard-HUD-Stil bei einer neuen Installation, und eine Taste am VRX, die 10 Sekunden am Stück gedrückt erscheint (z. B. weil sie klemmt), wird ignoriert, bis sie losgelassen wird.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="tricks"></a>
### Trick-Zähler

Der VRX erkennt deine Tricks am Gyro des Flugcontrollers und gibt Punkte. Jeder Trick erscheint kurz im Bild. Klappt ein Trick zum ersten Mal, steht **NEU!** dabei. Folgt ein Trick innerhalb von 2,5 s auf den nächsten, ist es eine Combo: Jeder weitere Trick bringt 25 % mehr Punkte, bis zum Doppelten. Ein Absturz zählt nicht. Seit 1.11 ist die Wertung eines Flugs seine **beste Minute**, und derselbe Trick innerhalb einer Minute bringt weniger: 100, 75, 50, danach 25 %. So rechnet auch die [Online-Bestenliste](#neu111).

Erkannt werden Front und Back Flip, Double und Triple Flip, Roll, Double und Triple Roll, Power Loop, Split-S, Matty Flip, Juicy Flip, Corkscrew, Rubik's Cube, Yaw Spin, Double Yaw Spin und Tornado.

Nach der Landung zeigt der Flugbericht die Punkte, den besten Trick und jeden Trick mit Anzahl. Die zehn besten Flüge nach ihrer besten Minute kommen auf die Highscore-Liste auf der SD-Karte, und jeder Flug mit Tricks wird als Flugdatei in `PandoraOS/Flights` gespeichert. Die Liste von vor 1.11 heißt danach `highscores-bis-1.10.txt`. Neu patchen lässt alles stehen. Der Patcher löscht sie nur, wenn du auf der Einstellungsseite **Highscores zurücksetzen** ankreuzt.

Menü: **SPIELE//RENNEN//TRICKS › Trick-Zähler** (Standard AUS) und **Highscores**. In Betaflight musst du nichts einstellen. Am besten mit PandoraOS Air 1.12, sie liest den Gyro im Flug 43-mal pro Sekunde. Es geht ab Air 1.9.

![Trick-Zähler im echten Flug](docs/media/trick-zaehler.gif)

Das ist eine echte DVR-Aufnahme mit PandoraOS 1.9 (HUD-Stil GLAS). Länger und auch mit dem Stil TELEMETRIE, dazu der Trick-Look aller 17 Stile: [Webseite](https://pandorasbuechse.github.io/PandoraOS/#tricks).

[↑ Zurück zur Übersicht](#uebersicht)

<a id="assistenten"></a>
### Signal-Kompass und Crash-Assistent

**Signal-Kompass** (Standard AN): Wird das Bild im Flug schwach, zeigt ein Pfeil zurück dorthin, wo das Signal zuletzt gut war, und wie weit du drehen musst. Mit GPS zeigt er auf genau diese Stelle, ohne GPS den Weg zurück, den du gekommen bist.

**Crash-Assistent** (Standard AN): Ist das Bild im Flug weg, siehst du nach dem Wiederverbinden, was die Drohne danach gemacht hat: wie lange sie noch geflogen ist, wann sie aufgeschlagen ist, wie sie liegt, was die Sticks gemacht haben, wie weit sie sich gedreht hat und die letzte GPS-Position. Das kommt aus der Black Box der Air Unit, die immer die letzten 30 s mitschreibt (braucht Air 1.9). OK spielt die letzten Sekunden in Zeitlupe ab, RECHTS öffnet den Drohnenfinder. Ist die Auto-Aufnahme aus, nimmt der VRX dafür jeden Flug auf und löscht die Aufnahme wieder, wenn nichts passiert ist.

Menü: **HUD//WARNUNGEN › Signal-Kompass**, **Crash-Assistent** und **Crash-Bericht**.

![Signal-Kompass, Crash-Assistent und Highscores](docs/media/assistenten.jpg)

Am PC mit Beispielwerten gezeigt.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="hudstile"></a>
### HUD-Stile und Farbeffekte

Neben GLAS gibt es seit 1.8 14 weitere HUD-Stile, vom Kampfjet-HUD bis zur Pixelschrift, seit 1.10.1 SQUADDING QUADS, seit 1.12.5 TORONTOFPV und seit 1.12.6 drei Cockpits. Alle zeigen Akku, Link, Flugzeit, Flugmodus, Temperaturen und Aufnahme. Warnungen, Flugbericht und Drohnenfinder sehen in allen Stilen gleich aus. Die Farben kommen aus **ANZEIGE//LOOK › Akzentfarbe**, jedes Farbschema passt also zu jedem Stil. Nur die drei Cockpits haben feste Farben. Menü: **HUD//WARNUNGEN › HUD-Stil**, auch im Patcher auf der Einstellungsseite.

| Stil | So sieht er aus |
|---|---|
| **JET** | Kampfjet-HUD: Horizont, Leitern für Tempo und Höhe, Kompass oben |
| **MINIMAL** | nur Akku und Link unten, die Flugzeit oben |
| **RACE** | große Flugzeit, Akku als Balken unten, Link als Säule rechts |
| **KINO** | schwarze Balken oben und unten wie im Kino, die Werte stehen darin |
| **RAND** | Akku und Link als Leuchtstreifen am linken und rechten Bildrand |
| **COCKPIT** | drei Rundinstrumente für Akku, Link und Temperatur |
| **ANALOG** | wie ein klassisches Analog-OSD |
| **ARCADE** | Pixelschrift, Akku als Herzen, Link als Power-Balken |
| **MECHA** | Bögen um die Bildmitte, Temperaturen in Sechsecken |
| **DASHBOARD** | eine Leiste unten mit Akku, Link, Zeit und Temperatur |
| **TICKER** | alles in einer Zeile ganz unten |
| **STICKER** | bunte, schräge Aufkleber |
| **TAKTIK** | Fadenkreuz, Kompass und Werte in eckigen Klammern |
| **TELEMETRIE** | vier Karten mit dem Verlauf der letzten 30 s: Latenz, Temperaturen, Akku, Link |
| **SQUADDING QUADS** | Comic-Look mit „SEND IT!“, Tricks als Comic-Sterne, eigene englische Sprachansagen *(neu in 1.10.1)* |
| **TORONTOFPV** | Comic-Look in Weiß, Grau, Schwarz und Pink, der Akku als Pille mit kleinen Blitzen *(neu in 2.1)* |
| **HUBSCHRAUBER SCHMAL** | Cockpit eines Hubschraubers, Instrumente am unteren Rand *(neu in 1.12.6)* |
| **HUBSCHRAUBER** | ganzes Instrumentenbrett mit Fensterstreben, verdeckt etwa ein Drittel des Bildes, nur VRX Pro *(neu in 1.12.6)* |
| **JAGDFLUGZEUG** | Cockpit eines Jagdflugzeugs, verdeckt etwas mehr als ein Viertel des Bildes, nur VRX Pro *(neu in 1.12.6)* |

JET, ANALOG und TAKTIK zeigen Tempo und Höhe auch ohne GPS. Bei den anderen Stilen bleiben Tempo und Kurs ohne GPS leer. Der Horizont von JET kommt direkt vom Flugcontroller, im Betaflight-OSD musst du nichts einschalten. Der HUD-Editor verschiebt nur die Blöcke von GLAS.

**Farbeffekte** *(neu in 1.8)*: 20 bewegte Farben, in jedem Stil. Sie ändern nur die Akzentfarbe und die zweite Neonfarbe. Weiße Zahlen, Grautöne und das Gelb und Rot der Warnungen bleiben, wie sie sind.

- PULS, NEON-ATMEN, HERZSCHLAG, REGENBOGEN, REGENBOGEN-WELLE, VERLAUF, GLANZ, SCANLINE, NEONRÖHRE, GLITCH, LAUFLICHT, FEUER, AURORA, SYNTHWAVE und DISCO laufen einfach durch.
- **AKKU-AMPEL**: grün, gelb oder rot je nach Akku. Je leerer der Akku, desto schneller pulsiert sie.
- **SIGNAL-PULS**: pulsiert schneller, je schwächer der Link ist.
- **GAS-GLÜHEN**: wird heller, je mehr Strom die Drohne zieht.
- **ZEITFARBE**: wandert in 5 Minuten Flugzeit von Türkis nach Orange.
- **ARM-WELLE**: Beim Armen und Disarmen läuft einmal eine Farbwelle durchs HUD.

Menü: **ANZEIGE//LOOK › Farbeffekt**, dazu **Effekt-Tempo** (LANGSAM / MITTEL / SCHNELL) und **Effekt im Flug** (LÄUFT, oder RUHIG: Dann blendet der Effekt beim Armen aus und beim Disarmen wieder ein). Solange ein Effekt läuft, zeichnet der VRX das HUD 30-mal pro Sekunde neu. Im Test lagen Latenz und verlorene Bilder trotzdem auf dem Stand von 1.7.3.

| HUD-Stile | Farbeffekte |
|---|---|
| ![HUD-Stile](docs/media/hud-stile.gif) | ![Farbeffekte](docs/media/farbeffekte.gif) |

| HUBSCHRAUBER SCHMAL | HUBSCHRAUBER | JAGDFLUGZEUG |
|---|---|---|
| ![HUBSCHRAUBER SCHMAL](docs/media/hubschrauber-schmal.gif) | ![HUBSCHRAUBER](docs/media/hubschrauber.gif) | ![JAGDFLUGZEUG](docs/media/jagdflugzeug.gif) |

Die Animationen zeigen das echte HUD von PandoraOS, am PC mit Beispielwerten über alte Aufnahmen gelegt. Alle 20 Effekte als Video gibt es auf der [Webseite](https://pandorasbuechse.github.io/PandoraOS/#hudstile).

[↑ Zurück zur Übersicht](#uebersicht)

<a id="funke"></a>
### Funke als Fernbedienung

Die Funke steuert jetzt auch den VRX. Die Air Unit liest die Kanäle der Funke beim Flugcontroller mit und schickt sie zum VRX. Du brauchst kein Backpack und musst in Betaflight nichts einstellen. Auf der Air Unit muss nur PandoraOS Air 1.7 laufen.

- **Nachtmodus-Schalter:** Ein Schalter auf einem AUX-Kanal schaltet den Nachtmodus. Oben S/W, unten AUS.
- **Aufnahme-Schalter:** Ein Schalter startet und stoppt die Aufnahme, auch im Flug.
- **Menü mit Sticks** (Standard AN): Drohne nicht scharf, Gas in der Mitte, Yaw rechts und Pitch hoch eine Sekunde halten. Das Menü geht auf, und die Sticks sind die Tasten des VRX: rechter Stick hoch, runter, links, rechts, Yaw rechts OK, Yaw links ZURÜCK.

Im Menü steht neben dem gewählten AUX-Kanal sein aktueller Wert. Schalter umlegen, und du siehst sofort, ob es der richtige ist. Zum Öffnen muss das Gas in der Mitte stehen, damit keine Stick-Befehle von Betaflight auslösen. Menü: **INFOS//WLAN › FUNKE**.

**Betaflight-Menü** *(neu in 1.9)*: Yaw links und Pitch hoch öffnet auch das OSD-Menü von Betaflight, und solange es offen ist, lässt sich die Drohne nicht armen. Geht es auf, schließt sich jetzt das VRX-Menü, das Betaflight-Menü ist zu sehen, und ein Hinweis sagt, wie man es wieder zumacht. Ist **HUD//WARNUNGEN › Flight-Controller-OSD** aus (bis 1.12.3 hieß es Betaflight OSD), sperrt die Air Unit (Air 1.9) die Stick-Befehle von Betaflight. Das steht nur im Arbeitsspeicher des Flugcontrollers, gespeichert wird nichts. Der Arm-Schalter geht weiter. Wer mit den Sticks armt, bei dem bleibt alles wie bisher.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="nacht"></a>
### Nachtmodus mit Rauschfilter

Mit PandoraOS Air 1.7 filtert die Kamera das Rauschen selbst, bevor das Bild komprimiert wird. Ruhige Flächen wie Himmel, Wiese oder Wände werden über mehrere Bilder geglättet. Kanten, die sich bewegen, nicht, damit nichts verschmiert. Dazu hellt die Kamera die Schatten auf und nimmt Schärfe und Farbe zurück. S/W lässt die Farbe ganz weg.

Im Test mit S/W und gleicher Szene war das Bild gegenüber 1.6 etwa 60 % weniger körnig und flackerte etwa 45 % weniger. Bildrate und Bitrate bleiben gleich. Im Dunkeln darf die Belichtung länger werden: bis 6 ms bei NORMAL, bis 8 ms bei STARK und S/W. Menü: **ANZEIGE//LOOK › Nachtmodus** (AUS / NORMAL / STARK / S/W), oder mit dem Nachtmodus-Schalter an der Funke.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="objektwarnung"></a>
### Objektwarnung

Im VRX Pro steckt ein KI-Chip (NPU), den die Caddx-Firmware nicht benutzt. PandoraOS lässt darauf ein Erkennungsmodell laufen. Es schaut sich bis zu 40 Bilder pro Sekunde an und zeichnet einen Rahmen um Personen (orange) und Fahrzeuge (gelb). Oben steht dann PERSON oder FAHRZEUG.

Das Videobild wird dadurch nicht langsamer. Die Erkennung läuft nebenher, der Rahmen kommt etwa 25 ms nach dem Bild. Ein Rahmen erscheint erst, wenn das Objekt dreimal gefunden wurde, und gleitet dann mit. Menü: **HUD//WARNUNGEN › Objektwarnung** (AUS / PERSONEN / ALLE).

![Objektwarnung](docs/media/objektwarnung.gif)

Die Laufzeit-Bibliothek von Rockchip lädt der Patcher beim Patchen direkt von Rockchip. Ohne Internet wird PandoraOS trotzdem geschrieben, nur ohne Objektwarnung.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="rand"></a>
### Am Rand aktuell statt verzögert

Ab Werk sendet die Air Unit jedes verlorene Videopaket bis zu 100-mal neu. Am Rand kommt das Bild dann über eine halbe Sekunde zu spät. PandoraOS macht es wie analog oder HDZero: Verlorenes bleibt verloren, die Heilung flickt die Lücke, und das Bild bleibt in Echtzeit.

![Verzögerung am Rand](docs/media/chart-rand-de.svg)

[↑ Zurück zur Übersicht](#uebersicht)

<a id="heilung"></a>
### Heilung

Die Caddx-Firmware lässt einen verlorenen Bildstreifen bis zu 100-mal neu senden. Dann fehlt selten etwas, aber am Rand hängt das Bild hinterher. PandoraOS wiederholt im Profil BALANCED 6-mal (wählbar sind 2, 3, 6, 12 und 100). Fehlt danach noch ein Streifen, nimmt PandoraOS den Streifen aus dem vorigen Bild und verschiebt ihn um die gemessene Bewegung. Alle 500 Bilder testet sich der VRX selbst und nimmt die Methode, die gerade am besten passt. Ein Streifen von 90 Zeilen braucht 0,6 bis 2 ms, nie mehr als 4 ms pro Bild. RAUSCHEN, GRAU und BILD sind weiter wählbar.

![Heilung bei schwachem Signal](docs/media/heilung.gif)

[↑ Zurück zur Übersicht](#uebersicht)

<a id="profile"></a>
### Profile

Statt vieler einzelner Schalter wählst du unter **FUNK › Profil** ein Profil, und Funk, Encoder, Heilung und Wiederholungen passen zusammen. Unter EIGENE gibt es wieder alle Einzelwerte.

| Profil | Wofür |
|---|---|
| LATENZ | So wenig Verzögerung wie möglich. 3 Funk-Wiederholungen, keine Glättung. |
| **BALANCED** | Der Standard. 40 MHz, gute Bitrate (seit Air 1.7.3 bis 25 Mbit), 6 Funk-Wiederholungen, Glättung an. |
| QUALITÄT | Das schönste Bild in der Nähe. |
| REICHWEITE | Am weitesten, dafür weniger Bitrate. |
| CADDX ORIGINAL | Wie die Werks-Firmware. |
| EIGENE | Alle Werte von Hand. |

![Bitrate je Profil](docs/media/chart-bitrate-de.svg)

Seit PandoraOS Air 1.7.3 darf das Video bis 25 statt 20 Mbit haben. Das ist so viel, wie Caddx selbst als Maximum der Lite+ angibt; wir hatten es bisher vorsichtshalber auf 20 begrenzt. Mehr als 20 Mbit gibt es nur bei 40 MHz und gutem Signal. Die Werte oben stammen noch aus den Flugtests mit 20 Mbit.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="glaettung"></a>
### Glättung

Funk kommt nie ganz gleichmäßig an. Landen zwei Bilder auf demselben Bildschirm-Refresh, zeigt der VRX ohne Glättung nur das neuere. Das ältere fällt weg, und man sieht einen kleinen Ruckler, auch bei gutem Empfang. Mit Glättung zeigt der VRX beide nacheinander. Das kostet im Schnitt etwa 3 ms. Im Profil LATENZ ist sie aus. Mit Kamera-Sync (seit 1.7.2) kommen die Bilder gleichmäßig an, die Glättung holt dann schon nach 30 ms wieder auf statt nach 250 ms. Seit 1.12.5 gibt es im Profil EIGENE dazu **RUHIG**, noch experimentell: weniger Sprünge im Bild, dafür etwa 7 ms mehr Latenz.

![Glättung](docs/media/chart-glaettung-de.svg)

[↑ Zurück zur Übersicht](#uebersicht)

<a id="latenz"></a>
### Weniger Latenz

PandoraOS dekodiert jeden Streifen, sobald er da ist, statt auf das ganze Bild zu warten. Nach dem letzten Streifen ist das Bild in unter 1 ms fertig. Kamera bis Bildschirm: ca. 26 ms im Median bei 720p100 mit Kamera-Sync (ohne: 29–31 ms).

[↑ Zurück zur Übersicht](#uebersicht)

<a id="kamerasync"></a>
### Kamera-Sync

Kamera und Bildschirm laufen beide mit 100 Hz, aber nie ganz gleich schnell: Die Kamera der Lite+ macht 100,13 Bilder pro Sekunde, der Bildschirm 100,00. Jedes Bild kam deshalb irgendwann zwischen zwei Bildwechseln an und wartete im Schnitt eine halbe Bildwiederholung, bis es zu sehen war.

Seit 1.7.2 misst der VRX, wann die Bilder ankommen, und lässt die Air Unit ihre Bilder um einzelne Sensorzeilen länger machen, jeweils ein paar Mikrosekunden. So kommt jedes Bild kurz vor dem Bildwechsel an. Das HDMI-Signal zu den Goggles bleibt dabei, wie es ist.

Im Test (VRX Pro an der BoxPro+, Drohne in der Hand geschwenkt): ca. 26 ms statt 30 ms von der Kamera bis zum Bild in den Goggles, ohne sichtbares Ruckeln. Menü **ANZEIGE//LOOK › Bildsynchronisation**: KAMERA (Standard) oder AUS. Braucht PandoraOS Air 1.7.2.

Seit 1.10.1 stellt der VRX die Kamera in Hundertstel-Zeilen nach statt in ganzen Zeilen und kann die Bilder auch kürzer machen. Dafür braucht die Air Unit Air 1.10.1. Die nutzt bei 100 fps den 120-fps-Modus des Sensors (97 % des Bildfelds) und liest jedes Bild etwa 0,5 ms schneller aus.

[↑ Zurück zur Übersicht](#uebersicht)

<a id="werkzeuge"></a>
### Flugbericht, Drohnenfinder, Antennen-Check

- **Flugbericht** nach jedem Flug: verlorene Pakete und Bilder, Signal, Distanz, Akku, Signalnote. Auf der Karte gespeichert und am Handy ansehbar.
- **Handyseite über das WLAN des VRX** *(neu in 1.7.1)*: Livebild, Aufnahmen, Flugberichte mit Link zum passenden Video. Dazu Akku, Temperaturen und freier Platz auf der Karte, und Aufnahme, Nachtmodus und Profil zum Umschalten. In der Menüsprache und im Farbschema des VRX.
- **Drohnenfinder:** Entfernung, wärmer/kälter, mit GPS die letzte Position als QR-Code.
- **Antennen-Check:** beide Empfangsantennen live.
- **15 s volle Sendeleistung nach dem Disarmen** *(neu in 1.5.1)*: Die Air Unit geht erst danach auf Standby, auch wenn der Flugcontroller nach einem Crash nichts mehr sendet. So siehst du noch, wo die Drohne liegt.

| Flugbericht | Drohnenfinder | Antennen-Check |
|---|---|---|
| ![Flugbericht](docs/media/flugbericht.gif) | ![Drohnenfinder](docs/media/drohnenfinder.gif) | ![Antennen-Check](docs/media/antennen-check.gif) |

[↑ Zurück zur Übersicht](#uebersicht)

<a id="aufnahme"></a>
### Aufnahme

Startet auf Wunsch beim Armen. Aufgenommen wird, was du siehst, mit HUD, bis 1080p. Daneben liegen Untertitel (.srt) mit Flugdaten und eine GPS-Spur (.gpx). Seit 1.5 bleibt die Aufnahme in Echtzeit, auch wenn der Bildschirm unterwegs die Bildrate wechselt.

**Ton** *(neu in 1.6)*: Die Lite+ hat ein Mikrofon. Ab PandoraOS Air 1.6 schickt die Air Unit den Ton zusammen mit dem Bild zum VRX, und der VRX legt ihn als Tonspur ins Video. Bild und Ton liegen auf etwa 20 ms genau übereinander. Zum Vergleich: Mit der Caddx-Firmware kam der Ton im Test rund 0,4 s zu spät. Fällt der Funk kurz aus, füllt der VRX die Lücke mit Stille, damit der Ton danach nicht verrutscht. Der Ton ist einfach gehalten (8 kHz, mono), das reicht für Motoren, Wind und Stimmen. Das Mikrofon ist leiser eingestellt als ab Werk, sonst übersteuern die Propeller. Menü: **AUFNAHME › Ton** (AN / AUS, Standard AN).

[↑ Zurück zur Übersicht](#uebersicht)

<a id="bedienung"></a>
### Menü und HUD

Neues Menü mit Animationen (im Flug bewegt sich nur, was warnt), HUD-Editor zum Ein-/Ausblenden und Verschieben, dein Pilotenname im Startbildschirm, 7 Sprachen (Deutsch, English, Français, Español, Italiano, 中文, 日本語).

**Startbild in 3D** *(neu in 1.9)*: Die Kamera schwenkt um die Box, Drohnen fliegen heraus und durch ein Bando dahinter, mit Flips, Rolls, Rubik's Cube, Power Loop und Chimney Dive. Das Starten dauert nicht länger als vorher.

**Temperaturen und VRX-Akku** *(neu in 1.7)*: Oben rechts zeigt das HUD die Temperaturen von VRX, Air Unit und Flugcontroller. Die Temperatur des Flugcontrollers kommt ab Betaflight 4.5 von selbst, bei älteren Versionen aus dem OSD-Element „Core Temperature“. Über dem Akku steht klein die Spannung des VRX-Akkus pro Zelle, mit Warnung bei 3,6 und 3,5 V. Beides lässt sich im HUD-Editor ausblenden und verschieben.

| Pilotenname | Sprachauswahl |
|---|---|
| ![Pilotenname](docs/media/pilotenname.gif) | ![Sprachauswahl](docs/media/sprachauswahl.gif) |

[↑ Zurück zur Übersicht](#uebersicht)

<a id="patcher"></a>
### Patcher

Ein Windows-Programm schreibt die SD-Karte und flasht die Ascent Lite+. Vorher wählst du Profil und Einstellungen. Die Caddx-Firmware steckt nicht im Download: Der Patcher lädt die Original-Firmware von Caddx, für den VRX Pro dazu das öffentliche Image von fpvOS, und die KI-Laufzeit von Rockchip und baut das Image auf deinem PC, Bit für Bit geprüft. Er sichert auf Wunsch die alte Karte, prüft die neue und hat einen Brick-Schutz für die Air Unit. Seit 1.6 kann er eine Karte für die Original-Firmware formatieren und holt sich für „Zurück auf Caddx-Firmware“ die Original-Firmware der Air Unit selbst von Caddx. Seit 1.7 schaut er beim Start, ob es eine neue Version gibt, und aktualisiert sich auf Klick selbst.

**Rennstrecken aus Uncrashed** *(neu in 1.12)*: Der Patcher sucht Uncrashed-Maps auf dem PC (Steam Workshop und eigene), zeigt sie mit Vorschaubild und kopiert die gewählten als Strecke auf die Karte. Seit 1.12 legt er auch den Bereich für die Aufnahmen gleich an, damit die Karte sofort am PC nutzbar ist.

**Air-Update über Funk** (**INFOS//WLAN › Air-Update**, Drohne nicht scharf): Air 1.12 oder neuer muss einmal mit dem Patcher per USB drauf. Danach bringt der VRX neue Air-Versionen selbst über Funk auf die Air Unit, ohne Kabel. Über Funk kommt nur das Air-Programm, Funkfirmware und Updater der Air 1.14 gibt es nur per USB. Das neue Programm wird geprüft und bleibt nur, wenn der VRX danach ein Bild bekommt, sonst startet die Air Unit wieder mit dem alten. Bis Air 1.10.1 hat das Update über Funk jedes echte Programm abgelehnt, darum dieses eine Mal das Kabel.

<a id="handy-app"></a>
#### Patcher fürs Android-Handy

Er liegt dem Release bei: [PandoraOS-Patcher-Android-2.0.apk](https://github.com/PandorasBuechse/PandoraOS/releases/download/v2.1/PandoraOS-Patcher-Android-2.0.apk) (rund 5,2 MB). Bei einem Tester hat sie auf einem echten Handy eine SD-Karte für den VRX Pro geschrieben und ohne Fehler geprüft (Pixel 10a, Kartenleser mit NS1081). Die App 1.12.8.1 läuft auch auf einem zweiten Handy. Ob sie dort eine Karte geschrieben hat, ist nicht gemeldet. Die App 2.0 ist bisher nur am PC geprüft. Mehr ist noch nicht ausprobiert.

Du brauchst Android 8.0 oder neuer mit 64 Bit, ein USB-Datenkabel oder einen OTG-Adapter und mindestens 25 % Akku oder das Ladegerät. Für die Karte des VRX Pro brauchst du außerdem einen USB-Kartenleser, der Kartenschacht im Handy geht dafür nicht, dazu rund 2 GB freien Speicher und beim ersten Mal etwa 450 MB Download. Neue Versionen meldet die App, installieren musst du sie selbst.

| Gerät | Das geht |
|---|---|
| **Caddx Ascent VRX Pro** | Karte bauen, schreiben und prüfen, Einstellungen vorab wählen. Dateien, Logs oder die ganze Karte sichern. Einstellungen sichern und zurückspielen. Rennstrecken. |
| **Caddx Ascent Lite+ und Lite** | Einbau, Update, zurück auf Caddx. **Nur am PC:** Rettungsdateien für eine Air Unit, die nicht mehr startet. |
| **Caddx Ascent VRX ohne Pro** | Einbau, Update, zurück auf Caddx. |
| **Caddx Nexus X5/X5S** | Einbau, Update, zurück auf Caddx. Am Modell ist nur der X5S geprüft. |
| **BETAFPV P1 HD VRX und P1 Air Unit** | Update, wenn PandoraOS oder fpvOS schon läuft, und zurück auf BETAFPV. Der USB-Weg ist nur am Modell des P1 AIO geprüft. **Nur am PC:** erste Installation und Wechsel von OpenIPC. |
| **BETAFPV P1 AIO** | Zurück auf BETAFPV, Rettung aus dem Lademodus. Installieren und Update sind seit 1.12.8 gesperrt. |

SteadyDigital, Draco VRX, VR04 HD, VR04 HD Pro und Ascent Goggles gehen nur mit dem Patcher am PC. In der Tabelle sind P1 Air Unit, P1 AIO, Ascent VRX ohne Pro und Nexus [Beta](#beta), Ascent Lite, P1 HD VRX und P1 VRX Nano nicht.

#### Was ist schon getestet?

**2.0:** Die Firmware für den VRX Pro ist die Testversion, die ich zuletzt geflogen bin, nur ohne den geführten Test. Mit dieser Testversion habe ich zwei kurze Flüge mit einer Ascent Lite+ (Air 1.14) gemacht, laut Log gingen 0 von 4180 Bildern verloren. Ein AR-Spiel und das Heim-WLAN liefen auch. Den Analogempfang hat am P1 VRX Nano ein Tester am Tisch ausprobiert, mit der Testversion, aus der 2.0 dort entstand. 2.0 nimmt für Digital die Funkfirmware der 1.12.6. Beides zusammen lief noch auf keinem echten P1. Analog lief auf dem VRX Pro zuerst bei Zedsispeho und auf dem P1 HD VRX zuerst bei NYTROPUKE. Die fertige 2.0 selbst ist nur am PC geprüft, in nachgebauten Geräten.

1.12.6 habe ich auf dem VRX Pro mit der Ascent Lite+ am Tisch und auf einem kurzen Flug getestet (31 s, bis 15 m weit), beides lief gut. Auf einem P1 VRX Nano lief sie bei einem Tester am Tisch auch gut, auf einer VR04 HD rund 10 Minuten ohne Absturz. Alles andere ist bisher nur am PC geprüft, in nachgebauten Geräten. Version 1.12.5 habe ich auf der **Caddx Ascent VRX Pro** mit der **Ascent Lite+** getestet: Update der Air Unit über Funk von Air 1.12 auf 1.14, danach zwei kurze Flüge von 18 und 36 Sekunden, bis 19 m weit. Laut Log ging kein Bild verloren. Noch nicht auf echter Hardware geprüft sind große Entfernung, lange Flüge und Air 1.14 mit dem Patcher 1.12.5 per USB. Mit 1.12.3 habe ich USB-Kamera, Renntore und die Zellspannung bei 2S-HV-LiPos getestet. Eine Ascent Lite ohne Plus lief bei einem Tester mit früheren Testversionen. Was dort lief und was noch offen ist, steht im [Beta-Bereich](#beta). Alle anderen Geräte gibt es nur als Beta.

![PandoraOS Patcher](docs/media/patcher.jpg)

[↑ Zurück zur Übersicht](#uebersicht)

---

## Installation

<a href="https://youtu.be/uHxIB4u8Ilo"><img src="docs/media/install-video-play.jpg" alt="Video: PandoraOS installieren" width="560"></a>

🎬 Als Video (5:33, Englisch mit deutschen Untertiteln): [PandoraOS installieren mit Windows und Android](https://youtu.be/uHxIB4u8Ilo)

[PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe) laden und starten. Links die SD-Karte patchen, rechts die Air Unit per USB (für Ton, Funke, den Rauschfilter im Nachtmodus und den Kamera-Sync braucht sie PandoraOS Air 1.7.2, für bis zu 25 statt 20 Mbit Air 1.7.3, für Black Box, Sperre des Betaflight-Menüs und den Trick-Zähler Air 1.9, für den feineren Kamera-Sync Air 1.10.1, für die Rennstrecken Air 1.12, gegen die Ruckler nach Funkstörungen Air 1.14. Ab Air 1.12 gehen neue Updates auch über Funk: **INFOS//WLAN › Air-Update**). Der Patcher ist nicht signiert: beim ersten Start „Weitere Informationen › Trotzdem ausführen“. Ausführlich: [docs/INSTALL.md](docs/INSTALL.md) · Notfall Air Unit: [docs/RETTUNG-AIRUNIT.md](docs/RETTUNG-AIRUNIT.md) · Versionen: [CHANGELOG.md](CHANGELOG.md)

## Häufige Fragen

**Das Bild flimmert drinnen, was tun?**

Das kann bei 720p100 in Ländern mit 60-Hz-Stromnetz passieren, zum Beispiel in den USA. Viele Lampen werden dort 120-mal pro Sekunde heller und dunkler, und das passt nicht zu 100 Bildern pro Sekunde.

Wähle dann im Menü unter **Video › Video Mode** den Modus **864p120**. Nachgemessen ist das an Videos aus einem VRX Pro mit einer Ascent Lite: Bei 720p100 flimmerte das Bild 20-mal pro Sekunde, bei 864p120 im selben Raum war dieses Flimmern weg.

In Ländern mit 50-Hz-Netz, also auch in Deutschland, passen 100 Bilder pro Sekunde zum Licht. Dort kannst du bei 720p100 bleiben.

**Windows meldet einen Virus, was tun?**

Bei einem Tester hat der Windows Defender den Patcher als `Trojan:Win32/Wacatac.B!ml` gemeldet und gesperrt. Das `!ml` steht für eine Vermutung aus einem Lernverfahren, nicht für einen bekannten Schädling. Der Patcher ist nicht signiert, das macht solche Meldungen wahrscheinlicher. Der Quelltext liegt dem Release bei.

1. Lass den Virenschutz an.
2. Lade den Patcher nur von der [Release-Seite](https://github.com/PandorasBuechse/PandoraOS/releases/latest).
3. Vergleiche die Prüfsumme: in der PowerShell im Download-Ordner `Get-FileHash .\PandoraOS-Patcher.exe` eingeben. Der Wert muss mit dem in `SHA256SUMS.txt` auf der Release-Seite übereinstimmen, Groß- und Kleinschreibung ist egal. Tut er das nicht, starte die Datei nicht und lösch sie. Hat der Defender die Datei schon weggeräumt, geht das erst nach dem Wiederherstellen.
4. Stimmt der Wert, hast du genau die Datei, die ich hochgeladen habe. Ob du ihr vertraust, entscheidest du. Zulassen kannst du sie unter Windows-Sicherheit › Viren- & Bedrohungsschutz › Schutzverlauf.
5. Wenn du unsicher bist, starte sie nicht und melde dich im [Discord](https://discord.gg/VGj9Cy5uRA), am besten mit dem Namen der Meldung.

## Technische Details

Was genau auf welchem Chip geändert wurde (Funk, Encoder, Decoder, Heilung, NPU, Funke, Nachtmodus, Patcher-Rezept): **[docs/TECHNIK.md](docs/TECHNIK.md)**

## Lizenz und Quellcode

GNU GPL v3 wie fpvOS ([LICENSE](LICENSE)). Alle Änderungen, der Patcher und die Build-Skripte liegen in [`source/`](source/) (Stand 2.0.1), Nachbau in [source/README.md](source/README.md). Der Quellcode liegt dem [Release](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.1) bei. Erkennungsmodell: YOLOv8n von Ultralytics (AGPL-3.0). Die NPU-Laufzeit `librknnrt.so` ist von Rockchip und wird nur vom Patcher geladen. Schriften: Chakra Petch, Share Tech Mono, Noto Sans SC/JP, VT323, Press Start 2P, Bangers, Black Ops One (SIL OFL).

**Code von anderen, den PandoraOS nutzt:** [fpvOS](https://github.com/gehee/fpvOS) von gehee (kestrel-gnd, kestrel-air, Open8030, fpvOS_flasher; GPL v3). Im VRX: [nlohmann/json](https://github.com/nlohmann/json) (MIT) für Streckendateien, [Monocypher](https://monocypher.org/) (CC0 / BSD-2) für die Unterschriften der Flugdateien, [AnalogAscention](https://github.com/abdukir/AnalogAscention) von abdukir (GPL v3) als Vorlage für die USB-Kamera, [tinyalsa](https://github.com/tinyalsa/tinyalsa) (BSD-3) für Warntöne und Sprachansagen über HDMI, [minimp4](https://github.com/lieff/minimp4) (CC0) und [stb_image](https://github.com/nothings/stb) (gemeinfrei / MIT) für Aufnahmen und Bilder, der [QR-Code-Generator](https://www.nayuki.io/page/qr-code-generator-library) von Project Nayuki (MIT), die EGL- und OpenGL-ES-Header der Khronos Group (Apache-2.0 / MIT) und die Hershey-Schriften (A. V. Hershey, gemeinfrei) über [HersheyFonts](https://github.com/apshu/HersheyFonts) (MIT) für den Feiertagsgruß. Ziffern und Buchstaben in den Bildern der Cockpits: [B612](https://github.com/polarsys/b612), [Barlow Condensed](https://github.com/jpt/barlow) und [DSEG7 Classic](https://www.keshikan.net/fonts-e.html) (alle SIL OFL 1.1). Spiele: [doomgeneric](https://github.com/ozkl/doomgeneric), die OPL-Musik von [Chocolate Doom](https://github.com/chocolate-doom/chocolate-doom) mit Nuked OPL3, [Freedoom](https://freedoom.github.io/), die libretro-Kerne [QuickNES](https://github.com/libretro/QuickNES_Core) und [Gambatte](https://github.com/libretro/gambatte-libretro), [miniz](https://github.com/richgel999/miniz). Sprachansagen erzeugt mit [Piper](https://github.com/rhasspy/piper), Stimmen: Thorsten (CC0), LJ Speech und John (gemeinfrei). Im Patcher: [Go](https://go.dev/) mit [klauspost/compress](https://github.com/klauspost/compress), [ulikunitz/xz](https://github.com/ulikunitz/xz), [go-lzo](https://github.com/rasky/go-lzo) (GPL-2.0 oder später), [modernc.org/libc und libz](https://gitlab.com/cznic), golang.org/x/sys und deren kleinen Hilfspaketen (BSD / MIT). Bestenliste: [OpenCV](https://opencv.org/) und [NumPy](https://numpy.org/) für die Videoprüfung, der Server läuft auf Cloudflare Workers. In den Paketen für P1 und Ascent VRX zusätzlich: ar_libre (GPL v2 oder später) und Bibliotheken aus Ubuntu 24.04 (glibc, cairo, FreeType und andere), Liste und Lizenzen in den Paketen.

**Ein besonderer Dank** geht an MarioFPV, den herausragenden Tester dieses Projekts: mit unermüdlichen Tests auf echter Hardware, klaren Rückmeldungen und den passenden Logs dazu. Danke an Zedsispeho, NYTROPUKE, Wandwuff, Skippy31, ShadowM3 und Arrrghmage für ihre Tests. Danke auch an Phosporite für gute Ideen und an TorontoFPV für den HUD-Stil TORONTOFPV. Danke auch an Henk Wiedig und MarioFPV für ihre OpenIPC-Testberichte zum BETAFPV P1 AIO. Mario hat außerdem bei der Einrichtung des Boards mit dem Patcher geholfen. In [seinem Live-Video](https://www.youtube.com/watch?v=HZk5GKLxZ5A) zeigt er, wie er es zum ersten Mal mit OpenIPC flasht.

**Funk:** Sendeleistung, Region und Kanäle stellst du selbst ein. Beachte beim Senden die Regeln deines Landes. In Deutschland sind auf 5,8 GHz ohne Amateurfunklizenz 25 mW EIRP erlaubt.

PandoraOS ist ein privates Hobbyprojekt und kein offizielles Produkt von Uncrashed, Caddx, BETAFPV, Skyzone, HGLRC, Walksnail, Artosyn, HiSilicon, Rockchip, Ultralytics oder dem fpvOS-Projekt. Alle Marken gehören ihren Inhabern und werden hier nur genannt, um zu beschreiben, für welche Geräte PandoraOS gedacht ist. [Datenschutz](https://pandorasbuechse.github.io/PandoraOS/datenschutz.html)
