# Linux in PandoraOS

The Ascent VRX package carries a whole kernel (below). The images for the Ascent Lite and Lite+ and the Nexus carry single kernel modules ([further down](#kernel-modules-in-the-other-packages)). The package for the VRX Pro carries no kernel from 1.12.5 Beta 2 on ([last part](#vrx-pro)).

# The kernel in the Ascent VRX package

The package for the Ascent VRX (without Pro) carries a kernel: **Linux 6.18.36 for the Artosyn AR9311**, licence GPL-2.0 (text: [`../licenses/GPL-2.0.txt`](../licenses/GPL-2.0.txt)). It is the kernel fpvOS built for its release 2026.11.beta1 (commit `1cdb3ac`). PandoraOS changes one file in it: the updater `/usr/sbin/fpvos-update` in the rescue system that is part of the kernel image. Linux itself is not changed by PandoraOS.

| File | What |
|---|---|
| `ascent-vrx/patches/` | fpvOS's 47 patches to Linux 6.18.36; first `1-common`, then `2-ascent-vrx`, each folder in the order of the file names (`LC_ALL=C`). All 47 apply to `linux-6.18.36.tar.xz` with `patch -p1` |
| `ascent-vrx/linux-6.18.36.config` | the complete configuration, read out of the kernel as shipped |
| `ascent-vrx/dts/` | the device tree of the Ascent VRX |
| `ascent-vrx/linux.hash` | SHA-256 of the kernel source and of its licence files |
| `fpvos-2026.11.beta1-pandora.tar.xz` | fpvOS at `1cdb3ac` with the updater of PandoraOS already in it (the three patches in `../fpvos/ascent-vrx/`): the Buildroot configuration, the rescue system, the updater, the scripts that build and pack. Left out: pictures and films, the radio settings `radio.json` of three boards, the file system overlay of the VRX Pro, and `linux-5.10.198-stock.config`. The kernel for the Ascent VRX needs none of them |

## The source archives

These files are attached to the release of 1.12.6, unchanged as their makers publish them: <https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.6>, and also to [1.12.5 Beta 2](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2)

| File | What it is for | From | SHA-256 |
|---|---|---|---|
| `linux-6.18.36.tar.xz` | the kernel of the Ascent VRX package | <https://cdn.kernel.org/pub/linux/kernel/v6.x/> | `fbab86c9f471c81075b280cca30bd85d790c060063a1245859b6344b07c9c44e` |
| `buildroot-2025.11.3.tar.xz` | compiler, build system, BusyBox's configuration and patches (commit `ffbffaea9f3fa08a5bdbad772441ee8e0e506401`) | <https://buildroot.org/downloads/> | `de145eae6b7757504ce39f3e3d3626a2e7379a8acbf1077f1d5a911a56831860` |
| `busybox-1.37.0.tar.bz2` | BusyBox (GPL-2.0) in the rescue system and in the other images | <https://busybox.net/downloads/> | `3311dff32e746499f4df0d5df04d7eb396382d7e108bb9250e7b519b837043a4` |
| `dropbear-2025.89.tar.bz2` | Dropbear in the rescue system and in the other images | <https://matt.ucc.asn.au/dropbear/releases/> | `0d1f7ca711cfc336dc8a85e672cab9cfd8223a02fe2da0a4a7aeb58c9e113634` |
| `linux-5.10.221.tar.xz` | the kernel modules of the Ascent Lite, Lite+ and the Nexus | <https://cdn.kernel.org/pub/linux/kernel/v5.x/> | `da1dd47febac4f7856654038a47703666da3afba348b8e96e39584e0972e2725` |

## Building it from source

On Linux, with Buildroot's usual host packages (`docs/BUILD.md` in the archive), about 30 GB of free disk:

```sh
tar xf fpvos-2026.11.beta1-pandora.tar.xz && cd fpvos
mkdir -p buildroot && tar xf ../buildroot-2025.11.3.tar.xz -C buildroot --strip-components=1
for f in linux-6.18.36.tar.xz busybox-1.37.0.tar.bz2 dropbear-2025.89.tar.bz2; do
  mkdir -p buildroot/dl/${f%%-*} && cp ../$f buildroot/dl/${f%%-*}/      # else Buildroot downloads them
done
./build.sh ascent-vrx kernel       # compiler, BusyBox, Dropbear, updater, rescue system, Linux
cd output/ascent-vrx/images
../host/bin/lz4 -f -9 -B7 -BI Image Image.lz4
../host/bin/mkimage -A arm64 -O linux -T kernel -C lz4 -a 0x20200000 -e 0x20200000 \
    -n 'fpvOS AR9311' -d Image.lz4 kernel.uImage
python3 ../../../boot/mkar9311img.py kernel.uImage kernel.img
```

(The host tools `lz4` and `mkimage` come from Buildroot: `make -C output/ascent-vrx host-lz4 host-uboot-tools`.) `kernel.img` is what the package holds as `parts/0`. A build of your own is not the same byte for byte, it holds the time and place of the build.

Without Buildroot, for a look at the kernel alone: unpack Linux, apply the patches in the order above, copy `linux-6.18.36.config` to `.config`, copy `layout.h`, `fpvos-bytes.h` and `ar9311-gpt.h` from the archive's `br-external/package/fpvos-update/` as `br-external/external.mk` does (`ASCENT_VRX_LAYOUT_KERNEL_HEADER`), and set `CONFIG_INITRAMFS_SOURCE` to a rescue system of your own or to nothing.

## How the shipped file was made

Byte for byte, from the public fpvOS package `fpvos-ascent-vrx-2026.11.beta1.fwu` (SHA-256 `f2cb51ca5ef009e45c9d11e56976995cb004ab5d9be1e8ddb2e6eac6f52b70ae`):

```sh
# the updater, with zig 0.17.1 (pip: ziglang) as the compiler; BUSYBOX is /bin/busybox of that package
tools/fpvos-update/build-zig.sh BUSYBOX fpvos-update      # sha256 b8e20a90222c736f...
# put into the rescue system of the kernel; tools/p1/ of the VRX source (patch 0204)
python3 tools/p1/kernel_avrx.py fpvos-ascent-vrx-2026.11.beta1.fwu fpvos-update kernel.img
# sha256 aa5992fa5568f1cf0ffc580f612e7861343ea641eb7497ee5d90c5845913bb63
```

# Kernel modules in the other packages

## Ascent Lite, Lite+ and Nexus: Linux 5.10.221

| Module | Source |
|---|---|
| `usb_f_fs.ko`, `usb_f_ncm.ko` (`/usrdata/fpv/air/usb/`) | `drivers/usb/gadget/function/` of Linux 5.10.221 (`f_fs.c`, `f_ncm.c`), built by fpvOS's package `br-external/package/ascent-lite-ffs` |
| `arlink.ko` (`/usrdata/fpv/air/`) | [gehee/ar_libre](https://github.com/gehee/ar_libre) at `aa94f45394cc76be5fa2955f51bd003a532ac60c`, folder `driver`, unmodified |

All of it is in `fpvos-2026.11.beta1-pandora.tar.xz`: the configuration (`br-external/board/ascent-lite/linux.defconfig` and `linux.fragment`), fpvOS's one patch (`linux-patches/`), the device tree and `br-external/configs/ascentlite_defconfig`, which names the kernel archive. The kernel itself stays Caddx's; PandoraOS does not pass it on. The modules are the same files in Air 1.13 and Air 1.14.

# VRX Pro

The package `PandoraOS-…-VRXPro.pandora` holds no kernel, no device tree and none of the system's programs and libraries. The patcher takes them out of fpvOS's public image, which it downloads from gehee:

| | |
|---|---|
| File | `fpvos-ascent-vrxpro-2026.11.beta1.img.xz`, 65,599,140 bytes |
| From | <https://github.com/gehee/fpvOS/releases/tag/2026.11.beta1> |
| SHA-256 | `3f3f3ec6ec00d0480cb02c93ceb8cf07bd36ecf0bf0aaf0f751debe07a2557f5` |

PandoraOS does not change the kernel (Linux 6.12.69, Rockchip's tree) or the device tree. The tool that makes the package (`patcher/tools/build_recipe.py`) stops when anything of that image would lie in the package itself.

The package of **1.12.5 Beta 1** still holds that kernel and those programs.

# SteadyDigital, Draco, VR04 HD and VR04 HD Pro

Their packages (`.pandora-p1`) hold no kernel, no device tree and no updater, only what PandoraOS puts in their place: the ground app with its libraries, and the tables of the file system that go with it. The patcher takes everything else, unchanged, out of fpvOS's public package, which it downloads from gehee:

| Device | File | SHA-256 | From |
|---|---|---|---|
| Skyzone SteadyDigital | `fpvos-steadydigital-2026.12.beta1.fwu` | `1e63c4c690cf51c46fe6a8f776e012d1ffde0051c96f5363201c94ffd601ed64` | <https://github.com/gehee/fpvOS/releases/tag/2026.12.beta1> |
| HGLRC Draco VRX | `fpvos-draco-2026.12.beta1.fwu` | `97336ca3a43fd931f0339f3ee68235170d46420df3de32a9528e5a094caf14bb` | the same |
| BETAFPV VR04 HD Pro | `fpvos-vr04-hd-pro-2026.12.beta1.fwu` | `58681cb2ddb01a0b81d8719eaad9e108d7e5107ef67d85ebdba9178149ba4ad2` | the same |
| BETAFPV VR04 HD | `fpvos-vr04-hd-2026.11.beta1.fwu` | `e86218aa3b78eb73ae36605e11657fb9b20bbf947b6faf78d159a9dd153ff164` | <https://github.com/gehee/fpvOS/releases/tag/2026.11.beta1> |

The source of what is in them: fpvOS at `9dc766d` (2026.12.beta1) and `1cdb3ac` (2026.11.beta1), with Linux 6.18.36 and Buildroot 2025.11.3 (`ffbffae`) for all four. Those two archives are the ones in the table above. fpvOS at `9dc766d` is here as `fpvos-2026.12.beta1-9dc766d.tar.xz`, its radio firmware as `open8030-82d8018.tar.xz`. For the VR04 HD Pro the patcher makes a second, small package on the user's PC, out of the kernel and the device tree of that same file and an empty system (`tools/p1/pack_pro.py`).
