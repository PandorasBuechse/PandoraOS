"""rettung.py VRX.cpio UPDATER OUT.cpio - Rettungssystem fuer den Kernel der CX10: das des Ascent VRX mit dem Updater, dem Helfer und den Vorgaben der CX10."""
import sys; sys.dont_write_bytecode=True; sys.path.insert(0,'/work/bau/kg-cx10-naechste/tools/p1')
import newc
F='/work/bau/fpvos-cx10-naechste/br-external/'; O=F+'board/ascent-f401/rootfs-overlay/'
f,t=newc.read(open(sys.argv[1],'rb').read()); e={x[0].removeprefix('./'):x for x in f}
def r(p): return open(p,'rb').read()
for n,d in {'usr/sbin/fpvos-update':r(sys.argv[2]),'usr/libexec/fpvos-update-backend':r(F+'package/fpvos-update/backends/ascent-f401/update-helper'),
  'etc/default/ar9311-usb':r(O+'etc/default/ar9311-usb'),'etc/default/dropbear':r(O+'etc/default/dropbear'),'etc/fpvos-version':b'2026.11.beta1-cx10\n'}.items(): assert n in e,n; e[n][2]=d
open(sys.argv[3],'wb').write(newc.write(f,t)); print(len(f),'Eintraege')
