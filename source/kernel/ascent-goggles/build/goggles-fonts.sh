#!/bin/bash
# rt.sh - Laufzeit wie p1-rt-b4, CJK-Schriften neu auf die Texte dieses Baums geschnitten (Tester-Test)
set -e; B=/work/bau; Z=$B/goggles-e8; K=$B/kg-goggles-e8; rm -rf $Z/rt; cp -a $B/p1-rt-b4 $Z/rt
python3 -I $K/tools/p1/fonts.py make $K /work/sysroot/usr/share/fonts/opentype/noto-cjk $Z/rt/fonts; python3 -I $K/tools/p1/fonts.py check $K $Z/rt/fonts | tail -2
ls -l $B/p1-rt-b4/fonts/Noto*.otf | awk '{print "alt",$5,$9}'
