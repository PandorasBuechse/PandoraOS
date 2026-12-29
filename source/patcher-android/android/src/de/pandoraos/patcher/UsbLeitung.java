package de.pandoraos.patcher;

import android.hardware.usb.UsbConstants;
import android.hardware.usb.UsbDevice;
import android.hardware.usb.UsbDeviceConnection;
import android.hardware.usb.UsbEndpoint;
import android.hardware.usb.UsbInterface;
import android.hardware.usb.UsbManager;
import android.hardware.usb.UsbRequest;

import java.io.IOException;
import java.nio.ByteBuffer;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.List;

/**
 * Ein serieller Anschluss (CDC-ACM) oder der Lademodus des P1 (HID) direkt über USB. Alles läuft über UsbRequest:
 * bulkTransfer mit Zeitgrenze verliert Daten, die gerade halb da sind, und unterscheidet „nichts gekommen“ nicht von „abgezogen“.
 */
final class UsbLeitung implements Geraete.Leitung {
    private static final int LESER = 16, STUECK = 16384, FLUG = 32; // bis Android 8.1 höchstens 16384 Byte je Auftrag

    private final UsbDeviceConnection c;
    private final List<UsbInterface> itf = new ArrayList<UsbInterface>();
    private final UsbEndpoint aus;
    private final int steuer; // Nummer der CDC-Steuerschnittstelle, -1: HID
    private final boolean hid;
    private final Deque<UsbRequest> frei = new ArrayDeque<UsbRequest>(); // Schreibaufträge
    private final List<UsbRequest> alle = new ArrayList<UsbRequest>();
    private final Deque<byte[]> da = new ArrayDeque<byte[]>();
    private int unterwegs, beiAndroid; // Schreibaufträge; alle Aufträge, die Android noch hat
    private boolean weg, zu;
    private String grund = "Das Gerät ist nicht mehr am USB.";

    UsbLeitung(UsbManager m, UsbDevice d, boolean hid, int baud) throws IOException {
        this.hid = hid;
        UsbInterface daten = null, st = null;
        for (int i = 0; i < d.getInterfaceCount(); i++) {
            UsbInterface f = d.getInterface(i);
            int typ = hid ? UsbConstants.USB_ENDPOINT_XFER_INT : UsbConstants.USB_ENDPOINT_XFER_BULK;
            if (ende(f, typ, true) == null || ende(f, typ, false) == null) continue;
            if (hid ? f.getInterfaceClass() == 3 : f.getInterfaceClass() == 10) {
                // Netzwerk über USB sieht bei den Daten gleich aus: es zählt die Steuerschnittstelle davor
                UsbInterface v = hid ? null : acm(d, i);
                if (!hid && v == null) continue;
                daten = f;
                st = v;
                break;
            }
        }
        if (daten == null) throw new IOException(hid ? "Der Lademodus antwortet nicht." : "Das Gerät hat keinen seriellen Anschluss.");
        try {
            c = m.openDevice(d);
        } catch (RuntimeException e) { // gerade abgezogen oder keine Erlaubnis
            throw new IOException("Das Gerät lässt sich nicht öffnen. Bitte neu anstecken.");
        }
        if (c == null) throw new IOException("Das Gerät lässt sich nicht öffnen. Bitte neu anstecken.");
        int typ = hid ? UsbConstants.USB_ENDPOINT_XFER_INT : UsbConstants.USB_ENDPOINT_XFER_BULK;
        aus = ende(daten, typ, false);
        steuer = st == null ? -1 : st.getId();
        boolean gut = false;
        try {
            for (UsbInterface f : st == null ? new UsbInterface[] {daten} : new UsbInterface[] {st, daten}) {
                if (!c.claimInterface(f, true)) throw new IOException("Android gibt das Gerät nicht frei. Bitte neu anstecken und andere Apps schließen.");
                itf.add(f);
            }
            if (st != null) { // wie der Treiber am PC: 8N1 und „Anschluss offen“
                byte[] l = {(byte) baud, (byte) (baud >> 8), (byte) (baud >> 16), (byte) (baud >> 24), 0, 0, 8};
                c.controlTransfer(0x21, 0x20, 0, steuer, l, l.length, 2000);
                c.controlTransfer(0x21, 0x22, 3, steuer, null, 0, 2000);
            }
            UsbEndpoint ein = ende(daten, typ, true);
            // je Auftrag genau ein Paket: ein größerer käme erst zurück, wenn das Gerät ein kurzes Paket schickt
            for (int i = 0; i < LESER; i++) {
                UsbRequest r = auftrag(ein, ByteBuffer.allocateDirect(ein.getMaxPacketSize()));
                if (!r.queue((ByteBuffer) r.getClientData(), ein.getMaxPacketSize())) throw new IOException("Das Gerät antwortet nicht. Bitte neu anstecken.");
                beiAndroid++;
            }
            for (int i = 0; i < (hid ? FLUG : 2); i++) frei.add(auftrag(aus, ByteBuffer.allocateDirect(hid ? 4096 : STUECK)));
            gut = true;
        } finally {
            if (!gut) freigeben();
        }
        Thread t = new Thread(new Runnable() { public void run() { warten(); } }, "USB");
        t.setDaemon(true);
        t.start();
    }

