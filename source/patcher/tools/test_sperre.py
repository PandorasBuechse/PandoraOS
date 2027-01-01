#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""The lock of build_recipe.py: python3 test_sperre.py [AIR.img]"""
import contextlib
import io
import json
import os
import sys
import tempfile
import unittest
HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../..')  # der Arbeitsordner

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import build_recipe as B
import klartext as K
import quellen_pruefen as Q

IMG = os.environ.get('AIR_IMG', HAUS + '/work/wa112r/Ascent_H_Sky_18_21_10.img')


class Sperre(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.F = B.fremd()
        t = B.tarfile.open(B.L + '/hisi/libs.tgz')
        cls.sdk = {os.path.basename(m.name): t.extractfile(m).read() for m in t.getmembers() if m.isfile() and '/lib/' in m.name}

    def pruefe(self, kind, path, b, regions=()):
        n = K.used(b)
        with contextlib.redirect_stdout(io.StringIO()) as o:
            K.pruefe_sperre(kind, [(path, b, n, n)], list(regions), self.F)
        return o.getvalue()

    def gesperrt(self, *a, **k):
        with self.assertRaises(K.Gesperrt) as e:
            self.pruefe(*a, **k)
        return str(e.exception)

    def test_eigene_datei(self):
        self.pruefe('air', '/fpv/air/VERSION', b'pandora-1.13\n')

    def test_unbekannte_datei(self):
        self.assertIn('not in erlaubt.txt', self.gesperrt('air', '/fpv/air/lib/libneu.so', os.urandom(5000)))

    def test_hersteller_unter_erlaubtem_namen(self):
        for n in ('libot_mpi_isp.so', 'libir_auto.so'):
            self.assertIn(n, self.gesperrt('air', '/fpv/air/pandora-audio.so', self.sdk[n]))
            # cut off at the end, and shifted by 4 bytes
            self.gesperrt('air', '/fpv/air/pandora-audio.so', self.sdk[n][:-600])
            self.gesperrt('air', '/fpv/air/pandora-audio.so', b'\1\2\3\4' + self.sdk[n])

    def test_npu_laufzeit(self):
        self.assertIn('librknnrt', self.gesperrt('vrx', '/usr/share/pandora/npu/x.so', open(B.RKNNRT_LOCAL, 'rb').read()))

    def test_text_anders_eingerueckt(self):
        v = open(B.L + '/stock/Ascent_VRX_Pro_18_21_10.img', 'rb').read()
        u = v[v.find(b'UBI#'):]
        n = B.ubifs_nodes(u)
        j = B.read_files(n, B.ubifs_paths(n))['usr/lib/firmware/bb_config_gnd_pro.json'].replace(b'\t', b' ')
        self.gesperrt('vrx', '/usr/share/pandora/funk.json', j)
        self.gesperrt('vrx', '/lib/firmware/open8030.json', j)

    def test_funkwerte_nur_eigene_offen(self):
        S = b'{\r\n\t"ap": {"mcs":1, "snr_up": 58},\r\n\t"freq": [4915000,4945000]\r\n}\r\n'
        ours = json.dumps({'ap': {'mcs': 1, 'snr_up': 303}, 'eigen': 5, 'mcs': 4945000, 'freq': [4915000, 4945000]}, indent=1).encode()
        b, offen = bytearray(len(ours)), bytearray(ours)
        for o, so, n in B.match_json(ours, S):
            b[o:o + n], offen[o:o + n] = S[so:so + n], bytes(n)
        self.assertEqual(bytes(x or y for x, y in zip(offen, b)), ours)
        rest = offen.replace(b'\0', b'')
        self.assertEqual([m for m in (b'303', b'"eigen"', b'5') if m not in rest], [])
        self.assertEqual([m for m in (b'ap', b'mcs', b'snr_up', b'freq', b'4915000', b'4945000', b'58') if m in rest], [])

    def test_quellarchiv(self):
        v = open(B.L + '/stock/Ascent_VRX_Pro_18_21_10.img', 'rb').read()
        n = B.ubifs_nodes(v[v.find(b'UBI#'):])
        j = B.read_files(n, B.ubifs_paths(n))['usr/lib/firmware/bb_config_gnd_pro.json'].replace(b'\r', b'').split(b'\n')
        def teil(pfad, zeilen):
            k = b'@@ -0,0 +1,%d @@\n' % len(zeilen)
            return (b'diff --git a/%s b/%s\nnew file mode 100644\n--- /dev/null\n+++ b/%s\n' % (pfad, pfad, pfad)) + k + b''.join(b'+' + z + b'\n' for z in zeilen)
        kopf, ende = b'From 1\nSubject: [PATCH] x\n\nText\n---\n f | 1 +\n\n', b'-- \n2.43.0\n\n'
        p = kopf + teil(b'a.c', [b'int a;']) + teil(b'tools/radio/open8030.json', j) + teil(b'b.c', [b'int b;']) + ende
        neu, weg = Q.ohne(p, ['tools/radio/open8030.json'])
        self.assertEqual((neu, weg), (kopf + teil(b'a.c', [b'int a;']) + teil(b'b.c', [b'int b;']) + ende, ['tools/radio/open8030.json']))
        self.assertTrue(Q.pruefe('0064-x.patch', p, self.F))
        self.assertFalse(Q.pruefe('0064-x.patch', neu, self.F))

    def test_grundlage_fpvos(self):
        """the VRX Pro from fpvOS's image: what is fpvOS's stops the build, unless it is ours by the list"""
        G = K.Fremd()
        lib, skript = os.urandom(9000), b''.join(b'echo zeile %d von fpvOS\n' % i for i in range(60))
        G.add('fpvOS: /usr/lib/libneu.so', lib)
        G.add('fpvOS: /usr/sbin/fpvos-wifi', skript)
        def geht(p, b, regions=()):
            with contextlib.redirect_stdout(io.StringIO()):
                K.pruefe_sperre('vrx', [(p, b, K.used(b), K.used(b))], list(regions), self.F, G)
        def steht(*a):
            with self.assertRaises(K.Gesperrt) as e:
                geht(*a)
            return str(e.exception)
        geht('/usr/bin/kestrel-gnd', os.urandom(9000))
        geht('/usr/sbin/fpvos-wifi', skript.replace(b'zeile 7 ', b'Zeile 7 '))
        self.assertIn('fetch it from fpvOS', steht('/usr/bin/kestrel-gnd', lib))
        for p in ('/usr/lib/libneu.so', '/bin/busybox', '/lib/modules/6.12.69/kernel/drivers/gpu/drm/panfrost/panfrost.ko', '/usr/lib/libavcodec.so.60'):
            self.assertIn('not in erlaubt.txt', steht(p, os.urandom(9000)))
        # the kernel's partitions: nothing at all, not even a kernel of our own
        self.assertIn('boot', steht('/etc/kestrel/x', b'x', [('boot', os.urandom(5000), None)]))

    def test_abgleich(self):
        r = B.numpy.random.default_rng(1)
        base = bytearray(1 << 20)
        base[0:100000] = r.bytes(100000)
        base[500000:560000] = r.bytes(60000)
        T = bytearray(base)
        T[50000:50100] = r.bytes(100)                       # changed by us
        T[700 << 10:710 << 10] = base[512 << 10:522 << 10]  # at another place
        T[900000:905000] = r.bytes(5000)                    # ours
        fills = [{'o': 10, 'n': 90, 's': 'caddx', 'so': 0, 'm': 'copy'}]
        B.match_base(bytes(T), bytes(base), 'f', fills)
        fills.sort(key=lambda f: f['o'])
        skel, p = bytearray(T), 0
        for f in fills:
            self.assertGreaterEqual(f['o'], p)
            p = f['o'] + f['n']
            if f['s'] == 'f':
                self.assertEqual(T[f['o']:p], base[f['so']:f['so'] + f['n']])
            skel[f['o']:p] = bytes(f['n'])
        self.assertLess(K.used(skel), 5200)
        self.assertGreater(K.used(skel), 5000)

    def test_bereich(self):
        b = open(HAUS + '/src/fpvOS/vendor/stock/uboot.img', 'rb').read()
        self.gesperrt('air', '/fpv/air/VERSION', b'x', regions=[('boot', b, None)])
        self.gesperrt('air', '/fpv/air/VERSION', b'x', regions=[('kernel', b'\1' * 200, 128)])

    @unittest.skipUnless(os.path.isfile(IMG), 'no air image')
    def test_ganzes_image(self):
        with tempfile.TemporaryDirectory() as d, contextlib.redirect_stdout(io.StringIO()):
            B.build_air(IMG, d + '/gut.pandora')
            alt, B.stripped = B.stripped, lambda a, b: False      # the tool as it was up to 1.12.3
            try:
                with self.assertRaises(K.Gesperrt) as e:
                    B.build_air(IMG, d + '/schlecht.pandora')
            finally:
                B.stripped = alt
            self.assertFalse(os.path.exists(d + '/schlecht.pandora'))
        self.assertEqual(str(e.exception).count('not in erlaubt.txt'), 18)


if __name__ == '__main__':
    unittest.main()
