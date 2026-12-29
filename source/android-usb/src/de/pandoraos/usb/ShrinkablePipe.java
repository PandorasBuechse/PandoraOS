package de.pandoraos.usb;

/** Leitung, die ihre Stückgröße nach einem Übertragungsfehler verkleinern kann. */
interface ShrinkablePipe extends BulkPipe {
    /** Auf die sichere Stückgröße (16384 Byte) zurückgehen. */
    void shrink();
}
