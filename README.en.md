# PANDORA//OS

**Free firmware for the Caddx Ascent VRX Pro and the Ascent Lite+ air unit.** Built on [fpvOS](https://github.com/gehee/fpvOS) by gehee. Without fpvOS there would be no PandoraOS.

🇩🇪 **[Deutsche README](README.md)** · 🌐 **[Website](https://pandorasbuechse.github.io/PandoraOS/en/)** · 🪄 **[Patcher for Windows](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe)** · ☕ **[Buy me a coffee (1 €)](https://www.paypal.com/donate/?business=daniel.obermaier%40hotmail.de&amount=1&currency_code=EUR&item_name=Kaffeekasse%20PandoraOS&no_recurring=1)**

Current: **PandoraOS 1.6** (VRX Pro), **PandoraOS Air 1.6** (Ascent Lite+) and **Patcher 1.6**.

> ⚠️ Built and tested for the **Caddx Ascent VRX Pro + Ascent Lite+**. Other combinations are not tested. Use at your own risk, hobby project without warranty.

![Start screen](docs/media/startbildschirm.png)

<a id="overview"></a>
## What changes compared to the Caddx firmware?

1. [**Object warning**](#object-warning) – the AI chip in the VRX, which Caddx doesn't use, puts a frame around people and vehicles. *(new in 1.5)*
2. [**Current at the edge**](#edge) – 3 retries instead of up to 100: the picture stays in real time instead of lagging half a second behind.
3. [**Healing**](#healing) – lost picture strips are filled in from the picture before.
4. [**Profiles**](#profiles) – five profiles instead of three modes, each sets radio, encoder and picture repair together. *(new in 1.5)*
5. [**Smoothing**](#smoothing) – when two pictures arrive close together, the VRX shows both instead of only the newer one. *(new in 1.5)*
6. [**Flight report, drone finder with GPS QR code, antenna check**](#tools) – right on the VRX. After disarming, the air unit keeps full power for 15 s. *(new in 1.5.1)*
7. [**Recording with sound**](#recording) – sound from the air unit's microphone, in sync with the picture. Plus a GPS track (.gpx) and the HUD in the video. *(sound new in 1.6)*
8. [**6 languages instead of 2**](#interface) – arrange the HUD freely.
9. [**Runs from the SD card**](#patcher) – without the card the VRX boots the original firmware. The patcher does card and air unit in one program and can also take both back to Caddx.

---

<a id="object-warning"></a>
### Object warning

The VRX Pro has an AI chip (NPU) that the Caddx firmware never uses. PandoraOS runs a detection model on it. It looks at about 18 pictures a second and draws a frame around people (orange) and vehicles (yellow). At the top it says PERSON or VEHICLE.

The video does not get slower. Detection runs alongside it, and the frame shows up about 25 ms after the picture. A frame only appears once the object was found in two of three pictures in a row. Menu: **DISPLAY › Object Warning** (OFF / PERSONS / ALL).

![Object warning](docs/media/objektwarnung.gif)

The patcher downloads Rockchip's runtime library straight from Rockchip while patching. Without internet PandoraOS is still written, just without the object warning.

[↑ Back to overview](#overview)

<a id="edge"></a>
### Current at the edge, not delayed

From the factory the air unit resends every lost video packet up to 100 times. At the edge the picture then arrives more than half a second late. PandoraOS does it like analog or HDZero: what is lost stays lost, healing patches the gap, and the picture stays in real time.

![Delay at the edge](docs/media/chart-edge-en.svg)

[↑ Back to overview](#overview)

<a id="healing"></a>
### Healing

The Caddx firmware has a lost picture strip resent up to 100 times. Then little goes missing, but at the edge the picture lags behind. PandoraOS retries 3 times in the BALANCED profile (0 to 12 to choose from). If a strip is still missing, PandoraOS takes the strip from the previous picture and shifts it by the measured motion. Every 500 pictures the VRX tests itself and uses the method that works best right now. A strip of 90 rows takes 0.6 to 2 ms, never more than 4 ms per picture. NOISE, GREY and PICTURE are still there.

![Healing with a weak signal](docs/media/heilung.gif)

[↑ Back to overview](#overview)

<a id="profiles"></a>
### Profiles

Instead of lots of single switches you pick a profile under **RADIO › Profile**, and radio, encoder, healing and retries fit together. CUSTOM gives you all single values back.

| Profile | For |
|---|---|
| LATENCY | As little delay as possible. No radio retries, no smoothing. |
| **BALANCED** | The everyday default. 40 MHz, good bitrate, 3 radio retries, smoothing on. |
| QUALITY | The best picture close in. |
| RANGE | Furthest, with less bitrate. |
| CADDX ORIGINAL | Like the stock firmware. |
| CUSTOM | Every value by hand. |

![Bitrate per profile](docs/media/chart-bitrate-en.svg)

[↑ Back to overview](#overview)

<a id="smoothing"></a>
### Smoothing

Radio never arrives perfectly even. When two pictures land on the same screen refresh, the VRX without smoothing shows only the newer one. The older one is lost and you see a small stutter, even with a good signal. With smoothing the VRX shows both, one after the other. That costs about 3 ms on average. In the LATENCY profile it is off.

![Smoothing](docs/media/chart-smoothing-en.svg)

[↑ Back to overview](#overview)

<a id="latency"></a>
### Lower latency

PandoraOS decodes every strip as soon as it is there instead of waiting for the whole picture. After the last strip the picture is done in under 1 ms. Camera to screen: 27–31 ms median at 720p100.

[↑ Back to overview](#overview)

<a id="tools"></a>
### Flight report, drone finder, antenna check

- **Flight report** after every flight: lost packets and pictures, signal, distance, battery, signal grade. Saved on the card and viewable on your phone.
- **Drone finder:** distance, warmer/colder, and with GPS the last position as a QR code.
- **Antenna check:** both receive antennas live.
- **15 s full power after disarming** *(new in 1.5.1)*: the air unit only goes to standby after that, also when the flight controller goes silent after a crash. So you can still see where the quad is.

| Flight report | Drone finder | Antenna check |
|---|---|---|
| ![Flight report](docs/media/flight-report.gif) | ![Drone finder](docs/media/drone-finder.gif) | ![Antenna check](docs/media/antenna-check.gif) |

[↑ Back to overview](#overview)

<a id="recording"></a>
### Recording

If you want, it starts on arm. It records what you see, with the HUD, up to 1080p. Next to it: subtitles (.srt) with flight data and a GPS track (.gpx). Since 1.5 the recording stays in real time even when the screen changes its refresh rate on the way.

**Sound** *(new in 1.6)*: The Lite+ has a microphone. With PandoraOS Air 1.6 the air unit sends the sound along with the picture, and the VRX puts it into the video as a sound track. Picture and sound line up to about 20 ms. For comparison: with the Caddx firmware the sound came about 0.4 s late in our test. If the link drops for a moment, the VRX fills the gap with silence so the sound doesn't slip afterwards. The sound is kept simple (8 kHz, mono), enough for motors, wind and voices. The microphone is set quieter than stock, otherwise the propellers clip. Menu: **DVR › Sound** (ON / OFF, default ON).

[↑ Back to overview](#overview)

<a id="interface"></a>
### Menu and HUD

New menu with animations (in flight only warnings move), HUD editor to show, hide and move blocks, night mode with no extra latency, your pilot name on the start screen, 6 languages (English, Deutsch, Español, Italiano, 中文, 日本語).

| Pilot name | Language pick |
|---|---|
| ![Pilot name](docs/media/pilot-name.gif) | ![Language pick](docs/media/sprachauswahl.gif) |

[↑ Back to overview](#overview)

<a id="patcher"></a>
### Patcher

One Windows program writes the SD card and flashes the Ascent Lite+. Before that you pick the profile and settings. There are no Caddx files in the download: the patcher fetches the original Caddx firmware and Rockchip's AI runtime and builds the image on your PC, checked bit for bit. If you want, it backs up the old card, verifies the new one and has brick protection for the air unit. Since 1.6 it can format a card for the original firmware, and for "Back to Caddx firmware" it fetches the air unit's original firmware from Caddx itself.

![PandoraOS Patcher](docs/media/patcher-en.jpg)

[↑ Back to overview](#overview)

---

## Install

Download and run [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe). Patch the SD card on the left, the air unit by USB on the right (for sound it needs PandoraOS Air 1.6). The patcher is not signed: on first start click "More info › Run anyway". Details: [website](https://pandorasbuechse.github.io/PandoraOS/en/#install) · Air unit emergency recovery: [docs/RETTUNG-AIRUNIT.md](docs/RETTUNG-AIRUNIT.md) · Versions: [CHANGELOG.md](CHANGELOG.md)

## Technical details

What exactly changed on which chip (radio, encoder, decoder, healing, NPU, patcher recipe): **[docs/TECHNICAL.md](docs/TECHNICAL.md)**

## License and source

GNU GPL v3 like fpvOS ([LICENSE](LICENSE)). All changes, the patcher and the build scripts are in [`source/`](source/), rebuild steps in [source/README.md](source/README.md). Detection model: YOLOv8n by Ultralytics (AGPL-3.0). The NPU runtime `librknnrt.so` is Rockchip's and is only downloaded by the patcher. Fonts: Chakra Petch, Share Tech Mono, Noto Sans SC/JP (SIL OFL).

PandoraOS is a private hobby project and is not affiliated with Caddx, Walksnail, Artosyn, HiSilicon, Rockchip, Ultralytics or the fpvOS project. [Privacy](https://pandorasbuechse.github.io/PandoraOS/datenschutz.html)
