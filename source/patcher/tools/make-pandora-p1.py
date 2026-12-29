#!/usr/bin/env python3
"""make-pandora-p1.py BASE.fwu FINISHED.fwu OUT.pandora-p1 [LABEL-VERSION]

Our part of a finished P1 package (tools/p1/pack.py), without the parts of BETAFPV and
Artosyn that fpvOS's public package holds. The patcher puts both together again,
bit for bit (p1build.go). Format: bau/P1-FORMAT.md.
The Ascent VRX without Pro has its own: tools/p1/make_part_avrx.py in the VRX tree. Takes nothing it was not told
about: a file outside MAY stops it."""
import gzip,hashlib,json,re,struct,sys,zipfile,zlib,io,os
sha=lambda b:hashlib.sha256(b).hexdigest()
# what may go out: our program and its open libraries, and fpvOS's own start scripts (GPL v3), changed by us
# by the base package's name: the ground units share one board number and differ in the device tree only
DEV={'fpvos-p1-hd-vrx-2026.11.beta1.fwu':dict(board=0x50314744,device='p1-gnd',end='-P1-HD-VRX',base=('fpvos-p1-hd-vrx-2026.11.beta1.fwu','23fc46a04141e4d501e560a08898504bfc9eeccb7072123f462740cf7f3b53c8'),
       may={'usr/share/kestrel/runtime.squashfs','usr/share/kestrel/runtime.sha256','etc/init.d/S44ar9311-radio',
            'lib/firmware/open8030.img','lib/firmware/open8030-nano-vrx.img','lib/firmware/open8030.version'}),   # our build of the open radio firmware (Open8030); its settings (.json) are the manufacturer's, never here
     'fpvos-vr04-hd-2026.11.beta1.fwu':dict(board=0x50314744,device='vr04',end='-VR04-HD',base=('fpvos-vr04-hd-2026.11.beta1.fwu','e86218aa3b78eb73ae36605e11657fb9b20bbf947b6faf78d159a9dd153ff164'),
       may={'usr/share/kestrel/runtime.squashfs','usr/share/kestrel/runtime.sha256','etc/init.d/S44ar9311-radio'}),
     'fpvos-p1-air-2026.11.beta1.fwu':dict(board=1345409867,device='p1-air',end='-P1-Air',base=('fpvos-p1-air-2026.11.beta1.fwu','e46eabd277ce483b05d001adf2098399e05469a6ac205f00ccf3654ca7c7cb35'),
       may={'usrdata/fpv/air/kestrel-air','usrdata/fpv/air/kestrel-air.version','usr/bin/kestrel-air-run','etc/init.d/S44ar9311-radio','etc/init.d/S47radio-check'})}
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
def main(base,done,out):
    B,board,_,bs=fwu(base); D=DEV.get(os.path.basename(base)); assert D and sha(B)==D['base'][1] and board==D['board'],'not the public base package'
    F,fb,label,fs=fwu(done); assert fb==board
    assert bs[:2]==fs[:2] and bs[2][0]==fs[2][0] and bs[2][2]==fs[2][2],'kernel or device tree changed'
    be,fe=cpio(gzip.decompress(bs[2][1])),cpio(gzip.decompress(fs[2][1])); old={e[0]:e for e in be}; new={e[0] for e in fe}
    assert len(old)==len(be) and len(new)==len(fe) and [e[0] for e in be if e[0] in new]==[e[0] for e in fe],'files added or moved'
    files=[];parts=[]
    for n,h,d in fe:
        o=old[n]; assert h[:6]+h[7:]==o[1][:6]+o[1][7:],('attributes changed',n)
        if d==o[2]: continue
        p=n.removeprefix('./'); assert p in D['may'],('not on the list of what may go out',p); assert h[1]>>12==8 and h[4]==1,n
        parts.append((f'parts/{len(parts)}',d)); files.append(dict(path=n,part=parts[-1][0],size=len(d),sha256=sha(d),base_sha256=sha(o[2])))
    gone=[e[0] for e in be if e[0] not in new]
    m=re.fullmatch(r'PandoraOS (?:Air )?(\S+)',label); assert m,label
    name=os.path.basename(out); assert name=='PandoraOS-'+m[1]+D['end']+'.pandora-p1',f'must be called PandoraOS-{m[1]}{D["end"]}.pandora-p1'
    man=dict(format='pandora-p1',v=1,device=D['device'],version=m[1],label=label,name=name.removesuffix('.pandora-p1')+'.fwu',
        base=dict(name=D['base'][0],size=len(B),sha256=sha(B)),files=files,remove=gone,out=dict(size=len(F),sha256=sha(F)))
    with zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED,compresslevel=9) as z:
        for n,d in [('manifest.json',(json.dumps(man,indent=1,ensure_ascii=False)+'\n').encode())]+parts:
            i=zipfile.ZipInfo(n,(2026,1,1,0,0,0)); i.compress_type=zipfile.ZIP_DEFLATED; i.external_attr=0o644<<16; z.writestr(i,d)
    print(out,os.path.getsize(out),sha(open(out,'rb').read())); print('files',[f['path'] for f in files],'removed',len(gone),'finished',man['out'])
if __name__=='__main__':
    if len(sys.argv)!=4: sys.exit(__doc__)
    main(*sys.argv[1:])
