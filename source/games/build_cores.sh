#!/bin/sh
# Builds the two emulator cores as static archives, for one compiler pair.
#   build_cores.sh host|arm
set -e
W=/home/claude/work
case "$1" in
  host) CC=gcc; CXX=g++; AR=ar; OUT=$W/games/cores-host ;;
  arm)  CC=aarch64-linux-gnu-gcc; CXX=aarch64-linux-gnu-g++; AR=aarch64-linux-gnu-ar; OUT=$W/games/cores-arm ;;
esac
mkdir -p $OUT
cd $W/doom/QuickNES_Core
make clean >/dev/null 2>&1 || true
make -j3 platform=unix CC=$CC CXX=$CXX >/dev/null 2>&1
rm -f $OUT/libquicknes.a; $AR rcs $OUT/libquicknes.a $(find . -name '*.o')
cd $W/doom/gambatte-libretro
make -f Makefile.libretro clean >/dev/null 2>&1 || true
make -f Makefile.libretro -j3 platform=unix CC=$CC CXX=$CXX >/dev/null 2>&1
rm -f $OUT/libgambatte.a; $AR rcs $OUT/libgambatte.a $(find . -name '*.o')
ls -la $OUT
