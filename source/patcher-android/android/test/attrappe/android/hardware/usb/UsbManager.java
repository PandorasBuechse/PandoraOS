package android.hardware.usb;
import java.io.*;
import java.net.*;
import java.util.*;
/** Fragt den Dienst der Modelle (usbdienst.py): „LISTE“ oder „AUF Schlüssel“, danach in beide Richtungen u16 Länge und ein Paket. */
public class UsbManager {
    final int tor;
    public UsbManager(int tor) { this.tor = tor; }
    public List<UsbDevice> liste() {
        List<UsbDevice> l = new ArrayList<UsbDevice>();
        try (Socket s = new Socket("127.0.0.1", tor)) {
            s.getOutputStream().write("LISTE\n".getBytes()); s.getOutputStream().flush();
            BufferedReader r = new BufferedReader(new InputStreamReader(s.getInputStream()));
            for (String z; (z = r.readLine()) != null; ) if (!z.isEmpty()) l.add(new UsbDevice(z));
        } catch (IOException e) { /* nichts da */ }
        return l;
    }
    public UsbDeviceConnection openDevice(UsbDevice d) {
        try { return new UsbDeviceConnection(new Socket("127.0.0.1", tor), d); } catch (IOException e) { return null; }
    }
}
