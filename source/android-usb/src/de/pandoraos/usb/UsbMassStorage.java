package de.pandoraos.usb;

import java.io.IOException;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * USB-Massenspeicher: Bulk-Only Transport (USB MSC BOT 1.0) und die nötigen SCSI-Befehle.
 *
 * Sicherheit:
 *  - open() liest nur. Schreibbefehle verlassen diese Klasse erst nach openForWriting().
 *  - Nur wechselbare Laufwerke (RMB) von 1 GB bis 2 TiB.
 *  - Nach jedem Zurücksetzen wird geprüft, ob es noch dieselbe Karte ist (Größe und ein
 *    zuletzt gelesener oder geschriebener Block). Bei Zweifel: DeviceException.CHANGED.
 *  - Karte gezogen oder gewechselt: Das Gerät bleibt gesperrt, auch wenn wieder eine Karte steckt.
 */
public final class UsbMassStorage {
    public static final long MIN_BYTES = 1000000000L;
    public static final long MAX_BYTES = 1L << 41;

    /** Ein Laufwerk (LUN) des Lesegeräts mit Karte. */
    public static final class Info {
        public final int lun;
        public final String vendor, product;
        public final int blockSize;
        public final long blockCount;
        /** Laut MODE SENSE; Lesegeräte ohne diese Auskunft melden false. */
        public final boolean writeProtected;

        Info(int lun, String vendor, String product, int blockSize, long blockCount, boolean wp) {
            this.lun = lun;
            this.vendor = vendor;
            this.product = product;
            this.blockSize = blockSize;
            this.blockCount = blockCount;
            this.writeProtected = wp;
        }

        public long size() { return blockCount * blockSize; }

        public String name() { return (vendor + " " + product).trim(); }
    }

    /** Übertragung gescheitert, Lesegerät wurde schon zurückgesetzt. */
    private static final class TransportException extends IOException {
        private static final long serialVersionUID = 1L;
        TransportException(String s) { super(s); }
    }

    private static final int NONE = 0, IN = 1, OUT = 2;
    private static final int CBW_SIG = 0x43425355, CSW_SIG = 0x53425355;
    private static final int TRIES = 5;

    // Zeiten; die Prüfungen stellen sie kürzer.
    int timeoutMs = 20000;
    int budgetMs = 60000;
    int readyMs = 10000;
    int pauseMs = 100;
    boolean force16; // nur für Prüfungen: immer READ/WRITE(16)

    private final BulkPipe pipe;
    private final int maxLun;
    private final List<Info> found = new ArrayList<Info>();
    private String refusal;       // warum ein Laufwerk nicht in Frage kommt
    private int refusalCode = DeviceException.REFUSED;

    private int tag = (int) System.nanoTime();
    private final byte[] cbw = new byte[31], csw = new byte[13], sense = new byte[18];
    private int senseKey, senseAsc, senseAscq;
    private int cbwFails;
    private boolean ignoreResidue;
    private boolean writeEnabled;
    private boolean fuaUnsupported, syncUnsupported;
    private int maxTransfer = 131072;

    private Info sel;             // das geöffnete Laufwerk
    private DeviceException dead;  // endgültiger Fehler
    private long anchorLba = -1;  // ein Block mit bekanntem Inhalt
    private byte[] anchor;
    private byte[] fresh;         // sein neuer Inhalt, solange ein Schreibbefehl ihn überschreibt
    private int freshOff;
    private Disk current;

    private UsbMassStorage(BulkPipe pipe, int maxLun) {
        this.pipe = pipe;
        this.maxLun = maxLun;
    }

    /**
     * Sucht die Karte im Lesegerät. Liest nur.
     * @param maxLun Antwort auf GET MAX LUN (0 bis 15), 0 wenn das Gerät sie verweigert
     */
    public static UsbMassStorage open(BulkPipe pipe, int maxLun) throws IOException {
        UsbMassStorage m = new UsbMassStorage(pipe, maxLun);
        m.scan();
        return m;
    }

