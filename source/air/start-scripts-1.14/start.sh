#!/bin/sh
# The fpvOS air app, started by the hook in the stock fpv_run_cx482.sh once the
# USB gadget, the PC tool's updater and the MPP modules are up, in place of the
# stock radio driver, daemon and air app. Output goes to /tmp/air.log.
#
#   $1 board_type  $2 board_ver  $3 HW_VER  $4 rf_board
#
# It never touches the updater, and never blocks the caller.

board_type=$1
board_ver=$2
HW_VER=$3
rf_board=$4
air=/usrdata/fpv/air

echo "air: fpvOS $(cat $air/VERSION) board_type=$board_type board_ver=$board_ver hw=$HW_VER rf=$rf_board"

# /tmp/air.log is in RAM (an unsized tmpfs, on a unit with 64 MB), and
# kestrel-air adds a status line every second: past 1 MiB it is moved to
# air.log.1 (the one before goes) and starts again, checked once a minute. The
# hook opens it for appending, so every writer goes on at the new end.
log=/tmp/air.log
(
	while sleep 60; do
		[ "$(wc -c < $log 2>/dev/null || echo 0)" -gt 1048576 ] || continue
		cp $log $log.1 && : > $log
	done
) < /dev/null > /dev/null 2>&1 &

# The USB network (192.168.2.1 and a DHCP server) is set up by our
# usb_ip.sh, which our config_ether.sh (CDC-NCM) runs when the link is
# switched to network.

# SSH when the image carries keys (FPVOS_AIR_SSH_KEYS at build time) or a root
# password (FPVOS_AIR_ROOT_PASSWORD, root by default); reachable once the USB
# link is switched to network (the PC tool's or the fpvOS Flasher's network
# switch, or /factory/run_rndis_flag at boot). The password goes in a copy of /etc/shadow
# mounted over the stock one, in RAM: the stock rootfs is never written. The
# host key is made on the first boot, in the writable app volume. First, so a
# stuck air app cannot keep you out.
ssh=$air/ssh
pwopt="-s -g"                     # no password login
if [ -s $ssh/root.hash ]; then
	awk -F: -v OFS=: -v h="$(cat $ssh/root.hash)" '$1 == "root" { $2 = h } { print }' \
		/etc/shadow > /tmp/shadow && chmod 0600 /tmp/shadow &&
		mount --bind /tmp/shadow /etc/shadow && pwopt="" &&
		echo "air: root password set"
fi
if [ -s $ssh/authorized_keys ] || [ -z "$pwopt" ]; then
	[ -s $ssh/dropbear_ed25519_host_key ] ||
		$air/bin/dropbearkey -t ed25519 -f $ssh/dropbear_ed25519_host_key
	$air/bin/dropbear -r $ssh/dropbear_ed25519_host_key -D $ssh $pwopt -P /tmp/dropbear.pid &&
		echo "air: ssh on port 22"
fi

# The stock radio start, with ar_libre's arlink.ko in place of artosyn_sdio.ko
# and no daemon: the same chip firmware and config, picked the same way as
# boot_ar8030/boot_ar8030.sh does (rf_board 17 is the cx472 v1.1 board).
if [ "$board_type" = 472 ]; then
	if [ "$rf_board" = 17 ]; then bb_cfg=bb_config_sky_cx472_v11.json; else bb_cfg=bb_config_sky_cx472.json; fi
	bb_fw=bb_demo_sky_cx472.img
elif [ "$board_type" = 4722 ]; then
	# Nexus X5 / X5S: the Lite+'s radio firmware with its own calibration, as stock
	# 18.21.17. Open8030 refuses this config (slot tx_mode 2TX_STBC), so stock's radio.
	bb_cfg=bb_config_sky_cx4722.json
	bb_fw=bb_demo_sky_cx472.img
else
	bb_fw=bb_demo_sky_3v3.img
	bb_cfg=bb_config_sky.json
fi
echo -n /usrdata/fpv/boot_ar8030 > /sys/module/firmware_class/parameters/path

# Open8030, the open radio firmware, when open8030/always says so, with the
# board's own stock radio config ($bb_cfg): both are copied to one directory for
# the firmware loader. One image serves the Lite and the Lite+ - their radio
# chips boot the same way (pins, pads, I/O domains), so their profiles are the
# same. If the copy fails the boot stays on stock's firmware. Remove the flag to
# go back.
if [ -e $air/open8030/always ] && { [ "$board_type" = 472 ] || [ "$board_type" = 482 ]; } &&
   [ -s $air/open8030/open8030.img ]; then
	mkdir -p /tmp/o8030 && cp $air/open8030/open8030.img /usrdata/fpv/boot_ar8030/$bb_cfg /tmp/o8030/ &&
		echo -n /tmp/o8030 > /sys/module/firmware_class/parameters/path && bb_fw=open8030.img &&
		echo "air: Open8030 radio firmware $(cat $air/open8030/version 2>/dev/null) ($bb_cfg)"
fi

