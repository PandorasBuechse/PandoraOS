# Voice prompts (PandoraOS 1.10)

The VRX Pro plays WAV files for SYSTEM > Voice from
`/usr/share/pandora/voice/de/` and `/usr/share/pandora/voice/en/` (16-bit mono,
in the release image). `hal/hdmi_beep.cpp` (patch 0060) plays them on the
HDMI audio. They are made with [Piper](https://github.com/rhasspy/piper) with `gen.py` and `gen2.py` (the texts are in there):

- German: `de_DE-thorsten-medium`, Thorsten Müller's dataset, CC0
- English: `en_US-ljspeech-high`, LJ Speech dataset, public domain

German texts use phonetic spellings for English words ("Bäck Flip", "Ahmd").
