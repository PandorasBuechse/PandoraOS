#!/usr/bin/env python3
"""Baut Fehler in UsbMassStorage ein; die Prüfungen müssen jeden bemerken. gegenprobe.py ORDNER"""
import os, shutil, subprocess, sys
here = os.path.dirname(os.path.abspath(__file__))
t = os.path.join(sys.argv[1], 'gegenprobe')
M = [
 ('Kartenwechsel nicht geprueft', 'if (doubt && !same) throw dead = other;', ''),
 ('Inhalt nach Reset nicht verglichen', 'if (!same(b, anchor, 0) && (', 'if (false && ('),
 ('Restbytes ignoriert', 'boolean ignoreResidue;', 'boolean ignoreResidue = true;'),
 ('Phasenfehler als gut', 'if (status != 0) throw recover("Phasenfehler");', ''),
 ('Tag nicht geprueft', '(int) u32le(b, off + 4) == t', 'true'),
 ('Signatur nicht geprueft', 'u32le(b, off) == (CSW_SIG & 0xffffffffL)', 'true'),
 ('keine Wiederholung', 'TRIES = 5', 'TRIES = 1'),
 ('Festplatten erlaubt', '(inq[1] & 0x80) == 0', 'false'),
 ('Groesse nicht begrenzt', 'last < 0 || last >= MAX_BYTES / bs', 'false'),
 ('kleine Karten erlaubt', 'count * bs < MIN_BYTES', 'false'),
 ('gezogene Karte nicht gesperrt', '        dead = new DeviceException(code, text);\n        return dead;', '        return new DeviceException(code, text);'),
 ('Halt nach Reset nicht geloest', '        pipe.clearHalt(true);\n        pipe.clearHalt(false);\n', ''),
 ('kein Bulk-Only-Reset', '        pipe.reset();\n', ''),
 ('Schreibschutz nicht gelesen', 'if (write && i.writeProtected)', 'if (false)'),
 ('nur Lesen nicht beachtet', 'if (!write) throw new DeviceException(DeviceException.WRITE_PROTECTED, "Die Karte ist nur', 'if (false) throw new DeviceException(DeviceException.WRITE_PROTECTED, "Die Karte ist nur'),
 ('falsches LUN', 'cbw[13] = (byte) lun;', 'cbw[13] = 0;'),
 ('CSW in den Daten nicht erkannt', 'done >= 13 && isCsw', 'false && isCsw'),
]
src = os.path.join(here, 'src/de/pandoraos/usb')
# Der letzte Eintrag darf unbemerkt bleiben: ohne ihn hilft Zeitgrenze + Reset + Wiederholung, nur langsamer.
missed = 0
for name, a, b in M:
    shutil.rmtree(t, ignore_errors=True)
    os.makedirs(t + '/k')
    shutil.copytree(src, t + '/s')
    p = t + '/s/UsbMassStorage.java'
    s = open(p).read()
    assert s.count(a) == 1, (name, s.count(a))
    open(p, 'w').write(s.replace(a, b))
    subprocess.run(['javac', '-nowarn', '-encoding', 'UTF-8', '-cp', '/usr/lib/android-sdk/platforms/android-23/android.jar', '-d', t + '/k']
                   + [t + '/s/' + f for f in os.listdir(t + '/s')], check=True, stderr=subprocess.DEVNULL)
    try:
        r = subprocess.run(['java', '-cp', t + '/k:' + here + '/aus/test', 'de.pandoraos.usb.Pruefung', t + '/karten'],
                           capture_output=True, text=True, timeout=300)
        n = r.stdout.count('FEHLER')
    except subprocess.TimeoutExpired:
        n = -1
    print(('bemerkt    ' if n else 'NICHT BEMERKT ') + name + (' (haengt)' if n < 0 else ' (%d)' % n), flush=True)
    missed += n == 0
shutil.rmtree(t, ignore_errors=True)
print('nicht bemerkt:', missed)
sys.exit(missed > 0)
