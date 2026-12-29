#!/bin/bash
# updater.sh ZIEL [fehler] - fpvos-update fuer die CX10 (backends/ascent-f401) aus bau/fpvos-cx10, wie fpvos-update.mk es baut: mit dem Bootstrap fuer das Original.
# fehler: eingebaute Fehler fuer die Gegenprobe des Pruefstands, nie ausliefern.
set -e; Z=/work/bau/cx10-naechste; N=/work/bau/fpvos-cx10-naechste/br-external/package/fpvos-update; T=$(mktemp -d); trap 'rm -rf $T' EXIT; cp -r $N/. $T/; cd $T
python3 - $T "${2:-heil}" <<'P'
import sys
T, f = sys.argv[1:]; B = T + '/backends/ascent-f401/'
F = {'heil': [],
 'fremder-baum': [('images.c', 'if (!strcmp((const char *)b + pos + i, expected))', 'if (1)')],
 'fremde-nummer': [('../../src/fpvos-bundle.h', 'fpvos_get_le32(h + 12) != fpvos_board.board_id', '0')],
 'alles-neu': [('nand.c', '__SCHREIBE_ALLES__', None)]}[f]
for d, a, c in F:
    s = open(B + d).read()
    if c is None: continue
    assert s.count(a) == 1, (d, a); open(B + d, 'w').write(s.replace(a, c))
P
C="aarch64-linux-gnu-gcc -mno-outline-atomics -O2 -Wall -Isrc"
python3 generate-profile.py backends/ascent-f401/profile.json profile.c
python3 embed-bootstrap.py /work/bau/avrx-arbeit/basis/work/bin/busybox backends/ascent-f401 res.c
$C -Dmain=fpvos_receiver_main -c src/receiver.c -o r.o; $C -Dmain=fpvos_verify_main -c src/verify.c -o v.o; $C -Dmain=fpvos_nand_main -c backends/ascent-f401/nand.c -o n.o
$C -static -o out src/main.c r.o v.o n.o profile.c res.c src/bootstrap-common.c backends/ascent-f401/{images,bootstrap}.c
aarch64-linux-gnu-strip --remove-section=.comment --remove-section=.note out; install -m755 out "$1"
