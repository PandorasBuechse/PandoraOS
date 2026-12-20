#!/usr/bin/env python3
# Test only: a made-up highlight clip for a flight file - a textured world
# seen by a camera that turns as the flight's gyro says, a few seconds around
# each trick, cut together, a HUD on top, 320 px wide VP9 (as the page sends).
# usage: make_test_clip.py FLIGHT.pflight OUT.webm [seed]
import subprocess
import sys

import cv2
import numpy as np

from check_video import read_flight

def main():
    header, ts, w, summary = read_flight(open(sys.argv[1], "rb").read())
    rng = np.random.default_rng(int(sys.argv[3]) if len(sys.argv) > 3 else 1)
    # a world as a camera sees it: big shapes, soft edges, a bright half and a dark half
    tex = np.zeros((900, 900), np.uint8)
    tex[:450] = 170
    tex[450:] = 70
    for _ in range(70):
        c = tuple(int(x) for x in rng.integers(0, 900, 2))
        cv2.circle(tex, c, int(rng.integers(15, 70)), int(rng.integers(20, 235)), -1)
    for _ in range(25):
        p0 = tuple(int(x) for x in rng.integers(0, 900, 2))
        cv2.rectangle(tex, p0, (p0[0] + int(rng.integers(20, 120)), p0[1] + int(rng.integers(20, 120))), int(rng.integers(0, 255)), -1)
    tex = cv2.GaussianBlur(tex, (0, 0), 2.5)
    tex = cv2.cvtColor(tex, cv2.COLOR_GRAY2BGR)
    # the camera's angles from the gyro
    ang = np.zeros((len(ts), 3))
    for i in range(1, len(ts)):
        ang[i] = ang[i - 1] + w[i - 1] * (ts[i] - ts[i - 1])
    ppd = 2.7    # pixels a degree at 320 wide
    W, H = 320, 180
    pieces, last = [], -1e9
    for tr in summary["tricks"]:
        te = tr[0] / 1000.0 + ts[0]
        a, b = te - 2.5, te + 1.6
        if a < last:
            pieces[-1] = (pieces[-1][0], b)
        else:
            pieces.append((a, b))
        last = b
    proc = subprocess.Popen(["ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "bgr24", "-s", f"{W}x{H}", "-r", "30",
                             "-i", "-", "-c:v", "libvpx-vp9", "-b:v", "350k", "-deadline", "realtime", "-cpu-used", "8", sys.argv[2]],
                            stdin=subprocess.PIPE)
    for a, b in pieces:
        for t in np.arange(max(a, ts[0]), min(b, ts[-1]), 1 / 30.0):
            p, y, r = (np.interp(t, ts, ang[:, k]) for k in range(3))
            m = cv2.getRotationMatrix2D((450, 450), r, 1.0)    # rolled right: the world turns the other way on the screen
            m[0, 2] += -y * ppd
            m[1, 2] += p * ppd                                  # nose up: the world goes down the screen
            img = cv2.warpAffine(tex, m, (900, 900), borderMode=cv2.BORDER_WRAP)
            fr = np.ascontiguousarray(img[450 - H // 2:450 + H // 2, 450 - W // 2:450 + W // 2])
            cv2.putText(fr, "4.10V  LQ 98  12:34", (8, 170), cv2.FONT_HERSHEY_SIMPLEX, 0.45, (255, 255, 255), 1)
            cv2.rectangle(fr, (250, 6), (312, 26), (255, 255, 255), 1)
            proc.stdin.write(fr.tobytes())
            if rng.random() < 0.05:                              # a frame twice, as a browser recording does now and then
                proc.stdin.write(fr.tobytes())
    proc.stdin.close()
    proc.wait()

if __name__ == "__main__":
    main()
