#!/bin/bash
# neu.sh - Kernel (Kopie von bau/cx10 plus Patch 0050), Teile, Programm, PC-Tests, Paket fuer den Stand cx10-naechste
set -eo pipefail; B=/work/bau; Z=$B/cx10-naechste; F=$B/fpvos-cx10-naechste/br-external; K=$B/kg-cx10-naechste; V=1.12.6-beta1-cx10n1; cd $Z
[ -z "$(git -C $K status --porcelain)" ]; [ -z "$(git -C $F status --porcelain)" ]; hv=$(git -C $K rev-parse --short=7 HEAD)
if [ ! -d linux-6.18.36 ]; then cp -a $B/cx10/linux-6.18.36 linux.neu; patch -d linux.neu -p1 -N < $F/board/ascent-f401/linux-patches/0050-*.patch; mv linux.neu linux-6.18.36; fi
./kbau.sh Image modules > kbau.log 2>&1 || { grep -m5 -A5 "error" kbau.log; exit 1; }
grep -E "warning" kbau.log | head -5 || true
cp $B/cx10/teile/open8030.img open8030.img; ./fertig.sh > fertig.log 2>&1 || { tail -20 fertig.log; exit 1; }; cp open8030.img teile/
sed "s|1.13.0-cx10-1|$V|" $B/cx10/init.cmake | sed "s|/kg-cx10/|/kg-cx10-naechste/|" > init.cmake
cmake -C init.cmake -S $K -B arm > cmake.log 2>&1; make -C arm -j4 kestrel-gnd > make.log 2>&1 || { grep -m5 -A5 error make.log; exit 1; }
grep -E "warning:.*(ascent_panel|ar9311_screen|late_open)|(ascent_panel|ar9311_screen|late_open).*warning:" make.log || true
strings arm/kestrel-gnd > s; grep -q "g$hv$" s; grep -qx $V s; rm s
export PANDORA_LICENSES=$B/beta4-bt/p1-runtime-LICENSES.txt PANDORA_AIR=$B/air-1.14-paket/kestrel-air CX10_PARTS=$Z/teile CX10_RADIO=$Z/teile/open8030.img:$(git -C $B/cx10/open8030 rev-parse HEAD) CADDX_ZIP=/work/legal/Ascent_V18.21.10.zip; mkdir -p paket
$K/tools/p1/pack_gnd.sh arm/kestrel-gnd $B/p1-rt-b4 $B/avrx-arbeit/fpvos-ascent-vrx-2026.11.beta1.fwu $V $Z/paket cx10
cmake -S $K -B pc -DKESTREL_HAL=pc -DKESTREL_BOARD=pc -DKESTREL_TESTS=ON -DCMAKE_BUILD_TYPE=Release -DAR8030_LIB=$B/kg-naechste-bt/libar8030_client.so > pc.log 2>&1; make -C pc -j4 -k all > pc.make 2>&1 || grep -E "error:" pc.make
cd pc; ctest -j4 2>&1 | grep -A9 "tests passed" || true
