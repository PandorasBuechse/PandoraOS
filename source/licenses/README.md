# Licences

PandoraOS is GPL v3, like fpvOS. Parts under other licences, and where that is written:

| Part | Licence | Written where | Text |
|---|---|---|---|
| kestrel-gnd, kestrel-air, fpvOS, the patcher | GPL-3.0 | `LICENSE` of each repository | `GPL-3.0.txt` |
| PandoraOS's own files with PandorasBuechse's copyright notice | GPL-3.0 with an additional attribution term, section 7(b) | the heads of the files, `NOTICE-PandoraOS.txt` of each tree | `GPL-3.0.txt`, `NOTICE-PandoraOS.txt` |
| Linux 6.18.36 in the packages for the Ascent VRX and the Ascent Goggles | GPL-2.0 (with the syscall note) | `COPYING` of Linux, checked by `kernel/ascent-vrx/linux.hash` | `GPL-2.0.txt` |
| Kernel modules of Linux 5.10.221 (Ascent Lite, Lite+, Nexus) | GPL-2.0 (with the syscall note) | `COPYING` of Linux; each module names its licence (`modinfo`) | `GPL-2.0.txt` |
| fpvos-update (the updater) and the rescue system | GPL-2.0-or-later | `package/fpvos-update/src/COPYING`, `fpvos-update.mk`, `fpvos-recovery.mk` of fpvOS | `GPL-2.0.txt` |
| BusyBox 1.37.0 in the rescue system and the air units | GPL-2.0 | `LICENSE` in `busybox-1.37.0.tar.bz2`, attached to the release | `GPL-2.0.txt` |
| Dropbear 2025.89 in the rescue system and the air units | MIT and others | `LICENSE` in `dropbear-2025.89.tar.bz2`, attached to the release | `dropbear-LICENSE.txt` |
| musl, linked into the updaters for the Ascent VRX and the Nexus, into BusyBox and Dropbear | MIT | its `COPYRIGHT` | `musl-COPYRIGHT.txt` |
| glibc 2.39 (Ubuntu 24.04), linked into the updater for the P1 AIO | LGPL-2.1-or-later | the package's `copyright` | `glibc-copyright.txt`, `LGPL-2.1.txt` |
| libfdt 1.7.0 (Ubuntu 24.04), linked into the updater for the P1 AIO | GPL-2.0-or-later or BSD-2-Clause | the package's `copyright` | `libfdt-copyright.txt` |
| ar_libre | GPL-2.0-or-later | `ar-libre.mk` of fpvOS, `NOTICE` in the packages | `GPL-2.0.txt` |
| Radio firmware `open8030.img`: Open8030, Zephyr 4.3.0, libgcc | MIT, Apache-2.0, GPL-3.0 with the GCC Runtime Library Exception 3.1; single files of Zephyr BSD-3-Clause, MIT, SHL-0.51 | `LICENSE` and `THIRD_PARTY.md` of Open8030, the files of Zephyr that are compiled in | `radio-firmware-LICENSES.txt` |
| glibc 2.39, libstdc++ and libgcc 14.2.0, cairo 1.18.0 and the other libraries of Ubuntu 24.04 in the packages for the P1 HD VRX, the VR04 HD, the Ascent VRX and the Ascent Goggles (in 2.1 cairo is built without X11, `tools/p1/cairo/` in the ground app's tree) | LGPL-2.1-or-later; GPL-3.0 with the GCC Runtime Library Exception 3.1; LGPL-2.1 or MPL-1.1; the others MIT, BSD and the like | each package's `copyright` | `p1-runtime-LICENSES.txt` |
| Analog receiver in kestrel-gnd (`analog/`, `third_party/analogascention/`) | GPL-3.0-or-later | the heads of the files, `third_party/analogascention/LICENSE` | `GPL-3.0.txt` |
| Radio client of the analog receiver (`third_party/ar_libre/`) | GPL-2.0-or-later | the heads of the files | `GPL-2.0.txt` |
| Characters of the analog OSD (`analog/osd_fonts.cpp`): fonts of [Betaflight Configurator](https://github.com/betaflight/betaflight-configurator) and [INAV Configurator](https://github.com/iNavFlight/inav-configurator) | GPL-3.0 | the two projects' repositories, the head of the file | `GPL-3.0.txt` |
| Radio firmware `analogascention-dmadiv.img`, `analogascention.img`: Open8030 with AnalogAscention's patches, both also with PandoraOS' `transmit-hold.patch` / `transmit-hold-standard.patch`, Zephyr 4.3.0, libgcc | GPL-3.0-or-later as a whole; the parts as for `open8030.img` | `open8030-analog/`, the heads of the files in the patches | `GPL-3.0.txt`, `radio-firmware-LICENSES.txt`, `vrx-pro-LICENSES.txt` |
| `wpa_supplicant` 2.11 by Jouni Malinen and contributors, with one change from Buildroot (`tools/vrx-pro/wpa_supplicant/` in the ground app's tree) | BSD-3-Clause | `README` in `archives/wpa_supplicant-2.11.tar.gz` | `wpa_supplicant-README.txt` |
| libnl 3.11.0, used by it, a shared library of fpvOS's image; its headers are used for the build | LGPL-2.1 | `COPYING` in `archives/libnl-3.11.0.tar.gz` | `LGPL-2.1.txt` |
| `pandora-wlan`, `wlan-dhcp`; the hotspot's script `fpvos-wifi` of fpvOS with our name | GPL-3.0 | the heads of the files, `tools/vrx-pro/rootfs/` in the ground app's tree, `vrx/rootfs/` | `GPL-3.0.txt` |
| Radio firmware `p1-analog.img` of the P1 HD VRX, P1 VRX Nano and VR04 HD, `f401-analog.img` of the Ascent Goggles: Open8030 with the six patches in `tools/funk-analog-p1/` (in the ground app's tree, `vrx/kestrel-gnd/`; the last one is the transmit hold), Zephyr 4.3.0, libgcc | GPL-3.0-or-later as a whole; the parts as for `open8030.img` | the heads of the files in the patches | `GPL-3.0.txt`, `radio-firmware-LICENSES.txt` |
| Games: PandoraOS Arcade (`arcade.c`), the frontend of the emulators (`retro_frontend.c`, `pandora_io.c`, `pandora_io.h`) and `gambatte/` | GPL-2.0-or-later | the head of each file | `GPL-2.0.txt` |
| Gambatte core at `c29be25`, without its `cc_resampler.c` and `cc_resampler.h` (GPL-3.0), which `games/gambatte/` takes the place of; `blipper.c` in it MIT | GPL-2.0, this version only | the heads of its files, `COPYING` | `GPL-2.0.txt`, `vrx-pro-LICENSES.txt` |
| QuickNES core at `26bb785` | GPL-2.0 as a whole, most files LGPL-2.1-or-later, `emu2413` a licence of its own | `LICENSE`, the heads of its files | `vrx-pro-LICENSES.txt` |
| Doom: doomgeneric at `e257a09`, Chocolate Doom at `a2dfd51`; Nuked OPL3 | GPL-2.0-or-later; LGPL-2.1-or-later | the heads of their files | `vrx-pro-LICENSES.txt` |
| B612, Barlow Condensed and DSEG7 Classic, drawn into the pictures of the cockpit HUD styles (`tools/cockpit/`) | SIL OFL 1.1 | the text beside each font | `cockpit-fonts-OFL.txt` |
| Freedoom 0.13.0 | BSD-3-Clause | its `COPYING` | `vrx-pro-LICENSES.txt` |
| NPU model `yolov8n-512x288-rk3568.rknn`, made from YOLOv8n by Ultralytics (`vrx/npu/`) | AGPL-3.0 | Ultralytics' repository; the licence is also written in `yolov8n.pt`, which is attached to the release | `vrx-pro-LICENSES.txt` |
| Libraries inside kestrel-gnd (`third_party/`) | MIT, BSD, CC0 and the like | beside each of them | `vrx-pro-LICENSES.txt` |
| Libraries inside the patcher | BSD, MIT, Apache-2.0; go-lzo GPL-2.0-or-later | the licence file of each module | `patcher/web/lizenzen.txt`, also linked at the bottom of the patcher's page |
| Headers of Rockchip's librga (`include/rga/`) | Apache-2.0 | `include/rga/COPYING` and each header | `librga-headers-Apache-2.0.txt` |

The archives of Zephyr, Open8030, wpa_supplicant and libnl (`archives/` in this table) are in `PandoraOS-2.1-Source.tar.gz` at the [release of 2.1](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.1); the Open8030 commit of `p1-analog.img` and `f401-analog.img` and the source of cairo are in `PandoraOS-2.1-P1-Source.tar.gz` and `PandoraOS-2.1-AscentGoggles-Source.tar.gz` there. The other source archives are attached to the release [1.12.5 Beta 2](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2). Names and SHA-256 of all of them: `SHA256SUMS` there; those for the kernel also in [`kernel/README.md`](../kernel/README.md).

Two files of Ubuntu's source package `gcc-14` have a `.` at the release where Ubuntu has a `~`, because GitHub does not keep a `~` in a file name. Their content is unchanged, and the `.dsc` still names the original file. Rename both before `dpkg-source -x`:

```
mv gcc-14_14.2.0-4ubuntu2.24.04.2.debian.tar.xz 'gcc-14_14.2.0-4ubuntu2~24.04.2.debian.tar.xz'
mv gcc-14_14.2.0-4ubuntu2.24.04.2.dsc 'gcc-14_14.2.0-4ubuntu2~24.04.2.dsc'
```

The `.dsc` files of Ubuntu's glibc also name `glibc_2.39.orig.tar.xz.asc` (833 bytes), the signature of the original archive. It is not attached; it lies beside the other files in Ubuntu's archive. Without it, unpack `glibc_2.39.orig.tar.xz` and the matching `.debian.tar.xz` inside it with `tar`.

## Not in PandoraOS's files

- **`librga.so.2`**, the library itself: PandoraOS does not pass it on. The patcher takes it out of the Caddx firmware the user downloads from Caddx. The licence above is that of the headers only; for this binary we have found no licence.
- **`bb_config_*.json`**, the radio settings of the makers: the same. In our files are only the values PandoraOS changes. We have found no licence for them. The packages for the P1 and the Ascent VRX do not hold them, they stay in fpvOS's public package.
- **fpvOS's image for the VRX Pro**, with the kernel, the device tree, the system's programs and libraries: the patcher downloads it from gehee's release 2026.11.beta1. See [`kernel/README.md`](../kernel/README.md#vrx-pro).
- **`librknnrt.so`**, Rockchip's NPU runtime: the patcher downloads it from Rockchip's repository.
