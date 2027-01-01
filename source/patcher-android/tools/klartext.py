#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""Which files of an image lie in the recipe in the clear (their bytes are in the
skeleton, not fetched from the user's Caddx zip / the SDK)?

  klartext.py REZEPT.pandora IMAGE     prints them

build_recipe.py uses it as a lock: see pruefe_sperre()."""
import fnmatch
import hashlib
import json
import os
import re
import struct
import sys

import zstandard

sha = lambda b: hashlib.sha256(b).hexdigest()
le = struct.unpack_from


# ------------------------------------------------------------------ ext4 ----
def ext4_files(T, base):
    """path -> (size, [(offset in T, length)]) of every regular file."""
    sb = T[base + 1024:base + 2048]
    assert le('<H', sb, 56)[0] == 0xEF53
    bs = 1024 << le('<I', sb, 24)[0]
    ipg, isz = le('<I', sb, 40)[0], le('<H', sb, 88)[0]
    first = le('<I', sb, 20)[0]
    is64 = le('<I', sb, 96)[0] & 0x80
    dsz = le('<H', sb, 254)[0] if is64 else 32
    gdt = base + (first + 1) * bs

    def inode(i):
        g, r = divmod(i - 1, ipg)
        d = gdt + g * dsz
        t = le('<I', T, d + 8)[0] | ((le('<I', T, d + 40)[0] << 32) if is64 and dsz >= 64 else 0)
        o = base + t * bs + r * isz
        return T[o:o + isz]

    def extents(n):
        """[(logical, physical, blocks)]"""
        out = []
        if not le('<I', n, 32)[0] & 0x80000:
            raise ValueError('ext4: file without extents')

        def walk(b):
            magic, cnt, _, depth = le('<HHHH', b, 0)
            assert magic == 0xF30A
            for k in range(cnt):
                e = b[12 + 12 * k:24 + 12 * k]
                if depth:
                    p = le('<I', e, 4)[0] | le('<H', e, 8)[0] << 32
                    walk(T[base + p * bs:base + p * bs + bs])
                else:
                    ln = le('<H', e, 4)[0]
                    if ln <= 32768:     # longer: unwritten, reads as zero
                        out.append((le('<I', e, 0)[0], le('<I', e, 8)[0] | le('<H', e, 6)[0] << 32, ln))
        walk(n[40:100])
        return out

    files = {}

    def tree(i, path):
        n = inode(i)
        for _, p, ln in extents(n):
            b = T[base + p * bs:base + (p + ln) * bs]
            o = 0
            while o + 8 <= len(b):
                ino, rl, nl, ft = le('<IHBB', b, o)
                if rl < 8:
                    break
                nm = b[o + 8:o + 8 + nl].decode('utf-8', 'replace')
                if ino and nm not in ('.', '..'):
                    c = inode(ino)
                    m = le('<H', c, 0)[0] & 0xF000
                    if m == 0x4000:
                        tree(ino, path + '/' + nm)
                    elif m == 0x8000:
                        sz = le('<I', c, 4)[0] | le('<I', c, 108)[0] << 32
                        ex = [(base + q * bs, min(l * bs, max(0, sz - lo * bs))) for lo, q, l in extents(c)] if sz else []
                        files[path + '/' + nm] = (sz, ex)
                o += rl
    tree(2, '')
    return files


def gpt_parts(T):
    assert T[512:520] == b'EFI PART'
    lba, n, sz = le('<QII', T, 512 + 72)
    out = []
    for i in range(n):
        e = T[lba * 512 + i * sz:lba * 512 + (i + 1) * sz]
        if any(e[:16]):
            a, z = le('<QQ', e, 32)
            out.append((e[56:128].decode('utf-16le').rstrip('\0'), a * 512, (z + 1 - a) * 512))
    return out


# ---------------------------------------------------------- in the clear ----
def used(b):
    return len(b) - b.count(0)


def klar_vrx(T, skel):
    """files: [(path, content, bytes in the clear, all bytes)]; regions, see pruefe_sperre"""
    out, regions = [], []
    parts = gpt_parts(T)
    for name, a, n in parts:
        if T[a + 1080:a + 1082] != b'\x53\xef':
            regions.append((name, skel[a:a + n], None))
            continue
        rest = bytearray(skel[a:a + n])
        for p, (sz, ex) in ext4_files(T, a).items():
            z = al = 0
            for o, l in ex:
                z += used(skel[o:o + l]); al += used(T[o:o + l])
                rest[o - a:o - a + l] = bytes(l)
            if z:
                b = b''.join(T[o:o + l] for o, l in ex)
                if z < al and b'\0' not in b:   # a text partly fetched: only what is in the clear counts
                    b = re.sub(b'\0+', b'\n', b''.join(skel[o:o + l] for o, l in ex))
                out.append((p, b, z, al))
        regions.append((name + ': file system', bytes(rest), 1 << 19))      # inodes, directories
    regions.append(('before the partitions', skel[:min(a for _, a, n in parts)], 4096))
    regions.append(('behind the partitions', skel[max(a + n for _, a, n in parts):], 4096))
    return out, regions


def read_recipe(path):
    b = open(path, 'rb').read()
    assert b[:6] == b'PNDR1\n'
    n = le('<I', b, 6)[0]
    return json.loads(b[10:10 + n]), zstandard.ZstdDecompressor().stream_reader(b[10 + n:]).read()


# ------------------------------------------------------------ similarity ----
class Fremd:
    """Fingerprints of the manufacturers' files: finds them again when they were
    stripped, cut or changed a little."""
    W, STEP = 32, 128

    def __init__(self):
        self.h, self.names, self.whole, self.lines = {}, [], {}, []

    def add(self, name, b):
        if len(b) < 64:
            return
        i = len(self.names)
        self.names.append(name)
        self.whole.setdefault(sha(b), i)
        if b'\0' not in b and len(b) < 1 << 20:
            self.lines.append((i, self.zeilen(b)))
        step = self.STEP if len(b) >= 4096 else self.W
        for o in range(0, len(b) - self.W + 1, step):
            c = b[o:o + self.W]
            if len(set(c)) > 12:                       # not padding or a table of small numbers
                self.h.setdefault(c, i)

    @staticmethod
    def zeilen(b):
        """the lines of a text without any white space: indented differently is still the same text"""
        return {z for z in (b''.join(x.split()) for x in b.split(b'\n')) if len(z) >= 6}

    def share(self, b):
        """(share of b's distinctive windows found in one of the makers' files, that file)"""
        i = self.whole.get(sha(b))
        if i is not None:
            return 1.0, self.names[i]
        W, S, h = self.W, self.STEP, self.h
        text = b'\0' not in b
        hits, n = {}, 0
        for o in range(0, max(1, len(b) - W - S + 1), 4 * S if len(b) > 65536 else S):
            if len(set(b[o:o + W])) <= 12:
                continue
            n += 1
            for d in range(o, o + S, 1 if text else 4):
                i = h.get(b[d:d + W])
                if i is not None:
                    hits[i] = hits.get(i, 0) + 1
                    break
        best = (0.0, '')
        if hits and (max(hits.values()) >= 8 or n < 16):
            i = max(hits, key=hits.get)
            best = (hits[i] / n, self.names[i])
        if text and len(b) < 1 << 20:
            z = self.zeilen(b)
            for i, l in self.lines:
                if len(z & l) >= 12 and len(z & l) / len(z) > best[0]:
                    best = (len(z & l) / len(z), self.names[i])
        return best


# -------------------------------------------------------------- the lock ----
class Gesperrt(SystemExit):
    pass


def erlaubt(kind, path, text=None):
    """(origin, flag) of an allowed file, or None. flag: '', 'frei' or 'bekannt'"""
    for l in (text or open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'erlaubt.txt')).read()).split('\n'):
        who, _, rest = l.partition(' ')
        if who != kind and (who, kind) != ('air', 'nexus'):     # the Nexus: the air unit's files, and its own
            continue
        pats, origin = rest.rsplit(' = ', 1)
        if any(fnmatch.fnmatchcase(path, p) for p in pats.split()):
            flag = origin.split(':')[0] if origin.startswith(('frei:', 'bekannt:')) else ''
            return origin, flag
    return None


AEHNLICH = 0.30     # share of a file found in a maker's file, from which on it counts as theirs


def pruefe_sperre(kind, files, regions, fremd, grund=None):
    """files: [(path, content, bytes in the clear, all)], regions: [(name, bytes of the
    skeleton there, most bytes that may be in the clear or None)]. Stops the build when
    something in the clear is not on the list, or is a maker's file whatever its name."""
    bad, known = [], []
    if grund:   # the VRX Pro, made from fpvOS's public image: nothing of that one in the clear either
        regions = [(n, b, 4096 if most is None else most) for n, b, most in regions]
        for p, b, z, al in files:
            e = erlaubt(kind, p)
            s, n = (0.0, '') if z < 0.02 * al else grund.share(b)
            if e and s >= AEHNLICH and not e[0].startswith(('geändert:', 'frei:')):
                bad.append(f'{p}: {100 * s:.0f} % of it is {n}: the patcher has to fetch it from fpvOS')
    for p, b, z, al in files:
        e = erlaubt(kind, p)
        s, n = (0.0, '') if z < 0.02 * al else fremd.share(b)
        if e is None:
            bad.append(f'{p}: {z} bytes in the clear, not in erlaubt.txt' + (f' (looks like {n}, {100 * s:.0f} %)' if s >= AEHNLICH else ''))
        elif s >= AEHNLICH and e[1] == 'bekannt':
            known.append(f'{p}: {e[0]}')
        elif s >= AEHNLICH and e[1] != 'frei':
            bad.append(f'{p}: {100 * s:.0f} % of it is {n}')
    for name, b, most in regions:
        if most is not None and used(b) > most:
            bad.append(f'{name}: {used(b)} bytes in the clear (at most {most})')
        if most is None:
            G = 1 << 16
            for o in range(0, len(b), G):
                c = b[o:o + G]
                if used(c) < 4096:
                    continue
                s, n = fremd.share(c)
                # the kernel's CRC and Unicode tables are in every free library too
                if s >= AEHNLICH and not re.search(r': /(usr/)?(lib|bin|sbin)/(?!modules|firmware|libmali|librga)', n):
                    bad.append(f'{name} at {o:#x}: {100 * s:.0f} % of it is {n}')
    for x in known:
        print('KNOWN, still in the clear:', x)
    if bad:
        raise Gesperrt("RECIPE STOPPED: a maker's file, or one of unknown origin, would be published in the clear:\n  " + '\n  '.join(bad))
    print(f'lock: {len(files)} files in the clear, all ours or free')


if __name__ == '__main__':
    r, sk = read_recipe(sys.argv[1])
    T = open(sys.argv[2], 'rb').read()
    if r['kind'] == 'vrx':
        f, rest = klar_vrx(T, sk)
        for p, b, z, al in sorted(f, key=lambda x: -x[2]):
            print(f'{z:10d} {100 * z // max(al, 1):3d}% {p}')
        print([(n, used(b)) for n, b, _ in rest])
