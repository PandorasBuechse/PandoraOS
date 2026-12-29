#!/bin/bash
# kernel.sh [vorbereiten|bauen] - Kernel der Ascent Goggles CX10 aus dem Quelltext: linux-6.18.36 (bau/quellarchive), Patches aus bau/fpvos-cx10,
# Konfiguration des oeffentlichen Ascent-VRX-Kernels (avrx-arbeit/kconfig) plus board/ascent-f401/linux.fragment.
set -eu
Z=/work/bau/cx10-naechste; F=/work/bau/fpvos-cx10-naechste/br-external; L=$Z/linux-6.18.36; export ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- KBUILD_BUILD_USER=pandoraos KBUILD_BUILD_HOST=cx10 KBUILD_BUILD_TIMESTAMP='2026-12-25'
if [ "$1" = vorbereiten ]; then
  rm -rf $L; mkdir -p $Z; tar xJf ../quellarchive/linux-6.18.36.tar.xz -C $Z
  for d in common/ar9311 ascent-vrx ascent-f401; do for p in $F/board/$d/linux-patches/*.patch; do echo "== $d ${p##*/}"; patch -d $L -p1 -N -s -F2 < $p; done; done
  grep -rl --include='Kconfig*' transitional $L | xargs sed -i '/^[[:space:]]*transitional$/d'; sed -i 's/^\tmodules$/\toption modules/' $L/kernel/module/Kconfig  # kconfiglib (konf.py) kennt nur diese Schreibweise
fi
N=$F/package/fpvos-update; install -m644 $N/backends/ascent-f401/layout.h $L/drivers/mtd/parsers/fpvos_ar9311_layout.h; install -m644 $N/src/fpvos-bytes.h $N/src/ar9311-gpt.h $L/drivers/mtd/parsers/
cd $L; cp $Z/../avrx-arbeit/kconfig .config; scripts/kconfig/merge_config.sh -m .config $F/board/ascent-f401/linux.fragment >$Z/merge.log
scripts/config --enable EXPERT --enable GPIO_SYSFS --enable GPIO_SYSFS_LEGACY --disable DRM_LONTIUM_LT9611 --disable RTC_DRV_ARTOSYN --set-str INITRAMFS_SOURCE "$Z/rettung.cpio" --set-val INITRAMFS_ROOT_UID 0 --set-val INITRAMFS_ROOT_GID 0; make olddefconfig >/dev/null
if [ "$1" = bauen ]; then make -j4 Image modules; fi
