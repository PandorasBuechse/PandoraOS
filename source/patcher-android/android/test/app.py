# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""app.py - baut Kern und Java-Klassen für den PC und startet die App ohne Android (Probe). KERN_BAU: Ordner dafür."""
import os, re, shutil, subprocess, threading, time, urllib.request, json
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../../..')  # der Arbeitsordner
HIER = os.path.dirname(os.path.realpath(__file__)); REPO = os.path.dirname(os.path.dirname(HIER)); USBLIB = os.environ.get('USB', REPO + '/../android-usb')
B = os.environ.get('KERN_BAU', HAUS + '/work/bau/pt-android-probe/bau')

def bauen():
    os.makedirs(B + '/cls', exist_ok=True); subprocess.run(['go', 'build', '-tags', 'handy', '-o', B + '/kern', '.'], cwd=REPO, env=dict(os.environ, CGO_ENABLED='0'), check=True)
    q = [f'{REPO}/android/src/de/pandoraos/patcher/{n}.java' for n in ('Kern', 'Karten', 'Geraete', 'UsbLeitung')]
    for w in (HIER, USBLIB + '/src', USBLIB + '/test/de'):
        for d, _, fs in os.walk(w): q += [f'{d}/{f}' for f in fs if f.endswith('.java') and f != 'AndroidUsb.java']
    namen = {}; [namen.setdefault(os.path.basename(x), x) for x in q]
    subprocess.run(['javac', '-nowarn', '-Xlint:none', '-encoding', 'UTF-8', '-d', B + '/cls', *namen.values()], check=True)

class App:
    """Ordner a: leser, akku, heim, Download wie in Probe.java."""
    def __init__(self, a, tor=None, **env):
        os.makedirs(a, exist_ok=True); self.a = a; self.zeilen = []; self.url = None
        self.p = subprocess.Popen(['java', '-Xmx160m', '-cp', B + '/cls', 'de.pandoraos.usb.Probe', B + '/kern', a], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, env={**os.environ, **({'PROBE_USB': str(tor)} if tor else {}), **env})
        threading.Thread(target=self.lies, daemon=True).start()
        for _ in range(200):
            if self.url: break
            time.sleep(.1)
        assert self.url, self.zeilen
        self.token = self.url.split('#')[1]; self.basis = re.match(r'http://[^/]+', self.url)[0]
        self.geraete = self.url.replace('handy.html', 'geraete.html')
    def lies(self):
        for z in self.p.stdout:
            z = z.rstrip(); self.zeilen.append(z)
            if z.startswith('URL '): self.url = z[4:]
    def ruf(self, pfad, daten=b'', frist=30, roh=False):
        if isinstance(daten, (dict, list)): daten = json.dumps(daten).encode()
        r = urllib.request.urlopen(urllib.request.Request(self.basis + pfad, data=daten, headers={'X-Token': self.token}), timeout=frist)
        return r if roh else json.loads(r.read() or b'null')
    def ende(self):
        """Wie das Beenden der App; gibt den Schlussstand zurück."""
        try: self.p.stdin.close(); self.p.wait(20)
        except Exception: self.p.kill(); self.p.wait()
        time.sleep(.2); return [z for z in self.zeilen if z.startswith(('USB ', 'ENDE '))]
    def tot(self): self.p.kill(); self.p.wait(); subprocess.run(['pkill', '-9', '-P', str(self.p.pid)])
