#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""make-pandora-p1.py BASE.fwu FINISHED.fwu OUT.pandora-p1 [--cameras=sc231ai,nt99235]

Our part of a finished P1 package (tools/p1/pack.py), without the parts of BETAFPV and
Artosyn that fpvOS's public package holds. The patcher puts both together again,
bit for bit (p1build.go). Format: bau/P1-FORMAT.md.
The Ascent VRX without Pro has its own: tools/p1/make_part_avrx.py in the VRX tree. Takes nothing it was not told
about: a file outside MAY stops it.
--cameras, P1 Air Unit only: the cameras the package runs with, for the patcher's check before
installing. Only for a firmware that writes /run/pandora/camera; without it: SC231AI only.

A P1 Air Unit package for both cameras (tools/p1/air_nt.py in the VRX tree) becomes manifest version 3: new files, from
the fixed list NEW alone. Those of fpvOS's P1 AIO package (FPVOS) are only named, never put in: the tuning in it is
BETAFPV's. The patcher fetches that package and takes them out; its list is p1nt.go's. The cameras come from the
package's own /etc/pandora-cameras."""
import gzip,hashlib,json,re,struct,sys,zipfile,zlib,io,os
sha=lambda b:hashlib.sha256(b).hexdigest()
# what may go out: our program and its open libraries, and fpvOS's own start scripts (GPL v3), changed by us
# by the base package's name: the ground units share one board number and differ in the device tree only
DEV={'fpvos-p1-hd-vrx-2026.11.beta1.fwu':dict(board=0x50314744,device='p1-gnd',end='-P1-HD-VRX',base=('fpvos-p1-hd-vrx-2026.11.beta1.fwu','23fc46a04141e4d501e560a08898504bfc9eeccb7072123f462740cf7f3b53c8'),
       may={'usr/share/kestrel/runtime.squashfs','usr/share/kestrel/runtime.sha256','etc/init.d/S44ar9311-radio',
            'etc/init.d/S45ar9311-sd','etc/init.d/S60kestrel-gnd',   # the start log and the card's time limit
            'lib/firmware/open8030.img','lib/firmware/open8030-nano-vrx.img','lib/firmware/open8030.version'}),   # our build of the open radio firmware (Open8030); its settings (.json) are the manufacturer's, never here
     'fpvos-vr04-hd-2026.11.beta1.fwu':dict(board=0x50314744,device='vr04',end='-VR04-HD',base=('fpvos-vr04-hd-2026.11.beta1.fwu','e86218aa3b78eb73ae36605e11657fb9b20bbf947b6faf78d159a9dd153ff164'),
       may={'usr/share/kestrel/runtime.squashfs','usr/share/kestrel/runtime.sha256','etc/init.d/S44ar9311-radio'}),
     'fpvos-p1-air-2026.11.beta1.fwu':dict(board=1345409867,device='p1-air',end='-P1-Air',base=('fpvos-p1-air-2026.11.beta1.fwu','e46eabd277ce483b05d001adf2098399e05469a6ac205f00ccf3654ca7c7cb35'),
       may={'usrdata/fpv/air/kestrel-air','usrdata/fpv/air/kestrel-air.version','usr/bin/kestrel-air-run','etc/init.d/S44ar9311-radio','etc/init.d/S47radio-check'})}
NT='usr/lib/p1-nt99235/'; MODS='lib/modules/6.18.36-fpvos-ar9311/updates/'; TUNING='lib/firmware/artosyn/nt99235-tuning-preview-fpv.bin'
MORE=dict(name='fpvos-p1-aio-2026.12.beta1.fwu',size=5789245,sha256='f0fc2fbd792ae80a960ea9347ceb60de11d2c198e385bd62e03c159029f3ce8a')
FPVOS={NT+'nt99235.ko':(0o100644,MODS+'nt99235.ko','0ee295215dc073f162832bbc7e3ed00b8ad53ecba4d830d7cf7977afc33c0794'),
 NT+'ar-csi2.ko':(0o100644,MODS+'ar-csi2.ko','a3e4abeb5e825a7a0a5ba082c1012d10ffc8c053be29aa81da96554c211acc07'),
 NT+'ar-vif.ko':(0o100644,MODS+'ar-vif.ko','2833cf1ee0498f3ca26f4b8cf99d8aed32b8523e7c4bcf16d3be1aa59f6fccd8'),
 NT+'ar-isp.ko':(0o100644,MODS+'ar-isp.ko','fb2f4e0edd5d15f8827e42a9a2ba5584a19b2dc05cd122253e8d5173ca92926f'),
 NT+'ar-cvisp.ko':(0o100644,MODS+'ar-cvisp.ko','908873bdcdecdf0f1f57a8f3903a6855243ffd571a3659b12a2569c60f006d40'),
 NT+'ar9311-aed':(0o100755,'usr/bin/ar9311-aed','22218118a817b9413137a279d672338117c744e1dde2010b3a4498e8fda9d4af'),
 NT+'ar9311-awbd':(0o100755,'usr/bin/ar9311-awbd','6949cb46ad906839986547e3037e588a0932bb3999625206021b8de6eaf46328'),
 TUNING:(0o100644,TUNING,'9255105ef5a9c2224e95091f5a20941bb017b7673e531519d12a24a960358c7f')}
NEW={NT[:-1]:0o40755,NT+'pandora_p1cam.ko':0o100644,'usr/lib/ar9311-camera-env':0o100644,'etc/default/ar9311-camera.nt99235':0o100644,
 'usr/libexec/pandora-limit':0o100755,'etc/pandora-cameras':0o100644}   # ours, or fpvOS's own scripts (GPL v3)