    static UsbMassStorage openForTest(BulkPipe pipe, int maxLun, int timeoutMs, int budgetMs) throws IOException {
        UsbMassStorage m = new UsbMassStorage(pipe, maxLun);
        m.timeoutMs = timeoutMs;
        m.budgetMs = budgetMs;
        m.readyMs = 500;
        m.pauseMs = 1;
        m.scan();
        return m;
    }

    /** Alle geeigneten Laufwerke mit Karte. Mehr als eines: die App muss mit select() wählen lassen. */
    public synchronized List<Info> cards() {
        return Collections.unmodifiableList(new ArrayList<Info>(found));
    }

    /** Die eine Karte. Stecken mehrere und ist keine gewählt: REFUSED. */
    public synchronized Info info() throws DeviceException {
        if (sel == null) {
            throw new DeviceException(DeviceException.REFUSED,
                    "Im Lesegerät stecken mehrere Karten. Bitte nur die eine Karte stecken lassen.");
        }
        return sel;
    }

    public synchronized void select(int lun) throws IOException {
        for (Info i : found) {
            if (i.lun == lun) {
                if (current != null) {
                    throw new DeviceException(DeviceException.BAD_REQUEST, "Die Karte ist schon geöffnet.");
                }
                choose(i);
                return;
            }
        }
        throw new DeviceException(DeviceException.BAD_REQUEST, "Dieses Laufwerk gibt es nicht.");
    }

    public synchronized BlockDevice openReadOnly() throws IOException { return openDisk(false); }

    /** Erst aufrufen, wenn der Nutzer die Karte ausdrücklich bestätigt hat. */
    public synchronized BlockDevice openForWriting() throws IOException { return openDisk(true); }

    private BlockDevice openDisk(boolean write) throws IOException {
        Info i = info();
        if (dead != null) throw again();
        if (write && i.writeProtected) {
            throw new DeviceException(DeviceException.WRITE_PROTECTED,
                    "Die Karte ist schreibgeschützt. Bitte den Schieber am Adapter prüfen.");
        }
        if (current != null) current.closed = true;
        // Seit dem Suchen kann die Karte gewechselt worden sein: ein Zugriff meldet das.
        byte[] b = new byte[i.blockSize];
        rw(0, b, 0, 1, false, false);
        writeEnabled = write;
        current = new Disk(write);
        return current;
    }

    // ---- Suche ----

    private void scan() throws IOException {
        long end = now() + Math.min(readyMs, 3000);
        while (true) {
            found.clear();
            refusal = null;
            boolean empty = false;
            for (int lun = 0; lun <= maxLun; lun++) {
                try {
                    Info i = probe(lun);
                    if (i != null) found.add(i);
                    else if (refusal == null) empty = true;
                } catch (TransportException e) {
                    if (cbwFails >= 3) throw lost();
                    refuse(DeviceException.IO, "Das Lesegerät antwortet nicht richtig. Bitte neu einstecken.");
                }
            }
            if (!found.isEmpty()) break;
            if (refusal != null && !(empty && refusalCode == DeviceException.IO)) {
                throw new DeviceException(refusalCode, refusal);
            }
            if (now() > end) {
                throw new DeviceException(DeviceException.NO_CARD, "Im Lesegerät steckt keine Karte.");
            }
            pause(200);
        }
        if (found.size() == 1) choose(found.get(0));
    }

    private void refuse(int code, String text) {
        refusal = text;
        refusalCode = code;
    }

