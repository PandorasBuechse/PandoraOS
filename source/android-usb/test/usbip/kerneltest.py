#!/usr/bin/env python3
"""Der Linux-Treiber usb-storage gegen unseren simulierten Leser (USB/IP, vhci_hcd). Als root.
kerneltest.py ORDNER gut|fehler. Fasst nur das Laufwerk an, das unter vhci_hcd hängt."""
import glob, os, random, socket, subprocess, sys, time
here = os.path.dirname(os.path.abspath(__file__)); root = os.path.dirname(os.path.dirname(here))
img = sys.argv[1] + '/kernelkarte'
V = '/sys/devices/platform/vhci_hcd.0/'
p = subprocess.Popen(['java', '-cp', root + '/aus/klassen:' + root + '/aus/test', 'de.pandoraos.usb.UsbipServer', img, '8000000000', sys.argv[2]],
                     stdout=subprocess.PIPE, text=True)
c = socket.create_connection(('127.0.0.1', int(p.stdout.readline())))
port = 0
rc = 1
try:
    open(V + 'attach', 'w').write(f'{port} {c.fileno()} 65538 3')
    c.close()
    end = time.time() + 30
    while not (g := [x for x in glob.glob('/sys/block/sd*') if '/vhci_hcd.0/' in os.path.realpath(x)]):
        if time.time() > end: raise SystemExit('kein Laufwerk erschienen')
        time.sleep(.2)
    dev = '/dev/' + os.path.basename(g[0])
    v = open(g[0] + '/device/vendor').read().strip()
    size = int(open(g[0] + '/size').read()) * 512
    assert v == 'PANDORA' and size == 8000000000 and len(g) == 1, (v, size)
    print('Kernel sieht', dev, v, size)
    time.sleep(3)
    fd = os.open(dev, os.O_RDWR)
    import mmap
    random.seed(1)
    ref = {}
    for k in range(24):
        off = random.randrange(0, 4000) << 20
        ref[off] = random.randbytes(1 << 20)
        os.pwrite(fd, ref[off], off)
    os.fsync(fd)
    os.posix_fadvise(fd, 0, 0, os.POSIX_FADV_DONTNEED)
    good = all(os.pread(fd, 1 << 20, o) == d for o, d in ref.items())
    os.close(fd)
    f = open(img, 'rb')
    for o, d in ref.items():
        f.seek(o); good &= f.read(1 << 20) == d
    print('Daten gleich:', good)
    rc = 0 if good else 1
finally:
    try: open(V + 'detach', 'w').write(str(port))
    except OSError as e: print('detach', e)
    print(p.stdout.readline().strip())
    p.wait(10)
    os.remove(img)
sys.exit(rc)
