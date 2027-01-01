#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""manifest_neu.py <AndroidManifest.xml, binär> <aus>: setzt für Platzhalter-Attribute die jüngeren ein, die
das android-23.jar noch nicht kennt. Prüft, dass jedes genau einmal vorkommt, und ordnet nach Nummern
(Android sucht sie so)."""
import struct, sys
NEU = {'fingerprintAuthDrawable': ('networkSecurityConfig', 0x01010527, 'application', None),
       'contextClickable': ('requestLegacyExternalStorage', 0x01010603, 'application', None),
       'scrollIndicators': ('foregroundServiceType', 0x01010599, 'service', 1)}  # dataSync
# alle Änderungen, auch density, colorMode und fontWeightAdjustment: Drehen lädt die Seite nie neu
CONFIG = 0x50007FF4
b = open(sys.argv[1], 'rb').read()
u16 = lambda o: struct.unpack_from('<H', b, o)[0]
u32 = lambda o: struct.unpack_from('<I', b, o)[0]
assert u16(0) == 3 and u32(4) == len(b)
chunks, o = [], 8
while o < len(b):
    chunks.append(b[o:o + u32(o + 4)]); o += u32(o + 4)
pool, ids = chunks[0], bytearray(chunks[1])
assert struct.unpack_from('<H', pool)[0] == 1 and struct.unpack_from('<H', ids)[0] == 0x180
_, hs, _, n, ns, fl, st, _ = struct.unpack_from('<HHIIIIII', pool)
assert ns == 0
def lesen(i):
    p = st + struct.unpack_from('<I', pool, hs + 4 * i)[0]
    if fl & 256:
        def l(p):
            return (((pool[p] & 127) << 8 | pool[p + 1]), p + 2) if pool[p] & 128 else (pool[p], p + 1)
        _, p = l(p); m, p = l(p)
        return pool[p:p + m].decode()
    m = struct.unpack_from('<H', pool, p)[0]; assert m < 0x8000
    return pool[p + 2:p + 2 + 2 * m].decode('utf-16le')
s = [lesen(i) for i in range(n)]
wo = {}
for alt, (neu, nr, *_ ) in NEU.items():
    assert s.count(alt) == 1, alt
    i = s.index(alt); wo[i] = alt
    assert i < (len(ids) - 8) // 4
    s[i] = neu; struct.pack_into('<I', ids, 8 + 4 * i, nr)
daten, off = b'', []
for x in s:
    off.append(len(daten)); daten += struct.pack('<H', len(x)) + x.encode('utf-16le') + b'\0\0'
daten += b'\0' * (-len(daten) % 4)
kopf = 28 + 4 * n
pool = struct.pack('<HHIIIIII', 1, 28, kopf + len(daten), n, 0, 0, kopf, 0) + struct.pack(f'<{n}I', *off) + daten
nummer = lambda i: struct.unpack_from('<I', ids, 8 + 4 * i)[0] if i < (len(ids) - 8) // 4 else 0
gesehen = []
for k, c in enumerate(chunks):
    if struct.unpack_from('<H', c)[0] != 0x102: continue
    c = bytearray(c); tag = s[struct.unpack_from('<I', c, 20)[0]]
    a0, az, an = struct.unpack_from('<HHH', c, 24)
    letzte = 0
    for j in range(an):
        p = 16 + a0 + j * az
        name = struct.unpack_from('<I', c, p + 4)[0]
        if name in wo:
            _, _, soll, wert = NEU[wo[name]]
            assert tag == soll, (tag, wo[name]); gesehen.append(name)
            if wert is not None:
                struct.pack_into('<I', c, p + 8, 0xffffffff)
                struct.pack_into('<HBBI', c, p + 12, 8, 0, 0x11, wert)
        if s[name] == 'configChanges':
            struct.pack_into('<I', c, p + 16, CONFIG); config = True
        if nummer(name):
            assert nummer(name) != letzte; letzte = nummer(name)
    # nach Nummern ordnen; Attribute ohne Nummer (package) bleiben am Ende
    r = [bytes(c[16 + a0 + j * az:16 + a0 + (j + 1) * az]) for j in range(an)]
    r.sort(key=lambda x: nummer(struct.unpack_from('<I', x, 4)[0]) or 1 << 40)
    c[16 + a0:16 + a0 + an * az] = b''.join(r)
    chunks[k] = bytes(c)
assert sorted(gesehen) == sorted(wo) and config
rest = pool + bytes(ids) + b''.join(chunks[2:])
open(sys.argv[2], 'wb').write(struct.pack('<HHI', 3, 8, 8 + len(rest)) + rest)
