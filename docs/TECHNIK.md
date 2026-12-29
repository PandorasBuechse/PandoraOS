# PandoraOS – technische Dokumentation

Stand: PandoraOS 2.0 (VRX Pro), PandoraOS Air 1.14 (Ascent Lite+). Die Menüwege gelten für den VRX Pro, auf den anderen Empfängern ist noch das alte Menü.

Die Messwerte stammen aus früheren Versionen und wurden für 2.0 nicht neu gemessen. Der [Analogempfang](#18-analogempfang-experimentell) steht am Ende.

Für alle, die wissen wollen, was genau auf welchem Chip passiert. Den Quellcode zu allem hier findest du in [`source/`](../source/).

🇬🇧 [English version](TECHNICAL.md) · [↩ zurück zur README](../README.md)

## Inhalt

1. [Hardware und Ausgangslage](#1-hardware-und-ausgangslage)
2. [Was wo läuft](#2-was-wo-läuft)
3. [Funk (AR8030, Open8030)](#3-funk-ar8030-open8030)
4. [Encoder der Air Unit (Hi3516CV610)](#4-encoder-der-air-unit-hi3516cv610)
5. [Dekodieren auf dem VRX (RK3568, MPP)](#5-dekodieren-auf-dem-vrx-rk3568-mpp)
6. [Heilung fehlender Streifen](#6-heilung-fehlender-streifen)
7. [Glättung und Bildausgabe](#7-glättung-und-bildausgabe)
8. [Objektwarnung auf der NPU](#8-objektwarnung-auf-der-npu)
9. [Aufnahme (DVR)](#9-aufnahme-dvr)
10. [Nachtmodus](#10-nachtmodus)
11. [Funke als Fernbedienung](#11-funke-als-fernbedienung)
12. [HUD: Temperaturen und VRX-Akku](#12-hud-temperaturen-und-vrx-akku)
13. [Einstellungen und Profile](#13-einstellungen-und-profile)
14. [Patcher und Rezept-Format](#14-patcher-und-rezept-format)
15. [Brick-Schutz der Air Unit](#15-brick-schutz-der-air-unit)
16. [Logs und Messwerte](#16-logs-und-messwerte)
17. [Quellcode](#17-quellcode)
18. [Analogempfang (experimentell)](#18-analogempfang-experimentell)

---

## 1. Hardware und Ausgangslage

| Gerät | SoC | Funk | Speicher, von dem PandoraOS läuft |
|---|---|---|---|
| Ascent VRX Pro | Rockchip RK3568 (4× Cortex-A55, Mali-G52, NPU) | Artosyn AR8030 | microSD-Karte |
| Ascent Lite+ | HiSilicon Hi3516CV610 | Artosyn AR8030 | NAND, zweite Firmware-Bank |

Grundlage ist [fpvOS](https://github.com/gehee/fpvOS) von gehee. fpvOS ersetzt die Caddx-Software auf beiden Seiten:
- **kestrel-gnd** auf dem VRX: Empfang, Dekodieren, Bildausgabe, HUD, Menü, Aufnahme.
- **kestrel-air** auf der Air Unit: Kamera, Encoder, Senden.
- **Open8030** als Konfiguration und Steuerung des Funkchips.

PandoraOS ist eine Patch-Serie auf kestrel-gnd und kestrel-air, dazu Änderungen am Root-Dateisystem und ein eigener Patcher.

[↑ Zurück zum Inhalt](#inhalt)

## 2. Was wo läuft

**VRX Pro:** Der VRX bootet PandoraOS von der SD-Karte. Auf den internen Speicher wird nichts geschrieben. Ohne Karte startet die Caddx-Firmware wie vorher.

**Ascent Lite+:** Die Air Unit hat zwei Firmware-Bänke. PandoraOS Air wird in eine Bank geflasht, die Caddx-Firmware bleibt in der anderen. „Zurück auf Caddx-Firmware“ im Patcher schaltet die Startbank um. Liegt in der anderen Bank keine Caddx-Firmware mehr (ein PandoraOS-Update hat sie überschrieben), holt der Patcher seit 1.6 `Ascent_H_Sky_18_21_10.img` aus der Caddx-ZIP, prüft es wie jedes Air-Image und flasht es.

Die Original-Konfigurationsdateien der Air Unit werden nie verändert. Was PandoraOS am Funk ändert, steht in einer Kopie im Arbeitsspeicher (siehe [Funk](#3-funk-ar8030-open8030)).

[↑ Zurück zum Inhalt](#inhalt)

## 3. Funk (AR8030, Open8030)

**Wiederholungen.** Ab Werk sendet die Air Unit ein verlorenes Videopaket bis zu 100-mal neu. Am Rand der Reichweite kommt das Bild dadurch über eine halbe Sekunde zu spät an (gemessen ca. 600 ms). PandoraOS wiederholt im Profil BALANCED 6-mal (bis 1.12.5: 3-mal, bis 1.5.2: 2-mal). Mit 2 Wiederholungen waren es am Rand ca. 25 ms, mit 6 ist es im Flug nicht gemessen. Dafür fehlen ab und zu Bildstreifen, die der VRX repariert (siehe [Heilung](#6-heilung-fehlender-streifen)).
- Einstellung: FUNK › Funk-Wiederholungen (Profil EIGENE): AUS, WENIG (2), 3, 6 (BALANCED), 12, NORMAL (100). AUS behandelt der Funk der Air Unit wie 4. 3, 6 und 12 brauchen Air 1.4.1 oder neuer.
- Der Wert wird in eine Kopie der Funk-Konfiguration im RAM der Air Unit geschrieben und gilt nach dem nächsten Einschalten der Air Unit.
- Sicherheitsnetz: Findet die Air Unit mit AUS 2 Minuten lang keinen VRX, geht sie zurück auf 3. Startet der Funkchip mit dem neuen Wert nicht, startet die Air Unit mit der Original-Konfiguration.

**Link-Profile** (`/lib/firmware/open8030.json`): wann der Funk die Datenrate (MCS) senkt und wieder hebt.
- LOW LATENCY: Eine Funkstufe mit Fehlern ist 2,5 s gesperrt statt 10 s, höchstens 15 s statt 80 s. Nach einem Einbruch ist das Bild sofort wieder scharf.
- REICHWEITE (eigenes, viertes Profil): senkt die Datenrate erst nach vielen Fehlern, höchstens MCS 6. Bei gutem Signal weiter MCS 8 auf 40 MHz.

**Bandbreite:** 40 / 20 MHz auf dem VRX Pro. 10 MHz lehnt sein Funk ab. Weniger Bandbreite bündelt die Sendeleistung, ca. +3 dB je Halbierung, bei weniger Bitrate.

**Funk-Frame:** SHORT oder STANDARD. STANDARD bringt ca. +3 dB auf dem Rückkanal und kostet ein paar Millisekunden.

**Bitrate:** Die Videobitrate wird auf 65 % der gemessenen Linkkapazität begrenzt, damit Spitzen nicht im Funk hängen bleiben (85 % mit dem Störungsbild GLITCH). Obergrenze seit Air 1.7.3: 25 Mbit/s, mehr als 20 nur bei 40 MHz und gutem Signal.

[↑ Zurück zum Inhalt](#inhalt)

## 4. Encoder der Air Unit (Hi3516CV610)

Der VRX schickt der Air Unit eigene Befehle über den Rückkanal. Die Air Unit bestätigt sie und meldet Temperatur und Sendeleistung zurück (`thermal=`, `txdbm=` im Log).

| Befehl | Inhalt |
|---|---|
| `0x4B` | Basis-Schicht an/aus |
| `0x4C` | Encoder-Profil und Heil-Tempo |

**Intra-Refresh (Heil-Tempo):** Statt ganzer Keyframes frischt der Encoder je Bild einige Spalten mit Intra-Blöcken auf. NORMAL 4, SCHNELL 6, SCHNELLSTE 8 Spalten. Bei 1280 Pixeln Breite (40 Spalten) ist das Bild rechnerisch nach 10, 7 oder 5 Bildern einmal aufgefrischt. Mehr Spalten kosten mehr Bitrate, wie viel ist nicht gemessen.

**Encoder-Profil:** STANDARD, DETAIL (feinere Blockentscheidungen bei gutem Link) und REICHWEITE (bei dünnem Link wird der Bildrand gröber statt flach grau). Die Werte liegen nur im RAM der Air Unit, der VRX schickt sie nach jedem Verbinden neu.

**Basis-Schicht:** Ein zusätzliches grobes Bild in 256×144 mit einem Zwölftel der Bitrate des Hauptencoders (mindestens 150, höchstens 1500 kbit/s). Der VRX prüft es als eine von drei Reparatur-Varianten. Auf der Hardware kommt es 20–30 ms nach seinem Bild an und wird deshalb selten gewählt. Im Log steht die Verspätung als `baselate=`.

**Streifen (Slices):** Jedes Bild wird in mehreren Streifen kodiert und gesendet. Geht ein Paket verloren, fehlt nur der Streifen, nicht das ganze Bild.

**Hitzeschutz:** Ab 95 °C begrenzt die Air Unit auf 100 mW. Das HUD zeigt dann gelb „HEISS 100 mW“.

[↑ Zurück zum Inhalt](#inhalt)

## 5. Dekodieren auf dem VRX (RK3568, MPP)

Dekodiert wird mit dem Hardware-Decoder des RK3568 über Rockchips MPP.

- **Scheibchenweise:** Jeder Streifen geht an den Decoder, sobald er da ist. Nach dem letzten Streifen ist das Bild in unter 1 ms fertig. Wird erst das komplette Bild dekodiert, sind es ca. 5 ms.
- **Bildspeicher im CPU-Cache:** Die Decoder-Puffer kommen aus dem System-DMA-Heap (gecacht) statt aus ungecachten DRM-Puffern. Die Reparatur liest das vorige Bild dadurch etwa 10-mal schneller.
- **Teil-Cache-Abgleich:** Weil die Puffer gecacht sind, müssen CPU und Decoder ihren Cache abgleichen. PandoraOS gleicht nur die Zeilen ab, die repariert werden, über Rockchips `DMA_BUF_IOCTL_SYNC_PARTIAL` (Offset und Länge auf 64 Byte ausgerichtet). Kennt der Kernel das nicht, wird der ganze Puffer abgeglichen. Für 90 Zeilen sinkt die Zeit von ca. 3,4 ms auf 0,6–2 ms.

[↑ Zurück zum Inhalt](#inhalt)

## 6. Heilung fehlender Streifen

Fehlt ein Streifen, schaut der VRX, welche Zeilen betroffen sind, und repariert sie im dekodierten Bild. Drei Methoden stehen zur Wahl:

1. Streifen aus dem vorigen Bild übernehmen.
2. Streifen aus dem vorigen Bild, verschoben um die Bewegung, die aus den beiden Bildern davor gemessen wird.
3. Basis-Schicht der Air Unit, mit derselben Bewegung.

**Selbsttest:** Alle 500 Bilder repariert der VRX probeweise einen Streifen, den er eigentlich hat, und vergleicht das Ergebnis mit dem echten Bild. Die Methode mit dem kleinsten Fehler wird benutzt, bis zum nächsten Test.

**Zeitbudget:** höchstens 4 ms pro Bild. Ein Streifen mit 90 Zeilen braucht 0,6–2 ms.

Weiter wählbar unter VIDEO › Fehlende Streifen: RAUSCHEN (bewegtes Rauschen unter dem HUD, wie analog), GRAU, BILD (Decoder-Inhalt stehen lassen).

[↑ Zurück zum Inhalt](#inhalt)

## 7. Glättung und Bildausgabe

Der VRX gibt jedes Bild ca. 1,2 ms vor dem nächsten Bildschirm-Refresh an die Anzeige. So wartet ein fertiges Bild nicht einen ganzen Refresh.

**Das Problem:** Funk kommt nicht gleichmäßig an. Landen zwei Bilder vor demselben Refresh, wird nur das neuere angezeigt. Ohne Glättung waren das 8–10 % aller Bilder. Man sieht kleine Ruckler, auch bei gutem Empfang.

**Glättung:** Das ältere Bild wird gezeigt, das neuere einen Refresh später (bei 100 Hz 10 ms). Nie gezeigte Bilder fallen auf ca. 1 %. Im Schnitt kostet das ca. 3 ms. Läuft der VRX länger hinterher, holt er nach höchstens 250 ms auf, indem er wieder ein Bild auslässt. Mit Kamera-Sync sind es 30 ms. Im Profil LATENZ ist die Glättung aus.

Gemessen Kamera bis Bildschirm, 720p100 mit Glättung: Median 27–31 ms (Version 1.7). Mit Kamera-Sync (seit 1.7.2) ca. 26 ms.

[↑ Zurück zum Inhalt](#inhalt)

## 8. Objektwarnung auf der NPU

Der RK3568 hat eine NPU, die die Caddx-Firmware nicht benutzt. PandoraOS lässt darauf ein Erkennungsmodell laufen.

**Modell:** YOLOv8n (Ultralytics, AGPL-3.0), Eingang 512×288, INT8-quantisiert für den RK3568. Das Netz wird vor dem Erkennungskopf abgeschnitten. Die NPU liefert die sechs Faltungsausgänge (Box und Klasse für drei Maßstäbe). DFL-Dekodierung und NMS laufen auf der CPU (`app/npu_detect.cpp`). Gebaut wird das Modell mit [`source/vrx/npu/make_model.py`](../source/vrx/npu/make_model.py). Beim Quantisieren müssen Bilder mit Personen und Autos dabei sein, sonst klemmt der Quantisierer die Klassenausgänge ab und jeder Wert kommt als 0,50 heraus.

**Laufzeit:** Rockchips `librknnrt.so` 2.5.0, geladen per `dlopen`. Die Datei liegt nicht im Repo und nicht im Release. Der Patcher lädt sie beim Patchen von Rockchips GitHub (`airockchip/rknn-toolkit2`, v2.5.0), prüft die SHA256 und schreibt sie zusammen mit dem Modell nach `/usr/share/pandora/npu/`. Ohne Internet schreibt der Patcher PandoraOS ohne Objektwarnung.

**Ablauf je Bild:**
1. Der Decoder legt das fertige Bild in den Speicher. kestrel-gnd reicht es an den Erkennungs-Thread weiter (`detect::offer`), ohne die Bildausgabe aufzuhalten.
2. Das NV12-Bild wird auf 512×288 RGB verkleinert (NHWC, uint8).
3. Die NPU rechnet ca. 15 ms, mit Bildvorbereitung ca. 25 ms.
4. Erkennungen ab 0,25 werden dekodiert. Angezeigt wird eine Person ab 0,40, ein Fahrzeug ab 0,35 (geglätteter Wert).
5. Ein Rahmen erscheint erst, wenn das Objekt dreimal gefunden wurde. Er verschwindet, wenn der Wert unter 0,25 fällt oder das Objekt fünf Bilder lang fehlt. So blitzen Fehlalarme nicht auf.
6. Das HUD zeichnet Eckrahmen (orange Person, gelb Fahrzeug) und oben PERSON / FAHRZEUG.

Die Bildlatenz ändert sich dadurch nicht, gemessen 26–33 ms vorher wie nachher.

**Suchreihenfolge:** Zuerst das 512×288-Modell, dann ein 320er, jeweils zuerst in `npu/` auf der Karte (`/media/dvr/npu`), dann in `/usr/share/pandora/npu`. Ein eigenes Modell auf der Karte hat also Vorrang, das 512er wird aber immer vor einem 320er genommen.

**Einstellung:** HUD//WARNUNGEN › Objektwarnung: AUS / PERSONEN / ALLE.

[↑ Zurück zum Inhalt](#inhalt)

## 9. Aufnahme (DVR)

Aufgenommen wird das Bild, wie es auf dem Bildschirm ankommt, mit HUD, bis 1080p.

- **Bildrate:** Wechselt der Bildschirm während einer Aufnahme die Bildrate (z. B. 120 → 100 Hz beim Verbinden), zählt die Aufnahme die Bilder nach echter Zeit. Vorher lief so ein Video etwa 12 % zu schnell.
- **1080p:** Das Bild wird vor dem Skalieren 1:1 kopiert, so bleibt die volle Bildrate.
- **Begleitdateien:** `.srt` mit Akku, Höhe, Tempo, GPS, SNR, MCS und Bitrate (5 Hz) und `.gpx` als GPS-Spur. Beide werden alle 2 s auf die Karte geschrieben.
- **Auto-Aufnahme:** startet beim Armen, stoppt 5 s nach dem Disarmen. Den Status bekommt der VRX per MSP vom Flight Controller.

**Ton (ab 1.6, braucht PandoraOS Air 1.6):**
- **Air Unit:** Das Mikrofon hängt am Audio-Codec des Hi3516CV610. Die Audio-Funktionen dafür gibt es nur in der Caddx-App der Air Unit. PandoraOS Air startet diese App mit einer kleinen Bibliothek (`pandora-audio.so`, per `LD_PRELOAD`), die statt der App nur deren Audio-Teil laufen lässt: 8 kHz, mono, Codec wie ab Werk eingestellt, nur die Eingangslautstärke auf 14 dB statt 30 (mit 30 übersteuerten im Flug die Propeller). Sie gibt kestrel-air Blöcke zu 1024 Samples (128 ms) mit ihrer Aufnahmezeit.
- **Funk:** kestrel-air packt jeden Block als IMA-ADPCM (4 Bit pro Sample, gut 32 kbit/s) und schickt ihn zwischen zwei Bildstreifen mit. Gesendet wird nur, solange der VRX Ton haben will (Befehl `0x4D`).
- **VRX:** Der VRX holt die Tonpakete aus dem Videostrom und legt jeden Block nach seiner Aufnahmezeit neben das Bild. Bei der Bildschirm-Aufnahme zählt, wann das Bild auf dem Bildschirm war. Die Uhren von Air Unit und VRX werden laufend abgeglichen. Lücken (kein Funk, Aufnahme schon vor der Verbindung gestartet) werden mit Stille gefüllt. Ins MP4 kommt eine AAC-Spur (8 kHz, mono, 32 kbit/s). Abgebrochene Aufnahmen (z. B. Akku raus) repariert der VRX samt Ton.
- **Gemessen:** Klatschen vor der Kamera, Bild und Ton höchstens 20 ms auseinander, im Flug alle Blöcke in der Aufnahme. Die Caddx-Firmware lag im selben Test etwa 0,4 s hinterher.
- **Menü:** AUFNAHME › Ton (AN / AUS, Standard AN). Gilt ab der nächsten Aufnahme.

[↑ Zurück zum Inhalt](#inhalt)

## 10. Nachtmodus

ANZEIGE//LOOK › Nachtmodus: AUS, NORMAL, STARK, S/W.

- **Belichtung:** Mit PandoraOS Air hebt der VRX die Obergrenze für die Belichtungszeit an, die er der Air Unit schickt: bei NORMAL auf 6 ms, bei STARK und S/W auf 8 ms. Länger als ein Bild wird die Belichtung nie. Dafür etwas mehr Bewegungsunschärfe und etwa 2 ms Latenz, nur nachts.
- **Kurve:** Mit PandoraOS Air hellt die Air Unit die Schatten im Bildprozessor (ISP) auf, also vor dem Encoder. Mit einer anderen Air Unit macht das der VRX auf dem Bildschirm.
- **Rauschfilter (ab Air 1.7):** So, wie HiSilicon eine Drohnenkamera auf diesem Chip für die Nacht abstimmt:
  - Der räumliche Filter im Bayer-NR (auf dem Rohbild) wird stärker: grobe und feine Stärke, Detailschutz und Schwelle werden je Stufe angehoben, bei jeder ISO-Stufe der Tuning-Datei und nie schwächer als sie.
  - Der zeitliche Filter im 3DNR darf ruhige, flache Flächen über mehrere Bilder glätten. In den Werks-Presets gilt jedes Pixel als bewegt (die Stärke-Kurve für Bewegung steht auf 0), dann geht das Korn ungefiltert zum Encoder und kommt als wabernde Flecken heraus. Jetzt bekommt die Bewegungserkennung je Stufe eine Schwelle, unter der ein Pixel als ruhig gilt, und eine Kurve, die bei Bewegung auf 0 zurückgeht. Bewegte Kanten bleiben beim räumlichen Filter, so gibt es keine Schlieren.
  - Keine zusätzliche Latenz: beides läuft im ISP, der das Bild ohnehin bearbeitet.
- **Gemessen (S/W, gleiche Szene, Air 1.6 gegen Air 1.7):** Körnung pro Bild etwa 60 % weniger, Flackern von Bild zu Bild etwa 45 % weniger. Bildrate und Bitrate unverändert.
- **Log der Air Unit:** `image: Bayer NR night …` und `image: 3DNR … night N: …` mit den gesetzten Werten.

[↑ Zurück zum Inhalt](#inhalt)

## 11. Funke als Fernbedienung

INFOS//WLAN › FUNKE: Nachtmodus-Schalter, Aufnahme-Schalter (je AUS oder AUX1–AUX12) und Menü mit Sticks (AN / AUS, Standard AN). Braucht PandoraOS Air 1.7.

- **Air Unit:** Sie fragt den Flugcontroller schon immer per MSP nach Akku, GPS, Status usw. Ab Air 1.7 steht auch `MSP_RC` (105) in den Tabellen, die Antwort geht unverändert zum VRX. Es gibt zwei Tabellen: am Boden (nicht scharf) kommen die Kanäle etwa 20-mal pro Sekunde (18 mit IMU des Flugcontrollers), im Flug 10-mal (8 ohne Kamera-IMU). Beim Wechsel zwischen den Tabellen fängt die Verteilung neu an. In Betaflight ist nichts einzustellen.
- **VRX:** liest die Kanäle aus der MSP-Antwort und den Arm-Status aus `MSP_STATUS`. Ausgewertet wird nur bei einem neuen Bericht, alle 25 ms.
- **Schalter:** AUX k ist Kanal 4+k (AUX1 = Kanal 5). Oben heißt über 1600, unten unter 1400. Eine Änderung zählt erst, wenn zwei Berichte sie zeigen. Beim ersten Bericht nach dem Start zählt nur „oben“, damit ein unten stehender Schalter nichts ausschaltet, was man im Menü eingeschaltet hat. Nachtmodus: oben S/W, unten AUS. Aufnahme: oben startet (wenn keine läuft), unten stoppt (wenn eine läuft).
- **Menü öffnen:** nicht scharf, Gas zwischen 1250 und 1750, Yaw über 1800, Pitch über 1800, Roll in der Mitte (±200), eine Sekunde lang. Das Gas in der Mitte hält die Stick-Befehle von Betaflight fern (die brauchen Gas unten oder oben).
- **Im Menü:** Rechter Stick und Yaw werden getrennt ausgewertet. Rechter Stick: ab 250 aus der Mitte zählt eine Richtung, unter 150 ist er wieder in der Mitte. Stehen Pitch und Roll beide weit draußen und fast gleich weit, zählt keine Richtung. Yaw: ab 300 rechts OK, links ZURÜCK, einmal pro Auslenkung. Die Richtungen wiederholen sich beim Halten (nach 450 ms, dann alle 180 ms). Die Sticks der Öffnen-Geste lösen erst nach dem Loslassen wieder aus. Das Gas ist egal, nur über 1850 wird nichts ausgewertet (Gas oben plus Pitch/Roll ist in Betaflight die Trimmung des Beschleunigungssensors).
- **Tasten:** Die Sticks drücken dieselben Tasten wie die Knöpfe des VRX, das Menü merkt keinen Unterschied. ZURÜCK ganz links im Menü schließt es. In der Galerie und der Sprachauswahl reagieren die Sticks nicht.
- **Log des VRX:** `radio control: sticks -> KEY` für jede Taste, bei offenem Menü alle 2 s die Werte von Roll, Pitch, Yaw und Gas.
- **Tests:** `rc_control_test` spielt Schalter, Gesten, Drift, schräge Sticks und Gas-Stellungen mit 8 und 20 Berichten pro Sekunde durch.

[↑ Zurück zum Inhalt](#inhalt)

## 12. HUD: Temperaturen und VRX-Akku

- **Temperaturen** oben rechts: VRX (RK3568), Air Unit (ihr SoC, wie sie es ohnehin meldet) und Flugcontroller. Den Flugcontroller liest der VRX aus `MSP_STATUS` (ab Betaflight 4.5). Bei älteren Versionen nimmt er das OSD-Element „Core Temperature“, wenn es im Betaflight-OSD eingeschaltet ist.
- **VRX-Akku pro Zelle** klein über dem Flug-Akku: Die Zellenzahl wird einmal aus der Spannung bestimmt, Warnung bei 3,6 V und 3,5 V pro Zelle.
- Beides lässt sich im HUD-Editor ein- und ausblenden und verschieben.

[↑ Zurück zum Inhalt](#inhalt)

## 13. Einstellungen und Profile

Alle Einstellungen stehen in `/etc/kestrel/kestrel-gnd.yaml`. Nach jeder Änderung schreibt der VRX eine Kopie nach `PandoraOS/settings-backup.yaml` auf die Karte. Nach einem frischen Flashen übernimmt er sie beim ersten Start.

**Profile** (FUNK › Profil) setzen mehrere Werte auf einmal:

| Profil | Link-Profil, Bandbreite, Funk-Frame, Encoder, Heil-Tempo, Wiederholungen, Glättung, Fehlende Streifen |
|---|---|
| LATENZ | so wenig Verzögerung wie möglich, 3 Wiederholungen, keine Glättung |
| BALANCED | Standard: 40 MHz, gute Bitrate, 6 Wiederholungen, Glättung an |
| QUALITÄT | bestes Bild auf kurze Distanz, 6 Wiederholungen |
| REICHWEITE | Link-Profil REICHWEITE, 20 MHz auf dem VRX Pro, weniger Bitrate, bis zu 100 Wiederholungen |
| CADDX ORIGINAL | wie die Werks-Firmware |
| EIGENE | alle Einzelwerte von Hand |

Die genauen Werte je Profil stehen im Quelltext in `hud/osd_detail.hpp` (`kLinkPresets`) und in der Einstellungsliste des Patchers (`settings-catalog.json`, steckt im Rezept).

[↑ Zurück zum Inhalt](#inhalt)

## 14. Patcher und Rezept-Format

Der Patcher ist ein Go-Programm. Er startet einen kleinen Webserver auf `127.0.0.1` und öffnet seine Oberfläche in Edge oder Chrome.

**Keine fremden Dateien im Release.** Ein PandoraOS-Image enthält Teile der Caddx-Firmware (Bootloader, Funkchip-Firmware, Treiber) und seit 1.5 Rockchips NPU-Laufzeit. Die werden nicht weitergegeben. Stattdessen gibt es eine Rezeptdatei (`.pandora`):

```
PNDR1\n
uint32 (LE)  Länge des JSON-Kopfs
JSON         Quellen, Füllungen, Größe und SHA256 des fertigen Images
zstd         Skelett: das Image, in dem alle fremden Bytes genullt sind
```

**Quellen**, aus denen der Patcher die Lücken füllt:
- `zip`: Datei aus `Ascent_V18.21.10.zip` von Caddx
- `rkaf`: Partition aus einem Rockchip-Update-Image in der ZIP
- `ubifs`: Datei aus einem UBIFS-Image
- `tar`: Datei aus einem Archiv
- `url`: Download, z. B. die NPU-Laufzeit von Rockchips GitHub
- `edit`: kleine Änderung an einer gefüllten Datei

Eine Quelle kann `optional` sein. Fehlt sie (kein Internet), bleiben ihre Bytes Null, und der Patcher prüft gegen `sha256_without_optional`.

**Prüfung:** Das fertige Image muss Bit für Bit die SHA256 im Rezept haben, sonst wird nichts geschrieben.

**Einstellungen vorab:** Die Auswahl im Patcher landet nur im 16-KiB-Block der Einstellungsdatei. Alles andere bleibt das geprüfte Image.

**Ohne Oberfläche:** `PandoraOS-Patcher.exe -assemble REZEPT.pandora Ascent_V18.21.10.zip AUSGABE.img`

**Karte für Original-VRX formatieren (1.6):** löscht die ganze Karte mit `diskpart` (auch den Bereich, den der VRX-Bootloader liest) und legt eine einzige exFAT-Partition über die volle Größe an. Ohne PandoraOS auf der Karte startet der VRX die Caddx-Firmware und nimmt auf die Karte auf.

**Selbst-Update (1.7):** Beim Start holt der Patcher ohnehin das neueste Release. Ist es neuer als er selbst und enthält eine `PandoraOS-Patcher.exe`, bietet die Oberfläche das Update an. Nur auf Klick: Die neue exe wird geladen, gegen die `SHA256SUMS.txt` des Releases geprüft und an die Stelle der alten gesetzt (Windows lässt eine laufende exe nur umbenennen: die alte wird zu `.old` und beim nächsten Start gelöscht). Dann startet die neue in einem eigenen Fenster, und die alte beendet sich.

[↑ Zurück zum Inhalt](#inhalt)

## 15. Brick-Schutz der Air Unit

Bevor die Air Unit geflasht wird, prüft der Patcher das Image:
- Dateiname und Größe gegen die Tabelle im Image-Kopf
- CRC32 aus dem Kopf gegen den berechneten Wert
- alle UBI-Blöcke lesbar, UBIFS-Superblock vorhanden
- **Space-Fixup-Flag gesetzt** (UBIFS mit `mkfs.ubifs -F` gebaut)

Ohne dieses Flag kann das Dateisystem der Air Unit beim ersten Start nicht richtig eingerichtet werden, und sie startet nicht mehr. Fehlt es, flasht der Patcher nicht.

Startet eine Air Unit gar nicht mehr, kann der Patcher Notfall-Rettungsdateien erstellen. Darüber lässt sich das Dateisystem über den USB-Brennmodus des Chips neu schreiben, ohne Bootloader und Werkskalibrierung anzufassen. Details: [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md).

[↑ Zurück zum Inhalt](#inhalt)

## 16. Logs und Messwerte

Der VRX schreibt ein Log auf die SD-Karte (`PandoraOS_…`). Nützliche Zeilen:
- Statistik mit Bitrate, verlorenen Streifen, Reparaturen mit Dauer und Bewegung, `base=` und `baselate=`
- Heilung: `(syncs a+b us, rows|whole)`, also ob der Teil-Cache-Abgleich greift
- Aufnahme: Zusammenfassung, wie oft der Bildschirm die Bildrate gewechselt hat
- Objektwarnung: alle 30 s, in wie vielen Bildern Personen und Fahrzeuge gefunden wurden, mit dem besten Wert, dazu Zeiten für Vorbereitung und NPU
- Ton: Abtastrate der Air Unit, wie viele Blöcke angekommen und in der Aufnahme gelandet sind, wie viel Stille eingefügt wurde
- Funke: jede Taste aus den Sticks (`radio control: sticks -> …`), bei offenem Menü alle 2 s die Stick-Werte

[↑ Zurück zum Inhalt](#inhalt)

## 17. Quellcode

| Ordner | Inhalt |
|---|---|
| `source/vrx/kestrel-gnd/` | Patch-Serie auf kestrel-gnd (fpvOS), nummeriert, 0043–0047 = 1.5, 0048–0050 = 1.5.1, 0051 = 1.5.2, 0052 = 1.5.3, 0053 = 1.6 (Ton), 0054 = 1.7 (Funke, Nachtmodus, HUD-Temperaturen), 0055 = 1.7.1 (Handyseite, Livebild-Fix), bis 0246 = 1.12.6. Alle Ordner: [`source/README.md`](../source/README.md) |
| `source/air/kestrel-air/` | Patch-Serie auf kestrel-air, 0018 = Air 1.4.1, 0019 = Air 1.6 (Ton, `pandora-air/audio/pandora_audio.c`), 0020 = Air 1.7 (Nachtmodus im ISP, Kanäle der Funke) |
| `source/vrx/rootfs/` | Änderungen am Root-Dateisystem des VRX |
| `source/vrx/npu/` | Bau des Erkennungsmodells |
| `source/vrx/translations/` | Texte in allen Sprachen |
| `source/patcher/` | Patcher (Go), Oberfläche, Rezept-Werkzeuge |

Lizenz: GPL v3 wie fpvOS. Erkennungsmodell: YOLOv8n, AGPL-3.0. Die NPU-Laufzeit gehört Rockchip und wird nur vom Patcher geladen.

[↑ Zurück zum Inhalt](#inhalt)

## 18. Analogempfang (experimentell)

Neu in 2.0 auf VRX Pro, P1 HD VRX und P1 VRX Nano. Auf dem P1 VRX Nano hat ihn ein Tester am Tisch benutzt. Vom VRX Pro und vom P1 HD VRX gibt es dazu noch keine Rückmeldung von einem echten Gerät.

- **Empfänger:** Der Teil, der das analoge Signal auswertet, kommt aus [AnalogAscention](https://github.com/abdukir/AnalogAscention) von abdukir (PAL und NTSC, 5,8 GHz). kestrel-gnd lädt dafür eine andere Firmware in den Funkchip. Der Wechsel dauert rund 15 Sekunden ohne Bild.
- **Ausgabe:** Das Bild läuft über dieselbe Ausgabe wie das digitale. HUD, Menü und Bildschirmaufnahme sind also dieselben.
- **CPU:** Während des Empfangs läuft sie mit vollem Takt. Beim Verlassen stellt der VRX die alten Werte wieder her, nach einem Absturz beim nächsten Start.
- **OSD lesen (VRX Pro):** Das OSD des Flugcontrollers hat ein festes Raster mit 30 Spalten. Der VRX sucht das Raster, erkennt die Schriftart und liest die Zeichen einige Male pro Sekunde. Was er nicht sicher erkennt, lässt er weg.
- **Horizont (VRX Pro):** Rollen und Nicken rechnet der VRX aus den Punkten des Horizontbalkens zurück. Mit den Werten ab Werk endet der Balken von Betaflight bei 40° Rollen und 20° Nicken. Ist er nicht sicher zu lesen, bleibt er im Bild stehen.

[↑ Zurück zum Inhalt](#inhalt)
