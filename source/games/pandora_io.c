// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2026 PandorasBuechse
#define _GNU_SOURCE
// PandoraOS games: see pandora_io.h.
#include "pandora_io.h"

#include <ctype.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <sched.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/resource.h>
#include <time.h>
#include <unistd.h>

#include <tinyalsa/pcm.h>

typedef struct {
    uint32_t magic, w, h;
    volatile uint32_t seq;
    uint32_t aspect_w, aspect_h, max_w, max_h;
    uint32_t pixels[];
} SharedFrame;

static SharedFrame* fb;
static unsigned char held[256], pressed[256];

uint64_t pio_now_us(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (uint64_t)ts.tv_sec * 1000000ull + ts.tv_nsec / 1000;
}

void pio_sleep_until(uint64_t t) {
    const uint64_t now = pio_now_us();
    if (t > now) usleep((useconds_t)(t - now));
}

// ---- sound: a ring of 48 kHz stereo, played by a thread of its own ----------
#define RING (PIO_RATE / 4)        /* 250 ms */
#define PERIOD 480
static int16_t ring[RING * 2];
static volatile unsigned r_head, r_tail;   // frames; head written here, tail by the player
static pthread_mutex_t r_mu = PTHREAD_MUTEX_INITIALIZER;

static int hdmi_card(void) {
    FILE* f = fopen("/proc/asound/cards", "r");
    if (!f) return -1;
    char line[256];
    int found = -1;
    while (found < 0 && fgets(line, sizeof line, f)) {
        int n = -1;
        if (sscanf(line, " %d [", &n) != 1 || n < 0) continue;
        for (char* p = line; *p; ++p) *p = (char)tolower((unsigned char)*p);
        if (strstr(line, "hdmi")) found = n;
    }
    fclose(f);
    return found;
}

int pio_audio_queued(void) {
    pthread_mutex_lock(&r_mu);
    const int q = (int)(r_head - r_tail);
    pthread_mutex_unlock(&r_mu);
    return q;
}

void pio_audio(const int16_t* lr, int frames) {
    pthread_mutex_lock(&r_mu);
    for (int i = 0; i < frames; i++) {
        if (r_head - r_tail >= RING) break;   // full: the rest is dropped
        const unsigned at = r_head % RING;
        ring[2 * at] = lr[2 * i];
        ring[2 * at + 1] = lr[2 * i + 1];
        r_head++;
    }
    pthread_mutex_unlock(&r_mu);
}

static struct pcm* open_hdmi(void) {
    static int said = 0;   // why there is no sound: once
    struct pcm* pcm = NULL;
    const int card = hdmi_card();
    if (card >= 0) {
        struct pcm_config cfg;
        memset(&cfg, 0, sizeof cfg);
        cfg.channels = 2; cfg.rate = PIO_RATE; cfg.format = PCM_FORMAT_S16_LE;
        cfg.period_size = PERIOD; cfg.period_count = 4;
        pcm = pcm_open((unsigned)card, 0, PCM_OUT, &cfg);
        if (!pcm || !pcm_is_ready(pcm)) {
            if (!said) printf("game: HDMI sound card %d not ready: %s - trying again\n", card, pcm ? pcm_get_error(pcm) : "?");
            said = 1;
            if (pcm) pcm_close(pcm);
            pcm = NULL;
        } else {
            printf("game: sound on HDMI card %d\n", card);
            said = 0;
        }
    } else {
        if (!said) printf("game: no HDMI sound card - no sound\n");
        said = 1;
    }
    return pcm;
}

