#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""apk_packen.py <roh.apk> <aus.apk> <Name im Archiv>=<Datei> ...: legt Dateien in die APK (ersetzt gleichnamige)."""
import sys, zipfile
neu = dict(x.split('=', 1) for x in sys.argv[3:])
with zipfile.ZipFile(sys.argv[1]) as a, zipfile.ZipFile(sys.argv[2], 'w') as z:
    alles = [(i.filename, a.read(i), i.compress_type) for i in a.infolist() if i.filename not in neu]
    alles += [(n, open(d, 'rb').read(), zipfile.ZIP_DEFLATED) for n, d in neu.items()]
    for name, daten, art in sorted(alles):
        i = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0)); i.external_attr = 0o644 << 16
        i.compress_type = zipfile.ZIP_STORED if name == 'resources.arsc' else art
        z.writestr(i, daten, compresslevel=9 if i.compress_type else None)
