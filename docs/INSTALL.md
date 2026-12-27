# Installation

> ⚠️ Gebaut und getestet für **Caddx Ascent VRX Pro + Ascent Lite+**. BETAFPV P1 HD VRX, P1 VRX Nano und Ascent Lite liefen bei Testern. Andere Geräte sind nicht getestet. Die Nutzung erfolgt auf eigene Gefahr.

PandoraOS wird mit dem **PandoraOS Patcher** (Windows) installiert. Der Patcher lädt einmal die Original-Firmware von Caddx (`Ascent_V18.21.10.zip`, ca. 350 MB), für den VRX Pro dazu das öffentliche Image von fpvOS (ca. 66 MB), und baut PandoraOS daraus auf deinem PC zusammen. Das fertige Image wird Bit für Bit mit dem geprüften verglichen, sonst wird nichts geschrieben.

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
3. **Air Unit (PandoraOS Air 1.14):** Am besten per USB, nur so kommen auch die neue Funkfirmware und der neue Updater drauf. Läuft schon Air 1.12, bietet der VRX Air 1.14 nach dem Verbinden auch über Funk an, dann kommt nur das Air-Programm. Ist die Caddx-Firmware älter als 16.4.4, zuerst mit dem PC Tool von Caddx aktualisieren. Ältere Air-Versionen laufen weiter, nur ohne die neueren Funktionen. Rechts müssen beim Brick-Schutz nur grüne Haken stehen. Die Air Unit per USB direkt an den PC stecken, **Verbinden**, sie in der Liste wählen, dann **Air Unit patchen**. Startet sie zwischendurch neu: **Air Unit erneut auswählen**.
4. Karte in den VRX Pro stecken und einschalten. Beim allerersten Start kommt die **Sprachauswahl** (▲▼ wählen, OK bestätigen). Unter **SYSTEM › Version** muss `1.12.6` stehen, unter **INFO › Air-App** `pandora-1.14` (oder die alte Version, wenn du die Air Unit nicht aktualisiert hast), unter **VIDEO › Fehlende Streifen** `REPARIEREN`.

![PandoraOS Patcher](media/patcher.jpg)

Auf die VRX Pro selbst wird **nichts** geschrieben. Ohne Karte startet sie die Originalfirmware.

<a id="p1"></a>
## P1 HD VRX und P1 VRX Nano installieren

1. Den VRX an externen Strom hängen und per USB an den PC stecken. Der Strom muss bis zum Ende dranbleiben. Geht etwas schief, startet er im schlimmsten Fall nicht mehr.
2. Im Patcher links „BETAFPV P1 HD VRX (+ Nano)“ wählen und auf **PandoraOS installieren** klicken. Auf dem VRX muss die BETAFPV-Version 2.0.8 oder 2.1.4 laufen. Hast du eine andere, brich ab und melde dich im Discord. Der Patcher sagt jeden Schritt an. Die erste Installation geht nur am PC, nicht mit der Handy-App.
3. Zurück geht es unter „Weitere Möglichkeiten“ mit **Zurück auf BETAFPV-Firmware**. Die Original-Firmware bleibt bei der Installation auf dem Gerät.

**Kein Bild mit Original-Firmware auf der Air Unit?** Läuft auf deiner Ascent Lite oder Lite+ noch die Firmware von Caddx, bricht die Verbindung am P1 wahrscheinlich nach etwa einer Sekunde wieder ab. Bei einem Tester mit den Ascent Goggles war das so, am P1 selbst ist es nicht getestet. Zwei Wege:

- Stell im Menü des VRX unter **Link › VRX-Funkfirmware** auf **STOCK** und bestätige mit OK. Auf den Ascent Goggles kam das Bild damit. Nach dem Aus- und Einschalten musst du es wahrscheinlich neu einstellen.
- Oder spiel PandoraOS Air 1.14 auf die Ascent Lite oder Lite+. So lief der Test mit dem P1 HD VRX.

<a id="beta"></a>
## Beta testen

Was neu ist, für welche Geräte es die Beta gibt, die Installation und der Weg zurück stehen im [Beta-Bereich der README](../README.md#beta). Nimm dafür den [Patcher der 1.12.7](https://github.com/PandorasBuechse/PandoraOS/releases/download/v1.12.7/PandoraOS-Patcher.exe).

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

**Zurück zu 1.12.5:** Stell vorher einen HUD-Stil ein, den es in der 1.12.5 gibt, falls du eins der neuen Cockpits benutzt. Dann im Patcher unter „Weitere Optionen“ den Beta-Schalter einschalten, links 1.12.5 wählen und die Karte neu patchen. Die Air Unit bleibt, wie sie ist. Die 1.12.5 gibt es nur für den VRX Pro.

**Zurück zu 1.12.3:** Im Patcher unter „Weitere Optionen“ den Beta-Schalter einschalten, sonst steht nur die neueste Version in der Liste. Links 1.12.3 wählen und die Karte neu patchen. War Französisch eingestellt, startet 1.12.3 auf Deutsch, umstellen unter SYSTEM › Sprache. Für die Air Unit rechts 1.12.3 wählen und per USB flashen. Air 1.12 schreibt den Bootloader mit, der Strom darf dabei nicht ausfallen. Ein Gerät mit Caddx 18.21.17 oder neuer nimmt Air 1.12 nicht an.

Air Unit startet gar nicht mehr? Dann hilft [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md).
