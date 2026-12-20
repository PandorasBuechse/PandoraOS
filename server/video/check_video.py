#!/usr/bin/env python3
# PandoraOS online highscores: does a highlight clip belong to a flight?
#
# The clip's picture moves as the quad moved. From the clip (made 320 px wide
# in the uploader's browser) we measure each frame how much the picture
# changes (fast in a trick, slow in between) and, where it can be read, how it
# turns (roll); from the flight file we have what the gyro measured. The
# highlight clip is pieces of the recording one after another, so the clip
# runs along the flight with a few jumps forward. We look for that path: each
# 3 s of the clip at the place in the flight where it fits best, a jump
# forward costing a little. A clip of this very flight follows the gyro on
# one path; a clip of another flight, or a made-up one, fits worse and jumps
# around.
#
# Thresholds: set with two real highlight clips (1.11-t1, Dec 2026): own
# flight 0.70 and 0.71, the other flight 0.53 and 0.38.
#
# usage: check_video.py FLIGHT.pflight CLIP.webm   -> JSON on stdout
import json
import math
import os
import struct
import sys

import cv2
import numpy as np

HZ = 30.0
WIN, HOP = 90, 30            # 3 s windows every 1 s (in 1/30 s)
JUMP = 0.35                  # what a jump forward costs
TOL = 6                      # 0.2 s: drifting this much is no jump
# made-up clips (tests.sh) follow the gyro less well than real ones and use 0.47
PASS_SCORE = float(os.environ.get("PANDORA_VIDEO_PASS", "0.62"))
NEG = -1e9


def read_flight(data):
    if data[:8] != b"PFLIGHT1":
        raise ValueError("not a flight file")
    p = 8
    (hl,) = struct.unpack_from("<I", data, p); p += 4
    header = json.loads(data[p:p + hl]); p += hl
    (n,) = struct.unpack_from("<I", data, p); p += 4
    t = 0
    ts, w = [], []
    for _ in range(n):
        k = data[p]; (dt,) = struct.unpack_from("<i", data, p + 1); p += 5
        t += dt
        if k == 0x53:
            a, b, c, _acc = struct.unpack_from("<hhhh", data, p); p += 8
            ts.append(t / 1e6); w.append((a / 10.0, b / 10.0, c / 10.0))
    (sl,) = struct.unpack_from("<I", data, p); p += 4
    summary = json.loads(data[p:p + sl])
    return header, np.array(ts), np.array(w), summary


def clip_features(path):
    """Each frame: time, how much the picture changed, its roll (deg, NaN where unreadable)."""
    cap = cv2.VideoCapture(path)
    prev, out = None, []
    while True:
        ok, fr = cap.read()
        if not ok:
            break
        t = cap.get(cv2.CAP_PROP_POS_MSEC) / 1000.0
        g = cv2.cvtColor(fr, cv2.COLOR_BGR2GRAY)
        h, w = g.shape
        g = cv2.resize(g, (160, max(2, int(round(160 * h / w)))), interpolation=cv2.INTER_AREA)
        b = cv2.GaussianBlur(cv2.resize(g, (80, max(2, int(round(80 * h / w)))), interpolation=cv2.INTER_AREA), (3, 3), 0).astype(np.float32)
        row = [t, np.nan, np.nan]
        if prev is not None:
            row[1] = float(np.mean(np.abs(b - prev[1])))
            pts = cv2.goodFeaturesToTrack(prev[0], 200, 0.01, 4)
            if pts is not None and len(pts) >= 10:
                nxt, st, _ = cv2.calcOpticalFlowPyrLK(prev[0], g, pts, None, winSize=(21, 21), maxLevel=3)
                good = st.ravel() == 1
                p0, p1 = pts[good].reshape(-1, 2), nxt[good].reshape(-1, 2)
                if len(p0) >= 8:
                    d = np.linalg.norm(p1 - p0, axis=1)
                    moving = d > 0.4
                    if moving.mean() > 0.3 and moving.sum() >= 8:     # leave out what stands still: the HUD
                        p0, p1 = p0[moving], p1[moving]
                    m, inl = cv2.estimateAffinePartial2D(p0, p1, method=cv2.RANSAC, ransacReprojThreshold=1.5)
                    if m is not None and inl is not None and inl.sum() >= 8 and inl.mean() > 0.5:
                        a = math.degrees(math.atan2(m[1, 0], m[0, 0]))
                        c = m @ np.array([g.shape[1] / 2, g.shape[0] / 2, 1.0])
                        if abs(a) < 12 and abs(c[1] - g.shape[0] / 2) < 15 and abs(c[0] - g.shape[1] / 2) < 15:
                            row[2] = a
            out.append(row)
        prev = (g, b)
    cap.release()
    return np.array(out) if out else np.zeros((0, 3))


