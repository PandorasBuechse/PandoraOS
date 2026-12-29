package android.hardware.usb;
import java.nio.ByteBuffer;
public class UsbRequest {
    UsbDeviceConnection c; UsbEndpoint e; Object daten; ByteBuffer b; int n; boolean offen;
    public boolean initialize(UsbDeviceConnection c, UsbEndpoint e) { this.c = c; this.e = e; return true; }
    public void setClientData(Object o) { daten = o; }
    public Object getClientData() { return daten; }
    public UsbEndpoint getEndpoint() { return e; }
    public boolean queue(ByteBuffer b, int n) { if (n > 16384) throw new IllegalArgumentException("zu lang"); if (offen) throw new IllegalStateException("zweimal eingereiht"); this.b = b; this.n = n; return c.reihe(this); }
    public boolean cancel() { return c != null && c.weg(this); }
    public void close() { if (offen) throw new IllegalStateException("noch offen"); c = null; }
}
