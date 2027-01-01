# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""brett.py - ein Modell einer Air Unit (liteplus.py, nexus.py) am USB des „Handys“."""
import hashlib, threading, time
from usbdienst import *

class Brett:
    """Das Modell am Kabel: verschwindet beim Neustart vom USB und kommt als neues Gerät wieder. zieh(): Kabel ab (Akku: läuft weiter)."""
    def __init__(self, usb, g):
        self.g = g; self.usb = usb; self.a = None; self.log = []; self.kabel = True; self.lebt = True; self.l = threading.RLock(); self.g.ein(); self.steck(); threading.Thread(target=self.wache, daemon=True).start()
    def steck(self):
        self.kabel = True
        if self.g.p: self.a = Anschluss(self.usb, 0x1d76, 0x101, pty_bruecke(self.g.m), 'SN0777')
    def zieh(self): self.kabel = False; self.a and self.a.zieh(); self.a = None
    def strom(self):
        """Strom weg und wieder an."""
        with self.l:
            k = self.kabel; self.zieh(); self.g.aus(); self.g.schnitt = None; time.sleep(.3); self.g.ein(); self.log.append((self.g.laeuft, self.g.sauber)); k and self.steck()
    def wache(self):
        while self.lebt:
            time.sleep(.1)
            with self.l:
                g = self.g
                if not g.p: continue
                if any((g.g / x).exists() for x in ('ps/neustart', 'rebooted')):
                    k = self.kabel; self.zieh(); (g.g / 'rebooted').unlink(missing_ok=True); time.sleep(.3)
                    try: g.ein(); self.log.append((g.laeuft, g.sauber)); k and self.steck()
                    except Exception as e: self.log.append(str(e))
                elif (g.g / 'ps/aus').exists() or g.p.poll() is not None: self.log.append('aus'); self.zieh(); g.aus()
    def flash(self): return {n: hashlib.sha256(self.g.mtd(n)).hexdigest() for n in range(10)}
    def ende(self): self.lebt = False; time.sleep(.2); self.zieh(); self.g.ende()
