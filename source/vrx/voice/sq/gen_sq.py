# PandoraOS 1.10-sq: the SQUADDING QUADS voice pack - English, loud, fast.
# Piper TTS; voices: joe / mike (CC0), bryce / john (public domain).
# usage: gen_sq.py <voice> <outdir>   (voice: joe, mike, bryce, john)
import subprocess, json, os, sys, wave
import numpy as np
P = {
 'armed': "Send it!", 'disarmed': "That's a wrap!",
 'batt_low': "Battery low! Head home!", 'batt_crit': "Battery's done! Land now!",
 'vrx_low': "Receiver battery low!", 'signal_weak': "Signal is getting weak!",
 'video_lost': "Video's gone!", 'video_back': "Video's back!",
 'fc_lost': "No data from the flight controller!", 'rec_on': "Recording! Let's go!",
 'rec_off': "Recording stopped.", 'arm_blocked': "Arming blocked!",
 'combo': "Combo!", 'crash': "Ouch!", 'new': "New trick!", 'highscore': "New high score!",
 'voice_on': "Squadding Quads voice on!",
 'back_flip': "Back flip!", 'front_flip': "Front flip!", 'double_flip': "Double flip!", 'triple_flip': "Triple flip!",
 'roll': "Roll!", 'double_roll': "Double roll!", 'triple_roll': "Triple roll!", 'power_loop': "Power loop!",
 'split_s': "Split S!", 'matty_flip': "Matty flip!", 'juicy_flip': "Juicy flip!", 'corkscrew': "The corkscrew!",
 'rubiks_cube': "Rubik's cube!", 'yaw_spin': "Yaw spin!", 'double_yaw_spin': "Double yaw spin!", 'tornado': "Tornado!",
}
for i, w in enumerate("One Two Three Four Five Six Seven Eight Nine Ten".split()):
    P[f'min{i+1}'] = f"{w} minute{'s' if i else ''}!"
voice, out = sys.argv[1], sys.argv[2]
only = sys.argv[3].split(',') if len(sys.argv) > 3 else None
model = f'/home/claude/work/voice/en_US-{voice}-medium.onnx'
os.makedirs(out, exist_ok=True)
UP = 1.06   # a touch higher and quicker: played at 6 % over its rate
def synth(text, ls=0.80):
    subprocess.run(['python3', '-m', 'piper', '-m', model, '-f', f'/tmp/sqv_{voice}.wav', '--sentence-silence', '0',
                    '--length-scale', str(ls), '--noise-scale', '0.75', '--noise-w', '0.9'],
                   input=text.encode(), check=True, capture_output=True)
    w = wave.open(f'/tmp/sqv_{voice}.wav'); a = np.frombuffer(w.readframes(w.getnframes()), np.int16).astype(np.float32) / 32768; r = w.getframerate(); w.close()
    return a, r
def trim(a, r):
    thr = 0.012; nz = np.nonzero(np.abs(a) > thr)[0]
    if len(nz) == 0: return a
    return a[max(0, nz[0] - int(r * 0.015)): min(len(a), nz[-1] + int(r * 0.05))]
def punch(a, r):
    # presence (a gentle high shelf by first difference), saturation, a short slap
    hp = np.concatenate([[0], np.diff(a)])
    a = a + 0.35 * hp
    a = a / (np.max(np.abs(a)) + 1e-9)
    a = np.tanh(2.4 * a) / np.tanh(2.4)
    d = int(r * 0.075); b = np.zeros(len(a) + d, np.float32); b[:len(a)] += a; b[d:] += 0.18 * a
    return b
def whoosh(r, dur=0.32):
    n = int(r * dur); t = np.arange(n) / r
    rng = np.random.default_rng(7); x = rng.standard_normal(n).astype(np.float32)
    # a rising band: one-pole low pass with a cutoff sweeping up, the level swelling
    fc = 300 * (12 ** (t / dur)); al = 1 - np.exp(-2 * np.pi * fc / r)
    y = np.zeros(n, np.float32); s = 0.0
    for i in range(n): s += al[i] * (x[i] - s); y[i] = s
    y -= np.concatenate([[0], y[:-1]]) * 0.6
    env = (t / dur) ** 2.2
    return 0.55 * y * env / (np.max(np.abs(y * env)) + 1e-9)
# Takes: a few of each (the voice is sampled - each one comes out a little
# different), the one a speech recogniser (Whisper base.en) hears best is kept.
import difflib, re
from faster_whisper import WhisperModel
asr = WhisperModel('base.en', device='cpu', compute_type='int8')
def norm(t): return re.sub(r'[^a-z0-9 ]', '', t.lower().replace("'", '').replace('-', ' ')).replace('  ', ' ').strip()
def hear(pcm, rate):
    a = pcm.astype(np.float32) / 32768; n = int(len(a) * 16000 / rate)
    x = np.interp(np.arange(n) * rate / 16000, np.arange(len(a)), a).astype(np.float32)
    x = np.concatenate([np.zeros(8000, np.float32), x, np.zeros(8000, np.float32)])
    segs, _ = asr.transcribe(x, beam_size=5, language='en')
    return ' '.join(sg.text.strip() for sg in segs)
NUM = {'one':'1','two':'2','three':'3','four':'4','five':'5','six':'6','seven':'7','eight':'8','nine':'9','ten':'10'}
def score(want, got):
    w = ' '.join(NUM.get(x, x) for x in norm(want).split()); g = ' '.join(NUM.get(x, x) for x in norm(got).split())
    return difflib.SequenceMatcher(None, w.replace(' ', ''), g.replace(' ', '')).ratio()
TAKES = [0.80, 0.86, 0.92, 0.80, 0.86, 0.92] * int(os.environ.get('TAKE_ROUNDS', '1'))
index = {}
for k, text in P.items():
    if only and k not in only: continue
    best = None
    for ls in TAKES:
        a, r = synth(text, ls)
        a = punch(trim(a, r), r)
        if k == 'armed': a = np.concatenate([whoosh(r), a])
        a = 0.80 * a / (np.max(np.abs(a)) + 1e-9)
        pcm = np.clip(np.round(a * 32767), -32768, 32767).astype(np.int16)
        rate = int(round(r * UP))
        got = hear(pcm, rate); sc = score(text, got)
        if best is None or sc > best[0] + 1e-6 or (abs(sc - best[0]) < 1e-6 and ls < best[3]): best = (sc, pcm, rate, ls, got)
        if sc >= 0.999 and ls <= 0.86: break
    sc, pcm, rate, ls, got = best
    o = wave.open(f'{out}/{k}.wav', 'wb'); o.setnchannels(1); o.setsampwidth(2); o.setframerate(rate); o.writeframes(pcm.tobytes()); o.close()
    index[k] = {'s': round(len(pcm) / rate, 2), 'heard': got, 'score': round(sc, 2), 'len': ls}
    print(f'{k:16s} {sc:.2f} {ls} | {got}', flush=True)
json.dump({'voice': voice, 'prompts': index}, open(f'{out}/index.json', 'w'), indent=1)
print(voice, len(index), round(sum(v['s'] for v in index.values()), 1), 's')
