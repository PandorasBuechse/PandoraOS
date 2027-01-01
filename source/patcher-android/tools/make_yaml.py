#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The VRX's settings file as shipped in the PandoraOS image: the stock
fpvOS keys, the catalogue's defaults, padded with comment lines to a fixed
size so the patcher can write other values into the same blocks.
  make_yaml.py CATALOG.json [KEY=VALUE ...] > kestrel-gnd.yaml
Prints the base text (what the patcher keeps) to stderr with --base.
"""
import json, sys

SIZE = 16384
BASE = """# PandoraOS: the VRX's settings. The menu writes this file as you change
# things; the PandoraOS Patcher fills the values below before flashing.
# Runtime state (each air unit's sky_<MAC>_* and TX power, each screen's
# screen_mode_<ID>) is learned and written here by the app, not shipped.
link: ar8030
vsync: true
enable_osd: true
dvr_dir: /media/dvr
dvr_screen: true
dvr_format: fmp4
decoder_name: rkmpp
bg_video_enabled: true
show_drone_model: false
show_latency_graph: false
hud_reactivity: false
hud_theme: 0
hud_msaa: false
hud_feather: true
clock_show: 1
clock_mode: 2
bb_watchdog: 0
demo_mode: 0
stream_decode: 1
early_present: 1
video_halves: 1
"""

def compose(catalog, chosen):
    """BASE + one line per catalogue key (chosen value or default) + padding."""
    chosen = dict(chosen)
    # 1.5: an option's "sets" (the profile) decides the keys it names
    for g in catalog['groups']:
        for it in g['items']:
            v = chosen.get(it['key'], it['default'])
            for o in it.get('options', []):
                if o['value'] == v: chosen.update(o.get('sets', {}))
    lines = [BASE, "# --- chosen in the PandoraOS Patcher (or the catalogue's defaults) ---\n"]
    for g in catalog['groups']:
        for it in g['items']:
            v = chosen.get(it['key'], it['default'])
            if v != '': lines.append(f"{it['key']}: {v}\n")   # '' = unset (Auto)
            also = [it.get('also', {})] + [o.get('also', {}) for o in it.get('options', []) if o['value'] == v]
            for a in also:   # the item's lines, then the chosen option's (1.12.4)
                for k in sorted(a): lines.append(f"{k}: {a[k]}\n")
    text = ''.join(lines)
    assert len(text.encode()) < SIZE - 2, len(text)
    pad = SIZE - len(text.encode())
    # padding: lines of '#', the last one ending the file exactly at SIZE
    text += ('#' * 79 + '\n') * (pad // 80)
    rest = SIZE - len(text.encode())
    if rest: text += '#' * (rest - 1) + '\n'
    b = text.encode()
    assert len(b) == SIZE, len(b)
    return b

if __name__ == '__main__':
    cat = json.load(open(sys.argv[1]))
    chosen = dict(a.split('=', 1) for a in sys.argv[2:] if '=' in a)
    if '--base' in sys.argv:
        sys.stderr.write(BASE)
    sys.stdout.buffer.write(compose(cat, chosen))
