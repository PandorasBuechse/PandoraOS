package de.pandoraos.usb;

import java.io.File;
import java.io.IOException;
import java.util.Arrays;
import java.util.Random;

/** Prüfungen der Bibliothek gegen den simulierten Kartenleser. Aufruf: Pruefung ORDNER [Startwert] */
public final class Pruefung {
    static final long GB = 1000000000L;
    static String dir;
    static int ok, bad;
    static int nr;
    static long seed = 1;

    interface Test { void run() throws Exception; }

    static void test(String name, Test t) {
        for (File f : new File(dir).listFiles()) f.delete();
        try {
            t.run();
            ok++;
            System.out.println("ok    " + name);
        } catch (Throwable e) {
            bad++;
            System.out.println("FEHLER " + name + ": " + e);
            StackTraceElement[] s = e.getStackTrace();
            for (int i = 0; i < Math.min(4, s.length); i++) System.out.println("         " + s[i]);
        }
    }

    static void check(boolean b, String s) { if (!b) throw new AssertionError(s); }

    static FakeReader.Lun lun(long bytes, int bs) throws IOException { return new FakeReader.Lun(dir + "/k" + nr++, bytes, bs); }

    static FakeReader.Lun marked(long bytes, int bs, int mark) throws IOException {
        FakeReader.Lun l = lun(bytes, bs);
        byte[] b = new byte[1 << 20];
        new Random(mark).nextBytes(b);
        l.f.seek(0);
        l.f.write(b);
        return l;
    }

    static UsbMassStorage open(FakeReader r) throws IOException { return UsbMassStorage.openForTest(r, r.luns.length - 1, 40, 4000); }

    static void clean(FakeReader r) { check(r.violations.isEmpty(), "Verstöße: " + r.violations); }

    static DeviceException expect(int code, Test t) throws Exception {
        try {
            t.run();
        } catch (DeviceException e) {
            check(e.code == code, "Code " + e.code + " statt " + code + ": " + e.getMessage());
            return e;
        }
        throw new AssertionError("kein Fehler, erwartet Code " + code);
    }

    static byte[] rnd(int n, long s) { byte[] b = new byte[n]; new Random(s).nextBytes(b); return b; }

    static byte[] file(FakeReader.Lun l, long lba, int blocks) throws IOException {
        byte[] b = new byte[blocks * l.bs];
        l.f.seek(lba * l.bs);
        l.f.readFully(b);
        return b;
    }

    static void refused(final FakeReader r, int code) throws Exception {
        expect(code, new Test() { public void run() throws Exception { open(r); } });
        check(r.writes == 0, "geschrieben");
        clean(r);
    }

    /** Ein Fehler beim Schreiben oder Lesen, der sich beheben lassen muss. */
    static void transientFault(final String kind, final int bs, final boolean write) {
        test(kind + (write ? " beim Schreiben" : " beim Lesen") + ", " + bs + "er Sektoren", new Test() { public void run() throws Exception {
            for (int times = 1; times <= 2; times++) {
                FakeReader r = new FakeReader(marked(8 * GB, bs, 1));
                BlockDevice d = open(r).openForWriting();
                byte[] w = rnd(1 << 20, 7);
                int n = w.length / bs;
                if (!write) { r.luns[0].f.seek(5000L * bs); r.luns[0].f.write(w); }
                r.fault(kind, write ? 0x2a : 0x28, 3, times);
                byte[] got = new byte[w.length];
                if (write) { d.write(5000, w, 0, n); d.flush(); got = file(r.luns[0], 5000, n); }
                else d.read(5000, got, 0, n);
                check(Arrays.equals(got, w), "Daten falsch");
                check(r.faultsHit == times, "Fehler kam " + r.faultsHit + "-mal");
                d.close();
                clean(r);
            }
        } });
    }