CHANGED={'etc/inittab','usr/bin/ar9311-camera-load'}   # fpvOS's own scripts (GPL v3), changed by us
def cpio(b):
    o=0;out=[]
    while True:
        assert b[o:o+6]==b'070701'
        h=[int(b[o+6+8*i:o+14+8*i],16) for i in range(13)]; n=b[o+110:o+110+h[11]-1].decode(); s=(o+110+h[11]+3)&~3
        out.append((n,h,b[s:s+h[6]])); o=(s+h[6]+3)&~3
        if n=='TRAILER!!!': return out
def fwu(p):
    b=open(p,'rb').read(); magic,v,board,size,n,label=struct.unpack_from('<8sIIII64s',b); assert (magic,v,n,size)==(b'FPVOSUP1',1,3,len(b)),p
    s=[];o=512
    for i in range(3):
        nm,l,h,f=struct.unpack_from('<32sI64sI',b,96+104*i); d=b[o:o+l]; o+=l; assert sha(d)==h.decode(); s.append((nm,d,f))
    return b,board,label.rstrip(b'\0').decode(),s
def main(base,done,out,cameras=None):
    B,board,_,bs=fwu(base); D=DEV.get(os.path.basename(base)); assert D and sha(B)==D['base'][1] and board==D['board'],'not the public base package'
    F,fb,label,fs=fwu(done); assert fb==board
    assert bs[:2]==fs[:2] and bs[2][0]==fs[2][0] and bs[2][2]==fs[2][2],'kernel or device tree changed'
    be,fe=cpio(gzip.decompress(bs[2][1])),cpio(gzip.decompress(fs[2][1])); old={e[0]:e for e in be}; new={e[0] for e in fe}
    assert len(old)==len(be) and len(new)==len(fe) and [e[0] for e in be if e[0] in new]==[e[0] for e in fe if e[0] in old],'files moved'
    added=[e for e in fe if e[0] not in old]; v=1; may=D['may']
    if added:   # version 3: the new ones at the end, in a row
        assert D['device']=='p1-air' and fe[-1-len(added):-1]==added and len(fe)==len(be)+len(added),'files added or moved'
        v=3; may=may|CHANGED; top=fe[0][1]; ino=max(e[1][0] for e in be); mtime=added[0][1][5]
        c=next((e[2] for e in added if e[0]=='etc/pandora-cameras'),b'').decode().split(); assert cameras in(None,c),('cameras',cameras,c); cameras=c
    assert cameras is None or D['device']=='p1-air' and 'sc231ai' in cameras and len(set(cameras))==len(cameras) and set(cameras)<={'sc231ai','nt99235'},('cameras',cameras)
    files=[];parts=[]
    for n,h,d in fe:
        if n not in old:
            ino+=1; f=FPVOS.get(n); mode=f[0] if f else NEW.get(n); assert mode,('not on the list of what may go out',n)
            assert h[:6]+h[7:11]+h[12:]==[ino,mode,0,0,2 if mode>>12==4 else 1,mtime,*top[7:9],0,0,0],('attributes',n,h)
            e=dict(path=n,mode=mode,size=len(d))
            if f: assert sha(d)==f[2],('not the file of '+MORE['name'],n); e|={'from':f[1],'sha256':f[2]}
            elif mode>>12==8: parts.append((f'parts/{len(parts)}',d)); e|=dict(part=parts[-1][0],sha256=sha(d))
            files.append(e); continue
        o=old[n]; assert h[:6]+h[7:]==o[1][:6]+o[1][7:],('attributes changed',n)
        if d==o[2]: continue
        p=n.removeprefix('./'); assert p in may,('not on the list of what may go out',p); assert h[1]>>12==8 and h[4]==1,n
        parts.append((f'parts/{len(parts)}',d)); files.append(dict(path=n,part=parts[-1][0],size=len(d),sha256=sha(d),base_sha256=sha(o[2])))
    gone=[e[0] for e in be if e[0] not in new]
    m=re.fullmatch(r'PandoraOS (?:Air )?(\S+)',label); assert m,label
    name=os.path.basename(out); assert name=='PandoraOS-'+m[1]+D['end']+'.pandora-p1',f'must be called PandoraOS-{m[1]}{D["end"]}.pandora-p1'
    man=dict(format='pandora-p1',v=v,device=D['device'],version=m[1],label=label,name=name.removesuffix('.pandora-p1')+'.fwu',
        base=dict(name=D['base'][0],size=len(B),sha256=sha(B)),files=files,remove=gone,out=dict(size=len(F),sha256=sha(F)))
    if v==3: man|=dict(more=MORE,mtime=mtime); assert not gone,gone
    if cameras: man['cameras']=cameras
    assert not any(sha(d)==f[2] for _,d in parts for f in FPVOS.values())
    with zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED,compresslevel=9) as z:
        for n,d in [('manifest.json',(json.dumps(man,indent=1,ensure_ascii=False)+'\n').encode())]+parts:
            i=zipfile.ZipInfo(n,(2026,1,1,0,0,0)); i.compress_type=zipfile.ZIP_DEFLATED; i.external_attr=0o644<<16; z.writestr(i,d)
    print(out,os.path.getsize(out),sha(open(out,'rb').read())); print('files',[f['path'] for f in files],'removed',len(gone),'finished',man['out'])
if __name__=='__main__':
    a=[x for x in sys.argv[1:] if not x.startswith('--')]; o=[x for x in sys.argv[1:] if x.startswith('--')]
    if len(a)!=3 or len(o)>1 or o and not o[0].startswith('--cameras='): sys.exit(__doc__)
    main(*a,o[0][10:].split(',') if o else None)
