# PANDORA//OS

**Kostenlose Firmware für die Caddx Ascent VRX Pro und die Ascent Lite+ Air Unit.** Basiert auf [fpvOS](https://github.com/gehee/fpvOS).

> 🙏 **PandoraOS baut auf [fpvOS](https://github.com/gehee/fpvOS) von gehee auf** (kestrel-gnd und kestrel-air). Ohne fpvOS gäbe es PandoraOS nicht. Der komplette Quellcode aller Änderungen liegt im Ordner [`source/`](source/).
>
> 🇬🇧 **Built on top of [fpvOS](https://github.com/gehee/fpvOS) by gehee.** PandoraOS would not exist without it. The complete source of all changes is in [`source/`](source/).

🌐 **Webseite mit Videos und Anleitungen: https://pandorasbuechse.github.io/PandoraOS/**
🪄 **Download: [PandoraOS Patcher für Windows](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe)** (SD-Karte und Air Unit in einem Programm) · [Releases](https://github.com/PandorasBuechse/PandoraOS/releases/latest)
☕ **[Kaffeekasse: 1 € über PayPal spendieren](https://www.paypal.com/donate/?business=daniel.obermaier%40hotmail.de&amount=1&currency_code=EUR&item_name=Kaffeekasse%20PandoraOS&no_recurring=1)** (freiwillig, PandoraOS bleibt kostenlos)

![Startbildschirm](docs/media/startbildschirm.png)

> ⚠️ **Gebaut und getestet für Caddx Ascent VRX Pro + Ascent Lite+.** Andere Kombinationen (andere Empfänger, Brillen oder Air Units) sind **nicht getestet**. Die Nutzung erfolgt auf eigene Gefahr. PandoraOS ist ein Hobbyprojekt ohne Garantie.

<details open><summary><b>🇬🇧 English</b></summary>

**Free, open-source custom firmware for the Caddx Ascent VRX Pro digital FPV receiver and the Ascent Lite+ air unit**, based on [fpvOS](https://github.com/gehee/fpvOS).

- **Lost picture strips are repaired, not painted over** (new in 1.4, default): the VRX rebuilds a missing strip from the previous picture, shifted by the motion it measured, and checks itself against the real picture every 500 frames. Noise, grey or stale picture are still selectable.
- **More picture at the edge of range** (new in 1.4): RANGE link profile, RANGE encoder profile and fastest heal speed on the air unit, HUD editor, settings backup on the card.
- **Low latency at the edge of range:** the picture breaks up instead of arriving half a second late (Radio Retries LOW). Latency median 21–27 ms at 720p100 in the 1.4 flight tests.
- **Auto record on arm**, `.srt` subtitles with flight data and a `.gpx` GPS track next to every recording.
- **Flight report** after every flight, **drone finder** with the last GPS position as a QR code, antenna check.
- Neon menu, night mode, 6 languages (English, Deutsch, Español, Italiano, 中文, 日本語).
- **One Windows program** patches the VRX's SD card and flashes the air unit, and lets you pick the settings before writing (recommended / not recommended / experimental, each explained). No Caddx files are distributed: the patcher downloads the original firmware from Caddx and builds the image on your PC.

🌐 **English website with videos and install guide: https://pandorasbuechse.github.io/PandoraOS/en/**
🪄 **Download: [PandoraOS Patcher for Windows](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe)**
🧩 **Source code:** all patches against fpvOS (kestrel-gnd, kestrel-air), the patcher and build scripts are in [`source/`](source/), with rebuild steps in [source/README.md](source/README.md). GPL-3.0.

⚠️ Built and tested for the Caddx Ascent VRX Pro + Ascent Lite+ only. Use at your own risk.

</details>

## Neu in 1.4: Heilung statt Rauschen

| | 1.3 | 1.4 |
|---|---|---|
| Fehlender Bildstreifen | Rauschen | **REPARIEREN** (Standard): aus dem vorigen Bild und der gemessenen Bewegung rekonstruiert, nichts wird überdeckt |
| Qualität des Streifens (Flugtest) | – | **32 dB** statt 31 dB fürs stehende Vorbild, bei Bewegung bis +6 dB, nie schlechter |
| Bildspeicher des Decoders | ungecacht | **im CPU-Cache**, spürbar flüssiger |
| Link-Profil | LOW LATENCY | **REICHWEITE** (Standard): hält einen dünnen Link am längsten |
| Encoder der Air Unit | ab Werk | **Profil REICHWEITE / DETAIL**, **Heil-Tempo SCHNELLSTE** (Air 1.4) |
| HUD | fest | **HUD-Editor**: Blöcke ein-/ausblenden und verschieben; „HEISS 100 mW“ bei Hitzeschutz |
| Einstellungen | nur auf dem VRX | **im Patcher vorab wählbar**, mit Sicherung auf der SD-Karte |
| Latenz-Median (720p100) | – | **21–27 ms** in allen Flugphasen |

Außerdem: LINK › Preset (STANDARD / REICHWEITE / DETAIL), RADIO › Max. Bandbreite und Funk-Frame, SYSTEM › Version zeigt das Build-Label. **Die Air Unit muss auf PandoraOS Air 1.4** (Encoder-Profil, Heil-Tempo, Basis-Schicht).

Alles im Detail: **[Update 1.4](https://pandorasbuechse.github.io/PandoraOS/update-1.4.html)** · [Changelog](CHANGELOG.md)

## Funktionen

| | |
|---|---|
| 💜 **Neon-Look** | Neues Design mit animierten Menüs (Animationen: Voll / Dezent / Aus). Im Flug bewegt sich nichts außer den Warnungen. |
| 📦 **Startbildschirm** | Die Büchse öffnet sich, Drohnen fliegen mit Flips und Rolls heraus, dazu dein Pilotenname und die Systemchecks. |
| ⚡ **Weniger Latenz** | Das Bild wird scheibchenweise dekodiert (unter 1 ms statt ca. 5 ms). Nach einem Verbindungsabbruch ist das Bild schneller wieder da. |
| 📡 **Funk-Wiederholungen** | Am Reichweitenrand kaputt statt verzögert: ca. 25 ms statt 600 ms. |
| 🩹 **Heilung** | Verlorene Bildstreifen werden aus dem vorigen Bild und der Bewegung repariert (Standard); wahlweise Rauschen, grau oder Bild. |
| 📶 **Reichweite** | Link-Profil REICHWEITE, Encoder-Profil REICHWEITE und schnellstes Heil-Tempo: mehr Bild am Rand, Preset mit einem Klick. |
| 🧩 **HUD-Editor** | Jeden HUD-Block ein-/ausblenden oder verschieben; Einstellungs-Sicherung auf der SD-Karte. |
| 🎥 **Auto-Aufnahme & Untertitel** | Aufnahme startet beim Armen, dazu .srt mit Flugdaten und .gpx-Spur neben jedem Video. |
| 🌙 **Nachtmodus** | Normal, Stark, S/W: viel helleres Bild in der Dämmerung, ohne zusätzliche Latenz. |
| 📊 **Flugbericht** | Nach dem Disarmen: Pakete, verlorene Bilder, Signal, Distanz, Akku und eine Signalnote. Gespeichert auf SD und am Handy ansehbar. |
| 📡 **Antennen-Check** | SNR und beide Empfangsantennen live. |
| 🔍 **Drohnenfinder** | Entfernung, näher/entfernt sich, heiß/kalt-Peilung und die letzte GPS-Position als QR-Code. |
| ✏️ **Pilotenname** | Am VRX oder am Handy übers WLAN des VRX. |
| 🌍 **6 Sprachen** | Deutsch, English, Español, Italiano, 中文, 日本語. |

## Installation

Mit dem **[PandoraOS Patcher](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe) (Windows):** Starten, links die SD-Karte patchen (vorher die Einstellungen durchsehen: jede mit EMPFOHLEN / NICHT EMPFOHLEN / EXPERIMENTELL und Erklärung), rechts die Air Unit per USB verbinden und patchen – **für 1.4 beides neu flashen**. Er lädt das neueste Release selbst, sichert auf Wunsch die alte Karte, prüft die Karte nach dem Schreiben und hat einen Brick-Schutz für die Air Unit. Weil er noch nicht signiert ist, beim ersten Start „Weitere Informationen › Trotzdem ausführen“ klicken.

**Keine Caddx-Dateien:** PandoraOS verteilt keine Dateien von Caddx. Im Release liegen nur die Teile von PandoraOS (`.pandora`-Dateien). Der Patcher lädt die Original-Firmware von Caddx (`Ascent_V18.21.10.zip`) und baut die Images auf deinem PC zusammen, geprüft Bit für Bit.

Ausführlich in [docs/INSTALL.md](docs/INSTALL.md). Notfall-Wiederherstellung der Air Unit: [docs/RETTUNG-AIRUNIT.md](docs/RETTUNG-AIRUNIT.md).

## Versionen

Siehe [CHANGELOG.md](CHANGELOG.md).

## Lizenz und Quellcode

PandoraOS basiert auf fpvOS und ist wie dieses freie Software unter der **GNU GPL v3** (siehe [LICENSE](LICENSE)). Der komplette Quellcode aller Änderungen liegt im Ordner [`source/`](source/): die vollständigen Patch-Serien gegen kestrel-gnd und kestrel-air (fpvOS), die rootfs-Patches, die Übersetzungen sowie der Quellcode des Patchers samt dem Skript, das die `.pandora`-Dateien baut. Wie man alles nachbaut, steht in [source/README.md](source/README.md).

Schriften: Chakra Petch, Share Tech Mono, Noto Sans SC/JP, alle unter der SIL Open Font License.

PandoraOS ist ein privates Hobbyprojekt und steht in keiner Verbindung zu Caddx, Walksnail, Artosyn, HiSilicon oder zum fpvOS-Projekt. Alle Marken gehören ihren Inhabern. [Datenschutz](https://pandorasbuechse.github.io/PandoraOS/datenschutz.html)
