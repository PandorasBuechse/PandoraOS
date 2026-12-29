package de.pandoraos.patcher;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.Closeable;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;

/**
 * Die Air Units, VRX und Flugsteuerungen am USB. Jedes bekommt beim Anstecken eine neue Nummer. Geöffnet wird eine Nummer;
 * ihre Daten gehen über 127.0.0.1 an den Kern, der sich mit einem Token meldet. Kommt ohne Android aus.
 *
 * Zum Gerät:   u32 Länge, Daten. Vom Gerät: u8 Art, u32 Länge, Inhalt.
 * Art 0: Daten. Art 1: so viele Bytes (u32) hat das Gerät angenommen. Art 2: es ist weg (Text). Zahlen: höchstes Byte zuerst.
 */
public final class Geraete {
    public interface Geraet {
        /** Eindeutig, auch nach erneutem Einstecken. */
        String schluessel();
        int hersteller();
        int produkt();
        String name();
        /** Leer, solange Android den Zugriff nicht erlaubt. */
        String seriennummer();
        /** Klassen der Schnittstellen in ihrer Reihenfolge. */
        int[] klassen();
        boolean erlaubt();
        /** Lässt Android den Nutzer fragen. */
        void fragen();
        /** hid: der Lademodus; sonst der serielle Anschluss. */
        Leitung oeffnen(boolean hid, int baud) throws IOException;
    }

    public interface Leitung extends Closeable {
        /** Wartet auf das nächste Paket; null: das Gerät ist weg oder die Leitung geschlossen. */
        byte[] lesen();
        /** Kehrt zurück, wenn das Gerät alles angenommen hat. Bei hid ist ein Aufruf ein Rahmen und wartet nur, bis er eingereiht ist. */
        void schreiben(byte[] b) throws IOException;
        /** Wartet, bis alle Rahmen angenommen sind. */
        void fertig() throws IOException;
        void close();
    }

    public interface Quelle { List<Geraet> geraete(); }

    private static final class Eintrag { int nummer; Geraet g; Bruecke b; }

    private final Quelle quelle;
    private final Map<String, Eintrag> da = new HashMap<String, Eintrag>();
    private int zaehler;

    public Geraete(Quelle q) { quelle = q; }

    /** Je Gerät sieben Felder: Nummer, Hersteller, Produkt (hex), erlaubt (1), Name, Seriennummer, Klassen (hex, Komma). */
    public synchronized List<String> liste() {
        abgleichen();
        List<String> aus = new ArrayList<String>();
        for (Eintrag e : sortiert()) {
            StringBuilder k = new StringBuilder();
            for (int x : e.g.klassen()) k.append(k.length() > 0 ? "," : "").append(String.format("%02x", x));
            boolean ja = e.g.erlaubt();
            aus.addAll(Arrays.asList(String.valueOf(e.nummer), String.format("%04x", e.g.hersteller()), String.format("%04x", e.g.produkt()),
                    ja ? "1" : "0", leer(e.g.name()), ja ? leer(e.g.seriennummer()) : "", k.toString()));
        }
        return aus;
    }

    private static String leer(String s) { return s == null ? "" : s.trim(); }

    private void abgleichen() {
        List<String> keys = new ArrayList<String>();
        for (Geraet g : quelle.geraete()) {
            keys.add(g.schluessel());
            if (da.containsKey(g.schluessel())) continue;
            Eintrag e = new Eintrag();
            e.nummer = ++zaehler;
            e.g = g;
            da.put(g.schluessel(), e);
        }
        for (Iterator<Map.Entry<String, Eintrag>> i = da.entrySet().iterator(); i.hasNext(); ) {
            Map.Entry<String, Eintrag> e = i.next();
            if (keys.contains(e.getKey())) continue;
            if (e.getValue().b != null) e.getValue().b.close();
            i.remove();
        }
    }

    private List<Eintrag> sortiert() {
        List<Eintrag> l = new ArrayList<Eintrag>(da.values());
        java.util.Collections.sort(l, new java.util.Comparator<Eintrag>() {
            public int compare(Eintrag a, Eintrag b) { return a.nummer - b.nummer; }
        });
        return l;
    }

    private Eintrag suchen(String nummer) throws IOException {
        abgleichen();
        for (Eintrag e : da.values()) if (String.valueOf(e.nummer).equals(nummer)) return e;
        throw new IOException("Das Gerät ist nicht mehr angesteckt.");
    }

    public synchronized void fragen(String nummer) throws IOException { suchen(nummer).g.fragen(); }

