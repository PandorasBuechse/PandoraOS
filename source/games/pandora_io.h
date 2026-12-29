// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2026 PandorasBuechse
// PandoraOS games: the child's side of the VRX's game protocol
// (kestrel-gnd app/game_runner.hpp), for the arcade and the emulators.
//   picture  up to 320 x 240 BGRA into the shared file named by
//            PANDORA_GAME_FB; a byte on fd 3 for every frame
//   keys     pairs of bytes on stdin: 1/0 (down/up), then the key
//   sound    48 kHz stereo, played here on the HDMI audio (tinyalsa)
// GPL v2 or later.
#pragma once
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif

enum {
    PIO_UP = 0xad, PIO_DOWN = 0xaf, PIO_LEFT = 0xac, PIO_RIGHT = 0xae,
    PIO_A = 0xa3, PIO_B = 0xa2, PIO_START = 13, PIO_SELECT = 9, PIO_ESC = 27,
};
#define PIO_MAX_W 320
#define PIO_MAX_H 240
#define PIO_RATE 48000

// Opens the frame file, the key pipe and the sound; false without a frame file.
int  pio_init(const char* name);
// The frame: w x h pixels, 0x00RRGGBB, `stride` pixels a row. aspect_w:aspect_h
// is how wide it is shown.
void pio_present(const uint32_t* px, int w, int h, int stride, int aspect_w, int aspect_h);
// Reads the keys that came; 0 when the VRX has closed the pipe (time to quit).
int  pio_poll(void);
int  pio_held(int key);        // held now
int  pio_pressed(int key);     // went down since the last pio_poll
// Sound: interleaved stereo at 48 kHz into the player's buffer (dropped when full).
void pio_audio(const int16_t* lr, int frames);
// How many frames the sound buffer holds now (to pace a game by its sound).
int  pio_audio_queued(void);
uint64_t pio_now_us(void);
void pio_sleep_until(uint64_t t_us);

#ifdef __cplusplus
}
#endif
