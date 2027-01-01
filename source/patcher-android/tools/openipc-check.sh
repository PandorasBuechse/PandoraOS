# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Runs on a P1 under OpenIPC (p1openipc.go): what is on its two banks. $1: the
# file system OpenIPC's root is, squashfs (HD VRX) or ubifs (air unit).
# Writes to neither bank: the other one's UBI is attached, its root mounted
# read-only and read once, then everything is let go of again (as OpenIPC's own
# sysupgrade does it). Answers in key=value lines; "end=1" is the last one.
export PATH=${PANDORA_TEST_BIN:+$PANDORA_TEST_BIN:}/usr/sbin:/usr/bin:/sbin:/bin
R=$PANDORA_TEST_ROOT
W=$R/tmp/sysupgrade # sysupgrade's own lock, so the two never meet
U=$R/sys/class/ubi
D=7
locked=

clean() {
	[ -n "$locked" ] || return
	umount $W/ro 2>/dev/null
	i=0
	while [ $i -lt 20 ]; do
		[ -e $R/dev/ubiblock${D}_0 ] && ubiblock --remove /dev/ubi${D}_0 >/dev/null 2>&1
		[ -e $U/ubi$D ] || break
		ubidetach -d $D >/dev/null 2>&1
		[ -e $U/ubi$D ] || break
		usleep 200000 2>/dev/null || sleep 1
		i=$((i + 1))
	done
	rm -rf $W
	locked=
}
stop() {
	echo "stop=$1"
	echo "what=$2"
	clean
	exit 0
}
mtd() { awk -v n="\"$1\"" '$4 == n { sub(":", "", $1); print $1 }' $R/proc/mtd; }
bank() { openipc-bsel "$1" 2>/dev/null | sed -n 's/.*bank=\([01]\)$/\1/p'; }
node() {
	i=0
	while [ ! -e "$R$1" ] && [ $i -lt 50 ]; do
		usleep 100000 2>/dev/null || sleep 1
		i=$((i + 1))
	done
	[ -e "$R$1" ]
}
# the driver whose chip answered; the NT99235's looks only since it shares the
# connector with the other one (bringup 3), before that it binds unseen
bound() { ls -d $R/sys/bus/i2c/drivers/$1/[0-9]*-* >/dev/null 2>&1; }

echo "model=$(tr -d '\0' < $R/proc/device-tree/model)"
[ -n "$(mtd gpt)" ] && stop aio
for t in openipc-bsel ubirename ubiattach ubidetach ubiblock nanddump awk sed find; do
	command -v $t >/dev/null || stop tools $t
done
for p in gpt0:00040000 gpt1:00040000 kernel0:00600000 kernel1:00600000 dtb0:00060000 dtb1:00060000 \
	userapp0:02d00000 userapp1:02d00000 usr_data:00600000; do
	[ "$(awk -v n="\"${p%:*}\"" '$4 == n { print $2 " " $3 }' $R/proc/mtd)" = "${p#*:} 00020000" ] || stop layout ${p%:*}
done
running=$(bank check_cmdline)
echo "running=$running"
echo "flash=$(bank check_flash)"
[ -n "$running" ] || stop layout ram
other=$((1 - running))
echo "other=$other"
echo "kernel=/dev/$(mtd kernel$other)"
echo "dtb=/dev/$(mtd dtb$other)"
if bound sc231ai; then
	echo "camera=sc231ai"
elif bound nt99235 && [ "$(cat $R/sys/module/nt99235/parameters/bringup 2>/dev/null)" = 3 ]; then
	echo "camera=nt99235"
fi

# OpenIPC's own bank, in use
m=$(mtd userapp$running)
u=
for d in $U/ubi*/mtd_num; do
	[ "mtd$(cat $d 2>/dev/null)" = "$m" ] && u=${d%/mtd_num} && u=${u##*/}
done
[ -n "$u" ] || stop root ubi
if [ "$1" = squashfs ]; then # the kernel calls it /dev/root: go by the block device's number
	n=$(cat $R/sys/class/block/ubiblock${u#ubi}_0/dev 2>/dev/null)
	[ -n "$n" ] && awk -v n="$n" '$3 == n && / - squashfs / { f = 1 } END { exit !f }' $R/proc/self/mountinfo || stop root mount
else
	awk -v n="$u" '($1 == n ":rootfs" || $1 == n "_0") && $3 == "ubifs" { f = 1 } END { exit !f }' $R/proc/mounts || stop root mount
fi
v=$U/${u}_0
echo "ubi=/dev/$u"
echo "vol=$(cat $v/name)"
echo "type=$(cat $v/type)"
echo "ebs=$(cat $v/reserved_ebs)"
echo "leb=$(cat $v/usable_eb_size)"
for x in $U/${u}_[1-9]*; do
	[ "$(cat $x/name 2>/dev/null)" = userapp ] && stop layout twice
done

# the other bank; a check whose connection broke may have left it attached
if [ -e $W ]; then
	[ -e $W/pandora ] || stop busy
	locked=1
	clean
fi
[ -e $U/ubi$D ] && stop busy
m=$(mtd userapp$other)
for d in $U/ubi*/mtd_num; do
	[ "mtd$(cat $d 2>/dev/null)" = "$m" ] && stop busy
done
mkdir $W 2>/dev/null || stop busy
locked=1
: > $W/pandora
trap 'clean; exit 1' HUP INT TERM PIPE
if ubiattach -m "${m#mtd}" -d $D >/dev/null 2>&1 && node /dev/ubi${D}_0; then
	n=$(cat $U/ubi${D}_0/name)
	echo "othervol=$n"
	if [ "$n" = userapp ] && ubiblock --create /dev/ubi${D}_0 >/dev/null 2>&1 && node /dev/ubiblock${D}_0 &&
		mkdir $W/ro && mount -t squashfs -o ro /dev/ubiblock${D}_0 $W/ro 2>/dev/null; then
		echo "sdk=$(cat $W/ro/usr/usrdata/sdk_version.json 2>/dev/null | tr -d '\r\n\t')"
		# every file once: squashfs fails on a block that does not unpack
		if find $W/ro -xdev -type f -exec cat {} + >/dev/null 2>$W/err && [ ! -s $W/err ]; then
			echo "rootread=1"
		else
			echo "rootread=0"
		fi
	fi
fi
clean
[ -e $U/ubi$D ] && stop detach
echo "end=1"
