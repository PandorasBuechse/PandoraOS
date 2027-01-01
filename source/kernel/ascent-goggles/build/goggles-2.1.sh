#!/bin/bash
# arm.sh gog|p1 : ARM-Bau 2.1 fertige Version
R=/work/bau/rel21/teil2; n=$1; Q=$R/kg; cd $R/$n; H=f9c916e;
[ -z "$(git -C $Q status --porcelain)" ] || { echo "HALT Baum nicht sauber" > arm.txt; exit 1; }
rm -rf arm; X=; [ $n = gog ] && X="-DKESTREL_LISTEN=OFF"
cmake -C init/$n.cmake -DPANDORA_ANALOG=ON -DPANDORA_HDZERO=OFF $X -DPANDORA_TESTER_TEST= -DPANDORA_GUIDED_TEST=OFF -DPANDORA_VRX_AUSZUG=OFF -DPANDORA_LEVEL_TRIAL=OFF -S $Q -B arm > log/cmake 2>&1 && schwer make -C arm -j4 kestrel-gnd > log/make 2>&1; r=$?; strings -n 3 arm/kestrel-gnd > log/str
{ echo "ARM rc $r, Stand $(grep -c "g$H[0-9a-f]\{0,3\}\$" log/str), Label $(grep -cx -- 2.1 log/str), Analog $(grep -c 'analog: receiver ' log/str), Testzeile(0) $(grep -c 'tester test: steps' log/str), HDZero-Text $(grep -c 'HDZERO DID NOT START' log/str), HDZero-o $(find arm -name '*.o' | grep -ci hdzero), dyn. Funkbibliothek $(readelf -d arm/kestrel-gnd | grep -c ar8030) $(grep -m4 -E 'error:|undefined' log/make)"; grep -E '^(PANDORA_|KESTREL_(LISTEN|WIFI|BOARD|HAL)|AR8030_LIB)[A-Z_]*:' arm/CMakeCache.txt | grep -v SYSROOT | tr '\n' ' '; } > arm.txt
