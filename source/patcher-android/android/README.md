# PandoraOS Patcher für Android

Derselbe Go-Kern und dieselbe Seite wie am PC, verpackt als App ohne Gradle. Kurz, was wo liegt und wie man prüft. Was geht und was nicht, steht in `MACHBARKEIT.md`.

## Aufbau
- `src/…/Kern.java` startet `lib/arm64-v8a/libpatcher.so` (Go, Bauschalter `android`, am PC `-tags handy`) und spricht über stdin/stdout mit ihm.
- `Karten.java` und `../../android-usb`: Kartenleser (USB-Massenspeicher). `Geraete.java`, `UsbLeitung.java`: serielle Geräte (CDC-ACM) und der Lademodus des P1 AIO (HID).
- `MainActivity.java`: WebView auf 127.0.0.1 mit Token. `PatcherService.java`: Vordergrunddienst, WakeLock, Benachrichtigung.
- `../handy*.go`: die Aufrufe der Handyseite, Dateisystem lesen (`handy_fat.go`) und schreiben (`handy_fatwrite.go`), Geräteleitung (`handy_usb.go`).
- `../web/handy.html`, `handy.js`: Seite für die Karte. `geraete.js`, `handy-serial.js`: die PC-Seite für Geräte am Kabel, mit einem Ersatz für `navigator.serial`. Alle Schutzprüfungen sind der Code des PC-Patchers.

## Bauen
`schwer bash android/bauen.sh` schreibt nach `aus/`. Nach Änderungen an `go.mod`: `python3 tools/lizenzen.py`. Texte prüfen: `python3 tools/check-lang.py`.

## Prüfen (ohne Handy, braucht root)
Alles läuft im Browser in Handygröße gegen den echten Kern, die echten Java-Klassen der Leitung und eine Attrappe von Androids USB, die Verstöße zählt.

| Skript | Gegenstück |
|---|---|
| `test/leitung.py` | Leitung allein: Tempo, Abziehen, Token, Erlaubnis, Akku |
| `test/probe.py`, `test/dateien.py` | Karte im simulierten Leser; es urteilen Linux-Kernel und das `fsck.exfat` des VRX |
| `test/lite.py` | Ascent Lite+ und Lite, Caddx' echtes Updateprogramm |
| `test/vrx.py` | Ascent VRX ohne Pro, `pruefstand-avrx` |
| `test/nexus.py` | Nexus X5S, `pruefstand-nexus` |
| `test/aio.py` | P1 AIO, `pruefstand-p1aio` |
| `test/freigabe.py` | Welche Geräte ohne Beta-Schalter da sind, und ein Release ohne P1-Paket |

Go: `go test .`, `HANDY_FSCK=<Wurzel des VRX-Systems> HANDY_MOUNT=1 go test -tags handy -run Handy .`
