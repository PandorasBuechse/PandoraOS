# Installation

> ⚠️ Gebaut und getestet für **Caddx Ascent VRX Pro + Ascent Lite+**. Andere Kombinationen sind nicht getestet. Die Nutzung erfolgt auf eigene Gefahr.

## Am einfachsten: PandoraOS Patcher (Windows)

1. [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe) laden und starten. Windows warnt beim ersten Mal, weil er nicht signiert ist: **Weitere Informationen › Trotzdem ausführen**. Ein schwarzes Fenster bleibt offen, die Oberfläche öffnet sich in Edge.
2. **SD-Karte:** Karte einstecken, links auswählen und **SD-Karte patchen** klicken.
   - Auf Wunsch werden die Dateien der Karte vorher nach `Dokumente\PandoraOS-Sicherung` gesichert.
   - Windows fragt nach Admin-Rechten: **Ja**.
   - Fragt Windows „Datenträger formatieren?“: **Abbrechen**.
3. **Air Unit:** Rechts müssen beim Brick-Schutz nur grüne Haken stehen. Die Air Unit per USB direkt an den PC stecken, **Verbinden**, sie in der Liste wählen, dann **Air Unit patchen**. Startet sie zwischendurch neu: **Air Unit erneut auswählen**.
4. Karte in den VRX Pro, einschalten, fertig.

![PandoraOS Patcher](media/patcher.jpg)

## Von Hand (ohne Patcher, auch macOS/Linux)

## Was du brauchst

- Eine microSD-Karte mit **mindestens 2 GB**. Alles darauf wird gelöscht.
- Einen PC mit [balenaEtcher](https://etcher.balena.io/) (kostenlos, Windows/macOS/Linux).
- Für die Air Unit: Chrome oder Edge und ein USB-Kabel.
- Die Dateien aus dem [neuesten Release](https://github.com/PandorasBuechse/PandoraOS/releases/latest):
  - `PandoraOS-<version>-VRXPro.img.xz` für den VRX Pro
  - `Ascent_H_Sky_18_21_10.img` für die Air Unit

## 1. VRX Pro

1. **Prüfsumme kontrollieren (optional).** Unter Windows in PowerShell:
   ```powershell
   Get-FileHash .\PandoraOS-1.2.4-VRXPro.img.xz
   ```
   Das Ergebnis muss mit der SHA256 im Release übereinstimmen.
2. **balenaEtcher starten**, dann **Flash from file** und die `.img.xz` wählen. **Nicht entpacken.**
3. **Select target**: die microSD-Karte wählen. Pass auf, dass es wirklich die Karte ist.
4. **Flash!** klicken und warten, bis „Flash Complete“ erscheint (ca. 2–5 Minuten).
5. **Karte in die VRX Pro stecken und einschalten.**
   - Erst kommt der Neon-Bootbildschirm. Der Start dauert etwas, weil das Funkmodul hochfährt.
   - Beim allerersten Start erscheint die **Sprachauswahl**: ▲▼ wählen, OK bestätigen.

   ![Sprachauswahl](media/sprachauswahl.png)
6. Das Menü öffnest du mit **OK**: ▲▼ Zeile, ▶ ändern, ◀ zurück.

   ![Menü](media/menue.png)

Auf die VRX Pro selbst wird **nichts** geschrieben. Ohne Karte startet sie die Originalfirmware.

## 2. Ascent Lite+ (Air Unit)

1. `Ascent_H_Sky_18_21_10.img` herunterladen. **Den Dateinamen nicht ändern.**
2. Den [fpvOS Flasher](https://gehee.github.io/fpvOS_flasher/) in **Chrome oder Edge** öffnen.
3. Die Air Unit per USB anschließen und auf **Connect** klicken.
4. **Choose a local file**, dann `Ascent_H_Sky_18_21_10.img` wählen und **Install** klicken.
5. Warten, bis der Flasher fertig meldet, dabei **nicht abziehen**.
   Das Air-Image **nicht** mit balenaEtcher schreiben, Etcher ist nur für die SD-Karte des VRX.
6. Air Unit an den Akku, VRX Pro (per HDMI an der Brille) einschalten. Unter **Info › Air-App** sollte `pandora-1.1.6` stehen, unter **LINK › Funk-Wiederholungen** `WENIG (2)`.

## 3. Erste Schritte

- **SYSTEM › Pilotenname**: dein Name im Startbildschirm.
- **SYSTEM › Region und Land**: Damit die Kanalseite die Regeln deines Landes kennt.
- **LINK › Funk-Wiederholungen**: WENIG (2) ist Standard. Nach jeder Änderung die Air Unit aus- und einschalten (der VRX erinnert dich mit einem roten Banner).
- **VIDEO › Fehlende Streifen**: GRAU (Standard) oder BILD.
- **LINK › Antennen-Check**: Antennen prüfen.
- **LINK › Drohnenfinder**: Drohne wiederfinden.
- **Flugberichte am Handy**: SYSTEM › WLAN-Hotspot einschalten und vorher eine externe Antenne an uFL stecken. Dann mit dem Handy verbinden und auf **FLÜGE** tippen.

## Zurück zur Originalfirmware

| Gerät | So geht's |
|---|---|
| VRX Pro | microSD-Karte herausnehmen |
| Ascent Lite+ | fpvOS Flasher › **Tools › Switch to stock** |

Air Unit startet gar nicht mehr? Dann hilft [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md).
