#!/bin/sh
# Übersetzt die Bibliothek gegen Android 23 nach aus/klassen (und aus/usb.jar).
set -e
cd "$(dirname "$0")"
rm -rf aus/klassen aus/usb.jar; mkdir -p aus/klassen
javac -Xlint:all,-options -source 8 -target 8 -encoding UTF-8 -bootclasspath /usr/lib/android-sdk/platforms/android-23/android.jar \
  -d aus/klassen src/de/pandoraos/usb/*.java
jar cf aus/usb.jar -C aus/klassen .
echo aus/usb.jar
