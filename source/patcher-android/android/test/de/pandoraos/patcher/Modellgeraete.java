package de.pandoraos.patcher;

import android.hardware.usb.UsbDevice;
import android.hardware.usb.UsbDeviceConnection;
import android.hardware.usb.UsbManager;

import java.io.IOException;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/** Die Modelle der Prüfstände (usbdienst.py) als Geräte am USB; UsbLeitung arbeitet darauf wie auf dem Handy. */
public final class Modellgeraete {
    /** ja: der Nutzer erlaubt nach 0,3 s; nein: nie. */
    public static Geraete am(int tor, final boolean ja) {
        final UsbManager m = new UsbManager(tor);
        final Set<String> erlaubt = new HashSet<String>();
        return new Geraete(new Geraete.Quelle() { public List<Geraete.Geraet> geraete() {
            List<Geraete.Geraet> l = new ArrayList<Geraete.Geraet>();
            for (final UsbDevice d : m.liste()) l.add(new Geraete.Geraet() {
                public String schluessel() { return d.schluessel; }
                public int hersteller() { return d.getVendorId(); }
                public int produkt() { return d.getProductId(); }
                public String name() { return "Modell"; }
                public String seriennummer() { return d.serie.equals("-") ? "" : d.serie; }
                public int[] klassen() { int[] k = new int[d.getInterfaceCount()]; for (int i = 0; i < k.length; i++) k[i] = d.getInterface(i).getInterfaceClass(); return k; }
                public boolean erlaubt() { synchronized (erlaubt) { return erlaubt.contains(d.schluessel); } }
                public void fragen() {
                    System.out.println("FRAGE " + d.schluessel);
                    if (ja) new Thread() { public void run() { try { sleep(300); } catch (InterruptedException e) { } synchronized (erlaubt) { erlaubt.add(d.schluessel); } } }.start();
                }
                public Geraete.Leitung oeffnen(boolean hid, int baud) throws IOException { return new UsbLeitung(m, d, hid, baud); }
            });
            return l;
        } });
    }
    public static String stand() { return "USB offen=" + UsbDeviceConnection.offeneVerbindungen + " verstoesse=" + UsbDeviceConnection.VERSTOSS; }
}
