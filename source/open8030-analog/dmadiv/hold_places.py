#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""hold_places.py [--places=N] IMAGE...: every place that loads the field code 0x08000201 (0x800 bit 2, the transmit hold) must pass 1,
and there must be N of them. Exit 1 if not. The same search as hdzero/funkprogramm/hold_places.py for the HDZero image; check_image.py
(VRX Pro), build.sh and p1/pack_gnd.sh ask it. A register write with a computed address is not seen here."""
import struct,sys,hashlib
def hold_places(d):
    """[(offset, value passed or None)] - order of lui/li/addi and instructions between them do not matter"""
    H=lambda i: struct.unpack_from('<H',d,i)[0]; W=lambda i: struct.unpack_from('<I',d,i)[0]; out=[]
    def a1(i):                                   # what the instruction at i puts into a1: a number, ('r', register) or None
        h=H(i)
        if h&3!=3:
            if h&0xef83==0x4581: return (h>>2&31)-(32 if h&0x1000 else 0)     # c.li a1
            if h&0xff83==0x8582 and h>>2&31: return ('r',h>>2&31)              # c.mv a1
        elif W(i)&0xfffff==0x00593: return W(i)>>20                            # addi a1,zero
        elif W(i)&0xfff==0x593 and W(i)>>12&7==0: return ('r',W(i)>>15&31) if not W(i)>>20 else 'other'
        return None
    for i in range(0,len(d)-12,2):
        if W(i)!=0x08000537: continue            # lui a0,0x8000
        j=i+4; v=None; code=False
        for _ in range(12):
            if j+4>len(d): break
            n=4 if H(j)&3==3 else 2
            if n==4 and W(j)==0x20150513: code=True                            # addi a0,a0,513
            elif n==4 and W(j)&0xfff==0x537: break                             # another lui a0
            elif n==4 and W(j)&0xfffff==0x50513 and not code: break            # another field of 0x800
            if (n==4 and W(j)&0x7f in(0x6f,0x67,0x63)) or (n==2 and H(j)&3==1 and H(j)>>13 in(1,5,6,7)) or (n==2 and H(j)&0xe07f==0x8002): break   # call, jump, branch
            x=a1(j); v=x if x is not None else v; j+=n
        if not code: continue
        k=i-2                                    # li a1 or mv a1 just before the lui
        while v is None and k>=i-8: v=a1(k); k-=2
        if isinstance(v,tuple):                  # from a register: the last c.li into it before this place
            r=v[1]; v=None
            for k in range(i+12,max(0,i-600),-2):
                h=H(k)
                if h&0xe003==0x4001 and h>>7&31==r: v=(h>>2&31)-(32 if h&0x1000 else 0); break
        out.append((i,v))
    return out
def faults(d,want=None):
    """[what is wrong], empty if every place sets the hold (and there are as many as wanted)"""
    p=hold_places(d); out=[f'THE TRANSMIT HOLD RELEASED at {a:#x} (passes {v})' for a,v in p if v!=1]
    if len(p)!=want if want else not p: out.append(f'{len(p)} places write the transmit hold, not {want or "one or more"}')
    return out
if __name__=='__main__':
    want=None; files=[]; bad_any=False
    for a in sys.argv[1:]:
        if a.startswith('--places='): want=int(a[9:])
        else: files.append(a)
    for f in files:
        d=open(f,'rb').read(); bad=faults(d,want); bad_any|=bool(bad)
        for b in bad: print(f'{f}: {b}')
        if not bad: print(f'{f}: {len(hold_places(d))} places write the transmit hold, all set it, sha256 {hashlib.sha256(d).hexdigest()[:16]}')
    sys.exit(bad_any or not files)
