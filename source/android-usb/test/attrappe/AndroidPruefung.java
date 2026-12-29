package de.pandoraos.usb;

import android.content.Context;
import android.hardware.usb.*;
import android.os.Build;
import java.util.*;

/** AndroidUsb gegen nachgestellte Android-Klassen, mit Datenfolge (Toggle) auf beiden Seiten. */
public final class AndroidPruefung {
    static final UsbEndpoint IN = new UsbEndpoint(0x81, 2), OUT = new UsbEndpoint(2, 2);

    static final class Conn extends UsbDeviceConnection {
        final FakeReader r;
        final boolean hostResets; // xHCI setzt seine Datenfolge nach einem Stall selbst zurück, EHCI nicht
        int limit = Integer.MAX_VALUE, biggest, lostPackets, setIfs, maxLun = 0;
        boolean truncate, forced, released, closed;
        final int[] host = {1, 1}, dev = {0, 0}; // verschieden: so hinterlässt es der alte Treiber im schlimmsten Fall

        Conn(FakeReader r, boolean hostResets) { this.r = r; this.hostResets = hostResets; }
        public boolean claimInterface(UsbInterface i, boolean f) { forced = f; return true; }
        public boolean releaseInterface(UsbInterface i) { released = true; return true; }
        public void close() { closed = true; }
        public boolean setInterface(UsbInterface i) {
            setIfs++;
            host[0] = host[1] = dev[0] = dev[1] = 0;
            r.clearHalt(true); r.clearHalt(false);
            return true;
        }
        public int controlTransfer(int t, int q, int v, int i, byte[] b, int l, int to) {
            if (t == 0xA1 && q == 0xFE) { if (maxLun < 0) return -1; b[0] = (byte) maxLun; return 1; }
            if (t == 0x21 && q == 0xFF && i == 3) { r.reset(); return 0; }
            if (t == 2 && q == 1 && v == 0 && (i == 0x81 || i == 2)) { r.clearHalt(i == 0x81); dev[i == 0x81 ? 1 : 0] = 0; return 0; }
            throw new AssertionError("Steueranfrage " + t + " " + q + " " + i);
        }
        public int bulkTransfer(UsbEndpoint e, byte[] b, int o, int l, int t) {
            biggest = Math.max(biggest, l);
            if (l > limit) { if (!truncate) return -1; l = limit; }
            int k = e == IN ? 1 : 0;
            if (host[k] != dev[k] && !r.halted(k == 1)) { // erstes Paket geht verloren
                lostPackets++;
                host[k] = dev[k];
                try { Thread.sleep(t); } catch (InterruptedException x) { }
                return -1;
            }
            int n = k == 1 ? r.in(b, o, l, t) : r.out(b, o, l, t);
            if (n < 0 || n < l && r.halted(k == 1)) { if (hostResets) host[k] = 0; return -1; }
            int p = Math.max(1, (n + 511) / 512) & 1;
            host[k] ^= p; dev[k] ^= p;
            return n;
        }
    }

    static void check(boolean b, String s) { if (!b) throw new AssertionError(s); }

    public static void main(String[] a) throws Exception {
        Pruefung.dir = a[0];
        new java.io.File(a[0]).mkdirs();
        for (int api : new int[] {23, 27, 28, 34}) for (int target : new int[] {23, 34}) for (boolean xhci : new boolean[] {true, false}) for (String k : new String[] {"", "datastall", "cbwstall", "short", "phase", "cswstall", "hang", "medium", "enomem"}) {
            Build.VERSION.SDK_INT = api;
            FakeReader r = new FakeReader(Pruefung.marked(8000000000L, 512, 1));
            Conn c = new Conn(r, xhci);
            boolean small = api < 28 || target < 28;
            if (small) { c.limit = 16384; c.truncate = true; }
            if (k.equals("enomem")) c.limit = Math.min(c.limit, 16384);
            c.maxLun = -1;
            UsbDevice d = new UsbDevice(new UsbInterface(0, 3, 1, 1), new UsbInterface(3, 8, 6, 0x50, OUT, IN));
            d.conn = c;
            UsbManager m = new UsbManager();
            m.l.put("maus", new UsbDevice(new UsbInterface(0, 3, 1, 2)));
            m.l.put("uas", new UsbDevice(new UsbInterface(0, 8, 6, 0x62, OUT, IN)));
            m.l.put("leser", d);
            Context x = new Context();
            x.usb = m;
            x.info.targetSdkVersion = target;
            AndroidUsb u = new AndroidUsb(x);
            check(u.readers().size() == 1 && u.readers().get(0) == d, "Geräte");
            try { u.open(d); check(false, "ohne Erlaubnis"); } catch (DeviceException e) { check(e.code == DeviceException.NO_PERMISSION, "Code"); }
            final int[] got = {0};
            AndroidUsb.PermissionCallback cb = new AndroidUsb.PermissionCallback() { public void onResult(UsbDevice q, boolean ok) { got[0] = ok ? 1 : 2; } };
            m.answer = false; u.requestPermission(d, cb); check(got[0] == 2, "abgelehnt");
            m.answer = true; u.requestPermission(d, cb); check(got[0] == 1 && x.recv.isEmpty(), "erlaubt");
            check((m.last.flags & 1 << 26) != 0 && "de.test".equals(m.last.i.pkg) && (api < 33 || x.regFlags == 4), "PendingIntent");
            AndroidUsb.Connection q = u.open(d);
            UsbMassStorage s = q.storage();
            s.timeoutMs = 40; s.pauseMs = 1; s.readyMs = 500;
            BlockDevice b = s.openForWriting();
            byte[] w = Pruefung.rnd(3 << 20, 5), g = new byte[w.length];
            for (int op : new int[] {0x2a, 0x28}) if (k.length() > 0 && !k.equals("enomem")) r.fault(k, op, 3, 2);
            b.write(1234, w, 0, w.length / 512);
            b.read(1234, g, 0, w.length / 512);
            check(Arrays.equals(w, g) && Arrays.equals(w, Pruefung.file(r.luns[0], 1234, w.length / 512)), "Daten " + api + k);
            if (small) check(c.biggest == 16384, "Stücke " + c.biggest);
            else check(c.biggest == 131072, "Stücke " + c.biggest);
            check(c.forced, "force");
            if (k.equals("")) check(c.lostPackets == 0, "verlorene Pakete " + c.lostPackets);
            if (xhci && k.equals("datastall")) check(c.lostPackets == 0, "xHCI verlorene Pakete " + c.lostPackets);
            b.close(); q.close();
            check(c.released && c.closed, "freigegeben");
        }
        for (java.io.File f : new java.io.File(a[0]).listFiles()) f.delete();
        System.out.println("AndroidUsb: 144 Faelle gut");
    }
}
