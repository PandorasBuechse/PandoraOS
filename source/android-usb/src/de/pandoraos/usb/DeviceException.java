package de.pandoraos.usb;

import java.io.IOException;

/** Fehler mit festem Code; der Code geht unverändert durch das Protokoll zum Go-Kern. */
public final class DeviceException extends IOException {
    private static final long serialVersionUID = 1L;

    public static final int IO = 1;              // Übertragung trotz Wiederholung gescheitert
    public static final int REMOVED = 2;         // Karte gezogen oder Lesegerät weg
    public static final int WRITE_PROTECTED = 3; // Schreibschutz, oder nur zum Lesen geöffnet
    public static final int BAD_REQUEST = 4;     // außerhalb der Karte, falsche Länge
    public static final int CLOSED = 5;          // schon geschlossen
    public static final int MEDIUM = 6;          // die Karte selbst meldet einen Defekt
    public static final int CHANGED = 7;         // andere Karte, oder nicht sicher dieselbe
    public static final int REFUSED = 8;         // kein geeignetes Laufwerk (nicht wechselbar, Größe, ...)
    public static final int NO_CARD = 9;         // Lesegerät da, keine Karte darin
    public static final int NO_PERMISSION = 10;  // Android hat den Zugriff nicht erlaubt

    public final int code;

    public DeviceException(int code, String text) {
        super(text);
        this.code = code;
    }
}
