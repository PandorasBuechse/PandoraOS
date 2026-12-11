#!/usr/bin/env python3
"""Build a PandoraOS recipe (.pandora): the image with every byte that comes
from Caddx (or from the HiSilicon SDK) left out, plus where those bytes come
from. The PandoraOS Patcher fetches the Caddx firmware zip itself and puts the
image back together; the result must match the SHA-256 recorded here.

  build_recipe.py vrx  SD.img            OUT.pandora
  build_recipe.py air  Ascent_H_Sky.img  OUT.pandora

Recipe file: b"PNDR1\\n", u32 LE json length, json, zstd(skeleton image).
Fill modes:  copy  - out[o:o+n] = src[so:so+n]
             zlib  - out[o:o+n] = raw-deflate(src[so:so+sn]) as mkfs.ubifs does
                     (zlib 1.3, level -1, windowBits -11, memLevel 8)
"""
import hashlib, json, os, struct, sys, difflib, tarfile, io
import zstandard

L = '/home/claude/legal'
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
# PandoraOS 1.5: Rockchip's NPU runtime (not free to pass on): the patcher
# fetches it from Rockchip's own repository. Optional: without it the image
# is written all the same, with no object warning.
RKNNRT_URL = ('https://raw.githubusercontent.com/airockchip/rknn-toolkit2/v2.5.0/'
              'rknpu2/runtime/Linux/librknn_api/aarch64/librknnrt.so')
RKNNRT_SHA = '4b6cc575bedf8952b13db4b1190fa3b3d2ac213f00be774ff6ccd19d651970c0'
RKNNRT_LOCAL = '/tmp/dl/rt_v2.5.0.so'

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


# ------------------------------------------------------------------ write ----
def write_recipe(out, kind, T, sources, fills, extra):
    fills.sort(key=lambda f: f['o'])
    prev = 0
    skel = bytearray(T)
    for f in fills:
        assert f['o'] >= prev, ('overlap', f)
        prev = f['o'] + f['n']
        skel[f['o']:f['o'] + f['n']] = bytes(f['n'])
    meta = {
        'format': 1, 'kind': kind,
        'out': {'size': len(T), 'sha256': sha(T)},
        'caddx': {'sha256': ZIP_SHA, 'urls': ZIP_URLS, 'page': ZIP_PAGE, 'name': 'Ascent_V18.21.10.zip'},
        'sources': sources, 'fills': fills,
    }
    meta.update(extra)
    opt = {k for k, v in sources.items() if v.get('optional')}
    if opt:
        w = bytearray(T)
        for f in fills:
            if f['s'] in opt:
                w[f['o']:f['o'] + f['n']] = bytes(f['n'])
        meta['out']['sha256_without_optional'] = sha(w)
    js = json.dumps(meta, separators=(',', ':')).encode()
    z = zstandard.ZstdCompressor(level=19, threads=-1).compress(bytes(skel))
    with open(out, 'wb') as f:
        f.write(b'PNDR1\n' + struct.pack('<I', len(js)) + js + z)
    filled = sum(f['n'] for f in fills)
    print(f'{out}: {len(T)} bytes, {len(fills)} fills, {filled} bytes from Caddx/SDK, '
          f'recipe {os.path.getsize(out)} bytes')


def zipsrc(sid, member, b):
    return {'kind': 'zip', 'member': member, 'sha256': sha(b), 'size': len(b)}


# -------------------------------------------------------------------- VRX ----
def build_vrx(img, out):
    T = open(img, 'rb').read()
    stock = open(L + '/stock/Ascent_VRX_Pro_18_21_10.img', 'rb').read()
    ubi_off = stock.find(b'UBI#')
    V = '/home/claude/src/fpvOS/vendor'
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
    used = {f['s'] for f in fills}
    used |= {sources[s]['of'] for s in used if 'of' in sources[s]}
    sources = {k: v for k, v in sources.items() if k in used}
    write_recipe(out, 'vrx', T, sources, fills, {'name': NAME or os.path.basename(img)})


# -------------------------------------------------------------------- AIR ----
def build_air(img, out):
    T = open(img, 'rb').read()
    stock = open(L + '/stock/Ascent_H_Sky_18_21_10.img', 'rb').read()
    assert T[0x80:AIR_FPV_OFF] == stock[0x80:AIR_FPV_OFF]
    sources = {'air.img': zipsrc('air.img', AIR_MEMBER, stock)}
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
    write_recipe(out, 'air', T, sources, fills, {'name': os.path.basename(img)})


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
    (build_vrx if kind == 'vrx' else build_air)(img, out)
