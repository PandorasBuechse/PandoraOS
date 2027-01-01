#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""Build a PandoraOS recipe (.pandora): the image with every byte that comes
from Caddx (or from the HiSilicon SDK) left out, plus where those bytes come
from. The PandoraOS Patcher fetches the Caddx firmware zip itself and puts the
image back together; the result must match the SHA-256 recorded here.

  build_recipe.py vrx  SD.img            OUT.pandora
  build_recipe.py air  Ascent_H_Sky.img  OUT.pandora   (Lite, Lite+; from Air 1.14 on Caddx's 18.21.17)
  build_recipe.py nexus Ascent_H_Sky_18_21_17.img OUT.pandora   (Nexus X5 / X5S; NEXUS_CADDX: Caddx's own image)

Recipe file: b"PNDR1\\n", u32 LE json length, json, zstd(skeleton image).
Fill modes:  copy  - out[o:o+n] = src[so:so+n]
             zlib  - out[o:o+n] = raw-deflate(src[so:so+sn]) as mkfs.ubifs does
                     (zlib 1.3, level -1, windowBits -11, memLevel 8)
"""
import hashlib, json, lzma, mmap, os, re, struct, sys, difflib, tarfile, tempfile, io
import numpy
import zstandard
import klartext

HAUS = os.environ.get('PANDORA_HOME') or os.path.abspath(__file__ + '/../../../../..')  # der Arbeitsordner

L = HAUS + '/legal'
ZIP_SHA = '833dc686a71e8e834096bdd97d8fc1392eee550e04bd219d1d6e04dd435a7997'
ZIP_URLS = [
    'https://drive.usercontent.google.com/download?id=1_IXl5OaJPVny78kg80CSn3FpWzYXQg3U&export=download&confirm=t',
]
ZIP_PAGE = 'https://wiki.caddxfpv.com/en/Download/Ascent-HD-Firmware'
AIR_MEMBER = 'Ascent_V18.21.10/Ascent_H_Sky_18_21_10.img'
VRX_MEMBER = 'Ascent_V18.21.10/Ascent_VRX_Pro_18_21_10.img'
HISI_URL = ('https://gist.githubusercontent.com/gehee/faf2c7f263052e51ad992b4048576f8c/raw/'
            '8027553bacdf51a7ea9a509fdfa7034e2d22549c/ascent-lite-libs-8aa59e0.tar.gz')
HISI_SHA = '10402f6a94d1873a4048a39044b22800d876f81f9cd5065b85d5c14c87bd693d'
AIR_FPV_OFF = 0x78b3a1
# Caddx Nexus X5 / X5S: Caddx's 18.21.17 (18.21.18 holds the same file). The patcher
# (nexus.go) knows where to get it and takes only this one.
NEXUS_SHA = '711de2e0b6e0d325e80c1c3a2b82d914236716eb8656b08581967e97ea9184f4'
NEXUS_IMG = os.environ.get('NEXUS_CADDX', L + '/stock/Ascent_H_Sky_18_21_17.img')
# PandoraOS 1.5: Rockchip's NPU runtime (not free to pass on): the patcher
# fetches it from Rockchip's own repository. Optional: without it the image
# is written all the same, with no object warning.
RKNNRT_URL = ('https://raw.githubusercontent.com/airockchip/rknn-toolkit2/v2.5.0/'
              'rknpu2/runtime/Linux/librknn_api/aarch64/librknnrt.so')
RKNNRT_SHA = '4b6cc575bedf8952b13db4b1190fa3b3d2ac213f00be774ff6ccd19d651970c0'
TMP = os.environ.get('RECIPE_TMP') or None         # big files without a name: a folder on the disk
RKNNRT_LOCAL = '/tmp/dl/rt_v2.5.0.so'

# fpvOS's public image: the kernel, the device tree and the free programs of the VRX Pro's
# image are fpvOS's. The patcher takes them from there (format 2, fpvos.go).
FPVOS_NAME = 'fpvos-ascent-vrxpro-2026.11.beta1.img.xz'
FPVOS_URL = 'https://github.com/gehee/fpvOS/releases/download/2026.11.beta1/' + FPVOS_NAME
FPVOS_SHA = '3f3f3ec6ec00d0480cb02c93ceb8cf07bd36ecf0bf0aaf0f751debe07a2557f5'
FPVOS_XZ = os.environ.get('FPVOS_VRX', HAUS + '/work/bau/quellarchive/' + FPVOS_NAME)

sha = lambda b: hashlib.sha256(b).hexdigest()
H = lambda b: hashlib.blake2b(b, digest_size=12).digest()


# ------------------------------------------------------------ UBI / UBIFS ----
def ubi_lebs(u, vol=0):
    peb = u.find(b'UBI#', 4)
    vo, do = struct.unpack('>II', u[0x10:0x18])
    lebs = {}
    for p in range(0, len(u) - peb + 1, peb):
        b = u[p:p + peb]
        if b[:4] != b'UBI#' or b[vo:vo + 4] != b'UBI!':
            continue
        v, ln = struct.unpack('>II', b[vo + 8:vo + 16])
        if v == vol:
            lebs[ln] = p + do
    return lebs, peb - do


def ubifs_nodes(u):
    lebs, lsz = ubi_lebs(u)
    out = []
    for ln in sorted(lebs):
        base = lebs[ln]
        d = u[base:base + lsz]
        i = 0
        while i + 24 <= len(d):
            if d[i:i + 4] != b'\x31\x18\x10\x06':
                i += 8
                continue
            nl = struct.unpack('<I', d[i + 16:i + 20])[0]
            if nl < 24 or i + nl > len(d):
                i += 8
                continue
            out.append((d[i + 20], base + i, d[i:i + nl]))
            i += (nl + 7) & ~7
    return out


def ubifs_paths(nodes):
    """inum -> path, from the directory entries (fresh images: no deletions)."""
    dents = {}
    for t, off, n in nodes:
        if t == 2:
            parent = struct.unpack('<I', n[24:28])[0]
            inum = struct.unpack('<Q', n[40:48])[0]
            nlen = struct.unpack('<H', n[50:52])[0]
            dents[inum] = (parent, n[56:56 + nlen].decode())
    paths = {1: ''}

    def path(i):
        if i in paths:
            return paths[i]
        p, name = dents[i]
        paths[i] = path(p) + '/' + name
        return paths[i]
    for i in dents:
        path(i)
    return paths


# --------------------------------------------------------------- matching ----
C = 512


def index_sources(srcs):
    idx = {}
    for sid, b in srcs.items():
        for o in range(0, len(b), C):
            ch = b[o:o + C]
            if len(ch) < C:
                ch = ch + b'\0' * (C - len(ch))   # a file's last block, as a filesystem pads it
            if ch.count(ch[:1]) == C:
                continue
            idx.setdefault(H(ch), (sid, o))
    return idx


def match(T, lo, hi, srcs, idx, fills):
    """Greedy: every 512-byte block of T[lo:hi] found in a source becomes a copy,
    extended byte-exact both ways; after a mismatch, a continuation of the same
    source within 64 bytes is picked up again (patched code: only the changed
    bytes stay in the skeleton)."""
    pos = lo
    last_end = lo
    while pos + C <= hi:
        ch = T[pos:pos + C]
        hit = None if ch.count(ch[:1]) == C else idx.get(H(ch))
        if not hit:
            pos += C
            continue
        sid, so = hit
        S = srcs[sid]
        o = pos
        # backwards
        while o > last_end and so > 0 and T[o - 1] == S[so - 1]:
            o -= 1; so -= 1
        while True:
            e, se = o, so
            # forwards in blocks, then bytes
            while e + C <= hi and se + C <= len(S) and T[e:e + C] == S[se:se + C]:
                e += C; se += C
            while e < hi and se < len(S) and T[e] == S[se]:
                e += 1; se += 1
            if e - o >= 32:
                fills.append({'o': o, 'n': e - o, 's': sid, 'so': so, 'm': 'copy'})
            # pick the same source up again after a short difference
            nxt = None
            for g in range(1, 65):
                if e + g + 32 <= hi and se + g + 32 <= len(S) and T[e + g:e + g + 32] == S[se + g:se + g + 32]:
                    nxt = g
                    break
            if nxt is None:
                break
            o, so = e + nxt, se + nxt
        last_end = e
        pos = max(pos + C, (e + C - 1) // C * C)


def match_fine(T, lo, hi, sid, S, slo, shi, fills):
    """Like match, for a small file whose parts moved by a few bytes (a device tree
    compiled again): any byte offset, pieces from 32 bytes on. Skips what is filled."""
    W = 32
    idx = {}
    for o in range(slo, shi - W + 1):
        idx.setdefault(S[o:o + W], []).append(o)
    busy = sorted((f['o'], f['o'] + f['n']) for f in fills if f['o'] < hi and f['o'] + f['n'] > lo)
    gaps, p = [], lo
    for a, b in busy:
        gaps.append((p, a)); p = max(p, b)
    gaps.append((p, hi))
    want = slo - lo                                     # where the same place of S would be
    for a, b in gaps:
        o = a
        while o + W <= b:
            c = T[o:o + W]
            hit = None if c.count(0) == W else idx.get(c)
            if not hit:
                o += 1
                continue
            so = min(hit, key=lambda x: abs(x - o - want))
            n = W
            while o + n < b and so + n < shi and T[o + n] == S[so + n]:
                n += 1
            fills.append({'o': o, 'n': n, 's': sid, 'so': so, 'm': 'copy'})
            want = so - o
            o += n


TOKEN = re.compile(rb'"[^"\n]*"|-?\d+(?:\.\d+)?|true|false|null|[{}\[\],:]')


def match_json(ours, S):
    """[(offset in ours, offset in S, length)] of what ours, a JSON text, has from the maker's
    JSON text S, however both are indented. In the clear stay the white space, the values
    that differ from S (ours) and the names S does not know."""
    a = [(m.group(), m.start()) for m in TOKEN.finditer(S)]
    b = [(m.group(), m.start()) for m in TOKEN.finditer(ours)]
    src = [None] * len(b)
    for i, j, n in difflib.SequenceMatcher(None, [x[0] for x in a], [x[0] for x in b], autojunk=False).get_matching_blocks():
        for k in range(n):
            src[j + k] = a[i + k][1]
    first = {}
    for t, o in a:
        first.setdefault(t, o)
    for k, (t, o) in enumerate(b):              # a name or a big number of theirs in a row of our own
        if src[k] is None and (t[:1] == b'"' or t.isdigit() and len(t) > 3):
            src[k] = first.get(t)
    out = []
    for (t, o), so in zip(b, src):
        if so is None:
            continue
        if out:
            lo, ls, ln = out[-1]
            if so - ls == o - lo and ours[lo + ln:o] == S[ls + ln:so]:      # the next one there too
                out[-1] = (lo, ls, o - lo + len(t))
                continue
        out.append((o, so, len(t)))
    return out


def fill_json(T, path, sid, S, fills):
    """fills for the file path of T's root file system, a JSON text made from the source sid"""
    found = [ex for _, a, n in klartext.gpt_parts(T) if T[a + 1080:a + 1082] == b'\x53\xef'
             for p, (sz, ex) in klartext.ext4_files(T, a).items() if p == path]
    if not found:
        return
    ex, = found
    ours = b''.join(T[o:o + n] for o, n in ex)
    assert not any(f['o'] < o + n and o < f['o'] + f['n'] for f in fills for o, n in ex), path
    at = 0
    pieces = match_json(ours, S)
    for o, n in ex:                             # a file may lie in several places of the image
        for po, so, pn in pieces:
            x, y = max(po, at), min(po + pn, at + n)
            if x < y:
                fills.append({'o': o + x - at, 'n': y - x, 's': sid, 'so': so + x - po, 'm': 'copy'})
        at += n


def unpacked(path):
    """the .xz unpacked into a file without a name, mapped: 1.1 GB that need not be in memory"""
    f = tempfile.TemporaryFile(dir=TMP)
    with lzma.open(path) as x:
        while b := x.read(1 << 22):
            f.write(b)
    f.flush()
    return mmap.mmap(f.fileno(), 0, access=mmap.ACCESS_READ)


def gaps(fills, n):
    p = 0
    for f in sorted(fills, key=lambda f: f['o']):
        if f['o'] > p:
            yield p, f['o']
        p = f['o'] + f['n']
    if p < n:
        yield p, n


def match_base(T, B, sid, fills, least=16):
    """What the image T still has in the clear and shares with the image B it was made from:
    first at the same place (from `least` bytes on), then blocks of 1 KiB at any other place."""
    G = 1 << 24
    new = []
    for lo, hi in list(gaps(fills, len(T))):
        hi = min(hi, len(B))
        for a in range(lo, hi, G):
            z = min(a + G, hi)
            t = numpy.frombuffer(T, numpy.uint8, z - a, a)
            same = numpy.concatenate(([False], t == numpy.frombuffer(B, numpy.uint8, z - a, a), [False]))
            edge = numpy.flatnonzero(same[1:] != same[:-1])
            for x, y in zip(edge[::2].tolist(), edge[1::2].tolist()):
                if y - x < least:
                    continue
                full = numpy.flatnonzero(t[x:y])
                if not len(full):
                    continue
                # long holes of zeros are in the skeleton anyway
                cut = numpy.flatnonzero(numpy.diff(full) > 1 << 16)
                for i, j in zip([0, *(cut + 1).tolist()], [*cut.tolist(), len(full) - 1]):
                    o = a + x + int(full[i])
                    new.append({'o': o, 'n': int(full[j] - full[i]) + 1, 's': sid, 'so': o, 'm': 'copy'})
    fills += new
    K = 1024
    idx = {}
    for o in range(0, len(B) - K + 1, K):
        c = B[o:o + K]
        if c.count(c[:1]) != K:
            idx.setdefault(H(c), o)
    new = []
    for lo, hi in list(gaps(fills, len(T))):
        for o in range((lo + K - 1) // K * K, hi - K + 1, K):
            c = T[o:o + K]
            so = None if c.count(c[:1]) == K else idx.get(H(c))
            if so is None:
                continue
            if new and new[-1]['o'] + new[-1]['n'] == o and new[-1]['so'] + new[-1]['n'] == so:
                new[-1]['n'] += K
            else:
                new.append({'o': o, 'n': K, 's': sid, 'so': so, 'm': 'copy'})
    fills += new


# ------------------------------------------------------------------ write ----
def write_recipe(out, kind, T, sources, fills, extra, klar, grund=None):
    fills.sort(key=lambda f: f['o'])
    prev = 0
    if grund:                               # a big image: a file without a name instead of memory
        tmp = tempfile.TemporaryFile(dir=TMP or os.path.dirname(os.path.abspath(out)))
        for o in range(0, len(T), 1 << 24):
            tmp.write(T[o:o + (1 << 24)])
        tmp.flush()
        skel = mmap.mmap(tmp.fileno(), 0)
    else:
        skel = bytearray(T)
    for f in fills:
        assert f['o'] >= prev, ('overlap', f)
        prev = f['o'] + f['n']
        skel[f['o']:f['o'] + f['n']] = bytes(f['n'])
    if not grund:
        skel = bytes(skel)
    files, regions = klar(T, skel)
    klartext.pruefe_sperre(kind, files, regions, fremd(), grund)      # stops here, before anything is written
    meta = {
        'format': 2 if grund else 1, 'kind': kind,
        'out': {'size': len(T), 'sha256': sha(T)},
        'caddx': {'page': ZIP_PAGE} if 'nexus' in {x['kind'] for x in sources.values()} else
        {'sha256': ZIP_SHA, 'urls': ZIP_URLS, 'page': ZIP_PAGE, 'name': 'Ascent_V18.21.10.zip'},
        'sources': sources, 'fills': fills,
    }
    meta.update(extra)
    opt = {k for k, v in sources.items() if v.get('optional')}
    if opt:
        h, p = hashlib.sha256(), 0
        for f in fills:
            if f['s'] in opt:
                h.update(memoryview(T)[p:f['o']])
                h.update(bytes(f['n']))
                p = f['o'] + f['n']
        h.update(memoryview(T)[p:])
        meta['out']['sha256_without_optional'] = h.hexdigest()
    js = json.dumps(meta, separators=(',', ':')).encode()
    z = zstandard.ZstdCompressor(level=19, threads=min(4, len(os.sched_getaffinity(0)))).compress(skel)
    with open(out, 'wb') as f:
        f.write(b'PNDR1\n' + struct.pack('<I', len(js)) + js + z)
    filled = sum(f['n'] for f in fills)
    print(f'{out}: {len(T)} bytes, {len(fills)} fills, {filled} bytes from Caddx/SDK, '
          f'recipe {os.path.getsize(out)} bytes')


def fremd():
    """What must never lie in a recipe in the clear: every file of Caddx's goggle and
    air unit, the HiSilicon SDK, Rockchip's NPU runtime."""
    F = klartext.Fremd()
    v = open(L + '/stock/Ascent_VRX_Pro_18_21_10.img', 'rb').read()
    a = open(L + '/stock/Ascent_H_Sky_18_21_10.img', 'rb').read()
    both = [("Caddx's goggle: /", v[v.find(b'UBI#'):]), ("Caddx's air unit: /", a[AIR_FPV_OFF:])]
    if os.path.isfile(NEXUS_IMG):
        both.append(("Caddx's Nexus: /", open(NEXUS_IMG, 'rb').read()[AIR_FPV_OFF:]))
    for name, u in both:
        nodes = ubifs_nodes(u)
        for p, b in read_files(nodes, ubifs_paths(nodes)).items():
            F.add(name + p, b)
    for f in ('uboot.img', 'boot.img'):
        F.add("Caddx's goggle: " + f, open(HAUS + '/src/fpvOS/vendor/stock/' + f, 'rb').read())
    for m in (t := tarfile.open(L + '/hisi/libs.tgz')).getmembers():
        if m.isfile() and '/lib/' in m.name:
            F.add('HiSilicon SDK: ' + os.path.basename(m.name), t.extractfile(m).read())
    F.add('Rockchip: librknnrt.so', open(RKNNRT_LOCAL, 'rb').read())
    return F


def klar_air(T, skel):
    U = T[AIR_FPV_OFF:]
    nodes = ubifs_nodes(U)
    paths = ubifs_paths(nodes)
    files = read_files(nodes, paths)
    n = {}
    for t, off, d in nodes:
        if t == 1:
            p = paths.get(struct.unpack('<I', d[24:28])[0]) or '?'
            o = AIR_FPV_OFF + off + 48
            z, al = n.get(p, (0, 0))
            n[p] = z + klartext.used(skel[o:o + len(d) - 48]), al + klartext.used(d[48:])
    return ([(p, files.get(p.lstrip('/'), b''), z, al) for p, (z, al) in n.items() if z],
            [('header, kernel, rootfs', skel[:AIR_FPV_OFF], 128)])


def zipsrc(sid, member, b):
    return {'kind': 'zip', 'member': member, 'sha256': sha(b), 'size': len(b)}


# -------------------------------------------------------------------- VRX ----
DTB = b'\xd0\r\xfe\xed'
RADIO_JSON = 'vrx:/usr/lib/firmware/bb_config_gnd_pro.json'


def build_vrx(img, out):
    with open(img, 'rb') as f:
        T = mmap.mmap(f.fileno(), 0, access=mmap.ACCESS_READ)
    stock = open(L + '/stock/Ascent_VRX_Pro_18_21_10.img', 'rb').read()
    ubi_off = stock.find(b'UBI#')
    V = HAUS + '/src/fpvOS/vendor'
    srcs, sources = {}, {'vrx.img': zipsrc('vrx.img', VRX_MEMBER, stock)}
    for part, f in (('uboot', 'uboot.img'), ('boot', 'boot.img')):
        b = open(f'{V}/stock/{f}', 'rb').read()
        sid = 'vrx.' + part
        srcs[sid] = b
        sources[sid] = {'kind': 'rkaf', 'of': 'vrx.img', 'part': part, 'sha256': sha(b), 'size': len(b)}
    # the stock rootfs files PandoraOS uses, by their path in the stock rootfs
    want = {}
    for line in open(V + '/MANIFEST'):
        line = line.split('#')[0].split()
        if len(line) >= 2 and line[0].startswith('rootfs/') and not line[0].startswith('rootfs/factory'):
            want[line[0][len('rootfs/'):]] = line[1]
    for rel, stockpath in sorted(want.items()):
        p = f'{V}/rootfs/{rel}'
        if not os.path.isfile(p) or any(x in rel for x in ('libmali', 'librockchip_mpp')):
            continue   # not in PandoraOS (mpp is built from source)
        b = open(p, 'rb').read()
        sid = 'vrx:' + stockpath
        if sid in srcs:
            continue
        srcs[sid] = b
        sources[sid] = {'kind': 'ubifs', 'of': 'vrx.img', 'offset': ubi_off, 'length': 0,
                        'path': stockpath, 'sha256': sha(b), 'size': len(b)}
    if os.path.isfile(RKNNRT_LOCAL):
        b = open(RKNNRT_LOCAL, 'rb').read()
        assert sha(b) == RKNNRT_SHA
        srcs['npu.rt'] = b
        sources['npu.rt'] = {'kind': 'url', 'url': RKNNRT_URL, 'sha256': RKNNRT_SHA, 'size': len(b),
                             'optional': True, 'label': 'Die NPU-Laufzeit von Rockchip'}
    idx = index_sources(srcs)
    fills = []
    match(T, 0, len(T), srcs, idx, fills)
    # Caddx's device tree, compiled again with our changes: it is in the image three times
    B = srcs['vrx.boot']
    b0 = B.find(DTB, 64)
    n0 = struct.unpack_from('>I', B, b0 + 4)[0]
    p = T.find(DTB)
    while p >= 0:
        n = struct.unpack_from('>I', T, p + 4)[0]
        if n0 // 2 < n < 2 * n0:
            match_fine(T, p, p + n, 'vrx.boot', B, b0, b0 + n0, fills)
        p = T.find(DTB, p + 4)
    # the radio's settings: Caddx's file with a few values of our own
    fill_json(T, '/lib/firmware/open8030.json', RADIO_JSON, srcs[RADIO_JSON], fills)
    # the rest of fpvOS's image, byte for byte out of fpvOS's own download
    xz = open(FPVOS_XZ, 'rb').read()
    if sha(xz) != FPVOS_SHA:
        sys.exit(f'{FPVOS_XZ}: not the {FPVOS_NAME} of 2026.11.beta1')
    base = unpacked(FPVOS_XZ)
    match_base(T, base, 'fpvos.vrx', fills)
    sources['fpvos.vrx'] = {'kind': 'fpvos', 'url': FPVOS_URL, 'path': FPVOS_NAME, 'sha256': FPVOS_SHA, 'size': len(xz)}
    grund = klartext.Fremd()
    for _, a, n in klartext.gpt_parts(base):
        if base[a + 1080:a + 1082] == b'\x53\xef':
            for p, (sz, ex) in klartext.ext4_files(base, a).items():
                grund.add('fpvOS: ' + p, b''.join(base[o:o + l] for o, l in ex))
    used = {f['s'] for f in fills}
    used |= {sources[s]['of'] for s in used if 'of' in sources[s]}
    sources = {k: v for k, v in sources.items() if k in used}
    write_recipe(out, 'vrx', T, sources, fills, {'name': NAME or os.path.basename(img)}, klartext.klar_vrx, grund)


# -------------------------------------------------------------------- AIR ----
def pieces(b, src):
    """b as [[offset in b, offset in src, length]], zeros between: a table taken out of src.
    None if b is anything else."""
    out, o = [], 0
    while o < len(b):
        if not b[o]:
            o += 1
            continue
        n = next((k for k in (48, 24, 12, 6) if src.find(b[o:o + k]) >= 0), 0)
        if not n:
            return None
        so = src.find(b[o:o + n])
        while o + n < len(b) and so + n < len(src) and b[o + n] == src[so + n]:
            n += 1
        out.append([o, so, n])
        o += n
    return out


def build_nexus(img, out):
    build_air(img, out, 'nexus')


def build_air(img, out, kind='air'):
    T = open(img, 'rb').read()
    # from Air 1.14 on also the Lite's and Lite+'s image builds on 18.21.17, the file the Nexus takes
    neu = kind == 'nexus' or struct.unpack_from('<3I', T, 8) == (18, 21, 17)
    if neu:
        stock = open(NEXUS_IMG, 'rb').read()
        assert sha(stock) == NEXUS_SHA
        sources = {'air.img': {'kind': 'nexus', 'sha256': NEXUS_SHA, 'size': len(stock)}}
    else:
        stock = open(L + '/stock/Ascent_H_Sky_18_21_10.img', 'rb').read()
        sources = {'air.img': zipsrc('air.img', AIR_MEMBER, stock)}
    assert T[0x80:AIR_FPV_OFF] == stock[0x80:AIR_FPV_OFF]
    fills = [{'o': 0x80, 'n': AIR_FPV_OFF - 0x80, 's': 'air.img', 'so': 0x80, 'm': 'copy'}]

    # what each file of the stock app volume holds, by content
    stock_ubi = stock[AIR_FPV_OFF:]
    snodes = ubifs_nodes(stock_ubi)
    spaths = ubifs_paths(snodes)
    sfiles = read_files(snodes, spaths)
    bycontent = {}
    for p, b in sfiles.items():
        if len(b) >= 64:
            bycontent.setdefault(sha(b), p)
    hisi = tarfile.open(L + '/hisi/libs.tgz')
    hfiles = {}
    for m in hisi.getmembers():
        if m.isfile() and '/lib/' in m.name:
            hfiles[m.name] = hisi.extractfile(m).read()
    hby = {sha(b): n for n, b in hfiles.items()}
    hbase = {os.path.basename(n): n for n in hfiles}

    U = T[AIR_FPV_OFF:]
    nodes = ubifs_nodes(U)
    paths = ubifs_paths(nodes)
    ours = read_files(nodes, paths)

    srcmap = {}   # path in our volume -> source id
    for p, b in ours.items():
        h = sha(b)
        if h in bycontent:
            sp = bycontent[h]
            sid = 'air:' + sp
            sources[sid] = {'kind': 'ubifs', 'of': 'air.img', 'offset': AIR_FPV_OFF, 'length': 0,
                            'path': sp, 'sha256': h, 'size': len(b)}
            srcmap[p] = sid
        elif h in hby:
            if 'hisi.tgz' not in sources:
                sources['hisi.tgz'] = {'kind': 'url', 'url': HISI_URL, 'sha256': HISI_SHA}
            sid = 'hisi:' + os.path.basename(hby[h])
            sources[sid] = {'kind': 'tar', 'of': 'hisi.tgz', 'path': hby[h], 'sha256': h, 'size': len(b)}
            srcmap[p] = sid
        elif neu and p == 'fpv/air/sns_tabl':
            # the picture tables out of Caddx's air app, where the sensor drivers look for them
            base = 'air:fpv/ar_ldyhs_sky'
            S = sfiles['fpv/ar_ldyhs_sky']
            sources[base] = {'kind': 'ubifs', 'of': 'air.img', 'offset': AIR_FPV_OFF, 'length': 0,
                             'path': 'fpv/ar_ldyhs_sky', 'sha256': sha(S), 'size': len(S)}
            sources['cut:' + p] = {'kind': 'cut', 'of': base, 'pieces': pieces(b, S), 'sha256': h, 'size': len(b)}
            srcmap[p] = 'cut:' + p
        elif os.path.basename(p) in hbase and stripped(hfiles[hbase[os.path.basename(p)]], b):
            # our tree has the SDK library without its .comment section: the original from
            # the SDK, with the bytes strip changed (ELF tables) as an edit
            hp = hbase[os.path.basename(p)]
            if 'hisi.tgz' not in sources:
                sources['hisi.tgz'] = {'kind': 'url', 'url': HISI_URL, 'sha256': HISI_SHA}
            base = 'hisi:' + os.path.basename(hp)
            sources[base] = {'kind': 'tar', 'of': 'hisi.tgz', 'path': hp, 'sha256': sha(hfiles[hp]), 'size': len(hfiles[hp])}
            sid = 'strip:' + os.path.basename(hp)
            sources[sid] = {'kind': 'edit', 'of': base, 'ops': text_edit(hfiles[hp], b), 'sha256': h, 'size': len(b)}
            srcmap[p] = sid
        elif p in sfiles and len(b) < 64 * 1024 and is_text(b) and is_text(sfiles[p]):
            ops = text_edit(sfiles[p], b)
            base = 'air:' + p
            sources[base] = {'kind': 'ubifs', 'of': 'air.img', 'offset': AIR_FPV_OFF, 'length': 0,
                             'path': p, 'sha256': sha(sfiles[p]), 'size': len(sfiles[p])}
            sid = 'edit:' + p
            sources[sid] = {'kind': 'edit', 'of': base, 'ops': ops, 'sha256': h, 'size': len(b)}
            srcmap[p] = sid
    srcdata = {}

    def data_of(sid):
        if sid not in srcdata:
            s = sources[sid]
            if s['kind'] == 'ubifs':
                srcdata[sid] = sfiles[s['path']]
            elif s['kind'] == 'tar':
                srcdata[sid] = hfiles[s['path']]
            elif s['kind'] == 'cut':
                z, S = bytearray(s['size']), data_of(s['of'])
                for o, so, n in s['pieces']:
                    z[o:o + n] = S[so:so + n]
                srcdata[sid] = bytes(z)
                assert sha(srcdata[sid]) == s['sha256'], sid
            elif s['kind'] == 'edit':
                srcdata[sid] = apply_edit(data_of(s['of']), s['ops'])
                assert sha(srcdata[sid]) == s['sha256'], sid
        return srcdata[sid]

    inum_path = paths
    for t, off, n in nodes:
        if t != 1:
            continue
        inum = struct.unpack('<I', n[24:28])[0]
        block = struct.unpack('<I', n[28:32])[0] & 0x1FFFFFFF
        size = struct.unpack('<I', n[40:44])[0]
        compr = struct.unpack('<H', n[44:46])[0]
        p = (inum_path.get(inum) or '').lstrip('/')
        sid = srcmap.get(p)
        if not sid:
            continue
        raw = data_of(sid)[block * 4096:block * 4096 + size]
        o = AIR_FPV_OFF + off + 48
        if compr == 0:
            assert n[48:] == raw
            fills.append({'o': o, 'n': len(n) - 48, 's': sid, 'so': block * 4096, 'm': 'copy'})
        elif compr == 2:
            fills.append({'o': o, 'n': len(n) - 48, 's': sid, 'so': block * 4096, 'sn': size, 'm': 'zlib'})
        else:
            sys.exit(f'compression {compr} in {p}')
    name = os.path.basename(img)
    write_recipe(out, kind, T, sources, fills, {'name': 'Nexus_' + name if kind == 'nexus' else name}, klar_air)


def lzo1x(d, size):
    import ctypes
    z = ctypes.CDLL('liblzo2.so.2')
    o, n = ctypes.create_string_buffer(size), ctypes.c_size_t(size)
    if z.lzo1x_decompress_safe(d, ctypes.c_size_t(len(d)), o, ctypes.byref(n), None):
        raise SystemExit('lzo: beschaedigter Block')
    return o.raw[:n.value]


def read_files(nodes, paths):
    import zlib
    sizes, blocks = {}, {}
    for t, off, n in nodes:
        if t == 0 and len(n) >= 160:
            inum = struct.unpack('<I', n[24:28])[0]
            mode = struct.unpack('<I', n[104:108])[0]
            sizes[inum] = (struct.unpack('<Q', n[48:56])[0], mode)
        elif t == 1:
            inum = struct.unpack('<I', n[24:28])[0]
            block = struct.unpack('<I', n[28:32])[0] & 0x1FFFFFFF
            size = struct.unpack('<I', n[40:44])[0]
            compr = struct.unpack('<H', n[44:46])[0]
            d = n[48:]
            if compr == 2:
                d = zlib.decompress(d, -15)
            elif compr == 1:
                d = lzo1x(d, size)
            elif compr != 0:
                raise SystemExit(f'compr {compr}')
            assert len(d) == size
            blocks.setdefault(inum, {})[block] = d
    files = {}
    for inum, (size, mode) in sizes.items():
        if (mode & 0o170000) != 0o100000 or inum not in paths:
            continue
        b = bytearray(size)
        for blk, d in blocks.get(inum, {}).items():
            b[blk * 4096:blk * 4096 + len(d)] = d
        files[paths[inum].lstrip('/')] = bytes(b)
    return files


def is_text(b):
    return b'\0' not in b


def stripped(old, new):
    """Is new the library old after strip? Then only ELF tables may differ."""
    if old[:4] != b'\x7fELF' or new[:4] != b'\x7fELF' or abs(len(old) - len(new)) > 1024:
        return False
    ops = text_edit(old, new)
    return apply_edit(old, ops) == new and sum(len(x) for o in ops if o[0] == 'i' for x in o[1]) <= 4096


def text_edit(old, new):
    """Lines of the stock file to keep, and our own lines: no stock text in it."""
    a = old.split(b'\n')
    b = new.split(b'\n')
    ops = []
    for tag, i1, i2, j1, j2 in difflib.SequenceMatcher(None, a, b, autojunk=False).get_opcodes():
        if tag == 'equal':
            ops.append(['k', i1, i2])
        else:
            if j2 > j1:
                ops.append(['i', [x.decode('latin-1') for x in b[j1:j2]]])
    return ops


def apply_edit(old, ops):
    a = old.split(b'\n')
    out = []
    for op in ops:
        if op[0] == 'k':
            out += a[op[1]:op[2]]
        else:
            out += [x.encode('latin-1') for x in op[1]]
    return b'\n'.join(out)


NAME = None
if __name__ == '__main__':
    kind, img, out = sys.argv[1:4]
    NAME = sys.argv[4] if len(sys.argv) > 4 else None
    {'vrx': build_vrx, 'air': build_air, 'nexus': build_nexus}[kind](img, out)
