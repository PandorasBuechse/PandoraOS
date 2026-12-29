package android.hardware.usb;
public final class UsbEndpoint {
    final int typ, adresse, max;
    UsbEndpoint(int t, int a, int m) { typ = t; adresse = a; max = m; }
    public int getType() { return typ; }
    public int getDirection() { return adresse & 128; }
    public int getAddress() { return adresse; }
    public int getMaxPacketSize() { return max; }
}
