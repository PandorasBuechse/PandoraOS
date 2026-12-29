#!/bin/bash
# fertig.sh - nach kbau.sh: fremde Module, depmod, kernel.img, Geraetebaum, Teileordner bau/cx10/teile fuer tools/p1/pack_cx10.py
set -e; Z=/work/bau/cx10-naechste; F=/work/bau/fpvos-cx10-naechste; X=$F/br-external; K=$Z/linux-6.18.36; V=6.18.36-fpvos-ar9311; M=$Z/fremd; T=$Z/teile
export KBUILD_BUILD_USER=pandoraos KBUILD_BUILD_HOST=cx10 KBUILD_BUILD_TIMESTAMP='2026-12-25'
rm -rf $M $T; mkdir -p $M/mmc $T
for p in ar9311-radio ar9311-temp ar9311-ge2d; do cp -r $X/package/$p/src $M/$p; [ -f $M/$p/Kbuild ] || cp $M/$p/Makefile $M/$p/Kbuild; done
git -C /work/mlk show e3885c6394a7025eacd3a23f473276d9823beb25:modules/dw_mci-artosyn.c > $M/mmc/dw_mci-artosyn.c
git -C /work/mlk show e3885c6394a7025eacd3a23f473276d9823beb25:modules/artosyn_gpio.c > $M/mmc/artosyn_gpio.c
mkdir $M/pp; mv $M/mmc $M/pp/modules; for p in $X/package/ar9311-mmc/0*.patch; do patch -s -p1 -d $M/pp < $p; done; mv $M/pp/modules $M/mmc
printf '%s\n' 'obj-m += dw_mci-artosyn.o artosyn_gpio.o' 'CFLAGS_dw_mci-artosyn.o := -I$(srctree)/drivers/mmc/host' > $M/mmc/Kbuild
mkdir $M/ar; tar xJf /work/bau/quellarchive/ar_libre-aa94f45.tar.xz -C $M/ar --strip-components=1; for p in $X/package/ar-libre/0*.patch; do patch -s -p1 -d $M/ar < $p; done
for d in ar9311-radio ar9311-temp ar9311-ge2d mmc ar/driver; do make -j4 -C $K M=$M/$d ARCH=arm64 CROSS_COMPILE=aarch64-linux-gnu- DTC=/usr/bin/dtc modules; done
L=$T/lib/modules/$V; mkdir -p $L/updates; (cd $K; sed 's/\.o$/.ko/' modules.order | while read f; do install -Dm644 $f $L/kernel/$f; done; cp modules.order modules.builtin modules.builtin.modinfo $L/)
sed -i 's|^|kernel/|; s|\.o$|.ko|' $L/modules.order; grep -q '^kernel/' $L/modules.builtin || sed -i 's|^|kernel/|' $L/modules.builtin
find $M -name "*.ko" -exec cp {} $L/updates/ \;; find $L -name "*.ko" -exec aarch64-linux-gnu-strip --strip-debug {} \;; depmod -b $T $V
python3 - $K/arch/arm64/boot/Image $T $F <<'P'
import sys,struct,zlib,time,lz4.frame
sys.path.insert(0,sys.argv[3]+'/boot'); from mkar9311img import wrap
z=lz4.frame.compress(open(sys.argv[1],'rb').read(),compression_level=9,block_size=lz4.frame.BLOCKSIZE_MAX4MB,block_linked=False,content_checksum=True,store_size=False)
h=bytearray(struct.pack('>7I4B32s',0x27051956,0,0,len(z),0x20200000,0x20200000,zlib.crc32(z),5,22,2,5,b'fpvOS AR9311')); struct.pack_into('>I',h,4,zlib.crc32(h))
o=wrap(bytes(h)+z); print('kernel.img',len(o)); assert len(o)<=6291456; open(sys.argv[2]+'/kernel.img','wb').write(o)
P
cpp -nostdinc -undef -D__DTS__ -x assembler-with-cpp -I $K/include -I $X/board/common/ar9311/dts $X/board/ascent-f401/dts/ascent-f401.dts | dtc -q -I dts -O dtb -o $T/ascent-f401.dtb -
$Z/overlay.sh $T/overlay; cp $Z/fpvos-update-cx10 $T/fpvos-update; find $L -name "*.ko" | wc -l; ls -la $T; diff <(cd /work/bau/avrx-arbeit/basis/work/lib/modules/$V; find . -type f | sort) <(cd $L; find . -type f | sort) && echo "dieselben Moduldateien wie die Grundlage" || true
