# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Runs on a P1 under OpenIPC, after openipc-check.sh said yes (p1openipc.go):
# $1 OpenIPC's bank, $2 stock's bank, $3 /dev/ubiN OpenIPC runs from.
# The order is what keeps a power cut harmless: first the bank to start from,
# then the name. It does not stop when the USB cable is pulled.
export PATH=${PANDORA_TEST_BIN:+$PANDORA_TEST_BIN:}/usr/sbin:/usr/bin:/sbin:/bin
R=$PANDORA_TEST_ROOT
W=$R/tmp/sysupgrade
trap '' HUP PIPE INT TERM
V=$R/sys/class/ubi/${3##*/}_0/name
bank() { openipc-bsel check_flash 2>/dev/null | sed -n 's/.*bank=\([01]\)$/\1/p'; }
end() {
	rm -rf $W
	echo "flash=$(bank)"
	echo "$1"
	exit 0
}

case "$1$2" in 01 | 10) ;; *) echo "fail=before"; exit 0 ;; esac
now=$(bank)
[ "$now" = "$1" ] || [ "$now" = "$2" ] || { echo "fail=before"; exit 0; }
[ "$(cat $V 2>/dev/null)" = rootfs ] || { echo "fail=before"; exit 0; }
mkdir $W 2>/dev/null || { echo "fail=before"; exit 0; }
: > $W/pandora

[ "$now" = "$2" ] || openipc-bsel set $2 2>&1
[ "$(bank)" = "$2" ] || end fail=bank
ubirename $3 rootfs userapp 2>&1
if [ "$(cat $V 2>/dev/null)" != userapp ]; then
	openipc-bsel set $1 2>&1
	end fail=rename
fi
sync
end done=1
