package android.hardware.usb;
import java.util.ArrayList;
import java.util.List;
/** Aus einer Zeile des Dienstes: Schlüssel vid pid Seriennummer Klassen (hex, Komma). 02: ACM oder, als „e0“, Netzwerk. */
public final class UsbDevice {
    public final String schluessel, serie; final int vid, pid; final List<UsbInterface> l = new ArrayList<UsbInterface>();
    public UsbDevice(String zeile) {
        String[] x = zeile.split(" ");
        schluessel = x[0]; vid = Integer.parseInt(x[1], 16); pid = Integer.parseInt(x[2], 16); serie = x[3];
        for (String k : x[4].split(",")) {
            int n = Integer.parseInt(k, 16), i = l.size();
            int typ = n == 3 ? 3 : 2, max = n == 3 ? 64 : 512;
            l.add(n == 3 || n == 10 ? new UsbInterface(i, n, 0, new UsbEndpoint(typ, 0x81 + i, max), new UsbEndpoint(typ, 1 + i, max))
                    : new UsbInterface(i, n, n == 2 ? 2 : 1, new UsbEndpoint(3, 0x91 + i, 16)));
        }
    }
    public int getVendorId() { return vid; }
    public int getProductId() { return pid; }
    public int getInterfaceCount() { return l.size(); }
    public UsbInterface getInterface(int i) { return l.get(i); }
}
