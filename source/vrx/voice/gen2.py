# PandoraOS 1.9.1-t2: German "Armed"/"Disarmed" (not "Scharf"/"Entschärft"), and "Crash"
import subprocess, json, wave, array, sys
P = {'armed': ("Ahmd.", None), 'disarmed': ("Diss-ahmd.", None), 'crash': ("Kräsch!", "Crash!")}
V = {'de': 'de_DE-thorsten-medium.onnx', 'en': 'en_US-ljspeech-high.onnx'}
index = json.load(open('out/index.json'))
for li, lang in enumerate(['de', 'en']):
    for k, t in P.items():
        if t[li] is None: continue
        out = f'out/{lang}/{k}.wav'
        subprocess.run(['python3', '-m', 'piper', '-m', V[lang], '-f', '/tmp/v.wav', '--sentence-silence', '0'], input=t[li].encode(), check=True, capture_output=True)
        w = wave.open('/tmp/v.wav'); fr = w.readframes(w.getnframes()); rate = w.getframerate(); w.close()
        a = array.array('h', fr); thr = 300
        s = next((i for i, x in enumerate(a) if abs(x) > thr), 0); e = len(a) - next((i for i, x in enumerate(reversed(a)) if abs(x) > thr), 0)
        s = max(0, s - int(rate * 0.02)); e = min(len(a), e + int(rate * 0.06))
        a = a[s:e]; peak = max(1, max(abs(x) for x in a)); g = 0.708 * 32767 / peak
        a = array.array('h', [max(-32768, min(32767, int(x * g))) for x in a])
        o = wave.open(out, 'wb'); o.setnchannels(1); o.setsampwidth(2); o.setframerate(rate); o.writeframes(a.tobytes()); o.close()
        index.setdefault(lang, {})[k] = [k + '.wav', round(len(a) / rate, 2)]
        print(lang, k, round(len(a) / rate, 2))
json.dump(index, open('out/index.json', 'w'), ensure_ascii=False, indent=1)
