# PANDORA//OS

**Kostenlose Firmware für die Caddx Ascent VRX Pro und die Ascent Lite+ Air Unit.** Basiert auf [fpvOS](https://github.com/gehee/fpvOS).

🌐 **Webseite mit Videos und Anleitungen: https://pandorasbuechse.github.io/PandoraOS/**
⬇️ **Download: [Releases](https://github.com/PandorasBuechse/PandoraOS/releases/latest)** · 🪄 **[PandoraOS Patcher für Windows](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe)** (SD-Karte und Air Unit in einem Programm)
☕ **[Kaffeekasse: 1 € über PayPal spendieren](https://www.paypal.com/donate/?business=daniel.obermaier%40hotmail.de&amount=1&currency_code=EUR&item_name=Kaffeekasse%20PandoraOS&no_recurring=1)** (freiwillig, PandoraOS bleibt kostenlos)

![Startbildschirm](docs/media/startbildschirm.png)

> ⚠️ **Gebaut und getestet für Caddx Ascent VRX Pro + Ascent Lite+.** Andere Kombinationen (andere Empfänger, Brillen oder Air Units) sind **nicht getestet**. Die Nutzung erfolgt auf eigene Gefahr. PandoraOS ist ein Hobbyprojekt ohne Garantie.

## Neu in 1.2.4: am Rand kaputt statt verzögert

![Breakup am Reichweitenrand](docs/media/fehlende-streifen-grau.jpg)

- **LINK › Funk-Wiederholungen:** NORMAL (100) / **WENIG (2, Standard)** / AUS (0). Am Reichweitenrand ca. 25 ms statt 600 ms Verzögerung: Das Bild bleibt aktuell und zerfällt lieber in Blöcke, wie analog oder HDZero. Wird nach dem Aus- und Einschalten der Air Unit aktiv, mit Sicherheitsnetz.
- **VIDEO › Fehlende Streifen:** Verlorene Bildstreifen werden für genau ein Bild grau abgedeckt statt alter Bildreste.
- **Bild bei Störung GLITCH** überarbeitet, kein falscher Neustart-Alarm mehr.
- Braucht **VRX Pro 1.2.4 und PandoraOS Air 1.1.6**.

Video und Details auf der [Webseite](https://pandorasbuechse.github.io/PandoraOS/#neu).

## Funktionen

| | |
|---|---|
| 💜 **Neon-Look** | Neues Design mit animierten Menüs (Animationen: Voll / Dezent / Aus). Im Flug bewegt sich nichts außer den Warnungen. |
| 📦 **Startbildschirm** | Die Büchse öffnet sich, Drohnen fliegen mit Flips und Rolls heraus, dazu dein Pilotenname und die Systemchecks. |
| ⚡ **Weniger Latenz** | Das Bild wird scheibchenweise dekodiert (unter 1 ms statt ca. 5 ms). Nach einem Verbindungsabbruch ist das Bild schneller wieder da. |
| 📡 **Funk-Wiederholungen** | Am Reichweitenrand kaputt statt verzögert: ca. 25 ms statt 600 ms. |
| ▒ **Fehlende Streifen grau** | Verlorene Bildstreifen grau statt alter Bildreste. |
| 🌙 **Nachtmodus** | Normal, Stark, S/W: viel helleres Bild in der Dämmerung, ohne zusätzliche Latenz. |
| 📊 **Flugbericht** | Nach dem Disarmen: Pakete, verlorene Bilder, Signal, Distanz, Akku und eine Signalnote. Gespeichert auf SD und am Handy ansehbar. |
| 📡 **Antennen-Check** | SNR und beide Empfangsantennen live. |
| 🔍 **Drohnenfinder** | Entfernung, näher/entfernt sich und heiß/kalt-Peilung. |
| ✏️ **Pilotenname** | Am VRX oder am Handy übers WLAN des VRX. |
| 🌍 **6 Sprachen** | Deutsch, English, Español, Italiano, 中文, 日本語. |

## Installation

**Am einfachsten mit dem [PandoraOS Patcher](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe) (Windows):** Starten, links die SD-Karte patchen, rechts die Air Unit per USB verbinden und patchen. Er lädt das neueste Release selbst, sichert auf Wunsch die alte Karte, prüft die Karte nach dem Schreiben und hat einen Brick-Schutz für die Air Unit. Weil er noch nicht signiert ist, beim ersten Start „Weitere Informationen › Trotzdem ausführen“ klicken.

**Von Hand (auch macOS/Linux):**


**VRX Pro:** Schreib `PandoraOS-<version>-VRXPro.img.xz` mit [balenaEtcher](https://etcher.balena.io/) auf eine microSD-Karte (mind. 2 GB), steck sie in die VRX Pro und schalte ein. Ohne Karte startet die VRX Pro wie vorher.

**Ascent Lite+ (Air 1.1.6):** Öffne den [fpvOS Flasher](https://gehee.github.io/fpvOS_flasher/) in Chrome oder Edge und wähle **Connect** › **Choose a local file** › `Ascent_H_Sky_18_21_10.img` (Dateinamen nicht ändern) › **Install**. Nicht mit balenaEtcher schreiben.

Ausführlich in [docs/INSTALL.md](docs/INSTALL.md). Notfall-Wiederherstellung der Air Unit: [docs/RETTUNG-AIRUNIT.md](docs/RETTUNG-AIRUNIT.md).

## Versionen

Siehe [CHANGELOG.md](CHANGELOG.md).

## Lizenz und Quellcode

PandoraOS basiert auf fpvOS und ist wie dieses freie Software unter der **GNU GPL v3** (siehe [LICENSE](LICENSE)). Der Quellcode aller Änderungen liegt jedem Release bei (`PandoraOS-<version>-Quellcode-Patches.tar.gz`, Patches gegen fpvOS bzw. kestrel-gnd und kestrel-air).

Schriften: Chakra Petch, Share Tech Mono, Noto Sans SC/JP, alle unter der SIL Open Font License.

PandoraOS steht in keiner Verbindung zu Caddx oder zum fpvOS-Projekt. Alle Marken gehören ihren Inhabern.
