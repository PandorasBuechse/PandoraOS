# PandoraOS – technical documentation

Covers PandoraOS 2.0 (VRX Pro) and PandoraOS Air 1.14 (Ascent Lite+). The menu paths are those of the VRX Pro, the other receivers still have the old menu.

The measurements come from earlier versions and were not repeated for 2.0. [Analog reception](#18-analog-reception-experimental) is at the end.

For anyone who wants to know exactly what runs on which chip. The source for everything here is in [`source/`](../source/).

🇩🇪 [Deutsche Version](TECHNIK.md) · [↩ back to the README](../README.en.md)

## Contents

1. [Hardware and starting point](#1-hardware-and-starting-point)
2. [What runs where](#2-what-runs-where)
3. [Radio (AR8030, Open8030)](#3-radio-ar8030-open8030)
4. [Air unit encoder (Hi3516CV610)](#4-air-unit-encoder-hi3516cv610)
5. [Decoding on the VRX (RK3568, MPP)](#5-decoding-on-the-vrx-rk3568-mpp)
6. [Healing missing strips](#6-healing-missing-strips)
7. [Smoothing and display output](#7-smoothing-and-display-output)
8. [Object warning on the NPU](#8-object-warning-on-the-npu)
9. [Recording (DVR)](#9-recording-dvr)
10. [Night mode](#10-night-mode)
11. [Your radio as a remote](#11-your-radio-as-a-remote)
12. [HUD: temperatures and VRX battery](#12-hud-temperatures-and-vrx-battery)
13. [Settings and profiles](#13-settings-and-profiles)
14. [Patcher and recipe format](#14-patcher-and-recipe-format)
15. [Air unit brick protection](#15-air-unit-brick-protection)
16. [Logs and measurements](#16-logs-and-measurements)
17. [Source code](#17-source-code)
18. [Analog reception (experimental)](#18-analog-reception-experimental)

---

## 1. Hardware and starting point

| Device | SoC | Radio | PandoraOS runs from |
|---|---|---|---|
| Ascent VRX Pro | Rockchip RK3568 (4× Cortex-A55, Mali-G52, NPU) | Artosyn AR8030 | microSD card |
| Ascent Lite+ | HiSilicon Hi3516CV610 | Artosyn AR8030 | NAND, second firmware bank |

The base is [fpvOS](https://github.com/gehee/fpvOS) by gehee. fpvOS replaces the Caddx software on both ends:
- **kestrel-gnd** on the VRX: receiving, decoding, display output, HUD, menu, recording.
- **kestrel-air** on the air unit: camera, encoder, sending.
- **Open8030** as configuration and control of the radio chip.

PandoraOS is a patch series on kestrel-gnd and kestrel-air, plus changes to the root file system and its own patcher.

[↑ Back to contents](#contents)

## 2. What runs where

**VRX Pro:** The VRX boots PandoraOS from the SD card. Nothing is written to its internal storage. Without the card it boots the Caddx firmware as before.

**Ascent Lite+:** The air unit has two firmware banks. PandoraOS Air goes into one, the Caddx firmware stays in the other. "Back to Caddx firmware" in the patcher switches the boot bank. If the other bank no longer holds the Caddx firmware (a PandoraOS update overwrote it), the patcher since 1.6 takes `Ascent_H_Sky_18_21_10.img` from the Caddx zip, checks it like any air image and flashes it.

The air unit's original configuration files are never changed. What PandoraOS changes on the radio lives in a copy in RAM (see [Radio](#3-radio-ar8030-open8030)).

[↑ Back to contents](#contents)

## 3. Radio (AR8030, Open8030)

**Retries.** From the factory the air unit resends a lost video packet up to 100 times. At the edge of range the picture then arrives more than half a second late (measured about 600 ms). PandoraOS retries 6 times in the BALANCED profile (up to 1.12.5: 3, up to 1.5.2: 2). With 2 retries the edge measured about 25 ms; with 6 it has not been measured in flight. In return, now and then strips go missing, which the VRX repairs (see [Healing](#6-healing-missing-strips)).
- Setting: SIGNAL › Radio Retries (CUSTOM profile): OFF, LOW (2), 3, 6 (BALANCED), 12, NORMAL (100). The air unit's radio treats OFF as 4. 3, 6 and 12 need Air 1.4.1 or later.
- The value is written to a copy of the radio configuration in the air unit's RAM and applies after the air unit's next power cycle.
- Safety net: if the air unit finds no VRX for 2 minutes with OFF, it goes back to 3. If the radio chip doesn't come up with the new value, the air unit starts with the original configuration.

**Link profiles** (`/lib/firmware/open8030.json`): when the radio lowers and raises the data rate (MCS).
- LOW LATENCY: a radio step with errors is locked for 2.5 s instead of 10 s, at most 15 s instead of 80 s. After a dip the picture is sharp again right away.
- RANGE (an added fourth profile): only lowers the rate after many errors, at most MCS 6. With good signal it still runs MCS 8 at 40 MHz.

**Bandwidth:** 40 / 20 MHz on the VRX Pro. Its radio refuses 10 MHz. Less bandwidth concentrates the transmit power, about +3 dB per halving, with less bitrate.

**Radio frame:** SHORT or STANDARD. STANDARD gives about +3 dB on the uplink and costs a few milliseconds.

**Bitrate:** The video bitrate is capped at 65 % of the measured link capacity so peaks don't get stuck in the radio (85 % with the GLITCH breakup style). The ceiling since Air 1.7.3 is 25 Mbit/s, more than 20 only at 40 MHz with good signal.

[↑ Back to contents](#contents)

## 4. Air unit encoder (Hi3516CV610)

The VRX sends the air unit its own commands over the uplink. The air unit confirms them and reports temperature and transmit power (`thermal=`, `txdbm=` in the log).

| Command | Content |
|---|---|
| `0x4B` | base layer on/off |
| `0x4C` | encoder profile and heal speed |

**Intra refresh (heal speed):** Instead of full keyframes the encoder refreshes a few columns per frame with intra blocks. NORMAL 4, FAST 6, FASTEST 8 columns. At 1280 pixels wide (40 columns) the picture is refreshed once every 10, 7 or 5 frames by calculation. More columns cost more bitrate; how much has not been measured.

**Encoder profile:** STANDARD, DETAIL (finer block decisions on a good link) and RANGE (on a thin link the edge of the picture gets coarser instead of flat grey). These only live in the air unit's RAM; the VRX sends them again after every connect.

**Base layer:** An extra coarse 256×144 picture at a twelfth of the main encoder's bitrate (at least 150, at most 1500 kbit/s). The VRX tests it as one of three repair options. On the hardware it arrives 20–30 ms after its frame, so it is rarely picked. The log shows the delay as `baselate=`.

**Slices:** Every frame is encoded and sent in several strips. A lost packet costs one strip, not the whole frame.

**Heat protection:** From 95 °C the air unit limits itself to 100 mW. The HUD then shows "HOT 100 mW" in yellow.

[↑ Back to contents](#contents)

## 5. Decoding on the VRX (RK3568, MPP)

Decoding uses the RK3568's hardware decoder through Rockchip's MPP.

- **Strip by strip:** Every strip goes to the decoder as soon as it arrives. After the last strip the frame is done in under 1 ms. Decoding the complete frame at once takes about 5 ms.
- **Frame buffers in the CPU cache:** The decoder buffers come from the system DMA heap (cached) instead of uncached DRM buffers. The repair reads the previous frame about 10 times faster.
- **Partial cache sync:** Because the buffers are cached, CPU and decoder have to sync their caches. PandoraOS only syncs the rows it repairs, using Rockchip's `DMA_BUF_IOCTL_SYNC_PARTIAL` (offset and length aligned to 64 bytes). If the kernel doesn't support it, the whole buffer is synced. For 90 rows the time drops from about 3.4 ms to 0.6–2 ms.

[↑ Back to contents](#contents)

## 6. Healing missing strips

When a strip is missing, the VRX finds the affected rows and repairs them in the decoded frame. There are three methods:

1. Take the strip from the previous frame.
2. Take the strip from the previous frame, shifted by the motion measured from the two frames before.
3. The air unit's base layer, with the same motion.

**Self test:** Every 500 frames the VRX repairs a strip it actually has and compares the result with the real picture. The method with the smallest error is used until the next test.

**Time budget:** at most 4 ms per frame. A 90-row strip takes 0.6–2 ms.

Still selectable under VIDEO › Missing Slices: NOISE (moving noise under the HUD, like analog), GREY, PICTURE (leave the decoder content).

[↑ Back to contents](#contents)

## 7. Smoothing and display output

The VRX hands each frame to the display about 1.2 ms before the next screen refresh, so a finished frame doesn't wait a full refresh.

**The problem:** Radio doesn't arrive evenly. When two frames land before the same refresh, only the newer one is shown. Without smoothing that was 8–10 % of all frames: small stutters, even with good signal.

**Smoothing:** The older frame is shown, the newer one a refresh later (10 ms at 100 Hz). Frames never shown drop to about 1 %. On average this costs about 3 ms. If the VRX falls behind for longer, it catches up after at most 250 ms by skipping a frame again. With Camera Sync it is 30 ms. Off in the LATENCY profile.

Measured camera to screen, 720p100 with smoothing: median 27–31 ms (version 1.7). With Camera Sync (since 1.7.2) about 26 ms.

[↑ Back to contents](#contents)

## 8. Object warning on the NPU

The RK3568 has an NPU that the Caddx firmware doesn't use. PandoraOS runs a detection model on it.

**Model:** YOLOv8n (Ultralytics, AGPL-3.0), 512×288 input, INT8-quantised for the RK3568. The network is cut before the detection head. The NPU returns the six convolution outputs (box and class for three scales). DFL decode and NMS run on the CPU (`app/npu_detect.cpp`). The model is built with [`source/vrx/npu/make_model.py`](../source/vrx/npu/make_model.py). The calibration set must contain people and cars, otherwise the quantiser clips the class outputs and every score comes out as 0.50.

**Runtime:** Rockchip's `librknnrt.so` 2.5.0, loaded with `dlopen`. It is not in the repo or the release. The patcher downloads it from Rockchip's GitHub (`airockchip/rknn-toolkit2`, v2.5.0) while patching, checks the SHA256 and writes it together with the model to `/usr/share/pandora/npu/`. Without internet the patcher writes PandoraOS without the object warning.

**Per frame:**
1. The decoder puts the finished frame in memory. kestrel-gnd passes it to the detection thread (`detect::offer`) without holding up the display.
2. The NV12 frame is scaled to 512×288 RGB (NHWC, uint8).
3. The NPU takes about 15 ms, about 25 ms with preparation.
4. Detections from 0.25 are decoded. A person is shown from 0.40, a vehicle from 0.35 (smoothed score).
5. A frame only appears once the object was found three times. It goes when the score falls below 0.25 or the object is missing for five frames, so false alarms don't flash up.
6. The HUD draws corner frames (orange person, yellow vehicle) and PERSON / VEHICLE at the top.

Picture latency doesn't change: measured 26–33 ms before and after.

**Search order:** first the 512×288 model, then a 320 one, each first in `npu/` on the card (`/media/dvr/npu`), then in `/usr/share/pandora/npu`. Your own model on the card takes priority, but a 512 model is always picked before a 320 one.

**Setting:** HUD//ALERTS › Object Warning: OFF / PERSONS / ALL.

[↑ Back to contents](#contents)

## 9. Recording (DVR)

The recording is the picture as it reaches the screen, with the HUD, up to 1080p.

- **Frame rate:** If the screen changes its refresh rate during a recording (e.g. 120 → 100 Hz on connect), the recording counts frames by real time. Before, such a video ran about 12 % too fast.
- **1080p:** The frame is copied 1:1 before scaling, so the full frame rate stays.
- **Companion files:** `.srt` with battery, altitude, speed, GPS, SNR, MCS and bitrate (5 Hz) and `.gpx` as a GPS track. Both are written to the card every 2 s.
- **Auto record:** starts on arm, stops 5 s after disarm. The VRX gets the arm state from the flight controller over MSP.

**Sound (since 1.6, needs PandoraOS Air 1.6):**
- **Air unit:** The microphone sits on the Hi3516CV610's audio codec. The audio functions for it exist only in the air unit's Caddx app. PandoraOS Air starts that app with a small library (`pandora-audio.so`, via `LD_PRELOAD`) that runs only its audio part instead of the app: 8 kHz, mono, codec set up as stock, only the input volume at 14 dB instead of 30 (at 30 the propellers clipped in flight). It hands kestrel-air blocks of 1024 samples (128 ms) with their capture time.
- **Radio:** kestrel-air codes each block as IMA ADPCM (4 bits per sample, a little over 32 kbit/s) and sends it between two picture strips. It only sends while the VRX asks for sound (command `0x4D`).
- **VRX:** The VRX takes the sound packets out of the video stream and places each block next to the picture by its capture time. For screen recordings, what counts is when the picture was on the screen. The clocks of air unit and VRX are matched all the time. Gaps (no link, recording started before the link) are filled with silence. The MP4 gets an AAC track (8 kHz, mono, 32 kbit/s). Cut-short recordings (battery pulled, say) are repaired by the VRX, sound included.
- **Measured:** clapping in front of the camera, picture and sound at most 20 ms apart, in flight every block in the recording. The Caddx firmware was about 0.4 s behind in the same test.
- **Menu:** RECORDING › Sound (ON / OFF, default ON). Takes effect with the next recording.

[↑ Back to contents](#contents)

## 10. Night mode

SCREEN//LOOK › Night Mode: OFF, NORMAL, STRONG, S/W.

- **Exposure:** With a PandoraOS air unit the VRX raises the exposure cap it sends to the air unit: to 6 ms at NORMAL, to 8 ms at STRONG and S/W. The exposure never gets longer than a frame. The price is a little more motion blur and about 2 ms latency, at night only.
- **Curve:** With PandoraOS Air the air unit lifts the shadows in the image processor (ISP), before the encoder. With another air unit the VRX does it on the screen.
- **Noise filter (from Air 1.7):** the way HiSilicon tunes a drone camera on this chip for the night:
  - The spatial filter in the Bayer NR (on the raw picture) gets stronger: coarse and fine strength, detail protection and threshold are raised per level, at every ISO step of the tuning file and never weaker than it.
  - The temporal filter in the 3DNR may smooth calm, flat areas over several pictures. In the stock presets every pixel counts as moving (the strength curve for motion is all 0), so the grain goes to the encoder unfiltered and comes out as crawling blotches. Now the motion detection gets a threshold per level below which a pixel counts as still, and a curve that falls back to 0 with motion. Moving edges stay with the spatial filter, so there are no trails.
  - No extra latency: both run in the ISP, which works on the picture anyway.
- **Measured (S/W, same scene, Air 1.6 against Air 1.7):** grain per picture about 60 % less, flicker from picture to picture about 45 % less. Frame rate and bitrate unchanged.
- **Air unit log:** `image: Bayer NR night …` and `image: 3DNR … night N: …` with the values set.

[↑ Back to contents](#contents)

## 11. Your radio as a remote

INFO//WI-FI › RADIO CONTROL: Night Switch, Record Switch (each OFF or AUX1–AUX12) and Stick Menu (ON / OFF, default ON). Needs PandoraOS Air 1.7.

- **Air unit:** it has always asked the flight controller over MSP for battery, GPS, status and so on. From Air 1.7 on, `MSP_RC` (105) is in the tables too, and the answer goes to the VRX as it is. There are two tables: on the ground (disarmed) the channels come about 20 times a second (18 with the flight controller's IMU), in flight 10 times (8 without a camera IMU). When the table changes, the schedule starts over. Nothing to set in Betaflight.
- **VRX:** reads the channels from the MSP answer and the arm state from `MSP_STATUS`. It only evaluates on a new report, every 25 ms.
- **Switches:** AUX k is channel 4+k (AUX1 = channel 5). Up means above 1600, down below 1400. A change counts only when two reports show it. On the first report after start only "up" counts, so a switch that sits down doesn't turn off what you turned on in the menu. Night: up S/W, down OFF. Recording: up starts (if none is running), down stops (if one is running).
- **Opening the menu:** disarmed, throttle between 1250 and 1750, yaw above 1800, pitch above 1800, roll in the middle (±200), for one second. Throttle in the middle keeps Betaflight's stick commands away (those need throttle low or high).
- **In the menu:** the right stick and the yaw are evaluated apart. Right stick: from 250 out of the middle a direction counts, below 150 it is back in the middle. If pitch and roll are both far out and almost equally far, no direction counts. Yaw: from 300, right OK, left BACK, once per deflection. Directions repeat while held (after 450 ms, then every 180 ms). The sticks of the open gesture only fire again after they were let go. The throttle doesn't matter, only above 1850 nothing is evaluated (throttle high plus pitch/roll is Betaflight's accelerometer trim).
- **Keys:** the sticks press the same keys as the VRX's buttons, the menu can't tell the difference. BACK at the far left of the menu closes it. In the gallery and the language picker the sticks do nothing.
- **VRX log:** `radio control: sticks -> KEY` for every key, and while the menu is open, the roll, pitch, yaw and throttle values every 2 s.
- **Tests:** `rc_control_test` plays through switches, gestures, drift, diagonal sticks and throttle positions at 8 and 20 reports a second.

[↑ Back to contents](#contents)

## 12. HUD: temperatures and VRX battery

- **Temperatures** top right: VRX (RK3568), air unit (its SoC, as it reports anyway) and flight controller. The VRX reads the flight controller's from `MSP_STATUS` (Betaflight 4.5 and newer). With older versions it takes the OSD element "Core Temperature" if it is turned on in Betaflight's OSD.
- **VRX battery per cell**, small, above the flight battery: the cell count is worked out once from the voltage, warnings at 3.6 V and 3.5 V per cell.
- Both can be shown, hidden and moved in the HUD editor.

[↑ Back to contents](#contents)

## 13. Settings and profiles

All settings live in `/etc/kestrel/kestrel-gnd.yaml`. After every change the VRX writes a copy to `PandoraOS/settings-backup.yaml` on the card. After a fresh flash it restores it on first boot.

**Profiles** (SIGNAL › Profile) set several values at once:

| Profile | link profile, bandwidth, radio frame, encoder, heal speed, retries, smoothing, missing strips |
|---|---|
| LATENCY | as little delay as possible, 3 retries, no smoothing |
| BALANCED | default: 40 MHz, good bitrate, 6 retries, smoothing on |
| QUALITY | best picture close in, 6 retries |
| RANGE | RANGE link profile, 20 MHz on the VRX Pro, less bitrate, up to 100 retries |
| CADDX ORIGINAL | like the stock firmware |
| CUSTOM | every value by hand |

The exact values per profile are in the source in `hud/osd_detail.hpp` (`kLinkPresets`) and in the patcher's settings list (`settings-catalog.json`, inside the recipe).

[↑ Back to contents](#contents)

## 14. Patcher and recipe format

The patcher is a Go program. It starts a small web server on `127.0.0.1` and opens its page in Edge or Chrome.

**No third-party files in the release.** A PandoraOS image contains parts of the Caddx firmware (bootloader, radio chip firmware, drivers) and, since 1.5, Rockchip's NPU runtime. These are not redistributed. Instead there is a recipe file (`.pandora`):

```
PNDR1\n
uint32 (LE)  length of the JSON header
JSON         sources, fills, size and SHA256 of the finished image
zstd         skeleton: the image with all third-party bytes zeroed
```

**Sources** the patcher fills the gaps from:
- `zip`: file from Caddx's `Ascent_V18.21.10.zip`
- `rkaf`: partition from a Rockchip update image inside the ZIP
- `ubifs`: file from a UBIFS image
- `tar`: file from an archive
- `url`: download, e.g. the NPU runtime from Rockchip's GitHub
- `edit`: small change to a filled file

A source can be `optional`. If it is missing (no internet), its bytes stay zero and the patcher checks against `sha256_without_optional`.

**Check:** The finished image must match the SHA256 in the recipe bit for bit, otherwise nothing is written.

**Settings up front:** The choices in the patcher only go into the 16 KiB block of the settings file. Everything else stays the checked image.

**Without the UI:** `PandoraOS-Patcher.exe -assemble RECIPE.pandora Ascent_V18.21.10.zip OUTPUT.img`

**Format card for original VRX (1.6):** erases the whole card with `diskpart` (the area the VRX boot loader reads included) and creates a single exFAT partition over the full size. With no PandoraOS on the card the VRX boots the Caddx firmware and records onto the card.

**Self-update (1.7):** at start the patcher fetches the newest release anyway. If it is newer than the patcher itself and carries a `PandoraOS-Patcher.exe`, the page offers the update. Only on a click: the new exe is downloaded, checked against the release's `SHA256SUMS.txt` and put in place of the old one (Windows only lets a running exe be renamed: the old one becomes `.old` and is removed at the next start). Then the new one starts in a window of its own, and the old one ends.

[↑ Back to contents](#contents)

## 15. Air unit brick protection

Before flashing the air unit, the patcher checks the image:
- file name and size against the table in the image header
- CRC32 from the header against the computed value
- all UBI blocks readable, UBIFS superblock present
- **space fixup flag set** (UBIFS built with `mkfs.ubifs -F`)

Without this flag the air unit can't set up its file system properly on first boot and won't start again. If it's missing, the patcher doesn't flash.

If an air unit doesn't start at all anymore, the patcher can create emergency rescue files. With them the file system can be rewritten over the chip's USB burn mode, without touching the bootloader or factory calibration. Details: [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md) (German).

[↑ Back to contents](#contents)

## 16. Logs and measurements

The VRX writes a log to the SD card (`PandoraOS_…`). Useful lines:
- statistics with bitrate, lost strips, repairs with duration and motion, `base=` and `baselate=`
- healing: `(syncs a+b us, rows|whole)`, i.e. whether the partial cache sync is used
- recording: a summary of how often the screen changed its refresh rate
- object warning: every 30 s, in how many frames people and vehicles were found, with the best score, plus times for preparation and NPU
- sound: the air unit's sample rate, how many blocks arrived and went into the recording, how much silence was filled in
- radio control: every key from the sticks (`radio control: sticks -> …`), and while the menu is open the stick values every 2 s

[↑ Back to contents](#contents)

## 17. Source code

| Folder | Content |
|---|---|
| `source/vrx/kestrel-gnd/` | patch series on kestrel-gnd (fpvOS), numbered, 0043–0047 = 1.5, 0048–0050 = 1.5.1, 0051 = 1.5.2, 0052 = 1.5.3, 0053 = 1.6 (sound), 0054 = 1.7 (radio control, night mode, HUD temperatures), 0055 = 1.7.1 (phone page, live view fix), up to 0246 = 1.12.6. All folders: [`source/README.md`](../source/README.md) |
| `source/air/kestrel-air/` | patch series on kestrel-air, 0018 = Air 1.4.1, 0019 = Air 1.6 (sound, `pandora-air/audio/pandora_audio.c`), 0020 = Air 1.7 (night mode in the ISP, the radio's channels) |
| `source/vrx/rootfs/` | changes to the VRX root file system |
| `source/vrx/npu/` | building the detection model |
| `source/vrx/translations/` | texts in all languages |
| `source/patcher/` | patcher (Go), UI, recipe tools |

License: GPL v3 like fpvOS. Detection model: YOLOv8n, AGPL-3.0. The NPU runtime belongs to Rockchip and is only downloaded by the patcher.

[↑ Back to contents](#contents)

## 18. Analog reception (experimental)

New in 2.0 on the VRX Pro, P1 HD VRX and P1 VRX Nano. On the P1 VRX Nano a tester has used it on the bench. There is no feedback yet from a real VRX Pro or P1 HD VRX.

- **Receiver:** the part that decodes the analog signal comes from [AnalogAscention](https://github.com/abdukir/AnalogAscention) by abdukir (PAL and NTSC, 5.8 GHz). kestrel-gnd loads a different firmware into the radio chip for it. Switching takes about 15 seconds without a picture.
- **Output:** the picture goes through the same output as the digital one, so HUD, menu and screen recording are the same.
- **CPU:** it runs at full clock while receiving. On leaving, the VRX puts the old values back, after a crash at the next start.
- **Reading the OSD (VRX Pro):** the flight controller's OSD has a fixed grid of 30 columns. The VRX finds the grid, recognises the font and reads the characters a few times a second. What it can't recognise for certain it leaves out.
- **Horizon (VRX Pro):** the VRX works out roll and pitch from the dots of the horizon bar. With default settings Betaflight's bar ends at 40° of roll and 20° of pitch. If it can't be read reliably, it stays in the picture.

[↑ Back to contents](#contents)
