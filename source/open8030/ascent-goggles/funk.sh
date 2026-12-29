#!/bin/bash
# funk.sh - Funkfirmware der Ascent Goggles bauen (Open8030 6efc12c, Profil ascent-f401.c aus diesem Ordner), dann das Paket
set -e; Z=$PANDORA_HOME/work/bau/cx10; cd $Z; cp ascent-f401.c open8030/profiles/; L=$HOME/zephyr-work/o8std/.local
(cd open8030; python3 ./open8030 image --profile profiles/ascent-f401.c --output $Z/teile/open8030.img --cflags=-DAR_PINS_BEFORE_FACTORY --zephyr $L/zephyr --toolchain $L/tools/zephyr-sdk-1.0.1/riscv64-zephyr-elf --python $L/zephyr-venv/bin/python > $Z/funk.log 2>&1) || { echo FUNK-FEHLER; tail -20 funk.log; exit 1; }
sha256sum teile/open8030.img; ./packen.sh "$@"
