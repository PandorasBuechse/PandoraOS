#!/bin/bash
# bauen.sh - Updater, Rettungssystem, Kernel, Module und Teile der CX10 neu (nach Aenderungen in bau/fpvos-cx10); die Funkfirmware bleibt
set -e; cd /work/bau/cx10-naechste; ./updater.sh $PWD/fpvos-update-cx10; python3 rettung.py rettung-vrx.cpio fpvos-update-cx10 rettung.cpio; ./kbau.sh Image modules > kbau.log 2>&1; ./fertig.sh > fertig.log 2>&1 || { tail -20 fertig.log; exit 1; }; ls -l teile
