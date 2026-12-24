# Installation

> ⚠️ Gebaut und getestet für **Caddx Ascent VRX Pro + Ascent Lite+**. Andere Kombinationen sind nicht getestet. Die Nutzung erfolgt auf eigene Gefahr.

PandoraOS wird mit dem **PandoraOS Patcher** (Windows) installiert. PandoraOS verteilt keine Dateien von Caddx: Der Patcher lädt einmal die Original-Firmware von Caddx (`Ascent_V18.21.10.zip`, ca. 350 MB) und baut PandoraOS daraus auf deinem PC zusammen. Das fertige Image wird Bit für Bit mit dem geprüften verglichen, sonst wird nichts geschrieben.

## Was du brauchst

- Windows 10/11 mit Edge oder Chrome, Internet für den ersten Download
- Eine microSD-Karte mit **mindestens 2 GB** (alles darauf wird gelöscht)
- Für die Air Unit ein USB-Kabel

## Schritte

1. [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe) laden und starten. Windows warnt beim ersten Mal, weil er nicht signiert ist: **Weitere Informationen › Trotzdem ausführen**. Ein schwarzes Fenster bleibt offen (das ist der Patcher), die Oberfläche öffnet sich in Edge.
2. **SD-Karte:** Karte einstecken, links auswählen und **SD-Karte patchen** klicken. Vorher kommt die Seite **Einstellungen vorab** (ab 1.4): jede Einstellung mit Standardwert, Kennzeichen (EMPFOHLEN / NICHT EMPFOHLEN / EXPERIMENTELL) und Erklärung. Nichts ändern = die empfohlenen Werte; alles lässt sich später im Menü ändern. Liegt auf der Karte schon eine Einstellungs-Sicherung (`PandoraOS/settings-backup.yaml`), nimmt der VRX beim ersten Start diese Werte.
   - Beim ersten Mal lädt der Patcher PandoraOS und die Caddx-Firmware und baut das Image zusammen.
   - Klappt der automatische Download von Caddx nicht, zeigt er den Link zum [Caddx-Wiki](https://wiki.caddxfpv.com/en/Download/Ascent-HD-Firmware): dort bei **V18.21.10** (nicht der neuesten Version) auf „Click to Download“ klicken und die ZIP im Patcher auswählen, ohne sie zu entpacken.
   - Auf Wunsch werden die Dateien der Karte vorher nach `Dokumente\PandoraOS-Sicherung` gesichert.
   - Windows fragt nach Admin-Rechten: **Ja**. Fragt Windows „Datenträger formatieren?“: **Abbrechen**.
3. **Air Unit (PandoraOS Air 1.12):** Die Rennstrecken und Air-Updates über Funk brauchen Air 1.12. Ältere Air-Versionen laufen weiter, nur ohne die neueren Funktionen. Rechts müssen beim Brick-Schutz nur grüne Haken stehen. Die Air Unit per USB direkt an den PC stecken, **Verbinden**, sie in der Liste wählen, dann **Air Unit patchen**. Startet sie zwischendurch neu: **Air Unit erneut auswählen**.
4. Karte in den VRX Pro stecken und einschalten. Beim allerersten Start kommt die **Sprachauswahl** (▲▼ wählen, OK bestätigen). Unter **SYSTEM › Version** muss `1.12.3` stehen, unter **INFO › Air-App** `pandora-1.12` (oder die alte Version, wenn du die Air Unit nicht neu gepatcht hast), unter **VIDEO › Fehlende Streifen** `REPARIEREN`.

![PandoraOS Patcher](media/patcher.jpg)

Auf die VRX Pro selbst wird **nichts** geschrieben. Ohne Karte startet sie die Originalfirmware.

<a id="beta"></a>
## Beta 1.12.4 testen

Die Beta ist eine Vorabversion. Ohne den Schalter im Patcher bekommst du weiter 1.12.3.

1. **PandoraOS-Patcher.exe** aus dem [Release 1.12.4 Beta](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.4-beta) laden, nicht über den Link oben. Der Patcher 1.12.3 zeigt keine Beta-Versionen.
2. Die Sprache stellst du oben rechts um. Unter **Weitere Optionen** den Schalter **Beta-Versionen anzeigen** einschalten.
3. Links bei der Version die 1.12.4 Beta wählen und die SD-Karte patchen.
4. Air Unit: Läuft auf der Ascent Lite+ schon Air 1.12, VRX und Air Unit einschalten und warten. Der VRX bietet Air 1.13 an, mit OK bestätigen (Drohne nicht scharf, dauert etwa eine Minute). Von Air 1.10.1 oder älter und von der Caddx-Firmware aus rechts im Patcher **Version von GitHub** anklicken und per USB flashen.
5. Unter **SYSTEM › Version** muss `1.12.4` stehen, unter **INFO › Air-App** `pandora-1.13`. Gegen die Ruckler braucht es beides.

Erst ohne Propeller prüfen: Verbindung, Bild, Menü und Aufnahme. Dann nah und niedrig fliegen.

**Zurück zu 1.12.3:** im selben Patcher links die Version 1.12.3 wählen und die Karte neu patchen. Die Air Unit rechts mit Version 1.12.3 per USB wieder auf Air 1.12 flashen. War Französisch eingestellt, erscheint 1.12.3 auf Deutsch. Die Sprache stellst du unter SYSTEM › Sprache um.

**BETAFPV P1 und Ascent VRX ohne Pro** sind ebenfalls Beta und erscheinen erst mit dem Schalter. PandoraOS kommt dort per USB in den internen Speicher, das Gerät kann dabei kaputtgehen. PandoraOS lief bisher auf einem einzigen echten P1 HD VRX und noch auf keiner P1 Air Unit und keinem Ascent VRX ohne Pro. Bei der P1 Air Unit geht nur die Kamera SC231AI (Platine SMX-231), nicht die mit der Platine M25007. Nicht für P1-AIO-Boards und VR04-Brillen.

Rückmeldungen und Logs bitte im [Discord](https://discord.gg/VGj9Cy5uRA). Die Logs holt der Patcher mit **Logs & Flugberichte holen** nach `Dokumente\PandoraOS-Logs`. Es reicht die neueste Datei `PandoraOS_<Datum>.log`. In Logs der 1.12.4 steht keine GPS-Position. In Logs älterer Versionen kann sie stehen (Zeile `finder: last GPS position`), die Zeile dann vorher löschen.

## Erste Schritte

- **SYSTEM › Pilotenname**: dein Name im Startbildschirm.
- **SYSTEM › Region und Land**: Damit die Kanalseite die Regeln deines Landes kennt.
- **LINK › Profil**: BALANCED (Standard), LATENZ, QUALITÄT, REICHWEITE oder CADDX ORIGINAL stellt Funk, Encoder, Heilung und Wiederholungen zusammen ein. Unter EIGENE gibt es alle Einzelwerte. Nach einer Änderung der Funk-Wiederholungen die Air Unit aus- und einschalten (der VRX erinnert dich mit einem roten Banner).
- **AUFNAHME › Ton**: AN (Standard) nimmt das Mikrofon der Air Unit mit auf (braucht PandoraOS Air 1.6 oder neuer).
- **SYSTEM › FUNKE**: Nachtmodus und Aufnahme auf einen Schalter der Funke legen. Das Menü mit den Sticks ist schon an: Drohne nicht scharf, Gas in die Mitte, Yaw rechts und Pitch hoch eine Sekunde halten (braucht PandoraOS Air 1.7).
- **VIDEO › Fehlende Streifen**: REPARIEREN (Standard), RAUSCHEN, GRAU oder BILD.
- **HUD › HUD-Editor**: Blöcke ein-/ausblenden oder verschieben.
- **LINK › Antennen-Check**: Antennen prüfen.
- **LINK › Drohnenfinder**: Drohne wiederfinden.
- **Flugberichte am Handy**: SYSTEM › WLAN-Hotspot einschalten und **vorher eine externe Antenne an den uFL-Anschluss stecken**. Dann mit dem Handy verbinden und auf **FLÜGE** tippen.

## Zurück zur Originalfirmware

| Gerät | So geht's |
|---|---|
| VRX Pro | microSD-Karte herausnehmen. Soll die Karte danach mit der Originalfirmware als Aufnahme-Karte dienen: im Patcher unter Werkzeuge **Karte für Original-VRX formatieren** (normales Formatieren in Windows reicht nicht) |
| Ascent Lite+ | im Patcher **Zurück auf Caddx-Firmware** (startet die Originalfirmware von der zweiten Speicherbank; ist sie dort nicht mehr da, holt der Patcher sie aus der Caddx-ZIP und flasht sie) |

Air Unit startet gar nicht mehr? Dann hilft [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md).
