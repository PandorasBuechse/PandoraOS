#!/bin/sh
# Runs kestrel-air, and gets the unit back to video if it dies.
#
# The camera pipeline cannot be started a second time until the unit reboots
# (OT_MPI_ISP_MemInit fails), so a crashed kestrel-air cannot just be run again:
# the unit reboots instead. At most 3 times in a row, so that a kestrel-air that
# crashes at once cannot make the unit reboot forever, which would also keep the
# Caddx PC tool from reflashing it. After that it stays up and idle, for ssh.
# A minute of running well resets the count. Stopping it on purpose (exit 0,
# SIGINT, SIGTERM, which is also how a reboot or a reflash ends it) does not
# reboot. What happened is also kept in $air/crash.log, which a reboot does not
# wipe, unlike /tmp/air.log.
#
# `run-kestrel-air.sh no-radio` (start.sh, when /dev/arlink0 did not appear
# even after arlink.ko was loaded again): kestrel-air is not run, and the unit
# reboots as if it had crashed, under the same count.
air=/usrdata/fpv/air
count=$air/crashes
log=$air/crash.log
max=3

note() {
	echo "air: $*" >> /tmp/air.log
	echo "up $(cut -d. -f1 /proc/uptime) s: $*" >> $log
}

cd $air
[ -f $log ] && [ "$(wc -c < $log)" -gt 20000 ] && tail -n 50 $log > $log.new && mv $log.new $log

if [ "$1" = no-radio ]; then
	note "no /dev/arlink0, even after loading arlink.ko again: no radio, so no kestrel-air"
else
	# PandoraOS Air 1.9: an air update from the VRX (kestrel-air's
	# ground/ota.c) waits in ota/: ota/pending and ota/trial/kestrel-air,
	# written only once the new program was taken in whole and checked. It
	# runs ONCE, on trial (ota/tried marks that): kestrel-air keeps it only
	# when the VRX confirms it has its picture from it (kestrel-air.prev is
	# then the one before). A trial that dies, or is not confirmed within
	# 150 s, ends in a restart, and then the one that ran before starts again.
	# The program that starts normally is never touched here. (The trial keeps
	# the name kestrel-air, in its own folder: usb/radio-stop's pidof finds it.)
	ota=$air/ota
	bin=./kestrel-air
	trial=0
	if [ -e $ota/pending ]; then
		if [ -x $ota/trial/kestrel-air ] && [ ! -e $ota/tried ]; then
			: > $ota/tried
			sync
			bin=$ota/trial/kestrel-air
			trial=1
			note "air update: trying $(cat $ota/trial.version 2>/dev/null) once, on trial"
		else
			if [ -e $ota/tried ]; then
				note "air update: $(cat $ota/trial.version 2>/dev/null) did not come up well - back to $(cat kestrel-air.version 2>/dev/null)"
			fi
			rm -f $ota/pending $ota/tried $ota/trial/kestrel-air $ota/trial.version
			sync
		fi
	fi

	# "Running well" is a minute without exiting; the timer is dropped when it
	# exits.
	( sleep 60; echo 0 > $count ) &
	timer=$!

	start=$(cut -d. -f1 /proc/uptime)
	# --imu wakes the unit's IMU and carries its samples in the video as SEI
	# PandoraOS Air 1.10.1: KA_* settings for a test from $air/env (none in a release)
	[ -f $air/env ] && . $air/env
	KA_OTA_TRIAL=$trial LD_LIBRARY_PATH=$air/lib $bin --imu &
	kpid=$!
	if [ $trial = 1 ]; then
		( sleep 150
		  if [ -e $ota/pending ]; then
			note "air update: not confirmed by the VRX within 150 s - stopping it"
			kill $kpid
		  fi ) < /dev/null > /dev/null 2>&1 &
		guard=$!
	fi
	wait $kpid
	rc=$?
	[ $trial = 1 ] && kill $guard 2>/dev/null
	kill $timer 2>/dev/null
	# A trial that ended unconfirmed: restart - the one before starts again.
	if [ $trial = 1 ] && [ -e $ota/pending ]; then
		note "air update: the trial ended (status $rc) unconfirmed - restarting into the one before"
		sync
		reboot
		exit 0
	fi
	up=$(( $(cut -d. -f1 /proc/uptime) - start ))
	note "kestrel-air exited, status $rc, after ${up} s"
	# PandoraOS: what it said last, kept with the note (the goggle's log
	# shows the crash log's last line as lastcrash= at the next link).
	case $rc in 0|130|143) ;; *)
		tail -n 8 /tmp/air.log 2>/dev/null | cut -c1-150 | sed 's/^/  last: /' >> $log
		note "kestrel-air died (status $rc after ${up} s) - see the lines above" ;;
	esac

	case $rc in 0|130|143) exit 0 ;; esac
fi

n=$(cat $count 2>/dev/null || echo 0)
if [ $n -ge $max ]; then
	note "$n reboots in a row without a good run: staying up, not rebooting again"
	sync
	exit 1
fi
echo $((n + 1)) > $count
note "rebooting ($((n + 1)) of $max)"
sync
reboot
