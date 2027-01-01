# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Which camera does this P1 Air Unit have? For BETAFPV's own firmware. Reads only.
# Its program arlink_fpv loads each camera's library to try it and closes it again (libmpi_vin.so,
# AR_MPI_VIN_ProbeDev); only the one it found stays loaded (AR_LOWDELAY_TX_VIN_GetAllSnsObj). Three looks at
# uneven intervals: a library that is only being tried is not there each time.
echo "unit=betafpv"
for n in 1 2 3; do
	[ $n = 1 ] || sleep $n.3
	for p in $R/proc/[0-9]*; do
		c=
		{ read -r c < $p/comm; } 2>/dev/null
		[ "$c" = arlink_fpv ] || continue
		echo "look$n=$(grep -o 'libsns_[A-Za-z0-9_]*' $p/maps 2>/dev/null | sort -u | tr '\n' ' ')"
	done
done
