package de.pandoraos.patcher;

import android.Manifest;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.hardware.usb.UsbDevice;
import android.hardware.usb.UsbManager;
import android.os.BatteryManager;
import android.os.Binder;
import android.os.Build;
import android.os.Environment;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.util.Log;

import de.pandoraos.usb.AndroidUsb;
import de.pandoraos.usb.UsbMassStorage;

import java.io.File;
import java.io.IOException;
import java.net.InetAddress;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.TimeZone;

/** Hält den Patcher-Kern am Leben, solange die App offen ist oder etwas läuft. */
public final class PatcherService extends Service implements Kern.Host {
    static final String TAG = "PandoraOS";
    private static final int NOTIZ = 1;
    private static final String KANAL = "arbeit";

    /** Die sichtbare Seite. Alles im Hauptthread. */
    interface Fenster {
        void zeige(String url);
        void laeuft(boolean an);
        void kaputt(String grund);
        void frageSpeicher();
        void frageNotiz();
    }

    final class Zugang extends Binder {
        PatcherService dienst() { return PatcherService.this; }
    }

    private final Handler haupt = new Handler(Looper.getMainLooper());
    private Kern kern;
    private Karten karten;
    private Geraete geraete;
    private AndroidUsb usb;
    private Fenster fenster;
    private String url;
    private String grund;
    private boolean laeuft, vorn;
    private PowerManager.WakeLock wach;
    private int neustarts;
    private final Object speicherTor = new Object();
    private Boolean speicherAntwort;

    @Override public IBinder onBind(Intent i) { return new Zugang(); }
    @Override public int onStartCommand(Intent i, int flags, int id) { return START_NOT_STICKY; }