    /** null: keine Karte, oder ungeeignet (dann steht der Grund in refusal). */
    private Info probe(int lun) throws IOException {
        byte[] inq = new byte[36];
        int n = query(lun, new byte[] {0x12, 0, 0, 0, 36, 0}, inq);
        if (n < 5) throw new TransportException("INQUIRY");
        int type = inq[0] & 0x1f, qual = (inq[0] & 0xff) >> 5;
        if (qual != 0) return null;
        if (type != 0) {
            refuse(DeviceException.REFUSED, "Das angeschlossene Gerät ist kein Kartenleser.");
            return null;
        }
        String vendor = text(inq, 8, 8, n), product = text(inq, 16, 16, n);
        if ((inq[1] & 0x80) == 0) {
            refuse(DeviceException.REFUSED, "Das ist eine Festplatte, kein Wechselmedium ("
                    + (vendor + " " + product).trim() + "). Sie wird nicht beschrieben.");
            return null;
        }
        if (!waitReady(lun)) return null;

        byte[] c = new byte[8];
        if (query(lun, new byte[] {0x25, 0, 0, 0, 0, 0, 0, 0, 0, 0}, c) < 8) {
            throw new TransportException("READ CAPACITY");
        }
        long last = u32be(c, 0);
        long bs = u32be(c, 4);
        if (last == 0xffffffffL) {
            byte[] d = new byte[32];
            byte[] cdb = new byte[16];
            cdb[0] = (byte) 0x9e;
            cdb[1] = 0x10;
            cdb[13] = 32;
            if (query(lun, cdb, d) < 12) {
                refuse(DeviceException.REFUSED, "Die Größe der Karte ist nicht lesbar.");
                return null;
            }
            last = (u32be(d, 0) << 32) | u32be(d, 4);
            bs = u32be(d, 8);
        }
        if (bs != 512 && bs != 1024 && bs != 2048 && bs != 4096) {
            refuse(DeviceException.REFUSED, "Unbekannte Sektorgröße (" + bs + ").");
            return null;
        }
        if (last < 0 || last >= MAX_BYTES / bs) {
            refuse(DeviceException.REFUSED, "Das Laufwerk ist größer als 2 TB. So große werden nicht beschrieben.");
            return null;
        }
        long count = last + 1;
        if (count * bs < MIN_BYTES) {
            refuse(DeviceException.REFUSED, "Die Karte ist zu klein (" + count * bs / 1000000 + " MB).");
            return null;
        }
        boolean wp = false;
        try {
            byte[] m = new byte[192];
            int g = query(lun, new byte[] {0x1a, 0, 0x3f, 0, (byte) 192, 0}, m);
            wp = g >= 3 && (m[2] & 0x80) != 0;
        } catch (TransportException e) {
            if (cbwFails >= 3) throw e;
            waitReady(lun);
        }
        return new Info(lun, vendor, product, (int) bs, count, wp);
    }

    /** Auswählen und probelesen: findet zu große Stücke, bevor geschrieben wird. */
    private void choose(Info i) throws IOException {
        sel = i;
        anchorLba = -1;
        fresh = null;
        int n = maxTransfer / i.blockSize;
        byte[] b = new byte[n * i.blockSize];
        rw(0, b, 0, n, false, false);
    }

    /** Lesebefehl beim Suchen, mit Wiederholung. Gibt die Bytezahl; -1, wenn der Befehl abgelehnt wird. */
    private int query(int lun, byte[] cdb, byte[] buf) throws IOException {
        TransportException last = null;
        for (int t = 0; t < 3; t++) {
            try {
                int n = transport(lun, cdb, IN, buf, 0, buf.length);
                if (n >= 0) return n;
                requestSense(lun);
                if (senseKey == 5) return -1;
            } catch (TransportException e) {
                last = e;
                if (cbwFails >= 3) throw e;
            }
        }
        if (last != null) throw last;
        return -1;
    }

