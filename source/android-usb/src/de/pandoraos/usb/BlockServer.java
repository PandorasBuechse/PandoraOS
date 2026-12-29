package de.pandoraos.usb;

import java.io.Closeable;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.BufferedOutputStream;
import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.util.Arrays;

/** Gibt ein BlockDevice über 127.0.0.1 an genau einen Klienten mit Token. Siehe PROTOKOLL.md. */
public final class BlockServer implements Closeable {
    private static final int MAX_BYTES = 4 << 20;
    private static final int LOGIN_MS = 3000;
    private static final byte[] MAGIC = {'P', 'D', 'B', '1'};

    private final BlockDevice dev;
    private final boolean allowWrite;
    private final ServerSocket server;
    private final byte[] token = new byte[32];
    private Socket client;
    private boolean closed;
    private Thread thread;

    public BlockServer(BlockDevice dev, boolean allowWrite) throws IOException {
        this.dev = dev;
        this.allowWrite = allowWrite;
        new SecureRandom().nextBytes(token);
        server = new ServerSocket();
        server.bind(new InetSocketAddress(InetAddress.getByAddress(new byte[] {127, 0, 0, 1}), 0), 4);
    }

    public int port() { return server.getLocalPort(); }

    public String address() { return "127.0.0.1:" + port(); }

    public String tokenHex() {
        StringBuilder s = new StringBuilder();
        for (byte b : token) s.append(String.format("%02x", b & 0xff));
        return s.toString();
    }

    public synchronized void start() {
        if (thread != null || closed) return;
        thread = new Thread(new Runnable() {
            public void run() { serve(); }
        }, "BlockServer");
        thread.setDaemon(true);
        thread.start();
    }

    /** Beendet die Verbindung und schließt das Gerät. Wartet auf einen laufenden Zugriff. */
    public void close() throws IOException {
        Thread t;
        synchronized (this) {
            closed = true;
            quiet(server);
            if (client != null) quiet(client);
            t = thread;
        }
        if (t != null && t != Thread.currentThread()) {
            try {
                t.join();
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
            }
        }
        dev.close();
    }

    private void serve() {
        try {
            Socket s = login();
            if (s != null) talk(s);
        } catch (IOException e) {
            // Verbindung weg: aufräumen
        } finally {
            quiet(server);
            synchronized (this) {
                if (client != null) quiet(client);
            }
            quiet(dev);
        }
    }

    /** Wartet auf den ersten Klienten mit richtigem Token. */
    private Socket login() throws IOException {
        while (true) {
            Socket s = server.accept();
            boolean good = false;
            try {
                byte[] b = new byte[MAGIC.length + token.length];
                long end = System.nanoTime() + LOGIN_MS * 1000000L;
                int n = 0;
                while (n < b.length) {
                    int left = (int) ((end - System.nanoTime()) / 1000000);
                    if (left <= 0) break;
                    s.setSoTimeout(left);
                    int r = s.getInputStream().read(b, n, b.length - n);
                    if (r < 0) break;
                    n += r;
                }
                good = n == b.length & Arrays.equals(Arrays.copyOf(b, MAGIC.length), MAGIC)
                        & MessageDigest.isEqual(Arrays.copyOfRange(b, MAGIC.length, b.length), token);
                if (good) {
                    synchronized (this) {
                        if (closed) return null;
                        client = s;
                    }
                    quiet(server);
                    s.setSoTimeout(0);
                    s.setTcpNoDelay(true);
                    s.getOutputStream().write(0);
                    return s;
                }
            } catch (IOException e) {
                if (good) throw e;
            } finally {
                if (!good) quiet(s);
            }
        }
    }

    private void talk(Socket s) throws IOException {
        DataInputStream in = new DataInputStream(s.getInputStream());
        DataOutputStream out = new DataOutputStream(new BufferedOutputStream(s.getOutputStream(), 65536));
        int bs = dev.blockSize();
        int maxBlocks = MAX_BYTES / bs;
        byte[] buf = new byte[MAX_BYTES];
        while (true) {
            int op = in.readUnsignedByte();
            long lba = in.readLong();
            int blocks = in.readInt();
            boolean range = blocks > 0 && blocks <= maxBlocks && lba >= 0 && lba <= dev.blockCount() - blocks;
            boolean stop = false;
            try {
                switch (op) {
                    case 1:
                        byte[] name = utf8(dev.name());
                        out.writeByte(0);
                        out.writeInt(bs);
                        out.writeLong(dev.blockCount());
                        out.writeInt(maxBlocks);
                        out.writeInt((allowWrite ? 1 : 0) | (dev instanceof DirectRead ? 2 : 0));
                        out.writeShort(name.length);
                        out.write(name);
                        break;
                    case 2:
                    case 6:
                        if (!range) throw bad();
                        boolean fua = false;
                        if (op == 6 && dev instanceof DirectRead) fua = ((DirectRead) dev).readDirect(lba, buf, 0, blocks);
                        else dev.read(lba, buf, 0, blocks);
                        out.writeByte(0);
                        if (op == 6) out.writeByte(fua ? 1 : 0);
                        out.write(buf, 0, blocks * bs);
                        break;
                    case 3:
                        if (blocks < 0 || blocks > maxBlocks) {
                            stop = true;
                            throw bad();
                        }
                        in.readFully(buf, 0, blocks * bs); // erst alles da haben, dann schreiben
                        if (!range) throw bad();
                        if (!allowWrite) {
                            throw new DeviceException(DeviceException.WRITE_PROTECTED, "Die Karte ist nur zum Lesen geöffnet.");
                        }
                        dev.write(lba, buf, 0, blocks);
                        out.writeByte(0);
                        break;
                    case 4:
                        dev.flush();
                        out.writeByte(0);
                        break;
                    case 5:
                        stop = true;
                        dev.close();
                        out.writeByte(0);
                        break;
                    default:
                        stop = true;
                        throw new DeviceException(DeviceException.BAD_REQUEST, "Unbekannte Anfrage " + op + ".");
                }
            } catch (DeviceException e) {
                error(out, e.code, e.getMessage());
            } catch (RuntimeException e) {
                error(out, DeviceException.IO, "Interner Fehler: " + e);
            }
            out.flush();
            if (stop) return;
        }
    }

    private static DeviceException bad() {
        return new DeviceException(DeviceException.BAD_REQUEST, "Zugriff außerhalb der Karte.");
    }

    private static void error(DataOutputStream out, int code, String text) throws IOException {
        byte[] t = utf8(String.valueOf(text));
        out.writeByte(1);
        out.writeByte(code);
        out.writeShort(t.length);
        out.write(t);
    }

    private static byte[] utf8(String s) throws IOException {
        if (s.length() > 1000) s = s.substring(0, 1000);
        return s.getBytes("UTF-8");
    }

    private static void quiet(Closeable c) {
        try {
            c.close();
        } catch (IOException e) {
            // egal
        }
    }
}