    @Override
    public void onCreate() {
        super.onCreate();
        usb = new AndroidUsb(this);
        karten = new Karten(new Karten.Quelle() { public List<Karten.Leser> leser() { return leserListe(); } });
        geraete = new Geraete(new Geraete.Quelle() { public List<Geraete.Geraet> geraete() { return geraeteListe(); } });
        PowerManager pm = (PowerManager) getSystemService(Context.POWER_SERVICE);
        wach = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "PandoraOS:Patcher");
        wach.setReferenceCounted(false);
        NotificationChannel k = new NotificationChannel(KANAL, "PandoraOS Patcher", 2 /* IMPORTANCE_LOW */);
        Neu.ruf(getSystemService(NOTIFICATION_SERVICE), "createNotificationChannel", new Class<?>[] {NotificationChannel.class}, k);
        starten();
    }

    private void starten() {
        File heim = new File(getFilesDir(), "kern"), tmp = new File(getCacheDir(), "tmp");
        heim.mkdirs();
        tmp.mkdirs();
        Map<String, String> u = new HashMap<String, String>();
        u.put("HOME", heim.getPath());
        u.put("TMPDIR", tmp.getPath());
        u.put("PATCHER_HOME", heim.getPath());
        u.put("PATCHER_DOWNLOADS", Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS).getPath());
        u.put("PATCHER_UTC_OFFSET", String.valueOf(TimeZone.getDefault().getOffset(System.currentTimeMillis()) / 1000));
        // Für den ersten Start: die Sprache, in der das Handy die App anzeigt (lang.go).
        u.put("PATCHER_LANGS", java.util.Locale.getDefault().toLanguageTag());
        // Android 14 und neuer liest die Stammzertifikate zuerst aus dem Conscrypt-Modul.
        u.put("SSL_CERT_DIR", "/apex/com.android.conscrypt/cacerts:/system/etc/security/cacerts");
        try {
            kern = new Kern(new File(getApplicationInfo().nativeLibraryDir, "libpatcher.so"), u, this);
        } catch (IOException e) {
            Log.e(TAG, "Kern startet nicht", e);
            grund = String.valueOf(e.getMessage());
            if (fenster != null) fenster.kaputt(grund);
        }
    }

    void setzeFenster(Fenster f) {
        fenster = f;
        if (f == null) return;
        if (grund != null) f.kaputt(grund);
        else if (url != null) f.zeige(url);
        f.laeuft(laeuft);
    }

    boolean arbeitet() { return laeuft; }

    @Override
    public void onDestroy() {
        if (kern != null) kern.beenden();
        new Thread(new Runnable() { public void run() { karten.ende(); geraete.ende(); } }).start();
        if (wach.isHeld()) wach.release();
        super.onDestroy();
    }

    // ---- was der Kern meldet ----

    public void bereit(final String u) {
        haupt.post(new Runnable() { public void run() {
            url = u;
            if (fenster != null) fenster.zeige(u);
        } });
    }

    public void beendet() {
        haupt.post(new Runnable() { public void run() {
            url = null;
            arbeitZeigen("idle", "", -1);
            Log.w(TAG, "Der Kern hat sich beendet");
            new Thread(new Runnable() { public void run() { karten.ende(); geraete.ende(); } }).start();
            if (neustarts++ < 3) starten();
            else {
                grund = "PandoraOS Patcher stopped.";
                if (fenster != null) fenster.kaputt(grund);
            }
        } });
    }

    public void protokoll(String z) { Log.i(TAG, z); }

    public void arbeit(final String zustand, final String text, final int prozent) {
        haupt.post(new Runnable() { public void run() { arbeitZeigen(zustand, text, prozent); } });
    }

    private void arbeitZeigen(String zustand, String text, int prozent) {
        boolean an = zustand.equals("run");
        if (an != laeuft) {
            laeuft = an;
            if (fenster == null) MainActivity.ohneFenster(an);
            if (fenster != null) {
                fenster.laeuft(an);
                if (an) fenster.frageNotiz();
            }
        }
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        if (an) {
            wach.acquire(3 * 3600 * 1000L);
            Notification n = notiz(text, prozent, true);
            if (!vorn) nachVorn(n);
            else nm.notify(NOTIZ, n);
            return;
        }
        if (vorn) stopForeground(true);
        vorn = false;
        if (wach.isHeld()) wach.release();
        if (fenster == null && !zustand.equals("idle")) nm.notify(NOTIZ, notiz(text, -1, false)); // Ergebnis, wenn niemand hinsieht
        else nm.cancel(NOTIZ);
    }

    private void nachVorn(Notification n) {
        try {
            // gestartet, nicht nur gebunden: läuft weiter, wenn die Seite weg ist
            Neu.ruf(this, "startForegroundService", new Class<?>[] {Intent.class}, new Intent(this, PatcherService.class));
            if (Build.VERSION.SDK_INT >= 29) {
                Neu.ruf(this, "startForeground", new Class<?>[] {int.class, Notification.class, int.class}, NOTIZ, n, 1 /* DATA_SYNC */);
            } else startForeground(NOTIZ, n);
            vorn = true;
        } catch (RuntimeException e) { // die App ist nicht sichtbar: Android erlaubt es dann nicht
            Log.w(TAG, "kein Vordergrunddienst", e);
        }
    }

    private Notification notiz(String text, int prozent, boolean fest) {
        Notification.Builder b;
        try {
            b = Notification.Builder.class.getConstructor(Context.class, String.class).newInstance(this, KANAL);
        } catch (ReflectiveOperationException e) {
            b = new Notification.Builder(this);
        }
        Intent i = new Intent(this, MainActivity.class).setFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP);
        b.setSmallIcon(R.drawable.notiz).setContentTitle("PandoraOS Patcher").setContentText(text)
                .setOngoing(fest).setAutoCancel(!fest).setOnlyAlertOnce(true).setColor(0xFF19F5D3)
                .setContentIntent(PendingIntent.getActivity(this, 0, i, 1 << 26 /* IMMUTABLE */));
        if (fest) b.setProgress(100, Math.max(prozent, 0), prozent < 0);
        return b.build();
    }

    /** Aufruf ab Android 15: sechs Stunden im Hintergrund sind um. Der Dienst muss dann gleich enden. */
    public void onTimeout(int startId, int typ) {
        Log.w(TAG, "Zeitgrenze von Android erreicht");
        stopForeground(true);
        vorn = false;
        stopSelf();
    }

    @Override
    public void onTaskRemoved(Intent i) { // aus der Übersicht gewischt
        if (!laeuft) stopSelf();
    }

    /** Die Seite ist zu. Ohne Arbeit endet auch der Dienst. */
    void fensterZu() {
        fenster = null;
        if (!laeuft) stopSelf();
    }

    // ---- was der Kern fragt (eigene Threads) ----

    public List<String> frage(String was, String[] f) throws Exception {
        if (was.equals("resolve")) {
            List<String> l = new ArrayList<String>();
            for (InetAddress a : InetAddress.getAllByName(f[0])) l.add(a.getHostAddress());
            return l;
        }
        if (was.equals("cards")) return karten.liste();
        if (was.equals("allow")) { karten.fragen(f[0]); return null; }
        if (was.equals("open")) return karten.oeffnen(f[0], f[1].equals("write"));
        if (was.equals("close")) { karten.schliessen(f[0]); return null; }
        if (was.equals("usb")) return geraete.liste();
        if (was.equals("usballow")) { geraete.fragen(f[0]); return null; }
        if (was.equals("usbopen")) return geraete.oeffnen(f[0], f[1].equals("hid"), Integer.parseInt(f[2]));
        if (was.equals("usbclose")) { geraete.schliessen(f[0]); return null; }
        if (was.equals("battery")) return akku();
        if (was.equals("storage")) { speicherErlaubnis(); return null; }
        if (was.equals("info")) return geraet();
        if (was.equals("share")) {
            Intent i = new Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_SUBJECT, "PandoraOS Patcher log").putExtra(Intent.EXTRA_TEXT, f[0]);
            startActivity(Intent.createChooser(i, "PandoraOS Patcher log").addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            return null;
        }
        if (was.equals("downloads")) {
            startActivity(new Intent("android.intent.action.VIEW_DOWNLOADS").addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            return null;
        }
        throw new IOException("unbekannt: " + was);
    }

    /** Für das Protokoll: Handy und Kartenleser, ohne Seriennummern. */
    private List<String> geraet() {
        List<String> l = new ArrayList<String>();
        l.add("phone: " + Build.MANUFACTURER + " " + Build.MODEL + ", Android " + Build.VERSION.RELEASE + " (API " + Build.VERSION.SDK_INT + ")");
        for (UsbDevice d : usb.readers()) {
            l.add(String.format(java.util.Locale.ROOT, "reader: %04x:%04x %s, allowed=%b", d.getVendorId(), d.getProductId(), d.getProductName(), usb.hasPermission(d)));
        }
        for (UsbDevice d : ((UsbManager) getSystemService(USB_SERVICE)).getDeviceList().values()) {
            StringBuilder k = new StringBuilder();
            for (int i = 0; i < d.getInterfaceCount(); i++) k.append(String.format(java.util.Locale.ROOT, " %02x/%02x", d.getInterface(i).getInterfaceClass(), d.getInterface(i).getInterfaceSubclass()));
            l.add(String.format(java.util.Locale.ROOT, "usb: %04x:%04x%s", d.getVendorId(), d.getProductId(), k));
        }
        return l;
    }

    private List<String> akku() {
        Intent i = registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        if (i == null) return null;
        int voll = i.getIntExtra(BatteryManager.EXTRA_SCALE, 100), ist = i.getIntExtra(BatteryManager.EXTRA_LEVEL, -1);
        return Arrays.asList(String.valueOf(ist < 0 || voll <= 0 ? -1 : ist * 100 / voll),
                i.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0) != 0 ? "1" : "0");
    }

    /** Ab Android 11 darf die App ohne Rückfrage in „Download“ schreiben, davor nicht. */
    private void speicherErlaubnis() throws IOException {
        if (Build.VERSION.SDK_INT >= 30 || speicherErlaubt()) return;
        synchronized (speicherTor) {
            speicherAntwort = null;
            haupt.post(new Runnable() { public void run() {
                if (fenster != null) fenster.frageSpeicher(); else speicherBeantwortet();
            } });
            long ende = System.currentTimeMillis() + 120000;
            try {
                while (speicherAntwort == null && System.currentTimeMillis() < ende) speicherTor.wait(1000);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
            }
        }
        if (!speicherErlaubt()) throw new IOException("Ohne die Erlaubnis für den Speicher kann die App nichts auf dem Handy sichern.");
    }

    private boolean speicherErlaubt() {
        return checkSelfPermission(Manifest.permission.WRITE_EXTERNAL_STORAGE) == PackageManager.PERMISSION_GRANTED;
    }

    void speicherBeantwortet() {
        synchronized (speicherTor) {
            speicherAntwort = Boolean.TRUE;
            speicherTor.notifyAll();
        }
    }

    // ---- Air Units, VRX, Flugsteuerungen ----

    private List<Geraete.Geraet> geraeteListe() {
        List<Geraete.Geraet> l = new ArrayList<Geraete.Geraet>();
        final UsbManager m = (UsbManager) getSystemService(USB_SERVICE);
        if (m == null) return l;
        List<UsbDevice> leser = usb.readers();
        for (final UsbDevice d : m.getDeviceList().values()) {
            if (leser.contains(d)) continue;
            l.add(new Geraete.Geraet() {
                public String schluessel() { return d.getDeviceName() + "#" + d.getDeviceId(); }
                public int hersteller() { return d.getVendorId(); }
                public int produkt() { return d.getProductId(); }
                public String name() { return d.getProductName(); }
                public String seriennummer() {
                    try { return d.getSerialNumber(); } catch (SecurityException e) { return ""; }
                }
                public int[] klassen() {
                    int[] k = new int[d.getInterfaceCount()];
                    for (int i = 0; i < k.length; i++) k[i] = d.getInterface(i).getInterfaceClass();
                    return k;
                }
                public boolean erlaubt() { return m.hasPermission(d); }
                public void fragen() {
                    haupt.post(new Runnable() { public void run() {
                        usb.requestPermission(d, new AndroidUsb.PermissionCallback() {
                            public void onResult(UsbDevice x, boolean ok) { /* der Kern fragt den Stand selbst ab */ }
                        });
                    } });
                }
                public Geraete.Leitung oeffnen(boolean hid, int baud) throws IOException { return new UsbLeitung(m, d, hid, baud); }
            });
        }
        return l;
    }

    // ---- die Kartenleser ----

    private List<Karten.Leser> leserListe() {
        List<Karten.Leser> l = new ArrayList<Karten.Leser>();
        for (final UsbDevice d : usb.readers()) {
            l.add(new Karten.Leser() {
                public String schluessel() { return d.getDeviceName() + "#" + d.getDeviceId(); }

                public String name() {
                    String s = d.getProductName();
                    return s == null || s.trim().isEmpty() ? "USB" : s.trim();
                }

                public boolean erlaubt() { return usb.hasPermission(d); }

                public void fragen() {
                    haupt.post(new Runnable() { public void run() {
                        usb.requestPermission(d, new AndroidUsb.PermissionCallback() {
                            public void onResult(UsbDevice x, boolean ok) { /* die Seite fragt den Stand selbst ab */ }
                        });
                    } });
                }

                public Karten.Verbindung oeffnen() throws IOException {
                    final AndroidUsb.Connection c = usb.open(d);
                    return new Karten.Verbindung() {
                        public UsbMassStorage speicher() { return c.storage(); }
                        public void close() { c.close(); }
                    };
                }
            });
        }
        return l;
    }
}