    /** false: keine Karte. */
    private boolean waitReady(int lun) throws IOException {
        long end = now() + readyMs;
        boolean started = false;
        int fails = 0;
        while (true) {
            try {
                if (transport(lun, new byte[6], NONE, null, 0, 0) >= 0) return true;
                requestSense(lun);
            } catch (TransportException e) {
                if (cbwFails >= 3 || ++fails >= 3) throw e;
                continue;
            }
            if (senseKey == 2 && senseAsc == 0x3a) return false;
            if (senseKey == 2 && senseAsc == 4 && senseAscq == 2 && !started) {
                started = true;
                transport(lun, new byte[] {0x1b, 0, 0, 0, 1, 0}, NONE, null, 0, 0);
            }
            if (now() > end) throw new TransportException("nicht bereit");
            if (senseKey != 6) pause(pauseMs);
        }
    }

    // ---- Lesen und Schreiben ----

    /** @return bei fua: ob das Lesegerät FUA angenommen hat */
    private boolean rw(long lba, byte[] buf, int off, int blocks, boolean write, boolean fua) throws IOException {
        if (dead != null) throw again();
        int bs = sel.blockSize;
        if (lba < 0 || blocks < 0 || lba > sel.blockCount - blocks || off < 0 || (long) blocks * bs > buf.length - off) {
            throw new DeviceException(DeviceException.BAD_REQUEST, "Zugriff außerhalb der Karte.");
        }
        long end = now() + budgetMs;
        int fails = 0;
        senseKey = 0;
        boolean direct = fua;
        while (blocks > 0) {
            int n = Math.min(blocks, Math.max(1, maxTransfer / bs));
            boolean f = fua && !fuaUnsupported;
            int len = n * bs;
            String why;
            fresh = write && anchorLba >= lba && anchorLba < lba + n ? buf : null;
            freshOff = off + (int) (anchorLba - lba) * bs;
            try {
                int got = transport(sel.lun, rwCdb(lba, n, write, f), write ? OUT : IN, buf, off, len);
                if (got == len) {
                    if (fresh != null) anchorLba = -1; // überschrieben
                    fresh = null;
                    remember(lba, buf, off, n);
                    direct &= f;
                    lba += n;
                    off += len;
                    blocks -= n;
                    fails = 0;
                    continue;
                }
                if (got >= 0) {
                    senseKey = 0;
                    why = "unvollständig, " + got + " von " + len + " Byte";
                } else {
                    requestSense(sel.lun);
                    why = "Fehler " + hex(senseKey) + "/" + hex(senseAsc) + "/" + hex(senseAscq);
                    // nicht jedes Lesegerät nennt den Grund: der NS1081 lehnt FUA mit 00/00/00 ab
                    if (f && (senseKey == 5 || senseKey == 0)) {
                        fuaUnsupported = true;
                        continue;
                    }
                    if (senseKey == 1) { // behoben, aber ohne Gewähr: noch einmal, notfalls gilt der Fehler
                        why = "von der Karte nur mit Mühe " + (write ? "geschrieben" : "gelesen");
                    }
                    checkSense(write);
                }
            } catch (TransportException e) {
                why = e.getMessage();
                if (f) fuaUnsupported = true; // manche Lesegeräte bleiben bei FUA hängen
                revalidate();
                senseKey = 0;
            }
            fails++;
            if (maxTransfer > 65536) maxTransfer = 65536; // manche Lesegeräte können nicht mehr
            if (fails >= TRIES || now() > end) {
                boolean medium = senseKey == 3;
                senseKey = 0;
                throw new DeviceException(medium ? DeviceException.MEDIUM : DeviceException.IO,
                        (write ? "Schreibfehler" : "Lesefehler") + " bei " + (lba * bs >> 20) + " MB (" + why + ")."
                        + (medium ? " Die Karte ist wahrscheinlich defekt." : ""));
            }
            pause(pauseMs);
        }
        return direct;
    }