    private UsbRequest auftrag(UsbEndpoint e, ByteBuffer b) throws IOException {
        UsbRequest r = new UsbRequest();
        if (!r.initialize(c, e)) throw new IOException("Das Gerät antwortet nicht. Bitte neu anstecken.");
        r.setClientData(b);
        alle.add(r);
        return r;
    }

    /** Die ACM-Steuerschnittstelle zur Datenschnittstelle an Stelle i, sonst null. */
    private static UsbInterface acm(UsbDevice d, int i) {
        for (int k = i - 1; k >= 0; k--) {
            UsbInterface f = d.getInterface(k);
            if (f.getInterfaceClass() == 10) continue; // weitere Einstellungen derselben Daten
            return f.getInterfaceClass() == 2 && f.getInterfaceSubclass() == 2 && f.getInterfaceProtocol() != 0xff ? f : null;
        }
        return null;
    }

    private static UsbEndpoint ende(UsbInterface f, int typ, boolean ein) {
        for (int i = 0; i < f.getEndpointCount(); i++) {
            UsbEndpoint e = f.getEndpoint(i);
            if (e.getType() == typ && e.getDirection() == (ein ? UsbConstants.USB_DIR_IN : UsbConstants.USB_DIR_OUT)) return e;
        }
        return null;
    }

    /** Der einzige Ort, der auf fertige Aufträge wartet; gibt am Ende auch alles frei. */
    private void warten() {
        int leer = 0;
        try {
            while (true) {
                UsbRequest r = c.requestWait();
                if (r == null) return;
                ByteBuffer b = (ByteBuffer) r.getClientData();
                synchronized (this) {
                    beiAndroid--;
                    if (zu) {
                        if (beiAndroid <= 0) return;
                        continue;
                    }
                    if (r.getEndpoint() == aus || r.getEndpoint().getAddress() == aus.getAddress()) {
                        if (b.position() != b.limit()) { grund = "Das Gerät hat die Daten nicht vollständig angenommen."; return; }
                        unterwegs--;
                        frei.add(r);
                        notifyAll();
                        continue;
                    }
                    int n = b.position();
                    leer = n == 0 ? leer + 1 : 0;
                    if (leer > 200) return; // nur noch Fehler: der Anschluss ist tot, Android sagt es nicht
                    byte[] x = new byte[n];
                    b.flip();
                    b.get(x);
                    if (n > 0) { da.add(x); notifyAll(); }
                    b.clear();
                    if (!r.queue(b, b.capacity())) return;
                    beiAndroid++;
                }
            }
        } catch (RuntimeException e) {
            /* abgezogen */
        } finally {
            synchronized (this) { weg = true; notifyAll(); }
            freigeben();
        }
    }

    public synchronized byte[] lesen() {
        try {
            while (da.isEmpty() && !weg && !zu) wait();
        } catch (InterruptedException e) {
            return null;
        }
        return zu ? null : da.poll(); // was noch kam, bevor es weg war, zählt
    }

    public void schreiben(byte[] b) throws IOException {
        for (int o = 0; o < b.length; ) {
            int n = Math.min(b.length - o, hid ? 4096 : STUECK);
            synchronized (this) {
                while (frei.isEmpty() && !weg && !zu) warte();
                if (weg || zu) throw new IOException(grund);
                UsbRequest r = frei.poll();
                ByteBuffer p = (ByteBuffer) r.getClientData();
                p.clear();
                p.put(b, o, n);
                p.flip();
                if (!r.queue(p, n)) throw new IOException(grund);
                unterwegs++;
                beiAndroid++;
            }
            o += n;
        }
    }

    public synchronized void fertig() throws IOException {
        while (unterwegs > 0 && !weg && !zu) warte();
        if (unterwegs > 0) throw new IOException(grund);
    }

    private void warte() throws IOException {
        try { wait(); } catch (InterruptedException e) { throw new IOException(grund); }
    }

    /** Bricht die offenen Aufträge ab; warten() bekommt sie zurück und gibt frei. */
    public void close() {
        synchronized (this) {
            if (zu) return;
            zu = true;
            notifyAll();
            if (weg) return;
            if (steuer >= 0) c.controlTransfer(0x21, 0x22, 0, steuer, null, 0, 500);
            for (UsbRequest r : alle) r.cancel();
        }
    }

    private synchronized void freigeben() {
        for (UsbRequest r : alle) r.cancel();
        for (UsbInterface f : itf) c.releaseInterface(f);
        itf.clear();
        c.close(); // zuerst: danach fasst Android die Aufträge nicht mehr an
        for (UsbRequest r : alle) r.close();
        alle.clear();
    }
}
