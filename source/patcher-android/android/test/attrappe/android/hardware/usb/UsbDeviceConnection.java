package android.hardware.usb;
import java.io.*;
import java.net.Socket;
import java.util.*;
/** Verhält sich wie usbfs: Aufträge der Reihe nach, abgezogen heißt: alle offenen kommen leer zurück, dann null. Zählt Verstöße. */
public class UsbDeviceConnection {
    public static final List<String> VERSTOSS = Collections.synchronizedList(new ArrayList<String>());
    public static volatile int offeneVerbindungen;
    private final Socket s; private final DataInputStream ein; private final DataOutputStream aus;
    private final Deque<UsbRequest> lesen = new ArrayDeque<UsbRequest>(), schreiben = new ArrayDeque<UsbRequest>(), fertig = new ArrayDeque<UsbRequest>();
    private final Deque<byte[]> pakete = new ArrayDeque<byte[]>();
    private final Set<Integer> mein = new HashSet<Integer>();
    private boolean tot, zu, dtr; private final UsbDevice d;
    UsbDeviceConnection(Socket s, UsbDevice d) throws IOException {
        this.s = s; this.d = d; s.setTcpNoDelay(true); s.setSendBufferSize(65536); offeneVerbindungen++;
        ein = new DataInputStream(new BufferedInputStream(s.getInputStream())); aus = new DataOutputStream(new BufferedOutputStream(s.getOutputStream()));
        aus.write(("AUF " + d.schluessel + "\n").getBytes()); aus.flush();
        if (ein.readByte() != 1) { offeneVerbindungen--; throw new IOException("weg"); }
        Thread a = new Thread(this::empfang); a.setDaemon(true); a.start(); Thread b = new Thread(this::senden); b.setDaemon(true); b.start();
    }
    private void empfang() {
        try { while (true) { byte[] p = new byte[ein.readUnsignedShort()]; ein.readFully(p); synchronized (this) { while (pakete.size() > 256) wait(); pakete.add(p); fuellen(); } } }
        catch (Exception e) { sterben(); }
    }
    private void fuellen() { // je Auftrag endet der Empfang erst mit einem kurzen Paket oder einem vollen Puffer
        while (!lesen.isEmpty() && !pakete.isEmpty()) {
            UsbRequest r = lesen.peek(); byte[] p = pakete.poll();
            if (r.b.position() + p.length > r.n) { VERSTOSS.add("Puffer zu klein"); }
            r.b.put(p); notifyAll();
            if (p.length < r.e.max || r.b.position() == r.n) { lesen.poll(); fertig(r); }
        }
    }
    private void fertig(UsbRequest r) { fertig.add(r); notifyAll(); }
    private void senden() {
        try { while (true) {
            UsbRequest r; synchronized (this) { while (schreiben.isEmpty() && !tot) wait(); if (tot) return; r = schreiben.peek(); }
            byte[] x = new byte[r.n]; for (int i = 0; i < r.n; i++) x[i] = r.b.get(i);
            for (int o = 0; o < x.length; o += r.e.max) { int n = Math.min(r.e.max, x.length - o); aus.writeShort(n); aus.write(x, o, n); }
            aus.flush(); if (ein == null) return;
            synchronized (this) { if (schreiben.peek() != r) continue; schreiben.poll(); r.b.position(r.n); fertig(r); }
        } } catch (Exception e) { sterben(); }
    }
    private synchronized void sterben() { if (tot) return; tot = true; for (UsbRequest r : lesen) fertig(r); for (UsbRequest r : schreiben) { r.b.position(0); fertig(r); } lesen.clear(); schreiben.clear(); notifyAll(); }
    synchronized boolean reihe(UsbRequest r) {
        if (zu) VERSTOSS.add("Auftrag nach close"); if (tot || zu) return false;
        if (!mein.contains((r.e.adresse & 15) - 1)) VERSTOSS.add("Schnittstelle nicht übernommen");
        r.offen = true; if (r.e.getDirection() == 128) { r.b.position(0); lesen.add(r); fuellen(); } else schreiben.add(r); notifyAll(); return true;
    }
    synchronized boolean weg(UsbRequest r) { if (lesen.remove(r) || schreiben.remove(r)) { if (r.e.getDirection() == 0) r.b.position(0); fertig(r); return true; } return false; }
    public UsbRequest requestWait() {
        synchronized (this) {
            try { while (fertig.isEmpty() && !tot && !zu) wait(); } catch (InterruptedException e) { return null; }
            UsbRequest r = fertig.poll(); if (r != null) r.offen = false; return r;
        }
    }
    public synchronized boolean claimInterface(UsbInterface f, boolean mitGewalt) { if (!mitGewalt) VERSTOSS.add("ohne Gewalt"); mein.add(f.id); return !tot; }
    public synchronized boolean releaseInterface(UsbInterface f) { return mein.remove(f.id); }
    public synchronized int controlTransfer(int typ, int was, int wert, int index, byte[] b, int n, int zeit) {
        if (zu) VERSTOSS.add("controlTransfer nach close"); if (d.l.get(index).klasse != 2) VERSTOSS.add("Steuerbefehl an falsche Schnittstelle"); if (was == 0x22) dtr = wert == 3; return tot ? -1 : n;
    }
    public synchronized void close() { if (zu) VERSTOSS.add("zweimal close"); else offeneVerbindungen--; zu = true; for (Deque<UsbRequest> q : Arrays.asList(lesen, schreiben, fertig)) { for (UsbRequest r : q) r.offen = false; q.clear(); } notifyAll(); try { s.close(); } catch (IOException e) { } }
}
