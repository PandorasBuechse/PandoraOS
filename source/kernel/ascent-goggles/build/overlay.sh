#!/bin/bash
# overlay.sh ZIEL - geaenderte Dateien des Systems (tools/p1/pack_cx10.py: PARTS/overlay) aus bau/fpvos-cx10
set -e; X=/work/bau/fpvos-cx10-naechste/br-external; S=$X/board/ascent-f401/rootfs-overlay; O=$1; mkdir -p $O/etc/{init.d,default} $O/usr/{sbin,libexec}
cp $S/etc/inittab $O/etc/; install -m755 $S/etc/init.d/S45ascent-f401-panel $O/etc/init.d/; cp $S/etc/default/{ar9311-usb,kestrel-state} $O/etc/default/; install -m755 $S/usr/sbin/ar9311-platform-check $O/usr/sbin/
install -m755 $X/package/fpvos-update/backends/ascent-f401/update-helper $O/usr/libexec/fpvos-update-backend
python3 - $X/package/fpvos-usb/0002-boards-ascent-f401.patch $O/etc/default/fpvos-usb <<'P'
import sys,re
t=open(sys.argv[1]).read(); b=[x for x in re.split(r'(?=^diff --git)',t,flags=re.M) if 'fpvos-usb.conf' in x.split('\n')[0]][0]
open(sys.argv[2],'w').write(''.join(l[1:]+'\n' for l in b.split('\n') if l.startswith('+') and not l.startswith('+++')))
P
echo fpvos-ascent-f401 > $O/etc/hostname; printf '127.0.0.1\tlocalhost\n127.0.1.1\tfpvos-ascent-f401\n' > $O/etc/hosts; echo "fpvOS Ascent Goggles CX10" > $O/etc/issue
