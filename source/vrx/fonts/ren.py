import sys
from fontTools.ttLib import TTFont
src,fam,out=sys.argv[1],sys.argv[2],sys.argv[3]
f=TTFont(src); name=f['name']
for rec in list(name.names):
    if rec.nameID in (1,4): rec.string=fam
    elif rec.nameID==2: rec.string='Regular'
    elif rec.nameID==6: rec.string=fam.replace(' ','')+'-Regular'
    elif rec.nameID==3: rec.string=fam+' Regular'
name.names=[r for r in name.names if r.nameID not in (16,17,21,22,25)]
f['OS/2'].usWeightClass=400
f['OS/2'].fsSelection=(f['OS/2'].fsSelection & ~0b1100001)|0x40
f['head'].macStyle=0
f.save(out)