    private byte[] rwCdb(long lba, int n, boolean write, boolean fua) {
        byte[] c;
        if (force16 || lba + n > 0x100000000L) {
            c = new byte[16];
            c[0] = (byte) (write ? 0x8a : 0x88);
            be32(c, 2, (int) (lba >>> 32));
            be32(c, 6, (int) lba);
            be32(c, 10, n);
        } else {
            c = new byte[10];
            c[0] = (byte) (write ? 0x2a : 0x28);
            be32(c, 2, (int) lba);
            c[7] = (byte) (n >> 8);
            c[8] = (byte) n;
        }
        if (fua) c[1] = 8;
        return c;
    }

    /** Wertet die letzte Fehlerauskunft aus: kehrt zurück, wenn eine Wiederholung sinnvoll ist. */
    private void checkSense(boolean write) throws IOException {
        switch (senseKey) {
            case 2:
                if (senseAsc == 0x3a) throw die(DeviceException.REMOVED, "Die Karte wurde herausgezogen.");
                revalidate();
                return;
            case 5:
                if (senseAsc == 0x21) throw new DeviceException(DeviceException.BAD_REQUEST, "Zugriff außerhalb der Karte.");
                return;
            case 6:
                if (senseAsc == 0x28) {
                    throw die(DeviceException.CHANGED, "Die Karte wurde gewechselt. Bitte von vorn beginnen.");
                }
                if (senseAsc == 0x29) sameCard(true);
                return;
            case 7:
                throw new DeviceException(DeviceException.WRITE_PROTECTED,
                        "Die Karte ist schreibgeschützt. Bitte den Schieber am Adapter prüfen.");
            default:
        }
    }

    private void remember(long lba, byte[] buf, int off, int n) {
        int bs = sel.blockSize;
        for (int i = n - 1; i >= 0; i--) {
            int p = off + i * bs;
            if (!plain(buf, p, bs)) {
                if (anchor == null || anchor.length != bs) anchor = new byte[bs];
                System.arraycopy(buf, p, anchor, 0, bs);
                anchorLba = lba + i;
                return;
            }
        }
    }

    /** Lauter gleiche Bytes: solche Blöcke gibt es auf jeder Karte, sie beweisen nichts. */
    private static boolean plain(byte[] b, int off, int len) {
        for (int k = 1; k < len; k++) {
            if (b[off + k] != b[off]) return false;
        }
        return true;
    }

    private static boolean same(byte[] a, byte[] b, int off) {
        for (int k = 0; k < a.length; k++) {
            if (a[k] != b[off + k]) return false;
        }
        return true;
    }

    /** Nach einem Zurücksetzen: warten, bis das Lesegerät bereit ist, und prüfen, ob es dieselbe Karte ist. */
    private void revalidate() throws IOException {
        long end = now() + readyMs, noCardEnd = now() + Math.min(readyMs, 3000);
        boolean doubt = false;
        while (true) {
            if (cbwFails >= 3) throw lost();
            try {
                if (transport(sel.lun, new byte[6], NONE, null, 0, 0) >= 0) break;
                requestSense(sel.lun);
            } catch (TransportException e) {
                if (now() > end) throw die(DeviceException.IO, "Das Lesegerät antwortet nicht mehr. Bitte neu einstecken.");
                continue;
            }
            if (senseKey == 6) {
                if (senseAsc == 0x28) doubt = true;
            } else if (senseKey == 2 && senseAsc == 0x3a) {
                doubt = true; // manche Lesegeräte melden das kurz nach dem Zurücksetzen
                if (now() > noCardEnd) throw die(DeviceException.REMOVED, "Die Karte wurde herausgezogen.");
            }
            if (now() > end) throw die(DeviceException.IO, "Das Lesegerät wird nicht wieder bereit. Bitte neu einstecken.");
            pause(pauseMs);
        }
        sameCard(doubt);
    }

