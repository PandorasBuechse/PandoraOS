import sys, glob, wave, numpy as np
from faster_whisper import WhisperModel
m = WhisperModel('base.en', device='cpu', compute_type='int8')
def load(f):
    w = wave.open(f); a = np.frombuffer(w.readframes(w.getnframes()), np.int16).astype(np.float32) / 32768; r = w.getframerate(); w.close()
    n = int(len(a) * 16000 / r); x = np.interp(np.arange(n) * r / 16000, np.arange(len(a)), a).astype(np.float32)
    return np.concatenate([np.zeros(8000, np.float32), x, np.zeros(8000, np.float32)])
for pat in sys.argv[1:]:
    for f in sorted(glob.glob(pat)):
        segs, _ = m.transcribe(load(f), beam_size=5, language='en')
        print(f.split('/')[-2], f.split('/')[-1][:-4], '|', ' '.join(s.text.strip() for s in segs))
