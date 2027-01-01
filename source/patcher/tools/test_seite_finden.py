#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The event centre finds the VRX behind pandora.local, says which address it tried, and sends no code to another device.
   go build -o ZM ./tools/zuschauer-messung; go build -o P .; python3 tools/test_seite_finden.py P ZM [picture.jpg]
Runs in a network of its own (unshare -n): a made-up 192.168.77.0/24 with no way out. Needs root or user namespaces."""
import os, re, shutil, socket, struct, subprocess, sys, tempfile, threading, time
P, ZM = map(os.path.abspath, sys.argv[1:3])
if not os.environ.get('EIGENES_NETZ'):
    os.environ['EIGENES_NETZ'] = '1'
    os.execvp('unshare', ['unshare', '-n' if os.getuid() == 0 else '-rn', sys.executable, '-B', *sys.argv])
for b in ('link set lo up', 'link add d0 type dummy', 'addr add 192.168.77.20/24 dev d0', 'addr add 192.168.77.40/24 dev d0', 'addr add 192.168.77.41/24 dev d0', 'link set d0 up multicast on'):
    subprocess.run(['ip', *b.split()], check=True)
from playwright.sync_api import sync_playwright
fehler = 0
def soll(ok, was):
    global fehler
    fehler += not ok; print('ok   ' if ok else 'FEHLT', was, flush=True)

ZIEL, fragen, gehoert = [''], [], []
def mdns():   # as the VRX's mdns_answer()
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1); s.bind(('', 5353))
    s.setsockopt(socket.IPPROTO_IP, socket.IP_ADD_MEMBERSHIP, socket.inet_aton('224.0.0.251') + socket.inet_aton('192.168.77.20'))
    while True:
        b, von = s.recvfrom(1500); fragen.append(von)
        if ZIEL[0] and b'\x07pandora\x05local\0' in b:
            s.sendto(b[:2] + b'\x84\0\0\0\0\x01\0\0\0\0\x07pandora\x05local\0\0\x01\x80\x01\0\0\0\x78\0\x04' + socket.inet_aton(ZIEL[0]), von)
threading.Thread(target=mdns, daemon=True).start()
def drucker():   # another device with port 80 open
    ls = socket.create_server(('192.168.77.41', 80))
    while True:
        a = ls.accept()[0]; a.settimeout(2)
        try: gehoert.append(a.recv(4096).decode()); a.sendall(b'HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n')
        except OSError: pass
        a.close()
threading.Thread(target=drucker, daemon=True).start()
heim = tempfile.mkdtemp()
vrx = subprocess.Popen([ZM, '-vrx', '192.168.77.40:80'], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
def sag(w): vrx.stdin.write(w + '\n'); vrx.stdin.flush(); return vrx.stdout.readline().strip()
VC = vrx.stdout.readline().split()[1]
pt = subprocess.Popen([P], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, env={**os.environ, 'HOME': heim, 'TMPDIR': heim, 'LANG': 'de_DE.UTF-8'})
url = ''
while not url: m = re.search(r'http://127\S+', pt.stdout.readline()); url = m and m[0]
threading.Thread(target=lambda: list(pt.stdout), daemon=True).start()
try:
    with sync_playwright() as p:
        b = p.chromium.launch(channel='chromium', headless=True, args=['--mute-audio', '--disable-dev-shm-usage'])
        c = b.new_context(viewport={'width': 1300, 'height': 760}); h = c.new_page(); h.goto(re.sub(r'lang=\w+', 'lang=de', url)); h.wait_for_timeout(1500)
        with h.expect_popup() as w: h.click('#ez')
        z = w.value; z.wait_for_selector('html.ready')
        T = lambda q: re.sub(r'\s+', ' ', z.inner_text(q)).strip()
        def bis(f, s=15):
            t = time.time()
            while time.time() - t < s:
                if f(): return round(time.time() - t, 1) or .1
                z.wait_for_timeout(100)
        def start(adr):
            z.fill('#adr', adr); z.fill('#vc', VC); z.click('#los')
        start('pandora.local'); soll(bis(lambda: 'nicht erreichbar' in T('#stand')) and 'Versuchte Adresse: pandora.local' in T('#stand'), 'nobody there: ' + T('#stand'))
        soll(z.is_visible('#adrneu') and not z.is_visible('#vrx'), '„Adresse ändern“ is offered')
        if len(sys.argv) > 3: z.screenshot(path=sys.argv[3], type='jpeg')
        ZIEL[0] = '192.168.77.41'
        soll(bis(lambda: '(192.168.77.41)' in T('#stand')), 'the name leads to another device: ' + T('#stand'))
        ZIEL[0] = '192.168.77.40'; t = bis(lambda: z.is_visible('#pille'), 20); soll(t, f'the VRX answers to its name: live after {t} s')
        n = len(fragen); z.wait_for_timeout(5000); soll(len(fragen) == n, f'found once, not asked again ({n} questions so far)')
        soll(z.evaluate("localStorage.getItem('zentrale-nr')") == '192.168.77.40', 'number kept for the next time')
        z.click('#stop'); z.wait_for_timeout(800); ZIEL[0] = ''; n = len(fragen); start('pandora.local')
        soll(bis(lambda: z.is_visible('#pille')) and len(fragen) == n, 'next time the kept number is enough')
        z.click('#anders'); start('192.168.77.41'); soll(bis(lambda: 'kein PandoraOS' in T('#stand')), 'a wrong number: ' + T('#stand'))
        z.click('#adrneu'); soll(z.is_visible('#vrx') and z.evaluate("document.activeElement.id") == 'adr', '„Adresse ändern“ opens the form')
        start('192.168.77.40'); soll(bis(lambda: z.is_visible('#pille')), 'the right number: live')
        soll(gehoert and not any(VC in g for g in gehoert), f'the other device was asked {len(gehoert)} times and never got the code')
        soll(sag('stand').split()[3] == '0', 'no wrong code at the VRX')
        b.close()
finally:
    for x in (pt, vrx): x.terminate(); x.wait()
    shutil.rmtree(heim, ignore_errors=True)
print('errors:', fehler); sys.exit(1 if fehler else 0)