# PandoraOS: Radio Retries (the VRX's RADIO > Radio Retries, saved by
# kestrel-air in $air/radio_retx_n as the count: 0 OFF, 2, 3 - the default,
# also with nothing saved -, 6, 12, 100 stock). Air 1.4.1: before it, the
# file was radio_retx with 6 for stock (read when radio_retx_n is not there).
# The air unit is the radio's AP: its video goes out on the AP's own channel,
# "br", whose retx_count is 100 in the stock config (1.1.4 changed "slot", the
# goggle's 2.5 MHz uplink, and nothing changed on the picture). Anything but
# stock goes there; "slot" keeps its 6. The radio reads them only when it boots, so
# they go in the RAM copy above (/tmp/o8030), never in the stock files. The
# copy is checked - the same lines, the size changed by exactly the digits
# swapped, br's line once with the new value, slot's 6 still there - and on
# anything else the stock copy goes back. Without Open8030's copy: stock.
retx=100
retx_note=
if [ -s $air/radio_retx_n ]; then
	retx_want=$(cat $air/radio_retx_n 2>/dev/null)
else
	retx_want=$(cat $air/radio_retx 2>/dev/null)
	[ "$retx_want" = 6 ] && retx_want=100
fi
# Nothing saved (a fresh flash) is 3, the default (Air 1.4.1; LOW, 2, before).
[ -n "$retx_want" ] || retx_want=3
case "$retx_want" in
0|2|3|6|12)
	cfg=/tmp/o8030/$bb_cfg
	if [ "$(cat /sys/module/firmware_class/parameters/path)" = /tmp/o8030 ] && [ -s "$cfg" ] &&
	   [ "$(grep -c '"retx_count":100,$' "$cfg")" = 1 ] && [ "$(grep -c '"retx_count":6$' "$cfg")" = 1 ]; then
		awk -v n="$retx_want" '{ if ($0 ~ /"retx_count":100,$/) sub(/"retx_count":100,$/, "\"retx_count\":" n ","); print }' \
			"$cfg" > "$cfg.new"
		if [ "$(wc -c < "$cfg.new")" = "$(( $(wc -c < "$cfg") - 3 + ${#retx_want} ))" ] &&
		   [ "$(wc -l < "$cfg.new")" = "$(wc -l < "$cfg")" ] &&
		   [ "$(grep -c "\"retx_count\":$retx_want,\$" "$cfg.new")" = 1 ] &&
		   [ "$(grep -c '"retx_count":100,$' "$cfg.new")" = 0 ] &&
		   [ "$(grep -c '"retx_count":6$' "$cfg.new")" = 1 ] &&
		   mv "$cfg.new" "$cfg"; then
			retx=$retx_want
			echo "air: radio retries $retx on the video channel br (RADIO > Radio Retries; stock 100)"
		else
			rm -f "$cfg.new"
			cp /usrdata/fpv/boot_ar8030/$bb_cfg "$cfg"
			retx_note=check_failed
			echo "air: radio retries $retx_want NOT applied (the config copy did not check out): stock"
		fi
	else
		retx_note=no_copy
		echo "air: radio retries $retx_want NOT applied (no Open8030 config copy): stock"
	fi
	;;
esac

# kestrel-air runs the Lite (482) and the Lite+ (472), as told apart by the
# stock board script (fpv_run_by_type.sh); any other board keeps stock.
export KA_BOARD_TYPE=$board_type
case $board_type in
482|472|4722) ours=1 ;;
*) ours=0; echo "air: board type $board_type is not a Lite or Lite+" ;;
esac
# Nexus X5 / X5S and Lite: nobody has read out the image sensor of either yet. With one kestrel-air does not
# know (asked three times), stock's own radio and air app run from here: a picture as with
# Caddx's firmware instead of none.
if [ "$board_type" = 4722 ] || [ "$board_type" = 482 ]; then
	n=0
	while LD_LIBRARY_PATH=$air/lib $air/kestrel-air --probe-camera; [ $? = 3 ]; do
		n=$((n + 1))
		if [ $n -ge 3 ]; then
			ours=0
			echo "air: an image sensor kestrel-air does not know: the stock air app"
			break
		fi
		sleep 1
	done
fi

# What the radio is loaded with, for fpvOS_usb's way back from bridge mode
# (usb/radio-start loads it again) and its board id (air/fpvos-usb).
printf 'board_type=%s\nradio_dir=%s\nradio_fw=%s\nradio_cfg=%s\nradio_retx=%s\nradio_retx_note=%s\n' "$board_type" \
	"$(cat /sys/module/firmware_class/parameters/path)" "$bb_fw" "$bb_cfg" "$retx" "$retx_note" > /tmp/air-radio