static void* sound_thread(void* arg) {
    (void)arg;
    int16_t buf[PERIOD * 2];
    struct pcm* pcm = open_hdmi();
    int waited = 0;   // periods without a card
    FILE* dump = getenv("PANDORA_GAME_PCM") ? fopen(getenv("PANDORA_GAME_PCM"), "wb") : NULL;
    uint64_t next = pio_now_us();
    for (;;) {
        // Taken (a voice prompt holds it for 1.5 s) or gone: again each second.
        if (!pcm && ++waited >= PIO_RATE / PERIOD) { waited = 0; pcm = open_hdmi(); }
        pthread_mutex_lock(&r_mu);
        int i = 0;
        for (; i < PERIOD && r_tail != r_head; i++, r_tail++) {
            const unsigned at = r_tail % RING;
            buf[2 * i] = ring[2 * at];
            buf[2 * i + 1] = ring[2 * at + 1];
        }
        pthread_mutex_unlock(&r_mu);
        for (; i < PERIOD; i++) buf[2 * i] = buf[2 * i + 1] = 0;
        if (dump) fwrite(buf, 4, PERIOD, dump);
        if (pcm) {
            if (pcm_writei(pcm, buf, PERIOD) < 0) {   // gone: on at the clock's pace
                printf("game: HDMI sound write failed: %s\n", pcm_get_error(pcm));
                pcm_close(pcm);
                pcm = NULL;
                next = pio_now_us();
                waited = 0;
            }
        } else {
            next += PERIOD * 1000000ull / PIO_RATE;
            pio_sleep_until(next);
        }
    }
    return NULL;
}

// ---- start --------------------------------------------------------------------

int pio_init(const char* name) {
    setvbuf(stdout, NULL, _IOLBF, 0);
    // Not the VRX's real-time priority, on every core, below the VRX.
    struct sched_param sp = { 0 };
    sched_setscheduler(0, SCHED_OTHER, &sp);
    cpu_set_t all;
    CPU_ZERO(&all);
    for (int i = 0; i < 8; i++) CPU_SET(i, &all);
    sched_setaffinity(0, sizeof all, &all);
    setpriority(PRIO_PROCESS, 0, 5);

    const char* path = getenv("PANDORA_GAME_FB");
    if (path) {
        const size_t size = sizeof(SharedFrame) + PIO_MAX_W * PIO_MAX_H * 4;
        int fd = open(path, O_RDWR);
        if (fd >= 0) {
            void* p = mmap(NULL, size, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
            close(fd);
            if (p != MAP_FAILED) fb = (SharedFrame*)p;
        }
    }
    if (!fb) printf("%s: no frame file - nothing will show\n", name);
    fcntl(0, F_SETFL, fcntl(0, F_GETFL) | O_NONBLOCK);
    fcntl(3, F_SETFL, fcntl(3, F_GETFL) | O_NONBLOCK);
    pthread_t t;
    pthread_create(&t, NULL, sound_thread, NULL);
    printf("%s: PandoraOS game up\n", name);
    return fb != NULL;
}

void pio_present(const uint32_t* px, int w, int h, int stride, int aw, int ah) {
    if (!fb) return;
    if (w > PIO_MAX_W) w = PIO_MAX_W;
    if (h > PIO_MAX_H) h = PIO_MAX_H;
    for (int y = 0; y < h; y++) {
        const uint32_t* s = px + (size_t)y * stride;
        uint32_t* o = fb->pixels + (size_t)y * w;
        for (int x = 0; x < w; x++) o[x] = s[x] | 0xff000000u;
    }
    fb->w = (uint32_t)w; fb->h = (uint32_t)h;
    fb->aspect_w = (uint32_t)aw; fb->aspect_h = (uint32_t)ah;
    __sync_synchronize();
    fb->seq++;
    static const char b = 'f';
    if (write(3, &b, 1) < 0) { /* the HUD is busy */ }
}

int pio_poll(void) {
    memset(pressed, 0, sizeof pressed);
    unsigned char buf[64];
    static unsigned char half[2];
    static int have = 0;
    for (;;) {
        const ssize_t n = read(0, buf, sizeof buf);
        if (n == 0) return 0;
        if (n < 0) return 1;
        for (ssize_t i = 0; i < n; i++) {
            half[have++] = buf[i];
            if (have == 2) {
                have = 0;
                if (half[0]) { if (!held[half[1]]) pressed[half[1]] = 1; held[half[1]] = 1; }
                else held[half[1]] = 0;
            }
        }
    }
}

int pio_held(int key) { return held[key & 255]; }
int pio_pressed(int key) { return pressed[key & 255]; }
