#!/usr/bin/env python3
"""release_pruefen.py ORDNER [--beta] - sind das genau die Dateien, die zu einem Release gehören?
Vor jedem Hochladen laufen lassen. Zu einem fertigen Release gehört ein Paket für jedes freigegebene Gerät (web/freigabe.js;
der Dateiname steht in beta.go: assetRe), dazu Patcher, Quellpaket und SHA256SUMS.txt mit richtigen Summen.
--beta: eine Vorabversion darf Pakete auslassen; ihr Quellpaket darf PandoraOS-<Version>-Source.tar heißen, README.txt und LICENSES.txt
dürfen dabei sein. Dateien der Hersteller (.fwu, .img, ...) dürfen nie hinein, auch
nicht in einem Paket. Ausgabe: je Fehler eine Zeile, Ende 1; sonst "Release vollständig"."""
import hashlib, io, json, os, re, sys, tarfile, zipfile
HIER = os.path.dirname(os.path.dirname(os.path.realpath(__file__)))


def geraete():
    """{Gerät: Muster des Dateinamens} der freigegebenen Geräte, aus dem Go-Quelltext."""
    q = ''.join(open(os.path.join(HIER, f), encoding='utf-8').read() for f in sorted(os.listdir(HIER)) if f.endswith('.go') and not f.endswith('_test.go'))
    frei = re.findall(r"^  '([\w-]+)',", open(os.path.join(HIER, 'web', 'freigabe.js'), encoding='utf-8').read(), re.M)
    re_ = dict(re.findall(r'^\t"([\w-]+)":\s*(\S+?),$', re.search(r'^var assetRe = .*?^}', q, re.M | re.S)[0], re.M))
    muster = {}
    for g in frei:
        x = re_[g]
        if not x.startswith('regexp'):
            x = re.search(r'^(?:var )?\s*' + x + r'\s*=\s*(regexp\.MustCompile\(`.*?`\))', q, re.M)[1]
        muster[g] = re.compile(re.search(r'`(.*)`', x)[1])
    return muster


def nur_pruefen():
    """Geräte, die diese Version nur prüft (CHECK_ONLY): ihr Paket darf nicht dabei sein."""
    return re.findall(r"'([\w-]+)'", re.search(r'^export const CHECK_ONLY = \[(.*?)\];', open(os.path.join(HIER, 'web', 'freigabe.js'), encoding='utf-8').read(), re.M)[1])


def fuer(datei):
    """Das Gerät eines .pandora-p1 nach seinem Namen (p1End in p1build.go), auch bei Beta-Geräten."""
    q = re.search(r'^var p1End = .*?}', open(os.path.join(HIER, 'p1build.go'), encoding='utf-8').read(), re.M | re.S)[0]
    return next((g for g, e in re.findall(r'"([\w-]+)":\s*"(-[\w-]+)"', q) if re.fullmatch(r'PandoraOS-\d[\w.]*(-(beta|test|t)\d+)?' + e + r'\.pandora-p1', datei)), None)


FREMD = re.compile(r'\.(fwu|img|img\.xz|ext4|ubi|ubifs|squashfs)$|(^|/)(bb_config|radio\.json)', re.I)
KOPF = (b'FPVOSUP1', b'OTRA')  # fpvOS-Paket, Artosyn-Image


def innen(name, b):
    """Namen und Anfänge der Dateien in einem Archiv."""
    if b[:2] == b'PK':
        z = zipfile.ZipFile(io.BytesIO(b))
        for i in z.infolist():
            with z.open(i) as f:
                yield i.filename, f.read(8)
    elif name.endswith(('.tar.gz', '.tar')):
        with tarfile.open(fileobj=io.BytesIO(b)) as t:
            for i in t:
                if i.isfile():
                    yield i.name, t.extractfile(i).read(8)


def pruefe(ordner, beta=False):
    fehler, summen = [], {}
    da = sorted(os.listdir(ordner))
    for g, m in geraete().items():
        n = [f for f in da if m.match(f)]
        if len(n) > 1 or not n and not beta:
            fehler.append(f'Paket für {g}: ' + (', '.join(n) if n else f'fehlt ({m.pattern})'))
    for was, m in (('Patcher', r'PandoraOS-Patcher\.exe$'), ('Quellpaket', r'PandoraOS-.*(Quellcode-Patches\.tar\.gz' + (r'|-Source\.tar' if beta else '') + ')$'), ('Prüfsummen', r'SHA256SUMS\.txt$')):
        if not any(re.match(m, f) for f in da):
            fehler.append(f'{was} fehlt')
    for f in da:
        if not re.match(r'PandoraOS-[\w.-]+\.(pandora|pandora-p1|exe|apk|tar\.gz)$|SHA256SUMS\.txt$|QUELLSTAND\.txt$' + (r'|PandoraOS-[\w.-]+-Source\.tar$|(README|LICENSES)\.txt$' if beta else ''), f):
            fehler.append(f'{f}: gehört nicht in ein Release')
        if not beta and re.search(r'-(beta|test|t)\d', f):
            fehler.append(f'{f}: Vorabversion')
        with open(os.path.join(ordner, f), 'rb') as d:  # in Stücken: von einem Windows-Laufwerk scheitert ein großer Lesevorgang
            b = b''.join(iter(lambda: d.read(1 << 20), b''))
        if fuer(f) in nur_pruefen():
            fehler.append(f'{f}: das Gerät wird in dieser Version nur geprüft')
        summen[f] = hashlib.sha256(b).hexdigest()
        if b[:8].startswith(KOPF):
            fehler.append(f'{f}: Herstellerdatei')
        try:
            for n, k in innen(f, b):
                if FREMD.search(n) or k == KOPF[0]:  # OTRA trägt auch unser eigener Kernel für den Ascent VRX
                    fehler.append(f'{f}: darin {n}')
            if f.endswith('.pandora-p1'):
                m = json.load(zipfile.ZipFile(io.BytesIO(b)).open('manifest.json'))
                if m.get('device') != fuer(f):
                    fehler.append(f'{f}: ist für {m.get("device")}')
                if m.get('version') and not f.startswith(f'PandoraOS-{m["version"]}-'):
                    fehler.append(f'{f}: darin Version {m["version"]}')
        except Exception as e:  # beschädigt ist auch ein Fehler
            fehler.append(f'{f}: nicht lesbar ({e})')
    if 'SHA256SUMS.txt' in da:
        liste = {n: s for s, n in re.findall(r'^([0-9a-f]{64}) [ *](.+)$', open(os.path.join(ordner, 'SHA256SUMS.txt'), encoding='utf-8').read(), re.M)}
        for f in da:
            if f.startswith('PandoraOS-') and liste.get(f) != summen[f]:
                fehler.append(f'{f}: ' + ('Summe stimmt nicht' if f in liste else 'nicht in SHA256SUMS.txt'))
        fehler += [f'{f}: in SHA256SUMS.txt, aber nicht da' for f in liste if f not in da]
    return fehler


if __name__ == '__main__':
    a = [x for x in sys.argv[1:] if x != '--beta']
    if len(a) != 1:
        sys.exit(__doc__)
    f = pruefe(a[0], '--beta' in sys.argv)
    print('\n'.join(f) or 'Release vollständig')
    sys.exit(bool(f))