if [ $ours = 1 ] && [ -x $air/kestrel-air ] && insmod $air/arlink.ko fw_name=$bb_fw cfg_name=$bb_cfg; then
	echo "air: arlink $(cat $air/ar-libre.version 2>/dev/null)"
	arlink_up() {
		for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do
			[ -e /dev/arlink0 ] && return 0
			sleep 1
		done
		return 1
	}
	if arlink_up; then
		echo "air: /dev/arlink0 after $i s"
	else
		# Once more, as fpvOS_usb's chip-load loads it: arlink.ko out, the
		# chip reset (when chip-load is there) and arlink.ko in again with the
		# same firmware and config.
		echo "air: NO /dev/arlink0 after 15 s: loading arlink.ko again"
		dmesg | grep -iE 'arlink|mmc0' | tail -n 8
		# PandoraOS: fewer radio retries in the config and no radio: the
		# stock config again, and NORMAL saved, before the second try.
		if [ "$retx" != 100 ]; then
			cp /usrdata/fpv/boot_ar8030/$bb_cfg /tmp/o8030/$bb_cfg
			echo 100 > $air/radio_retx_n.new && mv $air/radio_retx_n.new $air/radio_retx_n
			echo 6 > $air/radio_retx.new && mv $air/radio_retx.new $air/radio_retx && sync
			retx=100
			printf 'radio_retx=100\nradio_retx_note=no_radio\n' >> /tmp/air-radio
			echo "air: radio retries back to stock 100 (no radio with fewer)"
		fi
		if [ -x $air/usb/chip-load ]; then
			$air/usb/chip-load "$(cat /sys/module/firmware_class/parameters/path)" $bb_fw $bb_cfg
		else
			rmmod arlink
			insmod $air/arlink.ko fw_name=$bb_fw cfg_name=$bb_cfg
		fi
		arlink_up && echo "air: /dev/arlink0 after loading arlink.ko again" ||
			echo "air: NO /dev/arlink0 after loading arlink.ko again"
	fi
	# Bridge mode, kept by fpvOS_usb until switched back to normal: the radio
	# is the USB host's, so no kestrel-air; the same switch as the updater's
	# (from a loaded chip, as verified live).
	if [ "$($air/fpvos-usb saved 2>/dev/null)" = bridge ]; then
		echo "air: bridge mode (saved): the AR8030 is on USB"
		$air/fpvos-usb mode bridge
		exit 0
	fi
	if [ ! -e /dev/arlink0 ]; then
		# No radio: kestrel-air would wait for it forever, with no link and
		# never exiting. The runner takes it as a crash: a reboot (which
		# resets the chip) under its count of reboots in a row, then up and
		# idle for ssh and the PC tool. Not stock's radio: arlink.ko has had
		# the chip, which stock's driver only takes from its boot ROM.
		$air/run-kestrel-air.sh no-radio &
		exit 0
	fi
	echo "air: kestrel-air $(cat $air/kestrel-air.version 2>/dev/null)"
	$air/run-kestrel-air.sh &
	# PandoraOS: the microphone (pandora-audio, src/audio/audio.h). The CV610's
	# audio functions are in the stock air app only: pandora-audio.so runs them
	# in it, in place of its main (PANDORA_AUDIO=1), a process of its own that
	# hands kestrel-air the samples. Started once a ground has said it records
	# sound (kestrel-air makes /tmp/ka-audio.want; at power-up from
	# $air/audio_keep), again after a failure, at most 5 times; status 2 or 3
	# (no rate sets up, the stock app lacks the functions) ends it for this boot
	# and kestrel-air then says audio=0.
	if [ -e $air/pandora-audio.so ] && [ -x /usrdata/fpv/ar_ldyhs_sky ]; then
		[ -e $air/audio_keep ] && : > /tmp/ka-audio.want
		(
			# After kestrel-air's camera and radio are up (it opens the socket
			# after starting its video): the capture's set-up then never runs
			# alongside theirs.
			while [ ! -S /tmp/ka-audio.sock ]; do sleep 1; done
			sleep 2
			n=0
			while [ $n -lt 5 ]; do
				# Only while a ground records sound: pandora-audio stops (status
				# 0) when it no longer does, and waits here for the next ask.
				while [ ! -e /tmp/ka-audio.want ]; do sleep 1; done
				echo "air: pandora-audio start ($n)"
				PANDORA_AUDIO=1 LD_PRELOAD=$air/pandora-audio.so /usrdata/fpv/ar_ldyhs_sky
				rc=$?
				echo "air: pandora-audio exited, status $rc"
				case $rc in
				0) [ -e /tmp/ka-audio.want ] || continue ;;   # not wanted: not a failure
				2|3) break ;;
				esac
				n=$((n + 1))
				sleep 3
			done
			: > /tmp/ka-audio.failed
			echo "gave up after $n tries, status $rc - no sound this boot" > /tmp/ka-audio.status
			echo "air: pandora-audio given up: no sound this boot"
		) < /dev/null >> /tmp/air.log 2>&1 &
	fi
else
	# Not a Lite or Lite+, arlink.ko did not load (before it touches the chip),
	# or there is no kestrel-air: the stock radio driver, daemon and air app.
	echo "air: running the stock radio and air app"
	cd /usrdata/fpv/boot_ar8030 && ./boot_ar8030.sh $board_type $rf_board
	sleep 3
	telnetd &
	cd /usrdata/fpv
	./daemon_sdiov12 -i 1 &
	sleep 0.1
	./ar_ldyhs_sky --board_type $board_type --board_ver $board_ver &
	./ar_fpvhs_mp_service --hwver $HW_VER --board_type $board_type &
fi
