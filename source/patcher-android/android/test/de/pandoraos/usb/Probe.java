package de.pandoraos.usb;

import de.pandoraos.patcher.Geraete;
import de.pandoraos.patcher.Karten;
import de.pandoraos.patcher.Kern;
import de.pandoraos.patcher.Modellgeraete;

import java.io.File;
import java.net.InetAddress;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Die App ohne Android: echter Kern, echte Karten- und Brückenklassen, simulierter Kartenleser.
 * Probe KERN ORDNER. ORDNER/leser: je Zeile ein Leser: Schlüssel Datei Byte erlaubt(0/1) [Fehler Befehl nach mal],
 * wird bei jeder Abfrage neu gelesen. Meldungen gehen nach stdout.
 */
public final class Probe {
    static final Map<String, FakeReader> DA = new HashMap<String, FakeReader>();
    static final Map<String, Boolean> JA = new HashMap<String, Boolean>();

    public static void main(String[] a) throws Exception {
        final File leser = new File(a[1], "leser");
        final Karten karten = new Karten(new Karten.Quelle() { public List<Karten.Leser> leser() { return liste(leser); } });
        String um = System.getenv("PROBE_USB"); // Anschluss von usbdienst.py
        final Geraete geraete = Modellgeraete.am(um == null ? 1 : Integer.parseInt(um), System.getenv("PROBE_NEIN") == null);
        final File akku = new File(a[1], "akku");
        Map<String, String> u = new HashMap<String, String>(System.getenv());
        u.put("PATCHER_HOME", a[1] + "/heim");
        u.put("HOME", a[1] + "/heim");
        u.put("PATCHER_DOWNLOADS", a[1] + "/Download");
        u.put("PATCHER_UTC_OFFSET", "3600");
        new File(a[1], "heim").mkdirs();
        final Kern k = new Kern(new File(a[0]), u, new Kern.Host() {
            public List<String> frage(String was, String[] f) throws Exception {
                if (was.equals("resolve")) {
                    List<String> l = new ArrayList<String>();
                    for (InetAddress x : InetAddress.getAllByName(f[0])) l.add(x.getHostAddress());
                    System.out.println("NAME " + f[0] + " " + l);
                    return l;
                }
                if (was.equals("cards")) return karten.liste();
                if (was.equals("allow")) { karten.fragen(f[0]); return null; }
                if (was.equals("open")) return karten.oeffnen(f[0], f[1].equals("write"));
                if (was.equals("close")) { karten.schliessen(f[0]); return null; }
                if (was.equals("info")) return Arrays.asList("phone: Probe");
                if (was.equals("share")) { System.out.println("TEILEN " + f[0].length()); return null; }
                if (was.equals("usb")) return geraete.liste();
                if (was.equals("usballow")) { geraete.fragen(f[0]); return null; }
                if (was.equals("usbopen")) return geraete.oeffnen(f[0], f[1].equals("hid"), Integer.parseInt(f[2]));
                if (was.equals("usbclose")) { geraete.schliessen(f[0]); return null; }
                if (was.equals("battery")) return Arrays.asList(akku.exists() ? new String(Files.readAllBytes(akku.toPath())).trim() : "17", "0");
                return null;
            }
            public void bereit(String url) { System.out.println("URL " + url); }
            public void arbeit(String z, String t, int p) { System.out.println("ARBEIT " + z + " " + p + " " + t); }
            public void protokoll(String z) { System.out.println("LOG " + z); }
            public void beendet() { System.out.println("KERN ENDE"); System.exit(3); }
        });
        Thread zieher = new Thread(new Runnable() { public void run() { // wer nicht mehr in der Datei steht, ist abgezogen
            while (true) {
                try {
                    Thread.sleep(30);
                    String t = leser.exists() ? new String(Files.readAllBytes(leser.toPath())) : "";
                    for (Map.Entry<String, FakeReader> e : new HashMap<String, FakeReader>(DA).entrySet()) {
                        if (!("\n" + t).contains("\n" + e.getKey() + " ")) e.getValue().unplugged = true;
                    }
                } catch (Exception e) { return; }
            }
        } });
        zieher.setDaemon(true);
        zieher.start();
        while (System.in.read() >= 0) { }
        k.beenden();
        karten.ende();
        geraete.ende();
        Thread.sleep(500);
        System.out.println(Modellgeraete.stand());
        int v = 0, w = 0;
        for (FakeReader r : DA.values()) { v += r.violations.size(); w += r.writes; }
        System.out.println("ENDE verstoesse=" + v + " schreibbefehle=" + w);
    }

    /** PROBE_MBS: so schnell ist der Leser höchstens. */
    static BulkPipe langsam(final FakeReader r) {
        final String m = System.getenv("PROBE_MBS");
        if (m == null) return r;
        final long ns = 1000 / Long.parseLong(m);
        return new BulkPipe() {
            void warte(int n) { if (n > 4096) java.util.concurrent.locks.LockSupport.parkNanos(n * ns); }
            public int out(byte[] b, int o, int l, int t) { warte(l); return r.out(b, o, l, t); }
            public int in(byte[] b, int o, int l, int t) { warte(l); return r.in(b, o, l, t); }
            public void clearHalt(boolean in) { r.clearHalt(in); }
            public void reset() { r.reset(); }
        };
    }

    static List<Karten.Leser> liste(File f) {
        List<Karten.Leser> l = new ArrayList<Karten.Leser>();
        try {
            for (String z : f.exists() ? Files.readAllLines(f.toPath()) : new ArrayList<String>()) {
                final String[] x = z.trim().split("\\s+");
                if (x.length < 4) continue;
                if (x[3].equals("1") && !JA.containsKey(x[0])) JA.put(x[0], true);
                l.add(new Karten.Leser() {
                    public String schluessel() { return x[0]; }
                    public String name() { return "USB 3.0 Card Reader"; }
                    public boolean erlaubt() { return JA.containsKey(x[0]); }
                    public void fragen() { JA.put(x[0], true); }
                    public Karten.Verbindung oeffnen() throws java.io.IOException {
                        FakeReader r = DA.get(x[0]);
                        if (r == null) {
                            r = new FakeReader(new FakeReader.Lun(x[1], Long.parseLong(x[2]), 512));
                            if (x.length == 5) r.luns[0].wp = x[4].equals("wp");
                            if (x.length > 7) r.fault(x[4], Integer.decode(x[5]), Integer.parseInt(x[6]), Integer.parseInt(x[7]));
                            if (System.getenv("NS1081") != null) { r.luns[0].fua = false; r.luns[0].fuaStumm = true; } // lehnt FUA mit 00/00/00 ab
                            DA.put(x[0], r);
                        }
                        final UsbMassStorage s = UsbMassStorage.openForTest(langsam(r), 0, 2000, 4000);
                        return new Karten.Verbindung() {
                            public UsbMassStorage speicher() { return s; }
                            public void close() { }
                        };
                    }
                });
            }
        } catch (java.io.IOException e) { throw new RuntimeException(e); }
        return l;
    }
}
