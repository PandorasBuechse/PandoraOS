# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
# Which camera does this P1 Air Unit have? Reads only, for a running fpvOS or PandoraOS.
# PandoraOS writes /run/pandora/camera after its first look ("camera=sc231ai", "camera=nt99235", "camera=none"),
# newer fpvOS the sensor's name alone to /run/ar9311-camera.sensor. Neither there: the unit does not say.
echo "unit=p1"
[ ! -r $R/run/pandora/camera ] || echo "pandora=$(head -c 64 $R/run/pandora/camera | head -n 1)"
[ ! -r $R/run/ar9311-camera.sensor ] || echo "fpvos=$(head -c 64 $R/run/ar9311-camera.sensor | head -n 1)"
echo "up=$(cut -d ' ' -f 1 $R/proc/uptime)"
