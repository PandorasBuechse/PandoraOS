package de.pandoraos.usb;

import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.hardware.usb.UsbConstants;
import android.hardware.usb.UsbDevice;
import android.hardware.usb.UsbDeviceConnection;
import android.hardware.usb.UsbEndpoint;
import android.hardware.usb.UsbInterface;
import android.hardware.usb.UsbManager;
import android.os.Build;

import java.io.Closeable;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

/** Kartenleser an der USB-Buchse des Handys (USB-Host, ohne Root). */
public final class AndroidUsb {
    /** Kommt im Hauptthread. */
    public interface PermissionCallback {
        void onResult(UsbDevice device, boolean granted);
    }

    private static final int SAFE_CHUNK = 16384;   // bis Android 8.1 die Obergrenze von bulkTransfer
    private static final int LARGE_CHUNK = 131072; // darüber; geht bei einem Fehler von selbst zurück
    private static final int FLAG_IMMUTABLE = 1 << 26;
    private static final int RECEIVER_NOT_EXPORTED = 4;

    private final Context context;
    private final UsbManager manager;

    public AndroidUsb(Context context) {
        this.context = context.getApplicationContext();
        this.manager = (UsbManager) context.getSystemService(Context.USB_SERVICE);
    }

    /** false: Das Handy hat keinen USB-Host, ein Kartenleser kann nicht gehen. */
    public boolean supported() {
        return manager != null && context.getPackageManager().hasSystemFeature("android.hardware.usb.host");
    }

    /** Alle angeschlossenen Geräte, die Massenspeicher über Bulk-Only sind. */
    public List<UsbDevice> readers() {
        List<UsbDevice> l = new ArrayList<UsbDevice>();
        if (manager == null) return l;
        for (UsbDevice d : manager.getDeviceList().values()) {
            if (storageInterface(d) != null) l.add(d);
        }
        return l;
    }

    public boolean hasPermission(UsbDevice d) { return manager.hasPermission(d); }

    /** Fragt den Nutzer; hat er schon zugestimmt, kommt die Antwort sofort. */
    public void requestPermission(final UsbDevice device, final PermissionCallback cb) {
        if (manager.hasPermission(device)) {
            cb.onResult(device, true);
            return;
        }
        final String action = context.getPackageName() + ".USB_ERLAUBNIS." + System.nanoTime();
        BroadcastReceiver r = new BroadcastReceiver() {
            @Override
            public void onReceive(Context c, Intent i) {
                context.unregisterReceiver(this);
                // Nicht das Extra auswerten: Bei einem unveränderlichen PendingIntent fehlt es.
                cb.onResult(device, manager.hasPermission(device));
            }
        };
        register(r, new IntentFilter(action));
        Intent i = new Intent(action).setPackage(context.getPackageName());
        manager.requestPermission(device, PendingIntent.getBroadcast(context, 0, i,
                Build.VERSION.SDK_INT >= 23 ? FLAG_IMMUTABLE : 0));
    }

    private void register(BroadcastReceiver r, IntentFilter f) {
        if (Build.VERSION.SDK_INT >= 33) { // ab Ziel-API 34 Pflicht; die Methode fehlt in android-23.jar
            try {
                Context.class.getMethod("registerReceiver", BroadcastReceiver.class, IntentFilter.class, int.class)
                        .invoke(context, r, f, RECEIVER_NOT_EXPORTED);
                return;
            } catch (ReflectiveOperationException e) {
                // dann wie früher
            }
        }
        context.registerReceiver(r, f);
    }

    /**
     * Übernimmt das Lesegerät (Android gibt die Karte dabei frei) und sucht die Karte. Liest nur.
     * Nicht im Hauptthread aufrufen: dauert bis zu einigen Sekunden.
     */
    public Connection open(UsbDevice d) throws IOException {
        if (!manager.hasPermission(d)) {
            throw new DeviceException(DeviceException.NO_PERMISSION, "Android hat den Zugriff auf das Lesegerät nicht erlaubt.");
        }
        UsbInterface itf = storageInterface(d);
        if (itf == null) throw new DeviceException(DeviceException.REFUSED, "Das angeschlossene Gerät ist kein Kartenleser.");
        UsbDeviceConnection c;
        try {
            c = manager.openDevice(d);
        } catch (RuntimeException e) { // gerade abgezogen
            c = null;
        }
        if (c == null) {
            throw new DeviceException(DeviceException.IO, "Das Lesegerät lässt sich nicht öffnen. Bitte neu einstecken.");
        }
        boolean ok = false;
        try {
            if (!c.claimInterface(itf, true)) {
                throw new DeviceException(DeviceException.IO,
                        "Android gibt das Lesegerät nicht frei. Bitte neu einstecken und andere Apps schließen.");
            }
            // Nimmt nach dem Speichertreiber von Android die Datenfolge auf beiden Seiten auf null.
            if (Build.VERSION.SDK_INT >= 21) c.setInterface(itf);
            byte[] m = new byte[1];
            int n = c.controlTransfer(0xA1, 0xFE, 0, itf.getId(), m, 1, 2000);
            int maxLun = n == 1 && m[0] > 0 && m[0] < 16 ? m[0] : 0;
            Connection r = new Connection(c, itf, UsbMassStorage.open(new Pipe(c, itf, chunk()), maxLun));
            ok = true;
            return r;
        } finally {
            if (!ok) {
                c.releaseInterface(itf);
                c.close();
            }
        }
    }

