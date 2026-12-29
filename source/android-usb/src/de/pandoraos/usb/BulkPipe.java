package de.pandoraos.usb;

/** Die zwei Bulk-Endpunkte eines Lesegeräts. */
public interface BulkPipe {
    /** Sendet len Byte. Rückgabe: gesendete Byte oder negativ bei Fehler (Stall, Zeit, Gerät weg). */
    int out(byte[] b, int off, int len, int timeoutMs);
    /** Empfängt höchstens len Byte; ein kurzes Paket beendet die Übertragung. Rückgabe wie out. */
    int in(byte[] b, int off, int len, int timeoutMs);
    /** CLEAR_FEATURE(ENDPOINT_HALT) für einen der beiden Endpunkte. */
    void clearHalt(boolean in);
    /** Bulk-Only Mass Storage Reset (Klassenanfrage 0xFF). Die Halts löst der Aufrufer danach selbst. */
    void reset();
}
