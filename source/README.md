# PandoraOS source code

PandoraOS is a set of changes on top of [fpvOS](https://github.com/gehee/fpvOS) by gehee. All of fpvOS's groundwork (Open8030, kestrel-gnd, kestrel-air, the build system) is theirs; this folder holds only what PandoraOS changes. Everything here is GPL v3, like fpvOS.

This is the complete source for **PandoraOS 1.10 (VRX Pro)**, **PandoraOS Air 1.9 (Ascent Lite+)** and **PandoraOS Patcher 1.10**. Each patch series starts from a public upstream commit and rebuilds the exact source tree of the release.

| Folder | What | Applies to |
|---|---|---|
| `vrx/kestrel-gnd/` | 60 patches, PandoraOS 1.0 to 1.10 (VRX Pro ground app; 0023–0042 are 1.4, including the REPAIR pipeline `base/band_repair.cpp` and the test harnesses under `tools/`; 0043–0052 are 1.5 to 1.5.3; 0053 is 1.6, sound in the DVR: `dvr/audio_track.cpp`; 0054 is 1.7: the radio as a remote `base/rc_control.hpp` with `tools/test/rc_control_test.cpp`, HUD temperatures and VRX battery per cell; 0055 is 1.7.1: the phone page `web/webstream.cpp`, `web/page_i18n.inc`, `base/web_link.hpp`, and the live view fix in `display/screen_tap.cpp`. 0055 also carries the uplink probe `radio/ar8030_link_probe.cpp`, an experiment for later; its menu row is only built with `-DPANDORA_UPLINK_TEST`, so a release never runs it; 0056 is 1.7.2: Camera Sync `display/display_lock.cpp`, `display/cam_step.hpp`, `base/cam_sync.hpp` with the host tests `tools/test/cam_sync_test.cpp` and `tools/test/display_lock_sim.cpp`, Smoothing's short catch-up in `display/renderer.cpp`. 0056 also carries work for 1.8 that the 1.7.2 build leaves out: the games (`app/game_runner.cpp`, `hud/osd_games.cpp`; their menu row is not built with `-DPANDORA_NO_GAMES`), the standard Ascent VRX build (`-DKESTREL_SOFT_HUD=ON`, `render/softgl.cpp`, `app/pandora_ascent_main.cpp`) and the latency test (`app/lat_test.cpp`, only with `-DPANDORA_LAT_TEST`); 0057 is 1.7.3: the camera sharpness the patcher chose, sent once to the air unit (`cam_sharp_apply` in `radio/settings.hpp`, `radio/ar8030_link_air.cpp`); 0058 is 1.8: the HUD styles `hud/hud_styles.cpp`, the colour effects `hud/hud_fx.cpp`, the faces for them in `render/text_cache.cpp`, course over ground and climb rate from the flight controller in `msp/msp_telem.cpp`; 0059 is 1.9: the trick counter `motion/tricks.cpp`, each style's trick look in `hud/hud_styles.cpp`, the Signal Compass, the crash assistant and the highscore page in `hud/osd_assist.cpp`, the air update over the link in `base/assist.cpp` and `radio/ar8030_link_assist.cpp`, Betaflight's own menu kept shut in `base/fc_stick_lock.hpp` (host test `tools/test/fc_stick_lock_test.cpp`), the start screen in 3D in `hud/hud_boot.cpp`; 0060 is 1.10: the voice prompts `hal/hdmi_beep.cpp` (the prompts are made by `vrx/voice/`), the highlight clips `dvr/highlights.cpp`, WHY WON'T IT ARM? in `hud/hud_pandora.cpp`, a stuck button ignored in `bsp/vrx_buttons.hpp` and `platform/panel_logic.hpp` (host test `tools/test/ascent_panel_test.cpp`)) | [gehee/kestrel-gnd](https://github.com/gehee/kestrel-gnd) at `73df1622f8c342943a08a982b2f457bd351aca3a` |
| `vrx/rootfs/` | the only other changes to the VRX file system: Open8030 link profile config, MPP headers for the build sysroot | fpvOS root file system / sysroot |
| `vrx/translations/` | menu translations and the scripts that generate them | used by kestrel-gnd |
| `vrx/voice/` | the scripts that make the voice prompts with Piper (the WAV files in `/usr/share/pandora/voice/` of the image); voices Thorsten (German, CC0) and LJ Speech (English, public domain) | |
| `vrx/assets/`, `vrx/fonts/` | boot background, fonts with their licenses (SIL OFL) | |
| `air/kestrel-air/` | 23 patches, the Ascent Lite+ air app up to PandoraOS Air 1.9; Air 1.8 was the tree of Air 1.7.3 with a new version (0012–0017: base layer, encoder profile, heal speed; 0018: radio retries 3, 6 and 12; 0019: sound, `src/audio/` and the microphone capture `pandora-air/audio/pandora_audio.c`, built as `pandora-audio.so` with `make pandora-audio.so`; 0020: Night Mode noise reduction in the ISP `src/camera/image.c`, the radio's channels for the VRX `src/unit/fcpoll.c`; 0021: Camera Sync, `KA_CMD_CAM_TRIM` (0x4E) in `src/camera/pipeline.c`; 0022: the video's cap 25 Mbit/s instead of 20, `src/radio/radio.c`; 0023: Air 1.9, the air update over the link `src/ground/ota.c` with `pandora-air/run-kestrel-air.sh` and `tests/ota/`, the black box `src/unit/blackbox.c`, the gyro 28 times a second in `src/unit/fcpoll.c`, `KA_CMD_FC_MSP` for Betaflight's stick lock) | [gehee/kestrel-air](https://github.com/gehee/kestrel-air) at `3a84d7e` |
| `patcher/` | the Windows patcher 1.10, complete (`tools/build_recipe.py` builds a `.pandora` recipe from an image, `tools/add_preset.py` embeds the settings catalogue) (Go + web UI; the air unit flasher code and the standard Ascent VRX updater under `web/fpvos/assets/` come from [fpvOS_flasher](https://github.com/gehee/fpvOS_flasher); the Ascent VRX card is greyed out in 1.10 - a testers' build opens it with `-ldflags "-X main.testerBuild=1"`) | standalone |

## Rebuilding the source tree

```sh
git clone https://github.com/gehee/kestrel-gnd && cd kestrel-gnd
git checkout 73df1622f8c342943a08a982b2f457bd351aca3a
git am ../PandoraOS/source/vrx/kestrel-gnd/*.patch

git clone https://github.com/gehee/kestrel-air && cd kestrel-air
git checkout 3a84d7e
git am ../PandoraOS/source/air/kestrel-air/*.patch
```

The 1.10 tree is reached by applying all patches; the VRX binary is built with `-DKESTREL_GND_VERSION_LABEL=1.10 -DCMAKE_CXX_FLAGS=-DPANDORA_NO_GAMES`, the air app (unchanged since Air 1.9) with `KA_VERSION=pandora-1.9`. Since 1.10 the VRX image also carries the voice prompts in `/usr/share/pandora/voice/` (`vrx/voice/`). Since 1.9 the VRX image also carries that air app in `/usr/share/pandora/air-ota/` (with `kestrel-air.version`), for the air update over the link. Since 1.8 the VRX image also carries four unmodified fonts from Google Fonts (SIL OFL 1.1, licences in `vrx/fonts/`): VT323 (Peter Hull), Press Start 2P (CodeMan38), Bangers (Vernon Adams) and Black Ops One (James Grieshaber, Eben Sorkin), in `/usr/share/fonts/truetype/pandora/`. One difference to the 1.3 tag: in patch 0022 the example GPS position in the screenshot test tool (`tools/test/hud_shot.cpp`) was replaced with a public landmark. The test tool is not part of the firmware.

## Upstreaming

Some of these changes could be useful in fpvOS itself (for example the low radio retransmissions, the missing-slice handling and the LOW LATENCY timing). If the fpvOS developers want any of them, they are welcome to take them, and I'm happy to turn them into pull requests.

---

**Deutsch:** Hier liegt der vollständige Quellcode von PandoraOS 1.10, PandoraOS Air 1.9 und dem Patcher 1.10 (GPL v3). Die Patches setzen auf öffentliche Stände von fpvOS (kestrel-gnd `73df162`, kestrel-air `3a84d7e`) auf und ergeben genau den Quellstand der Releases.
