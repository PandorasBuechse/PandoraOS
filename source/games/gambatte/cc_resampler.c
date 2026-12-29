// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2026 PandorasBuechse
// The resampler PandoraOS leaves out: see cc_resampler.h.
#include "cc_resampler.h"

void CC_init(void) {}
void CC_renderaudio(audio_frame_t* in, unsigned count) { (void)in; (void)count; }
void CC_save_state(uint8_t* to) { (void)to; }
void CC_load_state(const uint8_t* from) { (void)from; }
