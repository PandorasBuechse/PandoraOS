package de.pandoraos.usb;

import java.io.IOException;
import java.io.RandomAccessFile;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

/** Kartenleser nach USB MSC BOT 1.0, auf Dateien. Streng: Verstöße des Hosts landen in violations. */
final class FakeReader implements BulkPipe {
    static final class Lun {
        RandomAccessFile f;
        int bs = 512;
        long blocks;
        boolean removable = true, card = true, wp, fua = true, sync = true, fuaStumm;
        int type = 0;
        String vendor = "PANDORA", product = "SD/MMC Pruefer";
        int ua = 0; // anstehende UNIT ATTENTION: asc<<8|ascq

        Lun(String path, long bytes, int bs) throws IOException {
            this.bs = bs;
            blocks = bytes / bs;
            if (path != null) {
                f = new RandomAccessFile(path, "rw");
                f.setLength(bytes);
            }
        }
    }

    /** Ein Fehler, der beim after-ten passenden Befehl zuschlägt, times-mal. */
    static final class Fault {
        final String kind;
        final int op;
        int after, times;

        Fault(String kind, int op, int after, int times) {
            this.kind = kind;
            this.op = op;
            this.after = after;
            this.times = times;
        }
    }

    final Lun[] luns;
    final List<Fault> faults = new ArrayList<Fault>();
    final List<String> violations = new ArrayList<String>();
    int writes, resets, commands, bigCommands, fuaReads, syncs, faultsHit;
    int maxBlocksHang = Integer.MAX_VALUE; // größere Befehle: Gerät hängt sich auf
    boolean alwaysResidue, unplugged, bugCswInData, swallowWrites;
    Lun swapTo;
    boolean pullUa28;

    java.util.Random dice;
    private int inRow;
    private static final String[] KINDS = {"datastall", "cbwstall", "short", "phase", "cswtag", "abort", "hang", "padded"};

    private static final int IDLE = 0, DIN = 1, DOUT = 2, STATUS = 3, WEDGED = 4, HUNG = 5;
    private int state = IDLE;
    private boolean haltIn, haltOut;
    private byte[] data = new byte[0];
    private int pos, hostLen, tag, status, stallAt = -1, hangAt = -1, takeMax;
    private long residueAdd;
    private boolean cswStall, cswHang, cswBadTag, cswBadSig, cswMissing;
    private Runnable done;
    private int key, asc, ascq;

    FakeReader(Lun... l) { luns = l; }

    void fault(String kind, int op, int after, int times) { faults.add(new Fault(kind, op, after, times)); }

    private void bad(String s) { violations.add(s); }

    private int hang(int t) {
        try {
            Thread.sleep(t + 1);
        } catch (InterruptedException e) { }
        return -1;
    }

    public synchronized int out(byte[] b, int off, int len, int t) {
        if (unplugged) return -1;
        if (t <= 0) bad("Zeitgrenze fehlt");
        if (haltOut) return -1;
        if (state == HUNG) return hang(t);
        if (state == DOUT) {
            int n = len;
            if (pos + n > hostLen) { bad("zu viele Daten"); n = hostLen - pos; }
            if (hangAt >= 0 && pos + n > hangAt) { state = HUNG; return hang(t); }
            int take = Math.min(n, Math.max(0, takeMax - pos));
            System.arraycopy(b, off, data, pos, take);
            if (stallAt >= 0 && pos + n > stallAt) {
                pos = Math.min(pos + take, stallAt);
                haltOut = true;
                done.run();
                state = STATUS;
                return -1;
            }
            pos += n;
            if (pos == hostLen) { done.run(); state = STATUS; }
            return n;
        }
        if (state != IDLE) { bad("Senden im Zustand " + state); wedge(); return -1; }
        if (len != 31 || u32le(b, off) != 0x43425355 || (b[off + 12] & 0x7f) != 0 || b[off + 13] > 15 || b[off + 14] < 1 || b[off + 14] > 16) {
            bad("ungültiges CBW");
            wedge();
            return -1;
        }
        return command(b, off) ? 31 : -1;
    }

