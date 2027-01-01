#!/bin/bash
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Baut aus/PandoraOS-Patcher-Android-<Version>.apk ohne Gradle. Die USB-Bibliothek kommt aus USB (Vorgabe ../../android-usb).
# Normale Version: VERSION=2.0 CODE=20009901 android/bauen.sh (2.0 = 2 00 0, dann 99 und Bau; eine Beta hat statt 99 ihre Nummer: 20000110).
# Der Schlüssel liegt außerhalb des Repos in SCHLUESSEL (Vorgabe ~/.pandora-android).
set -euo pipefail; cd "$(dirname "$0")"
USB=${USB:-../../android-usb}; SCHLUESSEL=${SCHLUESSEL:-$HOME/.pandora-android}
J=/usr/lib/android-sdk/platforms/android-23/android.jar; B=bau; MIN=26; ZIEL=35
V=${VERSION:-$(sed -n 's/^var version = "\(.*\)"$/\1/p' ../main.go)}; CODE=${CODE:-$(cat versionscode)}
rm -rf $B; mkdir -p $B/{gen,cls,stubs,lib/arm64-v8a} ../aus
(cd .. && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags "-s -w -buildid= -X main.version=$V" -o android/$B/lib/arm64-v8a/libpatcher.so .)
aapt2 compile --dir res -o $B/res.zip
aapt2 link -o $B/roh.apk --manifest AndroidManifest.xml -I $J --java $B/gen --min-sdk-version $MIN --target-sdk-version $ZIEL --version-code "$CODE" --version-name "$V" $B/res.zip
(cd $B && unzip -q roh.apk AndroidManifest.xml && mv AndroidManifest.xml m.bin && python3 -I ../manifest_neu.py m.bin AndroidManifest.xml)
O="-nowarn -Xlint:-options -encoding UTF-8 -source 8 -target 8 -g:source,lines -bootclasspath $J"
javac $O -d $B/stubs $(find stubs -name '*.java')
javac $O -cp $B/stubs -d $B/cls $(find src "$USB/src" $B/gen -name '*.java')
dalvik-exchange --dex --min-sdk-version=$MIN --output=$B/classes.dex $B/cls
python3 -I apk_packen.py $B/roh.apk $B/voll.apk AndroidManifest.xml=$B/AndroidManifest.xml classes.dex=$B/classes.dex lib/arm64-v8a/libpatcher.so=$B/lib/arm64-v8a/libpatcher.so
zipalign -f 4 $B/voll.apk $B/fertig.apk
A=../aus/PandoraOS-Patcher-Android-$V.apk; rm -f "$A"
apksigner sign --ks "$SCHLUESSEL/pandoraos.jks" --ks-pass "file:$SCHLUESSEL/kennwort" --min-sdk-version $MIN --v1-signing-enabled false --v2-signing-enabled true --v3-signing-enabled true --out "$A" $B/fertig.apk
rm -f "$A.idsig"; apksigner verify --verbose --min-sdk-version $MIN "$A"; zipalign -c 4 "$A" && ls -l "$A" && sha256sum "$A"