    /** Ein übernommenes Lesegerät. */
    public static final class Connection implements Closeable {
        private final UsbDeviceConnection c;
        private final UsbInterface itf;
        private final UsbMassStorage storage;
        private boolean closed;

        Connection(UsbDeviceConnection c, UsbInterface itf, UsbMassStorage storage) {
            this.c = c;
            this.itf = itf;
            this.storage = storage;
        }

        public UsbMassStorage storage() { return storage; }

        /** Erst das BlockDevice (oder den BlockServer) schließen, dann dies. */
        public synchronized void close() {
            if (closed) return;
            closed = true;
            c.releaseInterface(itf);
            c.close();
        }
    }

    private int chunk() {
        // Android 9 kürzt nicht mehr, aber nur für Apps, die auch dafür gebaut sind.
        return Build.VERSION.SDK_INT >= 28 && context.getApplicationInfo().targetSdkVersion >= 28 ? LARGE_CHUNK : SAFE_CHUNK;
    }

    private static UsbInterface storageInterface(UsbDevice d) {
        for (int i = 0; i < d.getInterfaceCount(); i++) {
            UsbInterface f = d.getInterface(i);
            if (f.getInterfaceClass() == UsbConstants.USB_CLASS_MASS_STORAGE && f.getInterfaceSubclass() == 6
                    && f.getInterfaceProtocol() == 0x50 && endpoint(f, true) != null && endpoint(f, false) != null) {
                return f;
            }
        }
        return null;
    }

    private static UsbEndpoint endpoint(UsbInterface f, boolean in) {
        for (int i = 0; i < f.getEndpointCount(); i++) {
            UsbEndpoint e = f.getEndpoint(i);
            if (e.getType() == UsbConstants.USB_ENDPOINT_XFER_BULK
                    && e.getDirection() == (in ? UsbConstants.USB_DIR_IN : UsbConstants.USB_DIR_OUT)) {
                return e;
            }
        }
        return null;
    }

    private static final class Pipe implements ShrinkablePipe {
        private final UsbDeviceConnection c;
        private final UsbInterface itf;
        private final UsbEndpoint in, out;
        private int chunk;

        Pipe(UsbDeviceConnection c, UsbInterface itf, int chunk) {
            this.c = c;
            this.itf = itf;
            this.in = endpoint(itf, true);
            this.out = endpoint(itf, false);
            this.chunk = chunk;
        }

        public int out(byte[] b, int off, int len, int timeoutMs) { return transfer(out, b, off, len, timeoutMs); }

        public int in(byte[] b, int off, int len, int timeoutMs) { return transfer(in, b, off, len, timeoutMs); }

        private int transfer(UsbEndpoint e, byte[] b, int off, int len, int timeoutMs) {
            int done = 0;
            while (done < len) {
                int n = Math.min(chunk, len - done);
                int r = c.bulkTransfer(e, b, off + done, n, timeoutMs);
                if (r < 0) return done > 0 ? done : -1;
                done += r;
                if (r < n) break;
            }
            return done;
        }

        public void clearHalt(boolean dirIn) {
            c.controlTransfer(0x02, 0x01, 0, (dirIn ? in : out).getAddress(), null, 0, 2000);
        }

        public void reset() {
            c.controlTransfer(0x21, 0xFF, 0, itf.getId(), null, 0, 5000);
            // CLEAR_FEATURE über controlTransfer setzt nur die Datenfolge (Toggle) im Gerät zurück, nicht die
            // im Handy. SET_INTERFACE nimmt beide Seiten auf null; die folgenden clearHalt ändern daran nichts.
            if (Build.VERSION.SDK_INT >= 21) c.setInterface(itf);
        }

        public void shrink() { chunk = SAFE_CHUNK; }
    }
}
