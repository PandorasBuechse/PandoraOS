# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Which BETAFPV ground unit is this? Reads only. For the unit's own fpvOS updater, running from memory
# (its device tree fits every unit), or for an installed fpvOS/PandoraOS (its tree is the unit's).
# BETAFPV's firmware finds the screen at its first start and keeps the answer in the calibration
# partition: hw_ver.txt, V2.0 VR04 HD, V2.1 VR04 HD Pro, V2.3 P1 HD VRX and Nano. It can be missing.
# That partition is attached only when the kernel itself has it read-only, and let go again:
# the updater allows no other mount.
t=$(tr '\000' ' ' < /proc/device-tree/compatible 2>/dev/null); echo "tree=$t"
hw() { head -c 16 "$1/hw_ver.txt" 2>/dev/null | tr -cd 'A-Za-z0-9.'; }
if grep -q ' /factory ubifs ' /proc/mounts; then echo "hw=$(hw /factory)"; exit 0; fi
m=
for p in /sys/class/mtd/mtd[0-9]*; do
	[ -f "$p/name" ] && [ "$(cat "$p/name")" = factory ] || continue
	[ "$(cat "$p/offset")" = 2097152 ] && [ "$(cat "$p/size")" = 6291456 ] && [ $(($(cat "$p/flags") & 1024)) = 0 ] && m=${p##*/mtd}
done
[ -n "$m" ] || { echo "hw="; exit 0; }
for p in /sys/class/ubi/ubi[0-9]*; do [ ! -f "$p/mtd_num" ] || [ "$(cat "$p/mtd_num")" != "$m" ] || { echo "hw="; exit 0; }; done
modprobe ubi 2>/dev/null; modprobe ubifs 2>/dev/null
d=/run/p1-unit; mkdir -p $d
v=
if ubiattach -m "$m" /dev/ubi_ctrl >/dev/null 2>&1; then
	for p in /sys/class/ubi/ubi[0-9]*; do
		[ -f "$p/mtd_num" ] && [ "$(cat "$p/mtd_num")" = "$m" ] || continue
		u=${p##*/}
		if [ "$(cat "$p/ro_mode")" = 1 ] && mount -t ubifs -o ro,nodev,nosuid,noexec "/dev/${u}_0" $d 2>/dev/null; then v=$(hw $d); umount $d; fi
		ubidetach -d "${u#ubi}" /dev/ubi_ctrl >/dev/null 2>&1
	done
fi
rmdir $d
echo "hw=$v"
