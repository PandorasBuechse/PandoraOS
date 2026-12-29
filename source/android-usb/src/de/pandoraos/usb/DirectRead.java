package de.pandoraos.usb;

import java.io.IOException;

/** Zusatz zu {@link BlockDevice}: Prüflesen am Zwischenspeicher des Lesegeräts vorbei. */
public interface DirectRead {
    /**
     * Liest mit gesetztem FUA-Bit.
     * @return true, wenn das Lesegerät FUA angenommen hat; false, wenn es FUA nicht kennt
     *         und deshalb normal gelesen wurde. Die Daten sind in beiden Fällen da.
     */
    boolean readDirect(long lba, byte[] buf, int off, int blocks) throws IOException;
}
