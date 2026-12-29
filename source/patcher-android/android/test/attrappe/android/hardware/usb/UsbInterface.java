package android.hardware.usb;
public final class UsbInterface {
    final int id, klasse, sub; final UsbEndpoint[] e;
    UsbInterface(int i, int k, int s, UsbEndpoint... e) { id = i; klasse = k; sub = s; this.e = e; }
    public int getId() { return id; }
    public int getInterfaceClass() { return klasse; }
    public int getInterfaceSubclass() { return sub; }
    public int getInterfaceProtocol() { return 1; }
    public int getEndpointCount() { return e.length; }
    public UsbEndpoint getEndpoint(int i) { return e[i]; }
}