    private void wedge() { state = WEDGED; haltIn = haltOut = true; }

    private boolean command(byte[] b, int off) {
        commands++;
        int newTag = u32le(b, off + 4);
        if (newTag == tag) bad("Tag wiederholt");
        tag = newTag;
        hostLen = u32le(b, off + 8);
        boolean in = (b[off + 12] & 0x80) != 0;
        int lun = b[off + 13];
        byte[] c = Arrays.copyOfRange(b, off + 15, off + 31);
        int op = c[0] & 0xff;
        for (int i = b[off + 14]; i < 16; i++) if (c[i] != 0) bad("Rest des CDB nicht null");
        pos = 0; status = 0; residueAdd = 0; stallAt = hangAt = -1;
        cswStall = cswHang = cswBadTag = cswBadSig = cswMissing = false;
        takeMax = hostLen;
        final Lun l = lun < luns.length ? luns[lun] : null;
        if (l == null) { fail(5, 0x25, 0, in); return true; }
        String fk = "";
        for (Fault f : faults) {
            if (f.times > 0 && (f.op == op || f.op == -1 || f.op == -2 && op != 3) && f.after-- <= 0) { fk = f.kind; f.times--; faultsHit++; break; }
        }
        if (dice != null && (op == 0x28 || op == 0x2a)) { // Zufallsfehler, höchstens zwei hintereinander
            if (inRow < 2 && dice.nextInt(25) == 0) { fk = KINDS[dice.nextInt(KINDS.length)]; inRow++; faultsHit++; }
            else inRow = 0;
        }
        if (fk.equals("unplug")) { unplugged = true; return false; }
        if (fk.equals("cbwstall")) { wedge(); return false; }
        if (fk.equals("pull")) { l.card = false; }
        if (fk.equals("pullhang")) { l.card = false; state = HUNG; l.ua = 0x2800; return true; }
        if (fk.equals("swap") || fk.equals("swaphang")) {
            swapTo.card = true; swapTo.ua = 0x2800; luns[lun] = swapTo;
            if (fk.equals("swaphang")) state = HUNG; else { fail(6, 0x28, 0, in); swapTo.ua = 0; }
            return true;
        }
        if (fk.equals("swapsilent")) { swapTo.card = true; luns[lun] = swapTo; state = HUNG; return true; }
        if (fk.equals("samehang")) { l.ua = 0x2800; state = HUNG; return true; } // Lesegerät meldet 28 nach Reset, Karte dieselbe
        if (fk.equals("ua29")) { l.ua = 0x2900; }
        if (fk.equals("medium")) { fail(3, 0x11, 0, in); return true; }
        if (fk.equals("abort")) { fail(0xb, 0x47, 0, in); return true; }
        if (fk.equals("busy")) { fail(2, 4, 1, in); return true; }
        if (fk.equals("hang")) { state = HUNG; return true; }
        if (fk.equals("phase")) { status = 2; }
        if (fk.equals("cswstall")) cswStall = true;
        if (fk.equals("cswhang")) cswHang = true;
        if (fk.startsWith("cswtag")) cswBadTag = true;
        if (fk.startsWith("cswsig")) cswBadSig = true;

        if (op != 0x12 && op != 3 && l.ua != 0) {
            int u = l.ua;
            l.ua = 0;
            fail(6, u >> 8, u & 255, in);
            return true;
        }
        if (op != 0x12 && op != 3 && op != 0x1b && !l.card) { fail(2, 0x3a, 0, in); return true; }
        byte[] r;
        switch (op) {
            case 0x00: case 0x1b: case 0x1e: nodata(); return true;
            case 0x03:
                r = new byte[18];
                r[0] = 0x70; r[2] = (byte) key; r[7] = 10; r[12] = (byte) asc; r[13] = (byte) ascq;
                key = asc = ascq = 0;
                give(r, c[4] & 255); return true;
            case 0x12:
                r = new byte[36];
                r[0] = (byte) l.type; r[1] = (byte) (l.removable ? 0x80 : 0); r[2] = 4; r[3] = 2; r[4] = 31;
                put(r, 8, 8, l.vendor); put(r, 16, 16, l.product); put(r, 32, 4, "1.00");
                give(r, c[4] & 255); return true;
            case 0x1a:
                give(new byte[] {3, 0, (byte) (l.wp ? 0x80 : 0), 0}, c[4] & 255); return true;
            case 0x25:
                r = new byte[8];
                be32(r, 0, l.blocks > 0xffffffffL ? -1 : (int) (l.blocks - 1)); be32(r, 4, l.bs);
                give(r, 8); return true;
            case 0x9e:
                r = new byte[32];
                be32(r, 0, (int) ((l.blocks - 1) >> 32)); be32(r, 4, (int) (l.blocks - 1)); be32(r, 8, l.bs);
                give(r, u32be(c, 10)); return true;
            case 0x35:
                syncs++;
                if (!l.sync) { fail(5, 0x20, 0, in); return true; }
                nodata(); return true;
            case 0x28: case 0x88: case 0x2a: case 0x8a:
                break;
            default:
                bad("unbekannter Befehl " + op);
                fail(5, 0x20, 0, in); return true;
        }
        final boolean write = op == 0x2a || op == 0x8a;
        final long lba;
        int n;
        if (op < 0x80) { lba = u32be(c, 2) & 0xffffffffL; n = (c[7] & 255) << 8 | c[8] & 255; }
        else { lba = (long) u32be(c, 2) << 32 | u32be(c, 6) & 0xffffffffL; n = u32be(c, 10); }
        if (n * l.bs != hostLen) bad("Länge im CBW passt nicht zum CDB");
        if (in == write) bad("falsche Richtung");
        if (n > 128) bigCommands++;
        if (n > maxBlocksHang) { state = HUNG; return true; }
        if (lba + n > l.blocks) { bad("Zugriff hinter dem Ende"); fail(5, 0x21, 0, in); return true; }
        if ((c[1] & 8) != 0) {
            if (!l.fua) { fail(l.fuaStumm ? 0 : 5, l.fuaStumm ? 0 : 0x24, 0, in); return true; }
            fuaReads++;
        }
        if (write && l.wp) { fail(7, 0x27, 0, in); return true; }
        data = new byte[hostLen];
        // Fehler mitten in den Daten
        int cut = (hostLen / 2) & ~511;
        if (fk.equals("datastall")) { stallAt = cut; status = 1; key = 0xb; asc = 0x47; }
        if (fk.equals("datahang")) hangAt = cut;
        if (fk.equals("short")) { // sauber gemeldete Restbytes
            residueAdd = hostLen - cut;
            if (!write) { stallAt = cut; residueAdd = 0; }
            takeMax = cut;
        }
        if (fk.equals("cswdata")) { bugCswInData = true; }
        if (fk.equals("padded")) { residueAdd = hostLen - cut; }
        if (write) {
            writes++;
            state = DOUT;
            final boolean pulled = !l.card;
            final boolean lose = fk.equals("lose") || fk.endsWith("verloren") || swallowWrites;
            done = new Runnable() {
                public void run() {
                    if (pulled || lose) return;
                    try {
                        l.f.seek(lba * l.bs);
                        l.f.write(data, 0, Math.min(pos, takeMax) / l.bs * l.bs); // nur ganze Sektoren
                    } catch (IOException e) { throw new RuntimeException(e); }
                }
            };
        } else {
            try {
                l.f.seek(lba * l.bs);
                l.f.readFully(data);
            } catch (IOException e) { throw new RuntimeException(e); }
            if (fk.equals("padded")) Arrays.fill(data, cut, hostLen, (byte) 0);
            if (fk.equals("flip")) data[hostLen / 3] ^= 4;
            state = DIN;
            if (fk.equals("cswdata")) { data = Arrays.copyOf(data, cut); cswMissing = true; }
        }
        return true;
    }

