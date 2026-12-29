package de.pandoraos.usb;

import java.io.*;
import java.net.*;
import java.util.Arrays;
import java.util.Random;

/** Hängt den simulierten Leser über USB/IP an den Linux-Kernel: prüft den Simulator gegen dessen Treiber.
 *  UsbipServer DATEI BYTES fehler|gut -> druckt den Port, ein Klient, siehe kerneltest.py */
public final class UsbipServer {
    static final byte[] DEV = {18, 1, 0, 2, 0, 0, 0, 64, 0x6b, 0x1d, 4, 1, 0, 1, 1, 2, 3, 1};
    static final byte[] CONF = {9, 2, 32, 0, 1, 1, 0, (byte) 0x80, 50, 9, 4, 0, 0, 2, 8, 6, 0x50, 0,
        7, 5, (byte) 0x81, 2, 0, 2, 0, 7, 5, 2, 2, 0, 2, 0};

    public static void main(String[] a) throws Exception {
        final FakeReader r = new FakeReader(new FakeReader.Lun(a[0], Long.parseLong(a[1]), 512));
        ServerSocket ss = new ServerSocket(0, 1, InetAddress.getByName("127.0.0.1"));
        System.out.println(ss.getLocalPort());
        Socket s = ss.accept();
        s.setTcpNoDelay(true);
        DataInputStream in = new DataInputStream(new BufferedInputStream(s.getInputStream(), 1 << 18));
        DataOutputStream out = new DataOutputStream(new BufferedOutputStream(s.getOutputStream(), 1 << 18));
        try {
            while (true) {
                int cmd = in.readInt(), seq = in.readInt();
                in.readInt();
                boolean dirIn = in.readInt() == 1;
                int ep = in.readInt();
                if (cmd == 2) { // UNLINK: alles ist schon beantwortet
                    in.skipBytes(28);
                    out.writeInt(4); out.writeInt(seq); out.write(new byte[12 + 4 + 24]);
                    out.flush();
                    continue;
                }
                in.readInt();
                int len = in.readInt();
                in.skipBytes(12);
                byte[] setup = new byte[8];
                in.readFully(setup);
                byte[] data = new byte[len];
                if (!dirIn) in.readFully(data);
                int n;
                if (ep == 0) n = control(r, setup, data);
                else if (dirIn) n = r.in(data, 0, len, 200);
                else {
                    n = r.out(data, 0, len, 200);
                    if (a[2].equals("fehler") && r.dice == null && r.writes > 0) r.dice = new Random(3);
                }
                out.writeInt(3); out.writeInt(seq); out.write(new byte[12]);
                out.writeInt(n < 0 ? -32 : 0);
                out.writeInt(Math.max(n, 0));
                out.writeInt(0); out.writeInt(0); out.writeInt(0); out.write(new byte[8]);
                if (dirIn && n > 0) out.write(data, 0, n);
                out.flush();
            }
        } catch (IOException e) {
            System.out.println("ENDE verstoesse=" + r.violations + " fehler=" + r.faultsHit + " resets=" + r.resets + " schreibbefehle=" + r.writes);
        }
    }

    static int control(FakeReader r, byte[] s, byte[] d) {
        int t = s[0] & 255, q = s[1] & 255, v = (s[2] & 255) | (s[3] & 255) << 8, i = s[4] & 255;
        if (t == 0x80 && q == 6) {
            if (v >> 8 == 1) return copy(DEV, d);
            if (v >> 8 == 2) return copy(CONF, d);
            if (v >> 8 == 3) {
                String x = (v & 255) == 0 ? "\u0409" : (v & 255) == 3 ? "0001" : "PANDORA Pruefer";
                byte[] b = new byte[2 + 2 * x.length()];
                b[0] = (byte) b.length; b[1] = 3;
                for (int k = 0; k < x.length(); k++) { b[2 + 2 * k] = (byte) x.charAt(k); b[3 + 2 * k] = (byte) (x.charAt(k) >> 8); }
                return copy(b, d);
            }
            return -1;
        }
        if (t == 0x80 && q == 0) return copy(new byte[] {0, 0}, d);
        if (t == 0 || t == 1) { if (q == 9) r.reset(); r.clearHalt(true); r.clearHalt(false); return 0; } // SET_CONFIGURATION, SET_INTERFACE
        if (t == 2 && q == 1) { r.clearHalt(i == 0x81); return 0; }
        if (t == 0xA1 && q == 0xFE) { d[0] = 0; return 1; }
        if (t == 0x21 && q == 0xFF) { r.reset(); return 0; }
        return -1;
    }

    static int copy(byte[] a, byte[] d) { int n = Math.min(a.length, d.length); System.arraycopy(a, 0, d, 0, n); return n; }
}
