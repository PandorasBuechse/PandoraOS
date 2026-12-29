package de.pandoraos.patcher;

import de.pandoraos.usb.BlockDevice;
import de.pandoraos.usb.BlockServer;
import de.pandoraos.usb.DeviceException;
import de.pandoraos.usb.UsbMassStorage;

import java.io.Closeable;
import java.io.IOException;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;

/**
 * Welche Karten gerade in Kartenlesern stecken. Jede bekommt eine Nummer; wird sie gewechselt oder neu
 * eingesteckt, gibt es eine neue. Geschrieben wird nur auf die Nummer, die der Nutzer bestätigt hat.
 * Kommt ohne Android aus.
 */
public final class Karten {
    /** Ein angeschlossener Kartenleser. */
    public interface Leser {
        /** Eindeutig, auch nach erneutem Einstecken. */
        String schluessel();
        String name();
        boolean erlaubt();
        /** Lässt Android den Nutzer fragen. */
        void fragen();
        Verbindung oeffnen() throws IOException;
    }

    public interface Verbindung extends Closeable {
        UsbMassStorage speicher();
        void close();
    }

    public interface Quelle { List<Leser> leser(); }

    private static final class Eintrag {
        int nummer;
        Leser leser;
        Verbindung v;
        BlockServer server;
        boolean geschrieben;
        byte[] abdruck;
    }

    private final Quelle quelle;
    private final Map<String, Eintrag> da = new HashMap<String, Eintrag>();
    private int zaehler;

    public Karten(Quelle q) { quelle = q; }

    /** Je Lesegerät sechs Felder: Nummer, Zustand (ok, empty, ask, no), Name, Größe, Schreibschutz (1), Text. */
    public synchronized List<String> liste() {
        List<String> aus = new ArrayList<String>();
        List<Leser> jetzt = quelle.leser();
        List<String> keys = new ArrayList<String>();
        for (Leser l : jetzt) keys.add(l.schluessel());
        for (Iterator<Map.Entry<String, Eintrag>> i = da.entrySet().iterator(); i.hasNext(); ) {
            Map.Entry<String, Eintrag> e = i.next();
            if (!keys.contains(e.getKey())) {
                loslassen(e.getValue());
                i.remove();
            }
        }
        for (Leser l : jetzt) {
            Eintrag e = da.get(l.schluessel());
            if (e == null) {
                e = new Eintrag();
                e.nummer = ++zaehler;
                e.leser = l;
                da.put(l.schluessel(), e);
            }
            if (e.v != null && e.server == null && !nochDa(e)) loslassen(e);
            String zustand = "ok", text = "";
            if (e.v == null) {
                if (!l.erlaubt()) zustand = "ask";
                else try {
                    aufnehmen(e);
                } catch (DeviceException x) {
                    zustand = x.code == DeviceException.NO_CARD ? "empty" : x.code == DeviceException.NO_PERMISSION ? "ask" : "no";
                    text = x.getMessage();
                } catch (IOException x) {
                    zustand = "no";
                    text = "Das Lesegerät antwortet nicht richtig. Bitte neu einstecken.";
                }
            }
            String name = l.name();
            long groesse = 0;
            boolean schutz = false;
            if (e.v != null) {
                try {
                    UsbMassStorage.Info i = e.v.speicher().info();
                    if (!i.name().isEmpty()) name = i.name();
                    groesse = i.size();
                    schutz = i.writeProtected;
                } catch (DeviceException x) {
                    zustand = "no";
                    text = x.getMessage();
                }
            }
            aus.addAll(Arrays.asList(String.valueOf(e.nummer), zustand, name, String.valueOf(groesse), schutz ? "1" : "0", text));
        }
        return aus;
    }

    private void aufnehmen(Eintrag e) throws IOException {
        Verbindung v = e.leser.oeffnen();
        boolean gut = false;
        try {
            v.speicher().info(); // mehrere Karten im Leser: abgelehnt
            BlockDevice d = v.speicher().openReadOnly();
            byte[] a = abdruck(d);
            d.close();
            e.v = v;
            e.abdruck = a;
            e.nummer = ++zaehler;
            gut = true;
        } finally {
            if (!gut) v.close();
        }
    }

    private static boolean nochDa(Eintrag e) {
        try {
            e.v.speicher().openReadOnly().close(); // liest einen Block; meldet auch eine gewechselte Karte
            return true;
        } catch (IOException x) {
            return false;
        }
    }

    /** Ein paar Stellen der Karte: eine unbemerkt gewechselte fällt damit auf. */
    private static byte[] abdruck(BlockDevice d) throws IOException {
        int bs = d.blockSize(), n = 32768 / bs;
        long z = d.blockCount();
        long[] wo = {0, 32768L * 512 / bs, z / 2, z - n};
        byte[] b = new byte[wo.length * n * bs];
        for (int i = 0; i < wo.length; i++) d.read(wo[i], b, i * n * bs, n);
        return b;
    }

    private static void loslassen(Eintrag e) {
        if (e.server != null) {
            try { e.server.close(); } catch (IOException x) { /* Karte weg */ }
            e.server = null;
        }
        if (e.v != null) e.v.close();
        e.v = null;
        e.abdruck = null;
    }

    private Eintrag suchen(String nummer) {
        for (Eintrag e : da.values()) if (String.valueOf(e.nummer).equals(nummer)) return e;
        return null;
    }

    public synchronized void fragen(String nummer) {
        Eintrag e = suchen(nummer);
        if (e != null) e.leser.fragen();
    }

    /** Adresse und Token der Brücke zu dieser Karte. */
    public synchronized List<String> oeffnen(String nummer, boolean schreiben) throws IOException {
        Eintrag e = suchen(nummer);
        if (e == null || e.v == null) {
            throw new DeviceException(DeviceException.CHANGED, "die gewählte Karte ist nicht mehr da oder hat sich geändert: bitte neu auswählen");
        }
        if (e.server != null) throw new DeviceException(DeviceException.BAD_REQUEST, "Die Karte wird gerade benutzt.");
        BlockDevice d = e.v.speicher().openReadOnly();
        boolean gleich = Arrays.equals(abdruck(d), e.abdruck);
        d.close();
        if (!gleich) {
            loslassen(e);
            throw new DeviceException(DeviceException.CHANGED, "Die Karte wurde gewechselt. Bitte von vorn beginnen.");
        }
        d = schreiben ? e.v.speicher().openForWriting() : e.v.speicher().openReadOnly();
        e.server = new BlockServer(d, schreiben);
        e.geschrieben = schreiben;
        e.server.start();
        return Arrays.asList(e.server.address(), e.server.tokenHex());
    }

    public synchronized void schliessen(String nummer) {
        Eintrag e = suchen(nummer);
        if (e == null || e.server == null) return;
        try { e.server.close(); } catch (IOException x) { /* der Kern hat den Fehler schon */ }
        e.server = null;
        if (e.geschrieben) loslassen(e); // sie ist jetzt eine andere: neu ansehen, neue Nummer
    }

    public synchronized void ende() {
        for (Eintrag e : da.values()) loslassen(e);
        da.clear();
    }
}
