# Blockgerät für den Patcher: Schnittstelle und Protokoll (Version 1)

## Ablauf in der App (Java)
```java
AndroidUsb usb = new AndroidUsb(context);
List<UsbDevice> l = usb.readers();                 // nur Klasse 8, SCSI (6), Bulk-Only (0x50)
usb.requestPermission(l.get(0), new AndroidUsb.PermissionCallback() {
    public void onResult(UsbDevice d, boolean ok) { ... } });  // Hauptthread
// ab hier NICHT im Hauptthread:
AndroidUsb.Connection c = usb.open(d);             // übernimmt die Schnittstelle, liest nur
UsbMassStorage.Info i = c.storage().info();        // vendor, product, size(), writeProtected ... zum Anzeigen
BlockDevice dev = c.storage().openForWriting();    // erst nach ausdrücklicher Bestätigung
BlockServer s = new BlockServer(dev, true);        // true = Schreiben erlaubt
s.start();                                         // eigener Thread
s.address();   // "127.0.0.1:43211"
s.tokenHex();  // 64 Hexzeichen, nur an den Go-Kern geben, nicht über die Kommandozeile
...
s.close(); c.close();                              // Reihenfolge so
```
`usb.open` wirft `DeviceException` mit `code` und deutschem Text: `NO_CARD`, `REFUSED`, `NO_PERMISSION` ...
`openReadOnly()` gibt dasselbe Gerät, das jedes Schreiben ablehnt.

## Go-Seite (go/blockclient.go, eine Datei, nur Standardbibliothek)
```go
c, err := DialBlock(addr, tokenHex)  // *BlockClient, passt auf die Schnittstelle Device des Patchers
c.Size(); c.Name(); c.BlockSize(); c.Writable()
c.ReadAt(p, off); c.WriteAt(p, off)  // beliebige Ausrichtung und Länge
c.Sync()                             // Puffer schreiben + SYNCHRONIZE CACHE: IMMER vor dem Prüflesen
c.SetDirect(true)                    // Prüflesen mit FUA; c.DirectOK() sagt, ob das Lesegerät es konnte
c.Close()                            // schreibt den Puffer noch; Fehler auswerten!
var be *BlockError; errors.As(err, &be) // be.Code siehe unten, be.Text deutsch
```
Kleine Schreibzugriffe werden gesammelt. Ein Fehler kann daher erst beim nächsten Zugriff, bei `Sync` oder
`Close` erscheinen. Nach einem Schreibfehler schlägt jeder weitere Zugriff fehl. Die erste Zeile (`package`) beim
Übernehmen anpassen.

## Protokoll
TCP auf 127.0.0.1, zufälliger Port. Alle Zahlen vorzeichenlos, Big Endian. Immer eine Anfrage, dann eine Antwort.

**Anmeldung:** Klient sendet `"PDB1"` + 32 Byte Token (roh). Antwort: ein Statusbyte 0. Bei falschem Token oder
nach 3 s ohne vollständige Anmeldung schließt der Server die Verbindung ohne Antwort und wartet weiter.
Nach der ersten gültigen Anmeldung nimmt er keine weitere Verbindung an.

**Anfrage:** 13 Byte Kopf: `op u8`, `lba u64`, `blocks u32`; bei WRITE folgen `blocks * blockSize` Byte Daten.

| op | Name | lba/blocks | Antwort nach Status 0 |
|---|---|---|---|
| 1 | INFO | 0/0 | `blockSize u32`, `blockCount u64`, `maxBlocks u32`, `flags u32` (Bit 0: Schreiben erlaubt, Bit 1: READ_DIRECT möglich), `nameLen u16`, Name UTF-8 |
| 2 | READ | Bereich | Daten |
| 3 | WRITE | Bereich | nichts |
| 4 | FLUSH | 0/0 | nichts |
| 5 | CLOSE | 0/0 | nichts, danach schließt der Server Gerät und Verbindung |
| 6 | READ_DIRECT | Bereich | `fua u8` (1 = am Zwischenspeicher vorbei), Daten |

`blocks` liegt zwischen 1 und `maxBlocks` (4 MiB). Der Server liest erst alles, dann antwortet er: Nach Status 0
kommen die Daten immer vollständig.

**Status:** `0` gut; `1` Fehler, dann `code u8`, `len u16`, Text UTF-8 (deutsch). Die Verbindung bleibt nach einem
Fehler benutzbar. Ausnahme: unbekannter `op` oder `blocks > maxBlocks` bei WRITE; dann schließt der Server nach der
Antwort, weil er den Datenteil nicht mehr zuordnen kann.
Bricht die Verbindung ab, schließt der Server das Gerät.

**Codes:** 1 IO, 2 REMOVED (Karte oder Lesegerät weg), 3 WRITE_PROTECTED, 4 BAD_REQUEST, 5 CLOSED, 6 MEDIUM (Karte
defekt), 7 CHANGED (andere Karte oder nicht sicher dieselbe), 8 REFUSED, 9 NO_CARD, 10 NO_PERMISSION.

**Zeit:** Eine Anfrage kann bei Wiederholungen dauern. Der Server gibt nach etwa 60 s auf, der Klient nach 120 s.

## Was die App dafür braucht
- `<uses-permission android:name="android.permission.INTERNET"/>`: auch 127.0.0.1 braucht sie, für die App und den Go-Prozess.
- `<uses-feature android:name="android.hardware.usb.host"/>`, `minSdkVersion` 21 oder höher.
- `targetSdkVersion` 28 oder höher, sonst kürzt Android jede USB-Übertragung auf 16384 Byte (geht, ist nur langsamer).
- Während des Schreibens einen Vordergrunddienst und einen WakeLock halten, sonst kann Android die App anhalten.
- `BlockServer.close()`, `usb.open()` und alles am `BlockDevice` nie im Hauptthread: sie warten auf laufende Zugriffe.
- Nach `Connection.close()` hängt Android die Karte vielleicht wieder ein und meldet „nicht unterstützt, formatieren?“.
  Dem Nutzer vorher sagen: nicht formatieren, Karte herausnehmen.
- USB-Sticks melden sich wie Kartenleser (wechselbar). Unterscheiden lassen sie sich nur am Namen: Name und Größe
  zeigen und bestätigen lassen.

## Prüfen
`./pruefen.sh ORDNER` (Simulator, nachgestellte Android-Klassen, Go gegen BlockServer), `./gegenprobe.py ORDNER`
(eingebaute Fehler müssen auffallen), `test/usbip/kerneltest.py ORDNER gut|fehler` als root nach
`modprobe vhci-hcd usb-storage` (Linux-Treiber gegen unseren Simulator).
