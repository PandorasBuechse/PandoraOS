# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Runs on a P1 under OpenIPC (p1openipc_stock.go): BETAFPV's own image, already
# in /tmp, onto the bank OpenIPC does not run from, with OpenIPC's own
# sysupgrade. $1 "room": is there space for $2 bytes? $1 "write": $2 the image's
# SHA-256, $3 the bank to write, $4 "gnd" or "air" (their options differ).
# Never forced, never made active: until the switch OpenIPC starts as before.
# HUP is ignored, sysupgrade included: a pulled USB cable does not stop it.
export PATH=${PANDORA_TEST_BIN:+$PANDORA_TEST_BIN:}/usr/sbin:/usr/bin:/sbin:/bin
R=$PANDORA_TEST_ROOT
F=$R/tmp/pandora-stock.img
trap '' HUP PIPE INT TERM
# PixelPilot holds memory the VRX needs for the image: stopped the way OpenIPC
# does it, started again if this comes to nothing. The air unit has none.
P=$R/etc/init.d/S99pixelpilot
video() { [ -x $P ] && $P $1 < /dev/null > /dev/null 2>&1; }
bank() { openipc-bsel "$1" 2>/dev/null | sed -n 's/.*bank=\([01]\)$/\1/p'; }

if [ "$1" = room ]; then
	[ -e $R/tmp/sysupgrade ] && { echo "fail=busy"; exit 0; }
	command -v sysupgrade >/dev/null && command -v sha256sum >/dev/null || { echo "fail=tools"; exit 0; }
	rm -f $F
	need=$(($2 / 1024))
	video stop
	# next to the image sysupgrade unpacks one partition (6 MB at most) at a time
	disk=$(df -k $R/tmp | awk 'NR > 1 { a = $(NF - 2) } END { print a }')
	mem=$(awk '$1 == "MemAvailable:" { print $2 }' $R/proc/meminfo)
	echo "disk=$disk"
	echo "mem=$mem"
	[ "${disk:-0}" -ge $((need + 8192)) ] && [ "${mem:-0}" -ge $((need + 16384)) ] && echo "room=1" || video start
	exit 0
fi

end() {
	rm -f $F
	[ "$1" = done=1 ] || video start
	echo "flash=$(bank check_flash)"
	echo "$1"
	exit 0
}
[ "$1" = write ] || exit 0
[ "$(sha256sum < $F | cut -d' ' -f1)" = "$2" ] || end fail=transfer
# running and active are the other one, so nothing the unit needs is written
[ "$(bank check_cmdline)" = $((1 - $3)) ] && [ "$(bank check_flash)" = $((1 - $3)) ] || end fail=bank
case $4 in
gnd) sysupgrade --image=$F --no-activate --slot=$3 --no_reboot 2>&1 ;;
air) sysupgrade --image=$F --no_switch --no_reboot 2>&1 ;;
*) end fail=unit ;;
esac
rc=$?
echo "rc=$rc"
[ $rc = 0 ] || end fail=sysupgrade
sync
end done=1