    private void nodata() { state = STATUS; if (hostLen != 0) bad("Daten erwartet"); }

    private void give(byte[] r, int alloc) {
        data = Arrays.copyOf(r, Math.min(r.length, alloc));
        state = DIN;
    }

    private void fail(int k, int a, int q, boolean in) {
        key = k; asc = a; ascq = q;
        status = 1;
        if (hostLen == 0) { state = STATUS; return; }
        data = new byte[hostLen];
        if (in) { data = new byte[0]; state = DIN; stallAt = 0; }
        else { state = DOUT; stallAt = 0; done = new Runnable() { public void run() { } }; }
    }

    public synchronized int in(byte[] b, int off, int len, int t) {
        if (unplugged) return -1;
        if (t <= 0) bad("Zeitgrenze fehlt");
        if (haltIn) return -1;
        if (state == HUNG) return hang(t);
        if (state == DIN) {
            int avail = data.length - pos;
            int n = Math.min(avail, len);
            if (stallAt >= 0 && pos + n >= stallAt) {
                n = stallAt - pos;
                System.arraycopy(data, pos, b, off, n);
                pos += n;
                haltIn = true;
                state = STATUS;
                return n > 0 ? n : -1;
            }
            if (hangAt >= 0 && pos + n > hangAt) { state = HUNG; return hang(t); }
            System.arraycopy(data, pos, b, off, n);
            pos += n;
            if (pos == data.length) {
                if (cswMissing) { // das CSW klebt an den Daten
                    byte[] s = csw();
                    System.arraycopy(s, 0, b, off + n, 13);
                    state = IDLE;
                    return n + 13;
                }
                state = STATUS;
                if (pos < hostLen && n == len) bad("Host liest zu wenig");
                // kurze Antwort: ein kurzes Paket beendet sie, ein volles nicht -> Stall
                if (pos < hostLen && pos % 512 == 0) haltIn = true;
            }
            return n;
        }
        if (state == STATUS) {
            if (len != 13) bad("CSW mit " + len + " Byte gelesen");
            if (cswStall) { cswStall = false; haltIn = true; return -1; }
            if (cswHang) { state = HUNG; return hang(t); }
            byte[] s = csw();
            System.arraycopy(s, 0, b, off, 13);
            state = status == 2 ? WEDGED : IDLE;
            return 13;
        }
        if (state == IDLE) return hang(t);
        bad("Empfangen im Zustand " + state);
        return -1;
    }

