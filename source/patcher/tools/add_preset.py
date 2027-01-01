#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""Add the settings preset to a VRX recipe (Patcher 1.3, PandoraOS 1.4+):
where the image holds /etc/kestrel/kestrel-gnd.yaml (make_yaml.py's padded
file), the text that always comes first, and the catalogue the patcher shows.
  add_preset.py RECIPE.pandora IMAGE.img ROOTFS_OFFSET CATALOG.json
IMAGE.img is the finished image the recipe builds; the yaml's blocks are read
with debugfs from its rootfs partition (ROOTFS_OFFSET: the partition's first
byte, 163840*512 for the VRX Pro SD image).
"""
import json, os, struct, subprocess, sys, tempfile
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from make_yaml import BASE, SIZE, compose

recipe, img, off, catalog = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
cat = json.load(open(catalog))
# the partition, for debugfs (it takes no offset)
with tempfile.NamedTemporaryFile(suffix='.ext4', delete=False) as t:
    with open(img, 'rb') as f:
        f.seek(off)
        while True:
            b = f.read(1 << 24)
            if not b: break
            t.write(b)
    part = t.name
try:
    bs = int([l for l in subprocess.run(['dumpe2fs', '-h', part], capture_output=True, text=True).stdout.splitlines()
              if l.startswith('Block size:')][0].split()[-1])
    out = subprocess.run(['debugfs', '-R', 'blocks /etc/kestrel/kestrel-gnd.yaml', part], capture_output=True, text=True).stdout
    blocks = [int(x) for x in out.split()]
finally:
    os.unlink(part)
assert blocks and len(blocks) * bs == SIZE, (blocks, bs)
ranges = []
for b in blocks:
    o = off + b * bs
    if ranges and ranges[-1][0] + ranges[-1][1] == o: ranges[-1][1] += bs
    else: ranges.append([o, bs])
# the image must hold exactly the default yaml there
want = compose(cat, {})
with open(img, 'rb') as f:
    got = b''.join((f.seek(o), f.read(n))[1] for o, n in ranges)
assert got == want, 'the image does not hold the default yaml in those blocks'
f = open(recipe, 'rb'); assert f.read(6) == b'PNDR1\n'
n = struct.unpack('<I', f.read(4))[0]; j = json.loads(f.read(n)); rest = f.read(); f.close()
j['preset'] = {'size': SIZE, 'ranges': ranges, 'base': BASE, 'catalog': cat}
js = json.dumps(j, separators=(',', ':'), ensure_ascii=False).encode()
with open(recipe, 'wb') as f:
    f.write(b'PNDR1\n' + struct.pack('<I', len(js)) + js + rest)
print(f'{recipe}: preset {SIZE} bytes in {len(ranges)} ranges {ranges}, {sum(len(g["items"]) for g in cat["groups"])} settings')
