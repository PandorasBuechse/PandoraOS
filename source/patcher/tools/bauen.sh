#!/bin/bash
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# bauen.sh VERSION ZIEL.exe - der Patcher für Windows mit dieser Versionsnummer (1.12.5, 1.12.6-beta1).
# Mit Symbolen (kein -s -w) und allen Dateieigenschaften: Eine gestrippte exe ohne Signatur hält Windows Defender eher für verdächtig
# (Trojan:Win32/Wacatac.B!ml bei einem Tester, 27.12.2026). Gepackt oder verschleiert wird nichts.
set -euo pipefail; V=$1; Z=$(realpath -m "$2"); cd "$(dirname "$0")/.."
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
git ls-files -co --exclude-standard -z | tar c --null -T - | tar x -C "$T"; cd "$T"; N=${V%%-*}
# die Vorgabe im Baum durch die gewünschte Nummer ersetzen, auch in den Dateieigenschaften
python3 - "$V" "$N" <<'P'
import json, sys
f = 'winres/winres.json'; j = json.load(open(f)); v, n = sys.argv[1], sys.argv[2] + '.0'
j['RT_MANIFEST']['#1']['0409']['identity']['version'] = n; w = j['RT_VERSION']['#1']['0000']
w['fixed'] = dict(file_version=n, product_version=n); w['info']['0407'].update(FileVersion=v, ProductVersion=v); json.dump(j, open(f, 'w'), ensure_ascii=False)
P
PATH=$PATH:$HOME/go/bin go-winres make --arch amd64
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-X main.version=$V" -o "$Z" .
sha256sum "$Z"
