// PandoraOS Doom: an OPL driver for chocolate-doom's music code, after its
// opl_sdl.c (GPL v2, Simon Howard and others). The chip is Nuked OPL3,
// emulated; instead of an SDL_mixer hook the sound thread of
// doomgeneric_pandora.c pulls its samples with OPL_Pandora_Mix().
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>

#include "SDL.h"
#include "opl3.h"
#include "opl.h"
#include "opl_internal.h"
#include "opl_queue.h"

typedef struct {
    unsigned int rate, enabled, value;
    uint64_t expire_time;
} opl_timer_t;

static SDL_mutex *callback_mutex = NULL;
static opl_callback_queue_t *callback_queue;
static SDL_mutex *callback_queue_mutex = NULL;
static uint64_t current_time;
static int opl_paused;
static uint64_t pause_offset;
static opl3_chip opl_chip;
static int register_num = 0;
static opl_timer_t timer1 = { 12500, 0, 0, 0 };
static opl_timer_t timer2 = { 3125, 0, 0, 0 };
static unsigned int mixing_freq = 48000;
static int16_t *mix_buffer = NULL;
static volatile int opl_ready = 0;
// Held while the sound thread mixes: the shutdown frees what it mixes with.
static SDL_mutex mix_mutex = PTHREAD_MUTEX_INITIALIZER;

static void AdvanceTime(unsigned int nsamples)
{
    opl_callback_t callback;
    void *callback_data;
    SDL_LockMutex(callback_queue_mutex);
    const uint64_t us = ((uint64_t) nsamples * OPL_SECOND) / mixing_freq;
    current_time += us;
    if (opl_paused) pause_offset += us;
    while (!OPL_Queue_IsEmpty(callback_queue)
        && current_time >= OPL_Queue_Peek(callback_queue) + pause_offset)
    {
        if (!OPL_Queue_Pop(callback_queue, &callback, &callback_data)) break;
        SDL_UnlockMutex(callback_queue_mutex);
        SDL_LockMutex(callback_mutex);
        callback(callback_data);
        SDL_UnlockMutex(callback_mutex);
        SDL_LockMutex(callback_queue_mutex);
    }
    SDL_UnlockMutex(callback_queue_mutex);
}

// The music, added into `out` (stereo, 48 kHz, `frames` frames, at most a
// second's worth) at `gain` (0..1).
void OPL_Pandora_Mix(int16_t *out, unsigned int frames, float gain)
{
    SDL_LockMutex(&mix_mutex);
    if (!opl_ready || frames == 0) { SDL_UnlockMutex(&mix_mutex); return; }
    unsigned int filled = 0;
    while (filled < frames)
    {
        uint64_t nsamples;
        SDL_LockMutex(callback_queue_mutex);
        if (opl_paused || OPL_Queue_IsEmpty(callback_queue)) {
            nsamples = frames - filled;
        } else {
            const uint64_t next = OPL_Queue_Peek(callback_queue) + pause_offset;
            nsamples = next > current_time ? (next - current_time) * mixing_freq : 0;
            nsamples = (nsamples + OPL_SECOND - 1) / OPL_SECOND;
            if (nsamples > frames - filled) nsamples = frames - filled;
        }
        SDL_UnlockMutex(callback_queue_mutex);
        if (nsamples) {
            OPL3_GenerateStream(&opl_chip, mix_buffer, (uint32_t) nsamples);
            int16_t *o = out + filled * 2;
            // The chip's output sits well off zero: a DC blocker (about
            // 8 Hz) per side, so the gain lifts the music and not the offset.
            static float x1[2], y1[2];
            for (unsigned int i = 0; i < nsamples * 2; i++) {
                const int c = i & 1;
                const float x = (float) mix_buffer[i];
                const float y = x - x1[c] + 0.999f * y1[c];
                x1[c] = x; y1[c] = y;
                int v = o[i] + (int) (y * gain);
                o[i] = (int16_t) (v > 32767 ? 32767 : v < -32768 ? -32768 : v);
            }
            filled += (unsigned int) nsamples;
        }
        AdvanceTime((unsigned int) nsamples);
    }
    SDL_UnlockMutex(&mix_mutex);
}

