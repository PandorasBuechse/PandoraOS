# Installation

> ⚠️ Gebaut und getestet für **Caddx Ascent VRX Pro + Ascent Lite+**. Andere Kombinationen sind nicht getestet. Die Nutzung erfolgt auf eigene Gefahr.

PandoraOS wird mit dem **PandoraOS Patcher** (Windows) installiert. PandoraOS verteilt keine Dateien von Caddx: Der Patcher lädt einmal die Original-Firmware von Caddx (`Ascent_V18.21.10.zip`, ca. 350 MB) und baut PandoraOS daraus auf deinem PC zusammen. Das fertige Image wird Bit für Bit mit dem geprüften verglichen, sonst wird nichts geschrieben.

## Was du brauchst

- Windows 10/11 mit Edge oder Chrome, Internet für den ersten Download
- Eine microSD-Karte mit **mindestens 2 GB** (alles darauf wird gelöscht)
- Für die Air Unit ein USB-Kabel

## Schritte

1. [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe) laden und starten. Windows warnt beim ersten Mal, weil er nicht signiert ist: **Weitere Informationen › Trotzdem ausführen**. Ein schwarzes Fenster bleibt offen (das ist der Patcher), die Oberfläche öffnet sich in Edge.
2. **SD-Karte:** Karte einstecken, links auswählen und **SD-Karte patchen** klicken.
   - Beim ersten Mal lädt der Patcher PandoraOS und die Caddx-Firmware und baut das Image zusammen.
   - Klappt der automatische Download von Caddx nicht, zeigt er den Link zum [Caddx-Wiki](https://wiki.caddxfpv.com/en/Download/Ascent-HD-Firmware): dort bei **V18.21.10** (nicht der neuesten Version) auf „Click to Download“ klicken und die ZIP im Patcher auswählen, ohne sie zu entpacken.
   - Auf Wunsch werden die Dateien der Karte vorher nach `Dokumente\PandoraOS-Sicherung` gesichert.
   - Windows fragt nach Admin-Rechten: **Ja**. Fragt Windows „Datenträger formatieren?“: **Abbrechen**.
3. **Air Unit:** Rechts müssen beim Brick-Schutz nur grüne Haken stehen. Die Air Unit per USB direkt an den PC stecken, **Verbinden**, sie in der Liste wählen, dann **Air Unit patchen**. Startet sie zwischendurch neu: **Air Unit erneut auswählen**.
4. Karte in den VRX Pro stecken und einschalten. Beim allerersten Start kommt die **Sprachauswahl** (▲▼ wählen, OK bestätigen). Unter **INFO › Air-App** muss `pandora-1.1.6` stehen, unter **LINK › Funk-Wiederholungen** `WENIG (2)`.

![PandoraOS Patcher](media/patcher.jpg)

Auf die VRX Pro selbst wird **nichts** geschrieben. Ohne Karte startet sie die Originalfirmware.

## Erste Schritte

- **SYSTEM › Pilotenname**: dein Name im Startbildschirm.
- **SYSTEM › Region und Land**: Damit die Kanalseite die Regeln deines Landes kennt.
- **LINK › Funk-Wiederholungen**: WENIG (2) ist Standard. Nach jeder Änderung die Air Unit aus- und einschalten (der VRX erinnert dich mit einem roten Banner).
- **VIDEO › Fehlende Streifen**: GRAU (Standard) oder BILD.
- **LINK › Antennen-Check**: Antennen prüfen.
- **LINK › Drohnenfinder**: Drohne wiederfinden.
- **Flugberichte am Handy**: SYSTEM › WLAN-Hotspot einschalten und **vorher eine externe Antenne an den uFL-Anschluss stecken**. Dann mit dem Handy verbinden und auf **FLÜGE** tippen.

## Zurück zur Originalfirmware

| Gerät | So geht's |
|---|---|
| VRX Pro | microSD-Karte herausnehmen |
| Ascent Lite+ | im Patcher **Zurück auf Caddx-Firmware** (startet die Originalfirmware von der zweiten Speicherbank) |

Air Unit startet gar nicht mehr? Dann hilft [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md).
