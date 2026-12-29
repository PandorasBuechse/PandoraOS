package de.pandoraos.usb;

import java.util.Random;

/** Simulierter Leser hinter dem BlockServer, für die Go-Prüfung.
 *  ServerMain DATEI BYTES SEKTOR MODUS: gut | fehler | lesen | ziehen | verschluckt | gekippt | schnell */
public final class ServerMain {
    public static void main(String[] a) throws Exception {
        final String mode = a[3];
        FakeReader.Lun l = new FakeReader.Lun(a[0], Long.parseLong(a[1]), Integer.parseInt(a[2]));
        final FakeReader r = new FakeReader(l);
        UsbMassStorage m = UsbMassStorage.openForTest(r, 0, 40, 4000);
        BlockDevice d = mode.equals("lesen") ? m.openReadOnly() : m.openForWriting();
        if (mode.equals("ziehen")) r.fault("pull", 0x2a, 5, 1);
        if (mode.equals("verschluckt")) r.fault("lose", 0x2a, Integer.parseInt(a[4]), 1);
        if (mode.equals("gekippt")) r.fault("flip", 0x28, 20, 1);
        if (mode.equals("fehler")) r.dice = new Random(5);
        BlockServer s = new BlockServer(d, !mode.equals("lesen"));
        s.start();
        System.out.println(s.address() + " " + s.tokenHex());
        while (System.in.read() >= 0) { } // Go beendet durch Schließen der Eingabe
        s.close();
        System.out.println("ENDE verstoesse=" + r.violations.size() + " fehler=" + r.faultsHit + " schreibbefehle=" + r.writes);
    }
}
