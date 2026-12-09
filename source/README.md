# PandoraOS source code

PandoraOS is a set of changes on top of [fpvOS](https://github.com/gehee/fpvOS) by gehee. All of fpvOS's groundwork (Open8030, kestrel-gnd, kestrel-air, the build system) is theirs; this folder holds only what PandoraOS changes. Everything here is GPL v3, like fpvOS.

This is the complete source for **PandoraOS 1.3 (VRX Pro)**, **PandoraOS Air 1.1.6 (Ascent Lite+)** and **PandoraOS Patcher 1.1**. Each patch series starts from a public upstream commit and rebuilds the exact source tree of the release.

| Folder | What | Applies to |
|---|---|---|
| `vrx/kestrel-gnd/` | 22 patches, PandoraOS 1.0 to 1.3 (VRX Pro ground app) | [gehee/kestrel-gnd](https://github.com/gehee/kestrel-gnd) at `73df1622f8c342943a08a982b2f457bd351aca3a` |
| `vrx/rootfs/` | the only other changes to the VRX file system: Open8030 link profile config, MPP headers for the build sysroot | fpvOS root file system / sysroot |
| `vrx/translations/` | menu translations and the scripts that generate them | used by kestrel-gnd |
| `vrx/assets/`, `vrx/fonts/` | boot background, fonts with their licenses (SIL OFL) | |
| `air/kestrel-air/` | 11 patches, the Ascent Lite+ air app up to PandoraOS Air 1.1.6 | [gehee/kestrel-air](https://github.com/gehee/kestrel-air) at `3a84d7e` |
| `patcher/` | the Windows patcher, complete (Go + web UI; the air unit flasher code comes from [fpvOS_flasher](https://github.com/gehee/fpvOS_flasher)) | standalone |

## Rebuilding the source tree

```sh
git clone https://github.com/gehee/kestrel-gnd && cd kestrel-gnd
git checkout 73df1622f8c342943a08a982b2f457bd351aca3a
git am ../PandoraOS/source/vrx/kestrel-gnd/*.patch

git clone https://github.com/gehee/kestrel-air && cd kestrel-air
git checkout 3a84d7e
git am ../PandoraOS/source/air/kestrel-air/*.patch
```

One difference to the 1.3 tag: in patch 0022 the example GPS position in the screenshot test tool (`tools/test/hud_shot.cpp`) was replaced with a public landmark. The test tool is not part of the firmware.

## Upstreaming

Some of these changes could be useful in fpvOS itself (for example the low radio retransmissions, the missing-slice handling and the LOW LATENCY timing). If the fpvOS developers want any of them, they are welcome to take them, and I'm happy to turn them into pull requests.

---

**Deutsch:** Hier liegt der vollständige Quellcode von PandoraOS 1.3, PandoraOS Air 1.1.6 und dem Patcher 1.1 (GPL v3). Die Patches setzen auf öffentliche Stände von fpvOS (kestrel-gnd `73df162`, kestrel-air `3a84d7e`) auf und ergeben genau den Quellstand der Releases.
