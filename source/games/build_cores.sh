#!/bin/sh
# Builds the two emulator cores as static archives, for one compiler pair.
#   build_cores.sh host|arm        CORES_SRC: the folder with QuickNES_Core (26bb785) and gambatte-libretro (c29be25)
# Gambatte is built from a copy in which gambatte/cc_resampler.c and .h (ours, GPL v2 or later, they do nothing)
# take the place of its own two files of that name: those are GPL v3, the rest of the core is GPL v2 only.
set -e
G=$(cd "$(dirname "$0")" && pwd); S=${CORES_SRC:-$G/../doom}
case "$1" in
  host) P=; OUT=$G/cores-host ;;
  arm)  P=aarch64-linux-gnu-; OUT=$G/cores-arm ;;
  *) echo "build_cores.sh host|arm"; exit 2 ;;
esac
mkdir -p "$OUT"; T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp -r "$S/QuickNES_Core" "$T/q"; cd "$T/q"
make clean >/dev/null 2>&1 || true
make -j3 platform=unix GIT_VERSION='" 26bb785"' CC=${P}gcc CXX=${P}g++ >/dev/null 2>&1
rm -f "$OUT/libquicknes.a"; ${P}ar rcs "$OUT/libquicknes.a" $(find . -name '*.o')
cp -r "$S/gambatte-libretro" "$T/g"; cp "$G/gambatte/cc_resampler.c" "$G/gambatte/cc_resampler.h" "$T/g/libgambatte/libretro/"; cd "$T/g"
make -f Makefile.libretro clean >/dev/null 2>&1 || true
make -f Makefile.libretro -j3 platform=unix GIT_VERSION='" c29be25"' CC=${P}gcc CXX=${P}g++ >/dev/null 2>&1
rm -f "$OUT/libgambatte.a"; ${P}ar rcs "$OUT/libgambatte.a" $(find . -name '*.o')
ls -la "$OUT"
