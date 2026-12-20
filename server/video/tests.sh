#!/bin/sh
# The video check on made-up clips: each clip passes with its own flight and
# fails with the others. (Needs ffmpeg with libvpx, python3 with opencv.)
set -e
# made-up clips follow the gyro less well than real ones: their own threshold
export PANDORA_VIDEO_PASS=0.47
cd "$(dirname "$0")"
F=../test/flights
fail=0
for c in 05 06 09 12; do
  python3 make_test_clip.py $F/PF-0000$c-test.pflight /tmp/pclip$c.webm 7
  for f in 05 06 08 09 10 11 12; do
    r=$(python3 check_video.py $F/PF-0000$f-test.pflight /tmp/pclip$c.webm)
    ok=$(echo "$r" | python3 -c "import json,sys; print(json.load(sys.stdin)['ok'])")
    want=False; [ $c = $f ] && want=True
    echo "clip $c flight $f: $ok (want $want) $(echo "$r" | python3 -c "import json,sys; d=json.load(sys.stdin); print(d.get('note'))")"
    [ "$ok" = "$want" ] || fail=1
  done
done
[ $fail = 0 ] && echo "video tests: PASS" || { echo "video tests: FAILED"; exit 1; }
