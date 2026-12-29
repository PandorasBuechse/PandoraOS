# Was die Handy-App kann und was nicht

Stand: 1.12.5-beta2, geprüft mit den fertigen Paketen dieses Releases und PandoraOS Air 1.14. „Modell“ heißt: durch die Seite der App am Prüfstand, nicht am echten Handy.

| Gerät | Am Handy | Geprüft |
|---|---|---|
| Ascent VRX Pro (Karte) | Karte bauen und schreiben, Dateien sichern, Einstellungen und Rennstrecken aufspielen, Karte für die Caddx-Firmware leeren | Modell |
| Ascent Lite+ / Lite | Einbau, Update, zurück zu Caddx | Modell |
| Ascent VRX ohne Pro | Einbau, Update, zurück zu Caddx, retten | Modell |
| Nexus X5 / X5S | Einbau, Update, zurück zu Caddx, Rettung aus einem halben Einbau | Modell (X5S) |
| BETAFPV P1 HD VRX und Air | Updates, sobald PandoraOS oder fpvOS darauf läuft, zurück auf BETAFPV | Paket vom Kern der App bytegleich; der Weg über USB nur am Modell des AIO, das Schreiben im NAND-Modell des P1 VRX ohne App |
| BETAFPV P1 AIO | Updates, zurück auf BETAFPV, Rettung aus dem Lademodus | Modell |

## Nur am PC
- **Erster Einbau auf BETAFPV P1 (VRX, Air, AIO).** Bei VRX und Air macht ihn das Hilfsprogramm von fpvOS, und das ist ein Windows-Programm. Beim AIO läuft er über das Netzwerk des Geräts und braucht dort eine feste Adresse, die Android keiner App gibt. Danach gehen Updates auch am Handy.
- **Rettungsdateien für eine Lite oder Lite+, die gar nicht mehr startet.** Dafür braucht es das Programm von HiSilicon am PC.
- **Geräte mit OpenIPC.** Auch dieser Weg läuft über das Netzwerk des Geräts. Die App erkennt OpenIPC und schreibt nichts.
- **FAT32 formatieren.** Wie am PC wird immer exFAT angelegt. Auf vorhandene FAT32-Karten schreibt die App.
- **Selbst-Update.** Die App weist nur auf eine neue Version hin.

## Störungen beim Schreiben
| Störung | Was passiert | Rettung |
|---|---|---|
| Kabel ab beim Senden | Gerät behält den alten Stand | neu anstecken, nochmal installieren |
| Kabel ab beim Schreiben | Das Gerät schreibt allein weiter | Strom anlassen, neu verbinden |
| App beendet | wie Kabel ab; beim VRX erinnert die App beim nächsten Start an den Strom | nochmal installieren |
| App im Hintergrund, Anruf, Bildschirm aus | Vordergrunddienst, WakeLock, die Seite bleibt für Chromium sichtbar. Steht sie trotzdem 20 s still, geht es danach weiter (Lite+ am Modell, am Anfang und am Ende des Sendens) | keine nötig; sonst wie „App beendet“ |
| Akku unter 25 % ohne Ladegerät | Die App fängt nicht an | laden |
| Strom am Gerät weg | Lite+, Lite, AIO: Es gibt eine zweite Hälfte bzw. den Lademodus. **Ascent VRX: Kernel und Gerätebaum gibt es nur einmal.** Fällt der Strom im letzten Fünftel aus, hilft nur der serielle Anschluss im Gerät. Die App warnt vorher davor | siehe links |
| Karte abgezogen | Karte unvollständig | nochmal schreiben |

## Nur am echten Handy prüfbar
- ob Android die Seite bei ausgeschaltetem Bildschirm und bei Anrufen wirklich ungebremst laufen lässt, je nach Hersteller
- die USB-Erlaubnis nach jedem Neustart des Geräts
- ob der USB-Anschluss des Handys das Gerät mit genug Strom versorgt
- Dateiauswahl mit mehreren Dateien
