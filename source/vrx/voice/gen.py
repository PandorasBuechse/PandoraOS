# PandoraOS voice prompts: Piper TTS (Thorsten medium, CC0; LJ Speech high, public domain)
import subprocess, json, os, wave
P = {
 'batt_low':   ("Akku niedrig.", "Battery low."),
 'batt_crit':  ("Akku kritisch. Landen!", "Battery critical. Land now!"),
 'vrx_low':    ("V R X Akku niedrig.", "Receiver battery low."),
 'signal_weak':("Signal schwach.", "Signal weak."),
 'video_lost': ("Bild weg.", "Video lost."),
 'video_back': ("Bild wieder da.", "Video back."),
 'fc_lost':    ("Keine Daten vom Flugcontroller.", "No data from the flight controller."),
 'rec_on':     ("Aufnahme läuft.", "Recording."),
 'rec_off':    ("Aufnahme gestoppt.", "Recording stopped."),
 'armed':      ("Ahmd.", "Armed."),
 'disarmed':   ("Diss-ahmd.", "Disarmed."),
 'arm_blocked':("Armen gesperrt.", "Arming blocked."),
 'combo':      ("Kombo!", "Combo!"),
 'crash':      ("Kräsch!", "Crash!"),
 'new':        ("Neu!", "New!"),
 'highscore':  ("Neuer Hai Skor!", "New high score!"),
 'BACK FLIP':  ("Bäck Flip.", "Back flip."),
 'FRONT FLIP': ("Front Flip.", "Front flip."),
 'DOUBLE FLIP':("Dabbel Flip.", "Double flip."),
 'TRIPLE FLIP':("Tripel Flip.", "Triple flip."),
 'ROLL':       ("Roll.", "Roll."),
 'DOUBLE ROLL':("Dabbel Roll.", "Double roll."),
 'TRIPLE ROLL':("Tripel Roll.", "Triple roll."),
 'POWER LOOP': ("Pauer Luhp.", "Power loop."),
 'SPLIT-S':    ("Split Ess.", "Split S."),
 'MATTY FLIP': ("Mätti Flip.", "Matty flip."),
 'JUICY FLIP': ("Dschuhssi Flip.", "Juicy flip."),
 'CORKSCREW':  ("Korkskruh.", "Corkscrew."),
 "RUBIK'S CUBE":("Rubiks Kjuhb.", "Rubik's cube."),
 'YAW SPIN':   ("Joh Spinn.", "Yaw spin."),
 'DOUBLE YAW SPIN':("Dabbel Joh Spinn.", "Double yaw spin."),
 'TORNADO':    ("Tornado.", "Tornado."),
}
mins_de = ["Eine Minute.", "Zwei Minuten.", "Drei Minuten.", "Vier Minuten.", "Fünf Minuten.", "Sechs Minuten.", "Sieben Minuten.", "Acht Minuten.", "Neun Minuten.", "Zehn Minuten."]
mins_en = ["One minute.", "Two minutes.", "Three minutes.", "Four minutes.", "Five minutes.", "Six minutes.", "Seven minutes.", "Eight minutes.", "Nine minutes.", "Ten minutes."]
for i in range(10): P[f'min{i+1}'] = (mins_de[i], mins_en[i])
V = {'de': 'de_DE-thorsten-medium.onnx', 'en': 'en_US-ljspeech-high.onnx'}
def fname(k): return k.lower().replace("'", "").replace(' ', '_').replace('-', '_') + '.wav'
index = {}
for li, lang in enumerate(['de', 'en']):
    for k, t in P.items():
        out = f'out/{lang}/{fname(k)}'
        subprocess.run(['python3', '-m', 'piper', '-m', V[lang], '-f', '/tmp/v.wav', '--sentence-silence', '0'], input=t[li].encode(), check=True, capture_output=True)
        w = wave.open('/tmp/v.wav'); fr = w.readframes(w.getnframes()); rate = w.getframerate(); w.close()
        # trim leading/trailing silence, normalise to -3 dBFS peak
        import array
        a = array.array('h', fr)
        thr = 300
        s = next((i for i, x in enumerate(a) if abs(x) > thr), 0); e = len(a) - next((i for i, x in enumerate(reversed(a)) if abs(x) > thr), 0)
        s = max(0, s - int(rate * 0.02)); e = min(len(a), e + int(rate * 0.06))
        a = a[s:e]; peak = max(1, max(abs(x) for x in a)); g = 0.708 * 32767 / peak
        a = array.array('h', [max(-32768, min(32767, int(x * g))) for x in a])
        o = wave.open(out, 'wb'); o.setnchannels(1); o.setsampwidth(2); o.setframerate(rate); o.writeframes(a.tobytes()); o.close()
        index.setdefault(lang, {})[k] = [fname(k), round(len(a) / rate, 2)]
json.dump(index, open('out/index.json', 'w'), ensure_ascii=False, indent=1)
print({l: len(v) for l, v in index.items()}, sum(x[1] for v in index.values() for x in v.values()))