    private void sameCard(boolean doubt) throws IOException {
        DeviceException other = new DeviceException(DeviceException.CHANGED,
                "Es ist nicht sicher, dass noch dieselbe Karte steckt. Bitte von vorn beginnen.");
        byte[] c = new byte[8];
        int n;
        try {
            n = query(sel.lun, new byte[] {0x25, 0, 0, 0, 0, 0, 0, 0, 0, 0}, c);
        } catch (TransportException e) {
            if (cbwFails >= 3) throw lost();
            n = -1;
        }
        long want = Math.min(sel.blockCount - 1, 0xffffffffL);
        if (n >= 8 && (u32be(c, 0) != want || u32be(c, 4) != sel.blockSize)) throw dead = other;
        boolean same = false;
        if (anchorLba >= 0) {
            byte[] b = new byte[sel.blockSize];
            try {
                n = query(sel.lun, rwCdb(anchorLba, 1, false, false), b);
            } catch (TransportException e) {
                if (cbwFails >= 3) throw lost();
                n = -1;
            }
            if (n == b.length) {
                // Wird der Block gerade überschrieben, kann schon der neue Inhalt dort stehen.
                if (!same(b, anchor, 0) && (fresh == null || plain(b, 0, b.length) || !same(b, fresh, freshOff))) {
                    throw dead = other;
                }
                same = true;
            }
        }
        if (doubt && !same) throw dead = other;
    }

    private void sync() throws IOException {
        if (dead != null) throw again();
        if (syncUnsupported) {
            // Das Lesegerät kennt den Befehl nicht: wenigstens prüfen, ob es und die Karte noch da sind.
            if (transport0(new byte[6])) return;
        }
        byte[] c = new byte[10];
        c[0] = 0x35;
        for (int fails = 0; fails < TRIES; fails++) {
            try {
                if (transport(sel.lun, c, NONE, null, 0, 0) >= 0) return;
                requestSense(sel.lun);
                if (senseKey == 5) {
                    syncUnsupported = true;
                    return;
                }
                if (senseKey == 1) return;
                checkSense(true);
            } catch (TransportException e) {
                revalidate();
            }
            pause(pauseMs);
        }
        throw new DeviceException(DeviceException.IO, "Das Lesegerät bestätigt das Schreiben nicht.");
    }

    private boolean transport0(byte[] cdb) throws IOException {
        for (int t = 0; t < TRIES; t++) {
            try {
                if (transport(sel.lun, cdb, NONE, null, 0, 0) >= 0) return true;
                requestSense(sel.lun);
                checkSense(false);
            } catch (TransportException e) {
                revalidate();
            }
        }
        return false;
    }

    private DeviceException die(int code, String text) {
        dead = new DeviceException(code, text);
        return dead;
    }

    private DeviceException again() { return new DeviceException(dead.code, dead.getMessage()); }

    private DeviceException lost() {
        return die(DeviceException.REMOVED, "Das Lesegerät ist nicht mehr verbunden. Bitte neu einstecken und von vorn beginnen.");
    }

    // ---- Bulk-Only Transport ----

