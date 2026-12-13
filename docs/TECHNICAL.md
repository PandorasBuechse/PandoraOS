# PandoraOS – technical documentation

Covers PandoraOS 1.6 (VRX Pro), PandoraOS Air 1.6 (Ascent Lite+), Patcher 1.6.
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
10. [Settings and profiles](#10-settings-and-profiles)
11. [Patcher and recipe format](#11-patcher-and-recipe-format)
12. [Air unit brick protection](#12-air-unit-brick-protection)
13. [Logs and measurements](#13-logs-and-measurements)
14. [Source code](#14-source-code)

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

**Retries.** From the factory the air unit resends a lost video packet up to 100 times. At the edge of range the picture then arrives more than half a second late (measured about 600 ms). PandoraOS sets this to 3 (up to 1.5.2: 2). At the edge that gives about 25 ms, but now and then strips go missing, which the VRX repairs (see [Healing](#6-healing-missing-strips)).
- Setting: RADIO › Radio Retries: OFF (0, experimental), LOW (2), 3 (default, BALANCED), 6, 12, NORMAL (100). 3, 6 and 12 need Air 1.4.1 or later.
- The value is written to a copy of the radio configuration in the air unit's RAM and applies after the air unit's next power cycle.
- Safety net: if the air unit finds no VRX for 2 minutes with OFF, it goes back to 3. If the radio chip doesn't come up with the new value, the air unit starts with the original configuration.

**Link profiles** (`/lib/firmware/open8030.json`): when the radio lowers and raises the data rate (MCS).
- LOW LATENCY: a radio step with errors is locked for 2.5 s instead of 10 s, at most 15 s instead of 80 s. After a dip the picture is sharp again right away.
- RANGE (an added fourth profile): only lowers the rate after many errors, at most MCS 6. With good signal it still runs MCS 8 at 40 MHz.

**Bandwidth:** 40 / 20 / 10 MHz. Less bandwidth concentrates the transmit power, about +3 dB per halving, with less bitrate.

**Radio frame:** SHORT or STANDARD. STANDARD gives about +3 dB on the uplink and costs a few milliseconds.

**Bitrate:** The video bitrate is capped at 65 % of the measured link capacity so peaks don't get stuck in the radio.

[↑ Back to contents](#contents)

## 4. Air unit encoder (Hi3516CV610)

The VRX sends the air unit its own commands over the uplink. The air unit confirms them and reports temperature and transmit power (`thermal=`, `txdbm=` in the log).

| Command | Content |
|---|---|
| `0x4B` | base layer on/off |
| `0x4C` | encoder profile and heal speed |

**Intra refresh (heal speed):** Instead of full keyframes the encoder refreshes a few columns per frame with intra blocks. NORMAL 4, FAST 6, FASTEST 8 columns. With 8 a picture error is gone after about 16 frames instead of 32, at about 10 % more bitrate.

**Encoder profile:** STANDARD, DETAIL (finer block decisions on a good link) and RANGE (on a thin link the edge of the picture gets coarser instead of flat grey). These only live in the air unit's RAM; the VRX sends them again after every connect.

**Base layer:** An extra coarse 256×144 picture at about 2 % of the bitrate (150–1500 kbit/s, follows the main encoder). The VRX tests it as one of three repair options. On the hardware it arrives 20–30 ms after its frame, so it is rarely picked. The log shows the delay as `baselate=`.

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

**Smoothing:** The older frame is shown, the newer one a refresh later (10 ms at 100 Hz). Frames never shown drop to about 1 %. On average this costs about 3 ms. If the VRX falls behind for longer, it catches up after at most 250 ms by skipping a frame again. Off in the LATENCY profile.

Measured camera to screen, 720p100 with smoothing: median 27–31 ms.

[↑ Back to contents](#contents)

## 8. Object warning on the NPU

The RK3568 has an NPU that the Caddx firmware doesn't use. PandoraOS runs a detection model on it.

**Model:** YOLOv8n (Ultralytics, AGPL-3.0), 512×288 input, INT8-quantised for the RK3568. The network is cut before the detection head. The NPU returns the six convolution outputs (box and class for three scales). DFL decode and NMS run on the CPU (`app/npu_detect.cpp`). The model is built with [`source/vrx/npu/make_model.py`](../source/vrx/npu/make_model.py). The calibration set must contain people and cars, otherwise the quantiser clips the class outputs and every score comes out as 0.50.

**Runtime:** Rockchip's `librknnrt.so` 2.5.0, loaded with `dlopen`. It is not in the repo or the release. The patcher downloads it from Rockchip's GitHub (`airockchip/rknn-toolkit2`, v2.5.0) while patching, checks the SHA256 and writes it together with the model to `/usr/share/pandora/npu/`. Without internet the patcher writes PandoraOS without the object warning.

**Per frame:**
1. The decoder puts the finished frame in memory. kestrel-gnd passes it to the detection thread (`detect::offer`) without holding up the display.
2. The NV12 frame is scaled to 512×288 RGB (NHWC, uint8).
3. The NPU takes about 15 ms, about 25 ms with preparation. That gives about 18 frames per second.
4. Detections from 0.25 are decoded. A person is shown from 0.40, a vehicle from 0.30.
5. A frame only appears once the object was found in 2 of 3 frames in a row (overlap IoU ≥ 0.2), so false alarms don't flash up.
6. The HUD draws corner frames (orange person, yellow vehicle) and PERSON / VEHICLE at the top.

Picture latency doesn't change: measured 26–33 ms before and after.

**Search order:** first the 512×288 model, then a 320 one, each first in `npu/` on the card (`/media/dvr/npu`), then in `/usr/share/pandora/npu`. Your own model on the card takes priority, but a 512 model is always picked before a 320 one.

**Setting:** DISPLAY › Object Warning: OFF / PERSONS / ALL.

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
- **Menu:** DVR › Sound (ON / OFF, default ON). Takes effect with the next recording.

[↑ Back to contents](#contents)

## 10. Settings and profiles

All settings live in `/etc/kestrel/kestrel-gnd.yaml`. After every change the VRX writes a copy to `PandoraOS/settings-backup.yaml` on the card. After a fresh flash it restores it on first boot.

**Profiles** (RADIO › Profile) set several values at once:

| Profile | link profile, bandwidth, radio frame, encoder, heal speed, retries, smoothing, missing strips |
|---|---|
| LATENCY | as little delay as possible, no retries, no smoothing |
| BALANCED | default: 40 MHz, good bitrate, 3 retries, smoothing on |
| QUALITY | best picture close in |
| RANGE | RANGE link profile, less bitrate |
| CADDX ORIGINAL | like the stock firmware |
| CUSTOM | every value by hand |

The exact values per profile are in patch `0043-PandoraOS-1.5-test-1-RADIO-Profile…` and in the patcher's settings list (`settings-catalog.json`, inside the recipe).

[↑ Back to contents](#contents)

## 11. Patcher and recipe format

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

[↑ Back to contents](#contents)

## 12. Air unit brick protection

Before flashing the air unit, the patcher checks the image:
- file name and size against the table in the image header
- CRC32 from the header against the computed value
- all UBI blocks readable, UBIFS superblock present
- **space fixup flag set** (UBIFS built with `mkfs.ubifs -F`)

Without this flag the air unit can't set up its file system properly on first boot and won't start again. If it's missing, the patcher doesn't flash.

If an air unit doesn't start at all anymore, the patcher can create emergency rescue files. With them the file system can be rewritten over the chip's USB burn mode, without touching the bootloader or factory calibration. Details: [RETTUNG-AIRUNIT.md](RETTUNG-AIRUNIT.md) (German).

[↑ Back to contents](#contents)

## 13. Logs and measurements

The VRX writes a log to the SD card (`PandoraOS_…`). Useful lines:
- statistics with bitrate, lost strips, repairs with duration and motion, `base=` and `baselate=`
- healing: `(syncs a+b us, rows|whole)`, i.e. whether the partial cache sync is used
- recording: a summary of how often the screen changed its refresh rate
- object warning: every 30 s, in how many frames people and vehicles were found, with the best score, plus times for preparation and NPU
- sound: the air unit's sample rate, how many blocks arrived and went into the recording, how much silence was filled in

[↑ Back to contents](#contents)

## 14. Source code

| Folder | Content |
|---|---|
| `source/vrx/kestrel-gnd/` | patch series on kestrel-gnd (fpvOS), numbered, 0043–0047 = 1.5, 0048–0050 = 1.5.1, 0051 = 1.5.2, 0052 = 1.5.3, 0053 = 1.6 (sound) |
| `source/air/kestrel-air/` | patch series on kestrel-air, 0018 = Air 1.4.1, 0019 = Air 1.6 (sound, `pandora-air/audio/pandora_audio.c`) |
| `source/vrx/rootfs/` | changes to the VRX root file system |
| `source/vrx/npu/` | building the detection model |
| `source/vrx/translations/` | texts in all languages |
| `source/patcher/` | patcher (Go), UI, recipe tools |

License: GPL v3 like fpvOS. Detection model: YOLOv8n, AGPL-3.0. The NPU runtime belongs to Rockchip and is only downloaded by the patcher.

[↑ Back to contents](#contents)
