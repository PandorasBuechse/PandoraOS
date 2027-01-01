#!/usr/bin/env python3
"""check_image.py IMAGE [--standard]: is this the VRX Pro's analog radio image (--standard: the reserve image) with the transmit hold? For the packing, exit 1 if not.
Looks into the machine code first, so that an image without the hold is named as one, then at the checksum beside this.
Every place that writes the hold is found by hold_places.py, whatever the order of its instructions."""
import hashlib, importlib.util, os, sys

here = os.path.dirname(os.path.abspath(__file__))
_f = next((f for f in (here + '/hold_places.py', here + '/../../funk-analog-p1/hold_places.py') if os.path.exists(f)), None)
if not _f: sys.exit('check_image.py: hold_places.py is missing (tools/funk-analog-p1)')
_s = importlib.util.spec_from_file_location('hold_places', _f)
holds = importlib.util.module_from_spec(_s); sys.dont_write_bytecode = True; _s.loader.exec_module(holds)
PLACES = 15   # in both images of the VRX Pro

SET = bytes.fromhex('370500088545 13051520')       # field(0x8000201, 1): the transmit hold set
RELEASE = bytes.fromhex('370500088145 13051520')   # field(0x8000201, 0): released
CRASH = bytes.fromhex('b717110a 03a70780 13675700 23a0e780')   # the crash handler: 0x0a110800 |= 5, before all else


def faults(image, want, standard=False):
    out = []
    if SET not in image: out.append('not an analog radio image built from Open8030')
    n = image.count(RELEASE)
    if n: out.append(f'WITHOUT THE TRANSMIT HOLD: released in {n} places')
    out += holds.faults(image, PLACES)
    if not standard and CRASH not in image: out.append('the crash handler does not hold the transmitter')
    got = hashlib.sha256(image).hexdigest()
    if got != want: out.append(f'sha256 {got[:16]}, not {want[:16]} as in the file beside this')
    return out


if __name__ == '__main__':
    standard = '--standard' in sys.argv[2:]
    want = open(here + ('/analogascention.img.sha256' if standard else '/analogascention-dmadiv.img.sha256')).read().split()[0]
    bad = faults(open(sys.argv[1], 'rb').read(), want, standard)
    for b in bad: print(f'{sys.argv[1]}: {b}')
    if not bad: print(f'{sys.argv[1]}: holds the transmitter, sha256 {want[:16]}')
    sys.exit(1 if bad else 0)
