#!/bin/bash
# bau.sh - Paket 1.13-goggles-e3: Funkfirmware mit AR_FACTORY_OPTIONAL, Programm (kg-goggles-e3), System (fpvos-goggles-e3). Kernel, Gerätebaum, Module, Updater unverändert aus cx10-naechste (Paket cx10n1)
set -eo pipefail; B=/work/bau; Z=$B/goggles-e3; K=$B/kg-goggles-e3; F=$B/fpvos-goggles-e3; V=1.13-goggles-e3; cd $Z
[ -z "$(git -C $K status --porcelain)" ]; [ -z "$(git -C $F status --porcelain)" ]; hv=$(git -C $K rev-parse --short=7 HEAD)
if [ ! -s open8030.img ]; then
  rm -rf open8030; git clone -q --shared $B/cx10/open8030 open8030; git -C open8030 checkout -q 6efc12c99b81750f3dc48fb884157452ae91be36; cp $B/cx10/ascent-f401.c open8030/profiles/; L=/work/zephyr-work/o8std/.local
  for n in alt neu; do f=-DAR_PINS_BEFORE_FACTORY; [ $n = alt ] || f="$f -DAR_FACTORY_OPTIONAL"
    (cd open8030; python3 ./open8030 image --profile profiles/ascent-f401.c --output $Z/funk-$n.img --build-dir $Z/funk-$n --cflags="$f" --zephyr $L/zephyr --toolchain $L/tools/zephyr-sdk-1.0.1/riscv64-zephyr-elf --python $L/zephyr-venv/bin/python > $Z/funk-$n.log 2>&1) || { echo FUNK-FEHLER $n; tail -20 funk-$n.log; exit 1; }; done
  cmp funk-alt.img $B/cx10-naechste/teile/open8030.img && echo "Funkfirmware mit den alten Schaltern: bytegleich mit der in e2"; cp funk-neu.img open8030.img
fi
rm -rf teile; cp -a $B/cx10-naechste/teile teile; rm -rf teile/overlay; sed "s|fpvos-cx10-naechste|fpvos-goggles-e3|; s|sbin/ar9311-platform-check \$O/usr/sbin/|sbin/{ar9311-platform-check,radio-report} \$O/usr/sbin/|" $B/cx10-naechste/overlay.sh > overlay.sh; bash overlay.sh $Z/teile/overlay; ls teile/overlay/usr/sbin; cp open8030.img teile/
sed "s|1.12.6-beta1-cx10n1|$V|; s|/kg-cx10-naechste/|/kg-goggles-e3/|" $B/cx10-naechste/init.cmake > init.cmake
cmake -C init.cmake -S $K -B arm > cmake.log 2>&1; make -C arm -j4 kestrel-gnd > make.log 2>&1 || { grep -m5 -A5 error make.log; exit 1; }
grep "warning:" make.log | grep -E "ar8030_link|osd|softgl|canvas" | head || true
strings arm/kestrel-gnd > s; grep -q "g$hv$" s; grep -qx $V s; rm s
export PANDORA_LICENSES=$B/beta4-bt/p1-runtime-LICENSES.txt PANDORA_AIR=$B/air-1.14-paket/kestrel-air CX10_PARTS=$Z/teile CX10_RADIO=$Z/teile/open8030.img:6efc12c99b81750f3dc48fb884157452ae91be36 CADDX_ZIP=/work/legal/Ascent_V18.21.10.zip; mkdir -p paket
$K/tools/p1/pack_gnd.sh arm/kestrel-gnd $B/p1-rt-b4 $B/avrx-arbeit/fpvos-ascent-vrx-2026.11.beta1.fwu $V $Z/paket cx10
