#!/bin/bash
# kbau.sh - Kernel und Module der CX10 nach konf.py; ohne flex/bison (dtc des Systems, kein syncconfig, kein genksyms).
set -e; Z=/work/bau/cx10-naechste; cd $Z/linux-6.18.36; export KBUILD_BUILD_USER=pandoraos KBUILD_BUILD_HOST=cx10 KBUILD_BUILD_TIMESTAMP='2026-12-25'
sleep 1; touch include/config/auto.conf include/config/auto.conf.cmd include/generated/autoconf.h include/generated/rustc_cfg
make -j4 ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- DTC=/usr/bin/dtc ${@:-Image modules}