def ncc(sig, ref):
    n = len(sig)
    s = (sig - sig.mean()) / (sig.std() + 1e-9)
    win = np.lib.stride_tricks.sliding_window_view(ref, n)
    wm = win.mean(axis=1, keepdims=True)
    ws = win.std(axis=1) + 1e-9
    return ((win - wm) @ s) / (n * ws)


def check(flight_bytes, clip_path):
    header, ts, w, summary = read_flight(flight_bytes)
    F = clip_features(clip_path)
    if len(ts) < 50 or len(F) < WIN + HOP:
        return {"ok": False, "note": "the clip or the flight is too short", "frames": int(len(F))}
    g = np.arange(F[0, 0], F[-1, 0], 1 / HZ)
    E = np.interp(g, F[:, 0], F[:, 1])
    valid = np.isfinite(F[:, 2])
    R = np.interp(g, F[valid, 0], F[valid, 2]) if valid.sum() > 10 else np.zeros_like(g)
    V = np.interp(g, F[:, 0], valid.astype(float)) > 0.5
    gt = np.arange(ts[0], ts[-1], 1 / HZ)
    G = np.convolve(np.interp(gt, ts, np.linalg.norm(w, axis=1)), np.ones(3) / 3, "same")
    GR = np.interp(gt, ts, w[:, 2])
    N, C = len(G), len(E)
    if N < WIN:
        return {"ok": False, "note": "the flight is shorter than a piece of the clip", "frames": int(len(F))}
    O = C + N                    # offset o = flight index - clip index + C
    dp, back, starts = None, [], []
    for c in range(0, C - WIN, HOP):
        r = ncc(E[c:c + WIN], G)
        if np.std(R[c:c + WIN]) > 0.3 and V[c:c + WIN].mean() >= 0.6:
            rr = np.maximum(ncc(R[c:c + WIN], GR), ncc(-R[c:c + WIN], GR))
            r = 0.5 * r + 0.5 * rr
        rk = np.full(O, NEG)
        rk[np.arange(len(r)) - c + C] = r
        starts.append(c)
        if dp is None:
            dp = rk
            back.append(None)
            continue
        stay, sa = np.full(O, NEG), np.zeros(O, int)
        for d in range(-TOL, TOL + 1):
            sh = np.roll(dp, d)
            if d > 0:
                sh[:d] = NEG
            elif d < 0:
                sh[d:] = NEG
            bt = sh > stay
            stay[bt] = sh[bt]
            sa[bt] = (np.arange(O) - d)[bt]
        pm = np.maximum.accumulate(dp)
        pa = np.maximum.accumulate(np.where(dp == pm, np.arange(O), 0))
        jump, ja = np.full(O, NEG), np.zeros(O, int)
        jump[TOL + 1:] = pm[:-TOL - 1] - JUMP
        ja[TOL + 1:] = pa[:-TOL - 1]
        use = jump > stay
        dp = np.where(use, jump, stay) + rk
        back.append(np.where(use, ja, sa))
    end = int(np.argmax(dp))
    score = float(dp[end]) / len(starts)
    if score < -1:
        return {"ok": False, "note": "the clip is longer than the flight", "frames": int(len(F))}
    path = [end]
    for b in reversed(back[1:]):
        path.append(int(b[path[-1]]))
    path.reverse()
    jumps = sum(1 for a, b in zip(path, path[1:]) if abs(a - b) > TOL)
    # where in the flight the clip is: each window's span, in s after the first reading
    spans = [((c + o - C) / HZ, (c + o - C + WIN) / HZ) for c, o in zip(starts, path)]
    best_at = summary.get("best_at", 0) / 1000.0
    # the tricks of the best minute (ms after the arm; the readings' times are s after the arm too)
    trick_ends = [tr[0] / 1000.0 - ts[0] for tr in summary.get("tricks", []) if best_at <= tr[0] / 1000.0 < best_at + 60]
    over_best = any(a - 0.5 <= te <= b + 0.5 for a, b in spans for te in trick_ends)
    max_jumps = max(2, len(summary.get("tricks", [])))
    ok = score >= PASS_SCORE and jumps <= max_jumps and over_best and len(starts) >= 3
    note = (f"the clip follows the gyro ({score:.2f}, {jumps} jumps)" if ok else
            f"the clip does not follow the gyro well enough ({score:.2f}, {jumps} jumps" + ("" if over_best else ", not over the best minute") + ")")
    return {"ok": bool(ok), "note": note, "score": round(score, 3), "jumps": jumps, "windows": len(starts),
            "frames": int(len(F)), "roll_frames": round(float(valid.mean()), 2),
            "spans": [[round(a, 1), round(b, 1)] for a, b in spans[:: max(1, len(spans) // 12)]]}


if __name__ == "__main__":
    with open(sys.argv[1], "rb") as f:
        print(json.dumps(check(f.read(), sys.argv[2])))
