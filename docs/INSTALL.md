# Installation

> ⚠️ Gebaut und getestet für **Caddx Ascent VRX Pro + Ascent Lite+**. Andere Kombinationen sind nicht getestet. Die Nutzung erfolgt auf eigene Gefahr.

## Was du brauchst

- Eine microSD-Karte mit **mindestens 2 GB**. Alles darauf wird gelöscht.
- Einen PC mit [balenaEtcher](https://etcher.balena.io/) (kostenlos, Windows/macOS/Linux).
- Für die Air Unit: Chrome oder Edge und ein USB-Kabel.
- Die Dateien aus dem [neuesten Release](https://github.com/PandorasBuechse/PandoraOS/releases/latest):
  - `PandoraOS-<version>-VRXPro.img.xz` für die Brille
  - `Ascent_H_Sky_18_21_10.img` für die Air Unit

## 1. VRX Pro

1. **Prüfsumme kontrollieren (optional).** Unter Windows in PowerShell:
   ```powershell
   Get-FileHash .\PandoraOS-1.2.1-VRXPro.img.xz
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
6. Air Unit an den Akku, Brille an. Unter **Info › Air-App** sollte `pandora-1.1.1` stehen.

## 3. Erste Schritte

- **SYSTEM › Pilotenname**: dein Name im Startbildschirm.
- **SYSTEM › Region und Land**: Damit die Kanalseite die Regeln deines Landes kennt.
- **LINK › Antennen-Check**: Antennen prüfen.
- **LINK › Drohnenfinder**: Drohne wiederfinden.
- **Flugberichte am Handy**: SYSTEM › WLAN-Hotspot einschalten und vorher eine externe Antenne an uFL stecken. Dann mit dem Handy verbinden und auf **FLÜGE** tippen.

## Zurück zur Originalfirmware

| Gerät | So geht's |
|---|---|
| VRX Pro | microSD-Karte herausnehmen |
| Ascent Lite+ | fpvOS Flasher › **Tools › Switch to stock** |

Air Unit startet gar nicht mehr? Dann hilft [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md).
