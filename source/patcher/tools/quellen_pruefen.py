#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""quellen_pruefen.py ORDNER [--ohne PFAD ...]    before the source archive is packed

--ohne takes files out of the patches in ORDNER (git format-patch), in every patch that touches
them; the series applies as before, only without these files. For the archive of PandoraOS:

  quellen_pruefen.py ORDNER --ohne tools/radio/open8030.json

(patch 0064 brought that file in, made from Caddx's radio settings, 0065 took it out again).
Then every file in ORDNER is compared with the files of the makers (build_recipe.py's fremd());
ends with 1 when one of them is in there."""
import os
import re
import sys

import klartext

AB_ZEILEN = 12      # so many lines of a maker's text in one file are no coincidence
ALLTAG = re.compile(rb'[#/*=-]+|continue;?|import(os|sys|re)|return;?|break;?|#!/bin/(ba)?sh|else|done|esac')


def ohne(b, pfade):
    """(the patch b without its parts for pfade, the paths taken out)"""
    teile = re.split(rb'(?m)^(?=diff --git a/)', b)
    out, weg = [teile[0]], []
    for t in teile[1:]:
        m = re.match(rb'diff --git a/(\S+) b/(\S+)\n', t)
        if m and m.group(2).decode() in pfade:
            weg.append(m.group(2).decode())
            i = t.rfind(b'\n-- \n')          # git's signature closes the last part
            if i >= 0:
                out.append(t[i + 1:])
        else:
            out.append(t)
    for p in weg:                               # and the lines of the overview
        out[0] = re.sub(rb'(?m)^ (%s +\| .*|(create|delete) mode \d+ %s)\n' % ((re.escape(p.encode()),) * 2), b'', out[0])
    return b''.join(out), weg


def pruefe(name, b, fremd):
    """what of a maker's text lies in the file, or ''"""
    if name.endswith('.patch'):
        b = b'\n'.join(z[1:] for z in b.split(b'\n') if z[:1] in b'+- ')
    if b'\0' in b:
        s, n = fremd.share(b)
        return f'{100 * s:.0f} % of it is {n}' if s >= klartext.AEHNLICH else ''
    z = {x for x in fremd.zeilen(b) if not ALLTAG.fullmatch(x)}
    n, von = max(((len(z & l), i) for i, l in fremd.lines), default=(0, 0))
    return f'{n} lines as in {fremd.names[von]}' if n >= AB_ZEILEN else ''


def main(ordner, pfade):
    import build_recipe
    F = build_recipe.fremd()
    n, bad = 0, []
    for r, _, fs in os.walk(ordner):
        for f in sorted(fs):
            p = os.path.join(r, f)
            b = open(p, 'rb').read()
            if f.endswith('.patch') and pfade:
                neu, weg = ohne(b, pfade)
                if weg:
                    open(p, 'wb').write(neu)
                    print(f'{f}: without', ', '.join(weg))
                    b = neu
            n += 1
            if w := pruefe(f, b, F):
                bad.append(f'{os.path.relpath(p, ordner)}: {w}')
    print(f'{n} files looked at')
    for x in bad:
        print('MAKER:', x)
    return 1 if bad else 0


if __name__ == '__main__':
    a = sys.argv[1:]
    i = a.index('--ohne') if '--ohne' in a else len(a)
    if i != 1:
        sys.exit(__doc__)
    sys.exit(main(a[0], a[2:]))
