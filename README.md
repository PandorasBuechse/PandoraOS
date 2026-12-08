# PANDORA//OS

**Kostenlose Firmware für die Caddx Ascent VRX Pro und die Ascent Lite+ Air Unit.** Basiert auf [fpvOS](https://github.com/gehee/fpvOS).

🌐 **Webseite mit Videos und Anleitungen: https://pandorasbuechse.github.io/PandoraOS/**
⬇️ **Download: [Releases](https://github.com/PandorasBuechse/PandoraOS/releases/latest)**

![Startbildschirm](docs/media/startbildschirm.png)

> ⚠️ **Gebaut und getestet für Caddx Ascent VRX Pro + Ascent Lite+.** Andere Kombinationen (andere Brillen, Empfänger oder Air Units) sind **nicht getestet**. Die Nutzung erfolgt auf eigene Gefahr. PandoraOS ist ein Hobbyprojekt ohne Garantie.

## Funktionen

| | |
|---|---|
| 💜 **Neon-Look** | Neues Design mit animierten Menüs (Animationen: Voll / Dezent / Aus). Im Flug bewegt sich nichts außer den Warnungen. |
| 📦 **Startbildschirm** | Die Büchse öffnet sich, Drohnen fliegen mit Flips und Rolls heraus, dazu dein Pilotenname und die Systemchecks. |
| ⚡ **Weniger Latenz** | Das Bild wird scheibchenweise dekodiert (unter 1 ms statt ca. 5 ms). Nach einem Verbindungsabbruch ist das Bild schneller wieder da. |
| 🌙 **Nachtmodus** | Normal, Stark, S/W: viel helleres Bild in der Dämmerung, ohne zusätzliche Latenz. |
| 📊 **Flugbericht** | Nach dem Disarmen: Pakete, verlorene Bilder, Signal, Distanz, Akku und eine Signalnote. Gespeichert auf SD und am Handy ansehbar. |
| 📡 **Antennen-Check** | SNR und beide Empfangsantennen live. |
| 🔍 **Drohnenfinder** | Entfernung, näher/entfernt sich und heiß/kalt-Peilung. |
| ✏️ **Pilotenname** | An der Brille oder am Handy übers Brillen-WLAN. |
| 🌍 **6 Sprachen** | Deutsch, English, Español, Italiano, 中文, 日本語. |

## Installation

**VRX Pro:** Schreib `PandoraOS-<version>-VRXPro.img.xz` mit [balenaEtcher](https://etcher.balena.io/) auf eine microSD-Karte (mind. 2 GB), steck sie in die VRX Pro und schalte ein. Ohne Karte startet die VRX Pro wie vorher.

**Ascent Lite+:** Öffne den [fpvOS Flasher](https://gehee.github.io/fpvOS_flasher/) in Chrome oder Edge und wähle **Connect** › **Choose a local file** › `Ascent_H_Sky_18_21_10.img` (Dateinamen nicht ändern) › **Install**.

Ausführlich in [docs/INSTALL.md](docs/INSTALL.md). Notfall-Wiederherstellung der Air Unit: [docs/RETTUNG-AIRUNIT.md](docs/RETTUNG-AIRUNIT.md).

## Versionen

Siehe [CHANGELOG.md](CHANGELOG.md).

## Lizenz und Quellcode

PandoraOS basiert auf fpvOS und ist wie dieses freie Software unter der **GNU GPL v3** (siehe [LICENSE](LICENSE)). Der Quellcode aller Änderungen liegt jedem Release bei (`PandoraOS-<version>-Quellcode-Patches.tar.gz`, Patches gegen fpvOS bzw. kestrel-gnd und kestrel-air).

Schriften: Chakra Petch, Share Tech Mono, Noto Sans SC/JP, alle unter der SIL Open Font License.

PandoraOS steht in keiner Verbindung zu Caddx oder zum fpvOS-Projekt. Alle Marken gehören ihren Inhabern.