    private byte[] csw() {
        byte[] s = new byte[13];
        le32(s, 0, cswBadSig ? 0x12345678 : 0x53425355);
        le32(s, 4, cswBadTag ? tag - 1 : tag);
        long res = hostLen - pos + residueAdd;
        if (alwaysResidue && hostLen > 36) res = hostLen;
        le32(s, 8, (int) res);
        s[12] = (byte) status;
        return s;
    }

    public synchronized void clearHalt(boolean in) {
        if (state == WEDGED) return; // erst der Reset hilft
        if (in) haltIn = false; else haltOut = false;
    }

    synchronized boolean halted(boolean in) { return in ? haltIn : haltOut; }

    public synchronized void reset() {
        resets++;
        state = IDLE; // Halts bleiben, bis der Host sie löst
    }

    static void put(byte[] r, int o, int n, String s) { for (int i = 0; i < n; i++) r[o + i] = (byte) (i < s.length() ? s.charAt(i) : ' '); }
    static int u32le(byte[] b, int o) { return b[o] & 255 | (b[o + 1] & 255) << 8 | (b[o + 2] & 255) << 16 | b[o + 3] << 24; }
    static int u32be(byte[] b, int o) { return b[o + 3] & 255 | (b[o + 2] & 255) << 8 | (b[o + 1] & 255) << 16 | b[o] << 24; }
    static void le32(byte[] b, int o, int v) { for (int i = 0; i < 4; i++) b[o + i] = (byte) (v >> 8 * i); }
    static void be32(byte[] b, int o, int v) { for (int i = 0; i < 4; i++) b[o + i] = (byte) (v >> 24 - 8 * i); }
}
