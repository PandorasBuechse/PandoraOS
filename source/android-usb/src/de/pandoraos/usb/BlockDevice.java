package de.pandoraos.usb;

import java.io.Closeable;
import java.io.IOException;

/** Ein Laufwerk aus gleich großen Blöcken. Fehler kommen als {@link DeviceException} mit Code. */
public interface BlockDevice extends Closeable {
    int blockSize();
    long blockCount();
    String name();
    void read(long lba, byte[] buf, int off, int blocks) throws IOException;
    void write(long lba, byte[] buf, int off, int blocks) throws IOException;
    void flush() throws IOException;
}
