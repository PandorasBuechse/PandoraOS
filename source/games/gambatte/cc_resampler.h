// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2026 PandorasBuechse
//
// Takes the place of the file of the same name in the Gambatte core. That one is
// GPL v3, the rest of Gambatte GPL v2 only, and the two must not end up in one
// program. The core uses it only when its option "gambatte_audio_resampler" is
// set to "cc", which PandoraOS never does: nothing here makes any sound.
#ifndef PANDORA_NO_CC_RESAMPLER_H
#define PANDORA_NO_CC_RESAMPLER_H
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif

typedef struct { int16_t left, right; } audio_frame_t;
#define CC_DECIMATION_RATE 32   // only for the sample rate the core would name
#define CC_STATE_SIZE 0         // nothing to keep in a save state

void CC_init(void);
void CC_renderaudio(audio_frame_t* in, unsigned count);
void CC_save_state(uint8_t* to);
void CC_load_state(const uint8_t* from);

#ifdef __cplusplus
}
#endif
#endif