static void OPL_Pandora_Shutdown(void)
{
    SDL_LockMutex(&mix_mutex);
    opl_ready = 0;
    if (callback_queue) { OPL_Queue_Destroy(callback_queue); callback_queue = NULL; }
    free(mix_buffer); mix_buffer = NULL;
    SDL_DestroyMutex(callback_mutex); callback_mutex = NULL;
    SDL_DestroyMutex(callback_queue_mutex); callback_queue_mutex = NULL;
    SDL_UnlockMutex(&mix_mutex);
}

static int OPL_Pandora_Init(unsigned int port_base)
{
    (void) port_base;
    opl_paused = 0;
    pause_offset = 0;
    callback_queue = OPL_Queue_Create();
    current_time = 0;
    mix_buffer = malloc(mixing_freq * 4);
    OPL3_Reset(&opl_chip, mixing_freq);
    callback_mutex = SDL_CreateMutex();
    callback_queue_mutex = SDL_CreateMutex();
    opl_ready = 1;
    return 1;
}

static unsigned int OPL_Pandora_PortRead(opl_port_t port)
{
    unsigned int result = 0;
    if (port == OPL_REGISTER_PORT_OPL3) return 0xff;
    if (timer1.enabled && current_time > timer1.expire_time) result |= 0xc0;
    if (timer2.enabled && current_time > timer2.expire_time) result |= 0xa0;
    return result;
}

static void OPLTimer_CalculateEndTime(opl_timer_t *timer)
{
    if (timer->enabled) {
        const int tics = 0x100 - timer->value;
        timer->expire_time = current_time + ((uint64_t) tics * OPL_SECOND) / timer->rate;
    }
}

static void WriteRegister(unsigned int reg_num, unsigned int value)
{
    switch (reg_num) {
    case OPL_REG_TIMER1: timer1.value = value; OPLTimer_CalculateEndTime(&timer1); break;
    case OPL_REG_TIMER2: timer2.value = value; OPLTimer_CalculateEndTime(&timer2); break;
    case OPL_REG_TIMER_CTRL:
        if (value & 0x80) { timer1.enabled = 0; timer2.enabled = 0; }
        else {
            if ((value & 0x40) == 0) { timer1.enabled = (value & 0x01) != 0; OPLTimer_CalculateEndTime(&timer1); }
            if ((value & 0x20) == 0) { timer2.enabled = (value & 0x02) != 0; OPLTimer_CalculateEndTime(&timer2); }
        }
        break;
    default:
        OPL3_WriteRegBuffered(&opl_chip, (uint16_t) reg_num, (uint8_t) value);
        break;
    }
}

static void OPL_Pandora_PortWrite(opl_port_t port, unsigned int value)
{
    if (port == OPL_REGISTER_PORT) register_num = value;
    else if (port == OPL_REGISTER_PORT_OPL3) register_num = value | 0x100;
    else if (port == OPL_DATA_PORT) WriteRegister(register_num, value);
}

static void OPL_Pandora_SetCallback(uint64_t us, opl_callback_t callback, void *data)
{
    SDL_LockMutex(callback_queue_mutex);
    OPL_Queue_Push(callback_queue, callback, data, current_time - pause_offset + us);
    SDL_UnlockMutex(callback_queue_mutex);
}

static void OPL_Pandora_ClearCallbacks(void)
{
    SDL_LockMutex(callback_queue_mutex);
    OPL_Queue_Clear(callback_queue);
    SDL_UnlockMutex(callback_queue_mutex);
}

static void OPL_Pandora_Lock(void) { SDL_LockMutex(callback_mutex); }
static void OPL_Pandora_Unlock(void) { SDL_UnlockMutex(callback_mutex); }
static void OPL_Pandora_SetPaused(int paused) { opl_paused = paused; }

static void OPL_Pandora_AdjustCallbacks(float factor)
{
    SDL_LockMutex(callback_queue_mutex);
    OPL_Queue_AdjustCallbacks(callback_queue, current_time, factor);
    SDL_UnlockMutex(callback_queue_mutex);
}

opl_driver_t opl_pandora_driver = {
    "PandoraOS",
    OPL_Pandora_Init,
    OPL_Pandora_Shutdown,
    OPL_Pandora_PortRead,
    OPL_Pandora_PortWrite,
    OPL_Pandora_SetCallback,
    OPL_Pandora_ClearCallbacks,
    OPL_Pandora_Lock,
    OPL_Pandora_Unlock,
    OPL_Pandora_SetPaused,
    OPL_Pandora_AdjustCallbacks,
};
