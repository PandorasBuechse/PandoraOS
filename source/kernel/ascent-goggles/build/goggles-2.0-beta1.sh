#!/bin/bash
# bau.sh - Paket 1.13-goggles-e8 : Funkfirmware wie e3, Programm (kg-goggles-e8), System (fpvos-goggles-e7). Kernel, Gerätebaum, Module, Updater unverändert aus cx10-naechste (Paket cx10n1)
set -eo pipefail; B=/work/bau; Z=$B/goggles-r200; K=$B/kg-goggles-e8; F=$B/fpvos-goggles-e7; V=2.0-beta1; cd $Z
[ -z "$(git -C $K status --porcelain)" ]; [ -z "$(git -C $F status --porcelain)" ]; hv=$(git -C $K rev-parse --short=7 HEAD)
cmp $B/goggles-e3/teile/open8030.img $B/goggles-e3/open8030.img; cp $B/goggles-e3/open8030.img open8030.img   # Funkfirmware: die von e3, byte fuer byte
rm -rf teile; cp -a $B/cx10-naechste/teile teile;
m=teile/lib/modules/6.18.36-fpvos-ar9311/updates/ar9311_temp.ko; [ -s $m ]; cp ar9311_temp.ko $m   # eigene Spannung: neues Modul (fpvos-goggles-e7), Kernel und Geraetebaum bleiben
 rm -rf teile/overlay; sed "s|fpvos-cx10-naechste|fpvos-goggles-e7|; s|sbin/ar9311-platform-check \$O/usr/sbin/|sbin/{ar9311-platform-check,radio-report} \$O/usr/sbin/|" $B/cx10-naechste/overlay.sh > overlay.sh; bash overlay.sh $Z/teile/overlay; ls teile/overlay/usr/sbin; cp open8030.img teile/
sed "s|1.12.6-beta1-cx10n1|$V|; s|/kg-cx10-naechste/|/kg-goggles-e8/|" $B/cx10-naechste/init.cmake > init.cmake
echo 'set(PANDORA_TESTER_TEST "goggles" CACHE STRING "")' >> init.cmake
cmake -C init.cmake -S $K -B arm > cmake.log 2>&1; make -C arm -j4 kestrel-gnd > make.log 2>&1 || { grep -m5 -A5 error make.log; exit 1; }
grep "warning:" make.log | grep -E "ar8030_link|osd|softgl|canvas" | head || true
strings arm/kestrel-gnd > s; grep -q "g$hv$" s; grep -qxF -- $V s; rm s
export PANDORA_LICENSES=$B/beta4-bt/p1-runtime-LICENSES.txt PANDORA_AIR=$B/air-1.14-paket/kestrel-air CX10_PARTS=$Z/teile CX10_RADIO=$Z/teile/open8030.img:6efc12c99b81750f3dc48fb884157452ae91be36 CADDX_ZIP=/work/legal/Ascent_V18.21.10.zip; mkdir -p paket
$K/tools/p1/pack_gnd.sh arm/kestrel-gnd $Z/rt $B/avrx-arbeit/fpvos-ascent-vrx-2026.11.beta1.fwu $V $Z/paket cx10
