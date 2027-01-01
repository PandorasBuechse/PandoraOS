#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""lizenzen.py - web/lizenzen.txt: die Lizenztexte von allem Fremden, das in der PandoraOS-Patcher.exe steckt. Nach jeder Änderung an go.mod neu laufen lassen."""
import glob, os, subprocess
R = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); E = dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0')
go = lambda *a: subprocess.run(['go', *a], cwd=R, env=E, check=True, capture_output=True, text=True).stdout
mods = sorted({l for l in go('list', '-deps', '-f', '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}\t{{.Dir}}{{end}}{{end}}', '.').splitlines() if l})
t = ['PandoraOS Patcher: GPL v3, https://github.com/PandorasBuechse/PandoraOS\n']
def dazu(name, *dateien):
    assert dateien, name; t.append('=' * 72 + f'\n{name}\n' + '=' * 72 + '\n\n' + '\n\n'.join(open(d, encoding='utf-8', errors='replace').read().strip() for d in dateien) + '\n')
dazu('fpvOS Flasher (gehee), GPL v3', R + '/web/fpvos/LICENSE')
dazu('fpvos-update (gehee, PandoraOS), the updater for the Ascent VRX: GPL v2 or later', '/usr/share/common-licenses/GPL-2')
dazu('musl, linked into the updater', os.path.join(os.path.dirname(__import__('ziglang').__file__), 'lib/libc/musl/COPYRIGHT'))
dazu('glibc 2.39 (Ubuntu 24.04, 2.39-0ubuntu8), linked into the check program for the Ascent Goggles: LGPL v2.1 or later. Source: PandoraOS source package and https://launchpad.net/ubuntu/+source/glibc', *(R + '/tools/lizenzen/glibc-' + n for n in ('COPYING.LIB', 'LICENSES')))
dazu('BusyBox 1.37.0, inside the updaters and the check program, built with Buildroot 2025.11.3 and its patches: GPL v2. Source: PandoraOS source package and https://busybox.net', R + '/tools/lizenzen/busybox-LICENSE')
dazu('Go ' + go('env', 'GOVERSION').strip(), go('env', 'GOROOT').strip() + '/LICENSE')
for m in mods:
    name, d = m.split('\t'); dazu(name, *sorted(x for x in glob.glob(d + '/*') if os.path.basename(x).upper().startswith(('LICENSE', 'LICENCE', 'COPYING', 'NOTICE', 'PATENTS')) and os.path.isfile(x)))
# von Hand dazugekommen (Schriften): steht am Ende und bleibt
alt = open(R + '/web/lizenzen.txt').read(); rest = '\n' + '=' * 72 + '\nSchrift '
if rest in alt: t.append(alt[alt.index(rest) + 1:])
open(R + '/web/lizenzen.txt', 'w').write('\n'.join(t)); print(len(mods), 'Module,', os.path.getsize(R + '/web/lizenzen.txt'), 'Byte'); print('\n'.join(m.split('\t')[0] for m in mods))