    /** Adresse und Token. Nur eine Leitung je Gerät. */
    public synchronized List<String> oeffnen(String nummer, boolean hid, int baud) throws IOException {
        Eintrag e = suchen(nummer);
        if (e.b != null && !e.b.zu) throw new IOException("Das Gerät wird gerade benutzt.");
        if (!e.g.erlaubt()) throw new IOException("Android hat den Zugriff auf das Gerät nicht erlaubt.");
        Leitung l = e.g.oeffnen(hid, baud);
        try {
            e.b = new Bruecke(l, hid);
        } catch (IOException x) {
            l.close();
            throw x;
        }
        return Arrays.asList("127.0.0.1:" + e.b.tor.getLocalPort(), e.b.token);
    }

    public void schliessen(String nummer) {
        Bruecke b = null;
        synchronized (this) {
            for (Eintrag e : da.values()) if (String.valueOf(e.nummer).equals(nummer)) b = e.b;
        }
        if (b != null) b.close();
    }

    public synchronized void ende() {
        for (Eintrag e : da.values()) if (e.b != null) e.b.close();
        da.clear();
    }

    private static final class Bruecke implements Closeable {
        final Leitung l;
        final boolean hid;
        final ServerSocket tor;
        final String token;
        volatile boolean zu;
        private Socket s;
        private DataOutputStream aus;

        Bruecke(Leitung l, boolean hid) throws IOException {
            this.l = l;
            this.hid = hid;
            byte[] t = new byte[32];
            new SecureRandom().nextBytes(t);
            StringBuilder b = new StringBuilder();
            for (byte x : t) b.append(String.format("%02x", x & 0xff));
            token = b.toString();
            tor = new ServerSocket();
            tor.bind(new InetSocketAddress(InetAddress.getByAddress(new byte[] {127, 0, 0, 1}), 0), 4);
            faden("USB-Schreiben", new Runnable() { public void run() { annehmen(); } });
        }

        private static void faden(String name, Runnable r) {
            Thread t = new Thread(r, name);
            t.setDaemon(true);
            t.start();
        }

        /** Wartet auf den Kern (10 s), dann gehen seine Daten zum Gerät. Endet er, wird das Gerät frei. */
        private void annehmen() {
            try {
                long ende = System.currentTimeMillis() + 10000;
                DataInputStream ein = null;
                while (ein == null) {
                    int rest = (int) (ende - System.currentTimeMillis());
                    if (rest <= 0) return;
                    tor.setSoTimeout(rest);
                    Socket k = tor.accept();
                    k.setSoTimeout(3000);
                    k.setTcpNoDelay(true);
                    DataInputStream d = new DataInputStream(new BufferedInputStream(k.getInputStream(), 65536));
                    byte[] t = new byte[64];
                    try {
                        d.readFully(t);
                    } catch (IOException x) {
                        k.close();
                        continue;
                    }
                    if (!MessageDigest.isEqual(t, token.getBytes("US-ASCII"))) { k.close(); continue; }
                    k.setSoTimeout(0);
                    synchronized (this) {
                        if (zu) { k.close(); return; }
                        s = k;
                        aus = new DataOutputStream(new BufferedOutputStream(k.getOutputStream(), 65536));
                    }
                    ein = d;
                }
                tor.close();
                faden("USB-Lesen", new Runnable() { public void run() { lesen(); } });
                int offen = 0;
                while (true) {
                    int n = ein.readInt();
                    if (n < 0 || n > 1 << 20 || hid && n > 4096) throw new IOException("Länge " + n);
                    byte[] b = new byte[n];
                    ein.readFully(b);
                    l.schreiben(b);
                    offen += n;
                    if (hid && ein.available() > 0) continue;
                    l.fertig();
                    senden(1, new byte[] {(byte) (offen >> 24), (byte) (offen >> 16), (byte) (offen >> 8), (byte) offen});
                    offen = 0;
                }
            } catch (IOException e) {
                try { senden(2, String.valueOf(e.getMessage()).getBytes("UTF-8")); } catch (IOException x) { /* der Kern ist weg */ }
            } finally {
                close();
            }
        }

        private void lesen() {
            try {
                for (byte[] b; (b = l.lesen()) != null; ) if (b.length > 0) senden(0, b);
                senden(2, new byte[0]);
            } catch (IOException e) {
                /* der Kern ist weg */
            } finally {
                close();
            }
        }

        private void senden(int art, byte[] b) throws IOException {
            DataOutputStream a;
            synchronized (this) { a = aus; }
            if (a == null) return;
            synchronized (a) {
                a.writeByte(art);
                a.writeInt(b.length);
                a.write(b);
                a.flush();
            }
        }

        public void close() {
            Socket k;
            synchronized (this) {
                if (zu) return;
                zu = true;
                k = s;
            }
            l.close();
            try { tor.close(); } catch (IOException e) { /* zu */ }
            if (k != null) try { k.close(); } catch (IOException e) { /* zu */ }
        }
    }
}
