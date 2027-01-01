# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""usbdienst.py - die Modelle der Prüfstände am USB des „Handys“. Ein Ordner: N.sock (Bytestrom des seriellen Anschlusses) und
N.json {"vid","pid","serie","klassen"}, wie in pruefstand-avrx/installation. Weg ist ein Gerät, wenn N.json fehlt oder der Strom endet.
Zur Java-Seite (android/test/attrappe): „LISTE“ oder „AUF N“, dann in beide Richtungen u16 Länge und ein USB-Paket."""
import glob, json, os, pty, select, socket, struct, threading, time, tty

class Dienst:
    bremse = 0   # Byte/s zum Gerät, 0: so schnell es geht
    def __init__(self, ordner):
        self.o = ordner; os.makedirs(ordner, exist_ok=True); self.s = socket.create_server(('127.0.0.1', 0)); self.s.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 65536); self.tor = self.s.getsockname()[1]
        threading.Thread(target=self.lauf, daemon=True).start()
    def lauf(self):
        while True:
            try: c, _ = self.s.accept()
            except OSError: return
            threading.Thread(target=self.einer, args=(c,), daemon=True).start()
    def einer(self, c):
        try:
            z = b''
            while not z.endswith(b'\n'):
                x = c.recv(1)
                if not x: return
                z += x
            z = z.decode().split()
            if z[0] == 'LISTE':
                for p in sorted(glob.glob(self.o + '/*.json')):
                    try: j = json.load(open(p))
                    except (OSError, ValueError): continue
                    c.sendall(f"{os.path.basename(p)[:-5]} {j['vid']:04x} {j['pid']:04x} {j.get('serie') or '-'} {j.get('klassen') or '02,0a'}\n".encode())
                return
            pfad = f'{self.o}/{z[1]}'; j = json.load(open(pfad + '.json')); max_ = 64 if (j.get('klassen') or '').startswith('03') else 512
            g = socket.socket(socket.AF_UNIX); g.connect(pfad + '.sock'); c.sendall(b'\x01'); weg = threading.Event()
            def rein():
                r = c.makefile('rb')
                try:
                    while (h := r.read(2)) and len(h) == 2:
                        d = r.read(struct.unpack('>H', h)[0]); g.sendall(d); self.bremse and time.sleep(len(d) / self.bremse)
                except OSError: pass
                weg.set()
                try: g.shutdown(socket.SHUT_RDWR)
                except OSError: pass
            threading.Thread(target=rein, daemon=True).start()
            while not weg.is_set():
                if not os.path.exists(pfad + '.json'): break
                if not select.select([g], [], [], .2)[0]: continue
                d = g.recv(max_)
                if not d: break
                c.sendall(struct.pack('>H', len(d)) + d)
            g.close()
        except (OSError, ValueError): pass
        finally:
            try: c.shutdown(socket.SHUT_RDWR)
            except OSError: pass
            c.close()

class Anschluss:
    """Ein Gerät im Ordner. bedient(verbindung) läuft je geöffneter Leitung; zieh() zieht das Kabel."""
    nr = 0
    def __init__(self, ordner, vid, pid, bedient, serie='', klassen=''):
        Anschluss.nr += 1; self.p = f'{ordner}/{Anschluss.nr}'; self.da = True; self.k = None; self.h = socket.socket(socket.AF_UNIX); self.h.bind(self.p + '.sock'); self.h.listen(2); self.b = bedient
        json.dump(dict(vid=vid, pid=pid, serie=serie, klassen=klassen), open(self.p + '.neu', 'w')); os.rename(self.p + '.neu', self.p + '.json'); threading.Thread(target=self.los, daemon=True).start()
    def los(self):
        while self.da:
            try: self.k, _ = self.h.accept()
            except OSError: return
            try: self.b(self.k)
            except (OSError, ValueError): pass # das Modell oder die App ist weg
            self.k.close()
    def zieh(self):
        self.da = False
        for e in ('.json', '.sock'):
            try: os.unlink(self.p + e)
            except OSError: pass
        for x in (self.k, self.h):
            try: x and x.shutdown(socket.SHUT_RDWR)
            except OSError: pass
            x and x.close()

def pty_bruecke(fd):
    """Der serielle Anschluss eines Modells, das an einem Pseudoterminal hängt (liteplus.py, nexus.py)."""
    def lauf(k):
        hin = her = b''; k.setblocking(False)
        while True:
            r, w, _ = select.select([x for x, p in ((k, hin), (fd, her)) if len(p) < 1 << 18], [x for x, p in ((k, her), (fd, hin)) if p], [], .2)
            if k in r:
                d = k.recv(1 << 16)
                if not d: return
                hin += d
            if fd in r: her += os.read(fd, 1 << 16)
            if fd in w: hin = hin[os.write(fd, hin[:4096]):]
            if k in w: her = her[k.send(her):]
    return lauf