    /**
     * Ein Befehl: CBW, Daten, CSW.
     * @return übertragene Byte; -1, wenn das Gerät den Befehl als gescheitert meldet (dann requestSense)
     * @throws TransportException Protokollfehler; das Gerät ist dann schon zurückgesetzt
     */
    private int transport(int lun, byte[] cdb, int dir, byte[] buf, int off, int len) throws TransportException {
        int op = cdb[0] & 0xff;
        boolean harmless = op == 0x00 || op == 0x03 || op == 0x12 || op == 0x1a || op == 0x1b || op == 0x25
                || op == 0x28 || op == 0x88 || op == 0x9e || op == 0x35;
        if (!harmless && !(writeEnabled && (op == 0x2a || op == 0x8a))) {
            throw new IllegalStateException("Schreibbefehl ohne Freigabe");
        }
        int t = ++tag;
        java.util.Arrays.fill(cbw, (byte) 0);
        le32(cbw, 0, CBW_SIG);
        le32(cbw, 4, t);
        le32(cbw, 8, len);
        cbw[12] = (byte) (dir == IN ? 0x80 : 0);
        cbw[13] = (byte) lun;
        cbw[14] = (byte) cdb.length;
        System.arraycopy(cdb, 0, cbw, 15, cdb.length);

        // Auskünfte kommen sofort oder gar nicht; nur Daten und SYNCHRONIZE CACHE dürfen lange dauern.
        boolean data = op == 0x28 || op == 0x88 || op == 0x2a || op == 0x8a || op == 0x35 || op == 0x1b;
        int timeoutMs = data ? this.timeoutMs : Math.min(this.timeoutMs, 5000);
        int r = pipe.out(cbw, 0, 31, timeoutMs);
        if (r != 31) {
            cbwFails++;
            throw recover("Befehl nicht angenommen");
        }
        cbwFails = 0;

        int done = 0;
        boolean haveCsw = false, halted = false;
        if (len > 0) {
            long t0 = now();
            r = dir == IN ? pipe.in(buf, off, len, timeoutMs) : pipe.out(buf, off, len, timeoutMs);
            done = Math.max(r, 0);
            if (r < 0 || dir == OUT && r < len) {
                if (now() - t0 >= timeoutMs) throw recover("Zeitüberschreitung");
                pipe.clearHalt(dir == IN);
                halted = true;
            }
            // Bricht das Gerät genau an einer Stückgrenze ab, steckt das CSW am Ende der Daten.
            if (dir == IN && done < len && done >= 13 && isCsw(buf, off + done - 13, t)) {
                done -= 13;
                System.arraycopy(buf, off + done, csw, 0, 13);
                haveCsw = true;
            }
        }
        if (!haveCsw) {
            // Nach einem Stall ist der Befehl zu Ende, die Antwort liegt bereit.
            int wait = halted ? Math.min(timeoutMs, 3000) : timeoutMs;
            long t0 = now();
            r = pipe.in(csw, 0, 13, wait);
            if (r <= 0) {
                if (now() - t0 >= wait) throw recover("Zeitüberschreitung");
                if (r < 0) pipe.clearHalt(true);
                r = pipe.in(csw, 0, 13, Math.min(timeoutMs, 3000));
            }
            if (r != 13 || !isCsw(csw, 0, t)) throw recover("keine gültige Antwort");
        }
        long residue = u32le(csw, 8);
        int status = csw[12];
        if (status == 1) return -1;
        if (status != 0) throw recover("Phasenfehler");
        if (residue != 0 && !ignoreResidue) {
            if (dir == IN && done == len && (op == 0x28 || op == 0x88) && !writeEnabled && current == null) {
                // Probelesen: alle Daten da, trotzdem Rest gemeldet. Bekannter Fehler billiger Lesegeräte.
                ignoreResidue = true;
            } else {
                done = (int) Math.min(done, Math.max(0, len - residue));
            }
        }
        return done;
    }

    private boolean isCsw(byte[] b, int off, int t) {
        return u32le(b, off) == (CSW_SIG & 0xffffffffL) && (int) u32le(b, off + 4) == t && b[off + 12] >= 0 && b[off + 12] <= 2;
    }

    private TransportException recover(String why) {
        pause(pauseMs);
        pipe.reset();
        pipe.clearHalt(true);
        pipe.clearHalt(false);
        if (pipe instanceof ShrinkablePipe) ((ShrinkablePipe) pipe).shrink();
        senseKey = 0;
        return new TransportException(why);
    }

    private void requestSense(int lun) throws TransportException {
        java.util.Arrays.fill(sense, (byte) 0);
        int n = transport(lun, new byte[] {3, 0, 0, 0, 18, 0}, IN, sense, 0, 18);
        senseKey = senseAsc = senseAscq = 0;
        if (n >= 3) senseKey = sense[2] & 0x0f;
        if (n >= 14) {
            senseAsc = sense[12] & 0xff;
            senseAscq = sense[13] & 0xff;
        }
    }

