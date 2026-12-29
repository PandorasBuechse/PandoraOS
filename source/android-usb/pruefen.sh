#!/bin/sh
# Prüft alles auf dem PC. ORDNER für die Kartenabbilder (lückenhaft, wenig Platz): $1
set -e
cd "$(dirname "$0")"
T=${1:?Ordner fuer Abbilder}
./bauen.sh >/dev/null
rm -rf aus/test aus/attrappe; mkdir -p aus/test
javac -encoding UTF-8 -cp aus/klassen -d aus/test test/de/pandoraos/usb/*.java
java -cp aus/klassen:aus/test de.pandoraos.usb.Pruefung "$T/karten"
# AndroidUsb gegen nachgestellte Android-Klassen
mkdir -p aus/attrappe
javac -encoding UTF-8 -cp aus/klassen:aus/test -d aus/attrappe $(find test/attrappe -name '*.java')
java -cp aus/attrappe:aus/klassen:aus/test de.pandoraos.usb.AndroidPruefung "$T/karten"
cd go && TMPDIR=$T /usr/local/go/bin/go test -count=1 -bench . -benchtime 100x .