    static void permanent(final String kind, final int code, final boolean write) {
        test(kind + (write ? " beim Schreiben" : " beim Lesen") + " dauerhaft -> Code " + code, new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            r.swapTo = marked(8 * GB, 512, 2);
            final byte[] before = file(r.swapTo, 0, 4096);
            final BlockDevice d = open(r).openForWriting();
            final byte[] w = rnd(1 << 20, 7);
            r.fault(kind, write ? 0x2a : 0x28, 3, kind.matches("pull.*|swap.*|unplug") ? 1 : 1000);
            expect(code, new Test() { public void run() throws Exception { if (write) d.write(100, w, 0, 2048); else d.read(100, w, 0, 2048); } });
            if (code == DeviceException.REMOVED || code == DeviceException.CHANGED) { // bleibt gesperrt, auch mit neuer Karte
                for (FakeReader.Lun l : r.luns) l.card = true;
                int n = r.writes;
                expect(code, new Test() { public void run() throws Exception { d.write(9000, w, 0, 1); } });
                check(r.writes == n, "nach dem Fehler geschrieben");
            }
            check(Arrays.equals(before, file(r.swapTo, 0, 4096)), "fremde Karte beschrieben");
            clean(r);
        } });
    }

    static void torture(final int bs, final double rate, final long seed) {
        test("Zufallsfolge mit Fehlern, " + bs + "er Sektoren, Startwert " + seed, new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, bs, 1));
            BlockDevice d = open(r).openForWriting();
            java.io.RandomAccessFile ref = new java.io.RandomAccessFile(dir + "/ref", "rw");
            ref.setLength(8 * GB);
            ref.write(rnd(1 << 20, 1));
            Random x = new Random(seed);
            String[] kinds = {"datastall", "cbwstall", "short", "hang", "datahang", "phase", "cswstall", "cswhang", "cswtag", "cswsig", "abort", "busy", "ua29", "samehang", "medium", "padded"};
            long total = 8 * GB / bs;
            int hits = 0;
            for (int i = 0; i < 1500; i++) {
                int n = 1 + x.nextInt(x.nextInt(4) == 0 ? (1 << 20) / bs : 16);
                long lba = x.nextInt(4096);
                if (x.nextInt(4) == 0) lba = total - n - x.nextInt(100);
                r.faults.clear();
                if (x.nextDouble() < rate) r.fault(kinds[x.nextInt(kinds.length)], x.nextBoolean() ? -2 : 0x2a, x.nextInt(3), 1 + x.nextInt(2));
                byte[] b = new byte[n * bs];
                int h = r.faultsHit;
                if (x.nextBoolean()) {
                    x.nextBytes(b);
                    d.write(lba, b, 0, n);
                    ref.seek(lba * bs);
                    ref.write(b);
                } else {
                    d.read(lba, b, 0, n);
                    byte[] e = new byte[b.length];
                    ref.seek(lba * bs);
                    ref.readFully(e);
                    check(Arrays.equals(b, e), "Lesen falsch in Schritt " + i);
                }
                if (r.faultsHit > h) hits++;
            }
            r.faults.clear();
            d.close();
            byte[] a = new byte[1 << 20], b = new byte[1 << 20];
            for (long p : new long[] {0, 1 << 20, 2 << 20, 3 << 20, 4 << 20, 8 * GB - (1 << 20)}) {
                ref.seek(p); ref.readFully(a);
                r.luns[0].f.seek(p); r.luns[0].f.readFully(b);
                check(Arrays.equals(a, b), "Karte falsch ab " + p);
            }
            ref.close();
            clean(r);
            check(rate == 0 || hits > 50, "nur " + hits + " Fehler gekommen");
        } });
    }

    public static void main(String[] a) throws Exception {
        dir = a[0];
        if (a.length > 1) seed = Long.parseLong(a[1]);
        new File(dir).mkdirs();

        test("Karte finden, nichts schreiben vor dem Öffnen", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(32 * GB, 512, 1));
            r.luns[0].ua = 0x2800;
            UsbMassStorage m = open(r);
            check(m.info().size() == 32 * GB / 512 * 512 && m.info().name().equals("PANDORA SD/MMC Pruefer"), "Info " + m.info().name());
            final BlockDevice ro = m.openReadOnly();
            expect(DeviceException.WRITE_PROTECTED, new Test() { public void run() throws Exception { ro.write(0, new byte[512], 0, 1); } });
            ro.close();
            expect(DeviceException.CLOSED, new Test() { public void run() throws Exception { ro.read(0, new byte[512], 0, 1); } });
            check(r.writes == 0, "geschrieben");
            clean(r);
        } });
        test("zwei LUNs, Karte im zweiten", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(lun(8 * GB, 512), marked(16 * GB, 512, 1));
            r.luns[0].card = false;
            UsbMassStorage m = open(r);
            check(m.info().lun == 1, "falsches LUN");
            BlockDevice d = m.openForWriting();
            byte[] w = rnd(4096, 3);
            d.write(77, w, 0, 8);
            check(Arrays.equals(w, file(r.luns[1], 77, 8)), "nicht im zweiten LUN");
            check(Arrays.equals(new byte[4096], file(r.luns[0], 77, 8)), "im ersten LUN geschrieben");
            clean(r);
        } });
        test("zwei Karten: erst nach Auswahl", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1), marked(16 * GB, 512, 2));
            final UsbMassStorage m = open(r);
            check(m.cards().size() == 2, "Anzahl");
            expect(DeviceException.REFUSED, new Test() { public void run() throws Exception { m.openForWriting(); } });
            m.select(1);
            check(m.openForWriting().blockCount() == 16 * GB / 512, "falsche Karte");
            clean(r);
        } });
        test("keine Karte", new Test() { public void run() throws Exception { FakeReader r = new FakeReader(lun(8 * GB, 512)); r.luns[0].card = false; refused(r, DeviceException.NO_CARD); } });
        test("Festplatte (kein RMB) abgelehnt", new Test() { public void run() throws Exception { FakeReader r = new FakeReader(lun(8 * GB, 512)); r.luns[0].removable = false; refused(r, DeviceException.REFUSED); } });
        test("CD-Laufwerk abgelehnt", new Test() { public void run() throws Exception { FakeReader r = new FakeReader(lun(8 * GB, 512)); r.luns[0].type = 5; refused(r, DeviceException.REFUSED); } });
        test("unter 1 GB abgelehnt", new Test() { public void run() throws Exception { refused(new FakeReader(lun(GB - 512, 512)), DeviceException.REFUSED); } });
        for (final int bs : new int[] {512, 4096}) {
            test("über 2 TB abgelehnt, " + bs, new Test() { public void run() throws Exception { refused(new FakeReader(new FakeReader.Lun(null, (1L << 41) + bs, bs)), DeviceException.REFUSED); } });
            test("genau 2 TiB, letzter Block, " + bs, new Test() { public void run() throws Exception {
                FakeReader r = new FakeReader(lun(1L << 41, bs));
                UsbMassStorage m = open(r);
                BlockDevice d = m.openForWriting();
                byte[] w = rnd(bs * 3, 5);
                d.write(d.blockCount() - 3, w, 0, 3);
                m.force16 = true;
                byte[] g = new byte[bs * 3];
                d.read(d.blockCount() - 3, g, 0, 3);
                check(Arrays.equals(w, g), "Daten");
                d.write(d.blockCount() - 7, w, 0, 3);
                check(Arrays.equals(w, file(r.luns[0], d.blockCount() - 7, 3)), "WRITE(16)");
                clean(r);
            } });
        }
        test("Schreibschutz", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            r.luns[0].wp = true;
            final UsbMassStorage m = open(r);
            expect(DeviceException.WRITE_PROTECTED, new Test() { public void run() throws Exception { m.openForWriting(); } });
            m.openReadOnly().read(0, new byte[512], 0, 1);
            // Schieber erst danach umgelegt
            r.luns[0].wp = false;
            final FakeReader r2 = new FakeReader(marked(8 * GB, 512, 1));
            final BlockDevice d = open(r2).openForWriting();
            r2.luns[0].wp = true;
            expect(DeviceException.WRITE_PROTECTED, new Test() { public void run() throws Exception { d.write(0, new byte[512], 0, 1); } });
            clean(r); clean(r2);
        } });
        test("außerhalb der Karte", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            final BlockDevice d = open(r).openForWriting();
            for (final long l : new long[] {-1, d.blockCount(), d.blockCount() - 1, Long.MAX_VALUE}) {
                expect(DeviceException.BAD_REQUEST, new Test() { public void run() throws Exception { d.write(l, new byte[1024], 0, 2); } });
            }
            check(r.writes == 0, "geschrieben");
            clean(r);
        } });
        test("Karte zwischen Suchen und Öffnen gewechselt", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            final UsbMassStorage m = open(r);
            r.luns[0] = marked(8 * GB, 512, 2);
            r.luns[0].ua = 0x2800;
            expect(DeviceException.CHANGED, new Test() { public void run() throws Exception { m.openForWriting(); } });
            check(r.writes == 0, "geschrieben");
        } });
        test("Lesegerät ohne FUA und SYNCHRONIZE CACHE", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            BlockDevice d = open(r).openForWriting();
            byte[] w = rnd(1 << 20, 9), g = new byte[1 << 20];
            d.write(0, w, 0, 2048);
            check(((DirectRead) d).readDirect(0, g, 0, 2048) && Arrays.equals(w, g) && r.fuaReads > 0, "FUA");
            d.flush();
            check(r.syncs == 1, "SYNC");
            r.luns[0].fua = r.luns[0].sync = false;
            Arrays.fill(g, (byte) 0);
            check(!((DirectRead) d).readDirect(0, g, 0, 2048) && Arrays.equals(w, g), "ohne FUA");
            d.flush();
            d.flush();
            clean(r);
        } });
        test("Lesegerät lehnt FUA ohne Begründung ab (NS1081: 00/00/00)", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            r.luns[0].fua = false;
            r.luns[0].fuaStumm = true;
            BlockDevice d = open(r).openForWriting();
            byte[] w = rnd(1 << 20, 9), g = new byte[1 << 20];
            d.write(0, w, 0, 2048);
            d.flush();
            check(!((DirectRead) d).readDirect(0, g, 0, 2048) && Arrays.equals(w, g), "ohne FUA");
            check(!((DirectRead) d).readDirect(0, g, 0, 2048) && Arrays.equals(w, g), "zweites Mal");
            clean(r);
        } });
        test("Lesegerät verträgt nur 64 KiB", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            r.maxBlocksHang = 128;
            BlockDevice d = open(r).openForWriting();
            byte[] w = rnd(1 << 20, 9);
            d.write(0, w, 0, 2048);
            check(Arrays.equals(w, file(r.luns[0], 0, 2048)), "Daten");
            check(r.bigCommands == 1, "große Befehle: " + r.bigCommands);
        } });
        test("Lesegerät meldet immer Restbytes", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
            r.alwaysResidue = true;
            BlockDevice d = open(r).openForWriting();
            byte[] w = rnd(1 << 20, 9);
            d.write(0, w, 0, 2048);
            check(Arrays.equals(w, file(r.luns[0], 0, 2048)), "Daten");
        } });
        test("Fehler schon beim Suchen", new Test() { public void run() throws Exception {
            for (int op : new int[] {0, 0x12, 0x25, 0x1a, 0x28}) for (String k : new String[] {"cbwstall", "cswstall", "cswtag", "phase", "hang"}) {
                FakeReader r = new FakeReader(marked(8 * GB, 512, 1));
                r.fault(k, op, 0, 1);
                UsbMassStorage m = open(r);
                check(m.info().blockCount == 8 * GB / 512 && r.faultsHit == 1, k + "/" + op);
                clean(r);
            }
        } });
        for (String k : new String[] {"datastall", "cbwstall", "short", "hang", "datahang", "phase", "cswstall", "cswhang", "cswtag", "cswsig", "abort", "busy", "medium", "ua29", "samehang", "padded"}) {
            for (int bs : new int[] {512, 4096}) { transientFault(k, bs, true); transientFault(k, bs, false); }
        }
        transientFault("cswdata", 512, false);
        transientFault("cswtag-verloren", 512, true); // alte Antwort, der Befehl selbst ging verloren
        transientFault("cswsig-verloren", 512, true);
        test("leere Karte gegen leere Karte getauscht", new Test() { public void run() throws Exception {
            FakeReader r = new FakeReader(lun(8 * GB, 512));
            r.swapTo = lun(8 * GB, 512);
            final BlockDevice d = open(r).openForWriting();
            r.fault("swaphang", 0x2a, 0, 1);
            expect(DeviceException.CHANGED, new Test() { public void run() throws Exception { d.write(0, rnd(512, 1), 0, 1); } });
            check(Arrays.equals(new byte[512], file(r.swapTo, 0, 1)), "fremde Karte beschrieben");
            clean(r);
        } });
        permanent("pull", DeviceException.REMOVED, true);
        permanent("pull", DeviceException.REMOVED, false);
        permanent("pullhang", DeviceException.REMOVED, true);
        permanent("unplug", DeviceException.REMOVED, true);
        permanent("unplug", DeviceException.REMOVED, false);
        permanent("swap", DeviceException.CHANGED, true);
        permanent("swaphang", DeviceException.CHANGED, true);
        permanent("swapsilent", DeviceException.CHANGED, true);
        permanent("medium", DeviceException.MEDIUM, true);
        permanent("medium", DeviceException.MEDIUM, false);
        permanent("short", DeviceException.IO, true);
        permanent("phase", DeviceException.IO, true);
        for (int i = 0; i < 4; i++) { torture(512, 0.3, seed + i); torture(4096, 0.3, seed + 100 + i); }
        System.out.println(ok + " gut, " + bad + " fehlerhaft");
        for (File f : new File(dir).listFiles()) f.delete();
        System.exit(bad == 0 ? 0 : 1);
    }
}