    // ---- das Blockgerät ----

    private final class Disk implements BlockDevice, DirectRead {
        private final boolean write;
        private boolean closed;

        Disk(boolean write) { this.write = write; }

        private void check() throws DeviceException {
            if (closed) throw new DeviceException(DeviceException.CLOSED, "Die Karte ist schon geschlossen.");
        }

        public int blockSize() { return sel.blockSize; }
        public long blockCount() { return sel.blockCount; }
        public String name() { return sel.name(); }

        public void read(long lba, byte[] buf, int off, int blocks) throws IOException {
            synchronized (UsbMassStorage.this) {
                check();
                guarded(lba, buf, off, blocks, false, false);
            }
        }

        public boolean readDirect(long lba, byte[] buf, int off, int blocks) throws IOException {
            synchronized (UsbMassStorage.this) {
                check();
                return guarded(lba, buf, off, blocks, false, true);
            }
        }

        public void write(long lba, byte[] buf, int off, int blocks) throws IOException {
            synchronized (UsbMassStorage.this) {
                check();
                if (!write) throw new DeviceException(DeviceException.WRITE_PROTECTED, "Die Karte ist nur zum Lesen geöffnet.");
                guarded(lba, buf, off, blocks, true, false);
            }
        }

        public void flush() throws IOException {
            synchronized (UsbMassStorage.this) {
                check();
                if (!write) return;
                try {
                    sync();
                } catch (TransportException e) {
                    throw new DeviceException(DeviceException.IO, "Übertragungsfehler (" + e.getMessage() + ").");
                }
            }
        }

        public void close() throws IOException {
            synchronized (UsbMassStorage.this) {
                if (closed) return;
                try {
                    if (dead == null) flush();
                } finally {
                    closed = true;
                    writeEnabled = false;
                    current = null;
                }
            }
        }
    }

    /** Wie rw, aber nach außen nur DeviceException. */
    private boolean guarded(long lba, byte[] buf, int off, int blocks, boolean write, boolean fua) throws IOException {
        try {
            return rw(lba, buf, off, blocks, write, fua);
        } catch (TransportException e) {
            throw new DeviceException(DeviceException.IO, "Übertragungsfehler (" + e.getMessage() + ").");
        }
    }

    // ---- Kleinkram ----

    private static long now() { return System.nanoTime() / 1000000; }

    private static void pause(int ms) {
        try {
            Thread.sleep(ms);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }

    private static String hex(int v) { return String.format("%02x", v); }

    private static String text(byte[] b, int off, int len, int valid) {
        StringBuilder s = new StringBuilder();
        for (int i = off; i < off + len && i < valid; i++) {
            if (b[i] >= 0x20 && b[i] < 0x7f) s.append((char) b[i]);
        }
        return s.toString().trim();
    }

    private static long u32be(byte[] b, int o) {
        return (b[o] & 0xffL) << 24 | (b[o + 1] & 0xffL) << 16 | (b[o + 2] & 0xffL) << 8 | b[o + 3] & 0xffL;
    }

    private static long u32le(byte[] b, int o) {
        return (b[o + 3] & 0xffL) << 24 | (b[o + 2] & 0xffL) << 16 | (b[o + 1] & 0xffL) << 8 | b[o] & 0xffL;
    }

    private static void be32(byte[] b, int o, int v) {
        b[o] = (byte) (v >> 24);
        b[o + 1] = (byte) (v >> 16);
        b[o + 2] = (byte) (v >> 8);
        b[o + 3] = (byte) v;
    }

    private static void le32(byte[] b, int o, int v) {
        b[o] = (byte) v;
        b[o + 1] = (byte) (v >> 8);
        b[o + 2] = (byte) (v >> 16);
        b[o + 3] = (byte) (v >> 24);
    }
}
