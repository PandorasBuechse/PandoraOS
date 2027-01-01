#!/bin/bash
# paket.sh - Ascent Goggles 2.1-g3: Laufzeit, Schriften, Paket, Vergleich mit g2. Programm aus arm.sh. Ergebnis: paket.txt
set -o pipefail; B=/work/bau; E=$B/rel21/teil2/gog; K=$B/rel21/teil2/kg; R=$B/goggles-r201; V=2.1; N=PandoraOS-$V-AscentGoggles; G1=$B/g3.Z5I6/paket/PandoraOS-2.1-g3-AscentGoggles.pandora-p1; cd $E; : > paket.txt
sag(){ echo "$*" | cut -c1-600 >> paket.txt; }; halt(){ sag "HALT $*"; exit 1; }
[ -x arm/kestrel-gnd ] && grep -q '^ARM rc 0, Stand [1-9][0-9]*, Label 1, Analog [1-9][0-9]*, Testzeile(0) 0, HDZero(0) [01], HDZero-o 0, dyn. Funkbibliothek 0' arm.txt || halt "ARM-Bau: $(head -1 arm.txt)"
hz=$(find arm -name "*.o" | grep -ci hdzero); hs=$(aarch64-linux-gnu-nm -C arm/kestrel-gnd | grep -ciE "hdzero_?receiver"); sag "HDZero-Objektdateien $hz, Symbole des HDZero-Empfaengers $hs (soll 0 und 0)"; [ "$hz$hs" = 00 ] || halt HDZero
[ -z "$(git -C $K status --porcelain)" ] || halt "Baum nicht sauber"
rm -rf rt aus paket; mkdir -p aus paket; cp -a $R/rt rt
# wie der P1 seit v21: cairo ohne X11 (runtime_list.py verlangt genau dieses), ohne die Bibliotheken dafuer, ohne DejaVuSans.ttf
rm rt/lib/{libX11.so.6,libXau.so.6,libXdmcp.so.6,libXext.so.6,libXrender.so.1,libxcb.so.1,libxcb-render.so.0,libxcb-shm.so.0,libbsd.so.0,libmd.so.0} rt/fonts/DejaVuSans.ttf || halt Laufzeit
cp -p $B/t17-bt/laeufe/2.0.2-t17/rt/lib/libcairo.so.2 rt/lib/ || halt cairo
sag "Laufzeit gegen die des P1 (2.0.2-t17), ohne Schriften: $(diff -rq -x fonts rt $B/t17-bt/laeufe/2.0.2-t17/rt | tr '\n' ';' | sed 's/^$/gleich/')"
{ python3 -I -B $K/tools/p1/fonts.py make $K /work/sysroot/usr/share/fonts/opentype/noto-cjk rt/fonts && python3 -I -B $K/tools/p1/fonts.py check $K rt/fonts; } > log/rt 2>&1; sag "Schriften rc $?"
l=$(grep -oE "PandoraOS-[0-9][^ ]*-Source\.tar\.gz" $E/fest/cx10-runtime-LICENSES.txt | sort -u); [ "$l" = PandoraOS-$V-AscentGoggles-Source.tar.gz ] || halt "Lizenzdatei nennt: $l"
export PANDORA_P1_ANALOG_IMG=$B/v21sperre-bau.HV9X/fertig/f401-analog.img PANDORA_LICENSES=$E/fest/cx10-runtime-LICENSES.txt PANDORA_AIR=$B/air-1.14-paket/kestrel-air CX10_PARTS=$R/teile CX10_RADIO=$R/teile/open8030.img:6efc12c99b81750f3dc48fb884157452ae91be36 CADDX_ZIP=/work/legal/Ascent_V18.21.10.zip
schwer $K/tools/p1/pack_gnd.sh arm/kestrel-gnd rt $B/avrx-arbeit/fpvos-ascent-vrx-2026.11.beta1.fwu $V aus cx10 > log/pack 2>&1; r=$?; sag "Packen rc $r: $(tail -2 log/pack | tr '\n' ' ')"; [ $r = 0 ] || exit 1
P=aus/$N.pandora-p1; [ -f $P ] || halt "kein $P"
for f in aus/* $G1; do sag "$(stat -c %s $f) $(sha256sum < $f | cut -c1-16) ${f##*/}"; done
g=$(python3 -I gleich.py $P $G1 2>&1); r=$?; sag "gegen g3 rc $r: $(echo $g)"; rc=$r
schwer python3 -I pruefe.py $P $G1 > log/pruefe 2>&1; r=$?; [ $r = 0 ] || rc=1; sag "Inhalt rc $r: $(grep -c '^ok' log/pruefe) ok, $(grep -c '^FEHLER' log/pruefe) Fehler"; grep -vE '^ok' log/pruefe | tail -8 | cut -c1-300 >> paket.txt
# ausgepackt gegen g3
python3 -I - $P $G1 tmp <<'PY' > log/manifest 2>&1
import sys,zipfile,json
for p,n in ((sys.argv[1],'neu'),(sys.argv[2],'g3')):
    z=zipfile.ZipFile(p); m=json.loads(z.read('manifest.json')); print('Manifest',n,m.get('device'),m.get('version'),[(x.get('path'),x.get('part')) for x in m.get('files',[])][:8])
    s=[i for i in z.namelist() if z.read(i)[:4]==b'hsqs']; open(f'{sys.argv[3]}/{n}.sq','wb').write(z.read(s[0]))
PY
sag "$(cut -c1-280 log/manifest)"
for n in g3 neu; do rm -rf tmp/$n; unsquashfs -q -n -d tmp/$n tmp/$n.sq > /dev/null 2>&1; done
sag "Laufzeit g3 -> 2.1: $(diff -rq --no-dereference tmp/g3 tmp/neu 2>&1 | sed 's#tmp/##g; s/^Files \(.*\) and .* differ/anders \1/' | tr '\n' ';')"
q="qemu-aarch64-static -cpu cortex-a53 tmp/neu/lib/ld-linux-aarch64.so.1 --library-path tmp/neu/lib tmp/neu/bin/kestrel-gnd"
sag "--version: $($q --version 2>&1 | head -2 | tr '\n' ' ')"
cmp tmp/neu/LICENSES.txt fest/cx10-runtime-LICENSES.txt && sag "Lizenz im Paket: $(grep -oE "PandoraOS-[0-9][^ ]*-Source\.tar\.gz" tmp/neu/LICENSES.txt | sort -u | tr "\n" " ")" || { rc=1; sag "FEHLER Lizenz im Paket"; }
cp $P paket/; sag "PAKET $([ $rc = 0 ] && echo GUT || echo MIT-FEHLERN)"; exit $rc
