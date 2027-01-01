# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# draco-diag.sh - runs on the unit in fpvOS's installer (from memory). READS ONLY: sysfs, the kernel's
# lines about the flash chip and the read-only nodes /dev/mtdNro. Nothing is attached, mounted, erased or written.
b=
for d in /sys/class/mtd/mtd*; do
  m=${d##*/}
  case $m in *ro) continue ;; esac
  n=$(cat $d/name)
  case $n in boot-state | gpt0) b=$m ;; esac
  echo "mtd $m $n $(for f in offset size erasesize writesize oobsize bad_blocks ecc_failures; do cat $d/$f 2>/dev/null || echo ?; done | tr '\n' ' ')"
  case $n in kernel[01] | dtb[01])
    s=$(sha256sum < /dev/${m}ro 2>/dev/null) || s=?
    e=yes; [ "$(tr -d '\377' < /dev/${m}ro 2>/dev/null | head -c 1 | wc -c)" -eq 0 ] || e=no
    echo "sum $n ${s%% *} empty $e" ;;
  esac
  case $n in dtb[01]) echo $n; dd if=/dev/${m}ro bs=2048 count=64 2>/dev/null | base64; echo end ;; esac
done
echo "model $(tr -d '\0' < /proc/device-tree/model)"
dmesg | grep -iE 'nand|bad eraseblock' | sed 's/^/chip /'
[ -c "/dev/${b}ro" ] || { echo complete; exit 0; }
ecc() { echo "ecc $1 $(cat /sys/class/mtd/$b/ecc_failures)"; }
ecc a
echo gpt0; dd if=/dev/${b}ro bs=2048 count=128 2>/dev/null | base64; echo end
ecc b
echo gpt1; dd if=/dev/${b}ro bs=2048 skip=128 count=128 2>/dev/null | base64; echo end
ecc c
echo complete
