# Source for the Ascent Goggles (CX10)

In the build scripts `PANDORA_HOME` is the working folder, above `work/bau/`.

Part of the source folder of PandoraOS 2.1. The package for the goggles is at the release [v2.1](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.1); its complete source, the ground app included, is `PandoraOS-2.1-AscentGoggles-Source.tar.gz` there. Earlier test versions have run on two real pairs of goggles, with live video and flights, and an earlier test version also with analog. When 2.1 was released, 2.1 itself had only run in tests on a PC. The way back to Caddx has worked on one real pair. Nothing in here is a file of Caddx; the goggles' radio settings are taken from Caddx's own firmware on the user's PC.

| Folder | What | Applies to |
|---|---|---|
| `vrx/kestrel-gnd/` | the ground app, the same tree as for every other receiver: all 249 patches, 2.1 is the tree after 0248, 0249 adds only the copyright notice. The packer is `tools/p1/pack_cx10.py`, the radio firmware for analog (`f401-analog.img`) `tools/funk-analog-p1/`, built with `build.sh WORKDIR f401`. `kernel/ascent-goggles/build/goggles-2.1.sh` builds the program, `goggles-2.1-pack.sh` packs it | [gehee/kestrel-gnd](https://github.com/gehee/kestrel-gnd) at `73df162`, with `git am --keep-cr` |
| `patcher/` | the Windows patcher 2.1; the installer and the check program for the goggles are in it as binaries, `web/fpvos/assets/ar9311-updater/f401-v1` and `f401-check-v1`. The first is built with `kernel/ascent-goggles/build/updater.sh`, the second with `tools/fpvos-update/build-check-f401.sh BUSYBOX OUT` of the patched fpvOS tree; both come out byte for byte | |
| `fpvos/ascent-goggles/` | 13 patches to fpvOS: the board (from [fpvOS PR #63](https://github.com/gehee/fpvOS/pull/63) by devil120442-creator, with other output registers), its updater backend `backends/ascent-f401/`, the way back to Caddx, the check program `backends/ascent-f401/check/` | after the 3 patches in `fpvos/ascent-vrx/` |
| `kernel/ascent-goggles/` | Linux 6.18.36: two patches more than the Ascent VRX (`patches/3-ascent-goggles`), after `1-common` and `2-ascent-vrx`; the complete configuration; device tree; the modules outside Linux (`modules/`); the build scripts as used (`build/`) | `linux-6.18.36.tar.xz` |
| `open8030/ascent-goggles/ascent-f401.c` | the radio firmware's profile, copied to `profiles/`; `funk.sh` builds it with `-DAR_PINS_BEFORE_FACTORY`, since 2.0.1 also with `-DAR_FACTORY_OPTIONAL` (`build/goggles-e3.sh`) | [gehee/Open8030](https://github.com/gehee/Open8030) at `6efc12c` |

Left out: `br-external/board/ascent-f401/gm8827c-init.json`, a register table for the display's bridge chip that was read out of Caddx's program. Nothing here uses it: no driver is bound to the chip, and the kernel, the updater and the package are built without it. Also left out: `radio-pinmux.json`, a list of 29 pin numbers of the radio, for the same reason; only the board's texts mention it. Both are in [fpvOS PR #63](https://github.com/gehee/fpvOS/pull/63). The board's `README.md` still mentions them, and the board's test `tests/test_board401.py` reads the register table: without that file the test stops with `FileNotFoundError`. To run the test, take the file from the pull request.

## Kernel and rescue system

The kernel is built from source with Ubuntu's `aarch64-linux-gnu-gcc`: `build/kernel.sh vorbereiten`, `konf.py`, `kbau.sh`, `fertig.sh`. The build machine has no flex and bison: `kernel.sh` stops at `olddefconfig` there, and `konf.py` works out the configuration with Zephyr’s kconfiglib instead. That one doesn’t know the keyword `transitional`, and only the older `option modules`, so `kernel.sh` changes these lines in the Kconfig files. All kernel modules of the package are built with it. The paths in the scripts are those of the build machine.

- `modules/ar9311-radio`, `ar9311-temp`, `ar9311-ge2d`: fpvOS, folder `br-external/package/`
- `modules/mmc`: `dw_mci-artosyn.c` and `artosyn_gpio.c`, with the patches of fpvOS's package `ar9311-mmc` already in them
- `arlink.ko`: [gehee/ar_libre](https://github.com/gehee/ar_libre) at `aa94f45` (`ar_libre-aa94f45.tar.xz`) with `modules/ar_libre-patches`

The rescue system inside the kernel is the one of the Ascent VRX package with five files changed (`build/rettung.py`): the updater, its helper, two default files and the version. BusyBox 1.37.0 and Dropbear 2025.89 in it are those of fpvOS's public package, built from `busybox-1.37.0.tar.bz2`, `dropbear-2025.89.tar.bz2` and `buildroot-2025.11.3.tar.xz`.

The updater (`build/updater.sh`) also holds the BusyBox binary of fpvOS's package, for the installation from Caddx's firmware.

The archives named here are attached to the 1.12.5 Beta 2 release: <https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2>. Licences: `licenses/` of this source folder; kernel, modules and updater GPL-2.0(-or-later), radio firmware MIT, the rest GPL-3.0. PandoraOS's own files with a copyright notice: `licenses/NOTICE-PandoraOS.txt`.
