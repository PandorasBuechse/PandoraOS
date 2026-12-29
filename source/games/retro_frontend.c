// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2026 PandorasBuechse
// PandoraOS games: a small libretro frontend for the VRX - one emulator core
// linked in (QuickNES for the NES, Gambatte for the Game Boy), its picture
// and sound through pandora_io. The pilot's own ROMs, from the SD card.
// Battery saves (.srm) next to the ROM. GPL v2 or later (the cores keep their own
// licences; each emulator is a program of its own).
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdbool.h>
#include <sys/stat.h>
#include <unistd.h>

#include "libretro.h"
#include "miniz.h"
#include <strings.h>
#include "pandora_io.h"

static enum retro_pixel_format pix_fmt = RETRO_PIXEL_FORMAT_0RGB1555;
static uint32_t frame_px[PIO_MAX_W * PIO_MAX_H];
static float aspect = 4.0f / 3.0f;
static double core_rate = 44100.0;
static char save_dir[1024] = ".";
static unsigned rom_kind = 0;   // 0 NES, 1 Game Boy

// ---- callbacks ----------------------------------------------------------------

static void log_cb(enum retro_log_level level, const char* fmt, ...) {
    if (level < RETRO_LOG_WARN) return;
    va_list ap;
    va_start(ap, fmt);
    printf("core: ");
    vprintf(fmt, ap);
    va_end(ap);
}

static bool env_cb(unsigned cmd, void* data) {
    switch (cmd) {
    case RETRO_ENVIRONMENT_SET_PIXEL_FORMAT: {
        const enum retro_pixel_format f = *(const enum retro_pixel_format*)data;
        if (f == RETRO_PIXEL_FORMAT_XRGB8888 || f == RETRO_PIXEL_FORMAT_RGB565 || f == RETRO_PIXEL_FORMAT_0RGB1555) {
            pix_fmt = f;
            return true;
        }
        return false;
    }
    case RETRO_ENVIRONMENT_GET_LOG_INTERFACE:
        ((struct retro_log_callback*)data)->log = log_cb;
        return true;
    case RETRO_ENVIRONMENT_GET_CAN_DUPE:
        *(bool*)data = true;
        return true;
    case RETRO_ENVIRONMENT_GET_SYSTEM_DIRECTORY:
    case RETRO_ENVIRONMENT_GET_SAVE_DIRECTORY:
        *(const char**)data = save_dir;
        return true;
    case RETRO_ENVIRONMENT_GET_INPUT_BITMASKS:
        return true;
    case RETRO_ENVIRONMENT_GET_VARIABLE:
        ((struct retro_variable*)data)->value = NULL;
        return false;
    case RETRO_ENVIRONMENT_GET_VARIABLE_UPDATE:
        *(bool*)data = false;
        return true;
    case RETRO_ENVIRONMENT_SET_GEOMETRY: {
        const struct retro_game_geometry* g = (const struct retro_game_geometry*)data;
        if (g->aspect_ratio > 0.1f) aspect = g->aspect_ratio;
        return true;
    }
    default:
        return false;
    }
}

static void video_cb(const void* data, unsigned w, unsigned h, size_t pitch) {
    if (!data) return;   // a duplicated frame: the last one stays
    if (w > PIO_MAX_W) w = PIO_MAX_W;
    if (h > PIO_MAX_H) h = PIO_MAX_H;
    for (unsigned y = 0; y < h; y++) {
        const uint8_t* row = (const uint8_t*)data + y * pitch;
        uint32_t* o = frame_px + y * w;
        if (pix_fmt == RETRO_PIXEL_FORMAT_XRGB8888) {
            const uint32_t* s = (const uint32_t*)row;
            for (unsigned x = 0; x < w; x++) o[x] = s[x] & 0xffffff;
        } else if (pix_fmt == RETRO_PIXEL_FORMAT_RGB565) {
            const uint16_t* s = (const uint16_t*)row;
            for (unsigned x = 0; x < w; x++) {
                const uint16_t p = s[x];
                const uint32_t r = (p >> 11) & 31, g = (p >> 5) & 63, b = p & 31;
                o[x] = ((r << 3 | r >> 2) << 16) | ((g << 2 | g >> 4) << 8) | (b << 3 | b >> 2);
            }
        } else {
            const uint16_t* s = (const uint16_t*)row;
            for (unsigned x = 0; x < w; x++) {
                const uint16_t p = s[x];
                const uint32_t r = (p >> 10) & 31, g = (p >> 5) & 31, b = p & 31;
                o[x] = ((r << 3 | r >> 2) << 16) | ((g << 3 | g >> 2) << 8) | (b << 3 | b >> 2);
            }
        }
    }
    // The aspect as a fraction for the VRX: x1000.
    pio_present(frame_px, (int)w, (int)h, (int)w, (int)(aspect * 1000.0f + 0.5f), 1000);
}

// Sound: the core's rate to 48 kHz, linear.
static double rs_pos = 0.0;
static int16_t rs_last[2];
static void push_audio(const int16_t* in, size_t frames) {
    static int16_t out[4096 * 2];
    const double step = core_rate / PIO_RATE;
    size_t n = 0;
    double pos = rs_pos;   // in input frames, from rs_last (= -1) on
    while (pos < (double)frames - 1.0 + 1.0 && n < 4096) {
        const int i = (int)pos;   // between frame i-1 and i (i = 0: rs_last)
        const double f = pos - i;
        const int16_t* a = i == 0 ? rs_last : in + 2 * (i - 1);
        const int16_t* b = in + 2 * i;
        if (i >= (int)frames) break;
        out[2 * n] = (int16_t)(a[0] + (b[0] - a[0]) * f);
        out[2 * n + 1] = (int16_t)(a[1] + (b[1] - a[1]) * f);
        n++;
        pos += step;
    }
    rs_pos = pos - (double)frames;
    if (frames) { rs_last[0] = in[2 * (frames - 1)]; rs_last[1] = in[2 * (frames - 1) + 1]; }
    pio_audio(out, (int)n);
}

static size_t audio_batch_cb(const int16_t* data, size_t frames) {
    while (frames > 0) {
        const size_t chunk = frames > 2048 ? 2048 : frames;
        push_audio(data, chunk);
        data += chunk * 2;
        frames -= chunk;
    }
    return frames;
}

static void audio_cb(int16_t l, int16_t r) {
    const int16_t s[2] = { l, r };
    push_audio(s, 1);
}

static void input_poll_cb(void) {}

static int16_t input_state_cb(unsigned port, unsigned device, unsigned index, unsigned id) {
    (void)index;
    if (port != 0 || (device != RETRO_DEVICE_JOYPAD)) return 0;
    static const struct { unsigned id; int key; } map[] = {
        { RETRO_DEVICE_ID_JOYPAD_UP, PIO_UP }, { RETRO_DEVICE_ID_JOYPAD_DOWN, PIO_DOWN },
        { RETRO_DEVICE_ID_JOYPAD_LEFT, PIO_LEFT }, { RETRO_DEVICE_ID_JOYPAD_RIGHT, PIO_RIGHT },
        { RETRO_DEVICE_ID_JOYPAD_A, PIO_A }, { RETRO_DEVICE_ID_JOYPAD_B, PIO_B },
        { RETRO_DEVICE_ID_JOYPAD_START, PIO_START }, { RETRO_DEVICE_ID_JOYPAD_SELECT, PIO_SELECT },
    };
    if (id == RETRO_DEVICE_ID_JOYPAD_MASK) {
        int16_t m = 0;
        for (size_t i = 0; i < sizeof map / sizeof map[0]; i++)
            if (pio_held(map[i].key)) m |= (int16_t)(1 << map[i].id);
        return m;
    }
    for (size_t i = 0; i < sizeof map / sizeof map[0]; i++)
        if (map[i].id == id) return pio_held(map[i].key) ? 1 : 0;
    return 0;
}

// ---- battery saves ----------------------------------------------------------

static char srm_path[1100];
static uint8_t* srm_copy;
static size_t srm_size;

static void srm_load(void) {
    uint8_t* mem = retro_get_memory_data(RETRO_MEMORY_SAVE_RAM);
    srm_size = retro_get_memory_size(RETRO_MEMORY_SAVE_RAM);
    if (!mem || !srm_size) return;
    srm_copy = malloc(srm_size);
    // A whole one still beside it: the game was killed before it was put in place.
    char tmp[sizeof srm_path + 8];
    snprintf(tmp, sizeof tmp, "%s.tmp", srm_path);
    struct stat st;
    if (stat(tmp, &st) == 0 && (size_t)st.st_size == srm_size) rename(tmp, srm_path);
    FILE* f = fopen(srm_path, "rb");
    if (f) {
        const size_t n = fread(mem, 1, srm_size, f);
        fclose(f);
        printf("game: save loaded (%zu bytes)\n", n);
    }
    memcpy(srm_copy, mem, srm_size);
}

static void srm_save(int force) {
    uint8_t* mem = retro_get_memory_data(RETRO_MEMORY_SAVE_RAM);
    if (!mem || !srm_size || !srm_copy) return;
    if (!force && memcmp(mem, srm_copy, srm_size) == 0) return;
    if (memcmp(mem, srm_copy, srm_size) == 0) return;
    // Beside it first, then in its place: a full card or a switch-off while
    // writing leaves the save there was.
    char tmp[sizeof srm_path + 8];
    snprintf(tmp, sizeof tmp, "%s.tmp", srm_path);
    FILE* f = fopen(tmp, "wb");
    int ok = f != NULL;
    if (f) {
        ok = fwrite(mem, 1, srm_size, f) == srm_size && fflush(f) == 0 && fsync(fileno(f)) == 0;
        if (fclose(f) != 0) ok = 0;
    }
    if (!ok || rename(tmp, srm_path) != 0) {
        unlink(tmp);
        printf("game: save NOT written (card full?)\n");
        return;
    }
    memcpy(srm_copy, mem, srm_size);
    printf("game: save written\n");
}

// ---- main -----------------------------------------------------------------

int main(int argc, char** argv) {
    if (argc < 2) { printf("usage: %s ROM\n", argv[0]); return 1; }
    const char* rom = argv[1];
    pio_init(argv[0]);
    // Saves next to the ROM.
    snprintf(save_dir, sizeof save_dir, "%s", rom);
    char* slash = strrchr(save_dir, '/');
    if (slash) *slash = 0; else strcpy(save_dir, ".");
    snprintf(srm_path, sizeof srm_path, "%s", rom);
    char* dot = strrchr(srm_path, '.');
    if (dot && (!slash || dot > srm_path + (slash - save_dir))) *dot = 0;
    strncat(srm_path, ".srm", sizeof srm_path - strlen(srm_path) - 1);

    retro_set_environment(env_cb);
    retro_set_video_refresh(video_cb);
    retro_set_audio_sample(audio_cb);
    retro_set_audio_sample_batch(audio_batch_cb);
    retro_set_input_poll(input_poll_cb);
    retro_set_input_state(input_state_cb);
    retro_init();

    struct retro_system_info si;
    memset(&si, 0, sizeof si);
    retro_get_system_info(&si);
    struct retro_game_info gi;
    memset(&gi, 0, sizeof gi);
    gi.path = rom;
    void* data = NULL;
    const size_t rl = strlen(rom);
    if (rl > 4 && !strcasecmp(rom + rl - 4, ".zip")) {
        // A zipped ROM: the first .nes/.gb/.gbc in it, unpacked into memory.
        mz_zip_archive zip;
        memset(&zip, 0, sizeof zip);
        if (!mz_zip_reader_init_file(&zip, rom, 0)) { printf("game: %s: not a zip I can read\n", rom); return 1; }
        const mz_uint n = mz_zip_reader_get_num_files(&zip);
        for (mz_uint i = 0; i < n && !data; i++) {
            char name[512];
            mz_zip_reader_get_filename(&zip, i, name, sizeof name);
            const size_t l = strlen(name);
            const int ok = (l > 4 && !strcasecmp(name + l - 4, ".nes")) || (l > 3 && !strcasecmp(name + l - 3, ".gb")) ||
                           (l > 4 && !strcasecmp(name + l - 4, ".gbc"));
            if (!ok) continue;
            size_t size = 0;
            data = mz_zip_reader_extract_to_heap(&zip, i, &size, 0);
            if (data) { gi.data = data; gi.size = size; printf("game: %s from the zip (%zu bytes)\n", name, size); }
        }
        mz_zip_reader_end(&zip);
        if (!data) { printf("game: %s: no ROM in it\n", rom); return 1; }
    } else if (!si.need_fullpath) {
        FILE* f = fopen(rom, "rb");
        if (!f) { printf("game: cannot open %s\n", rom); return 1; }
        fseek(f, 0, SEEK_END);
        const long len = ftell(f);
        fseek(f, 0, SEEK_SET);
        if (len <= 0 || len > 16 * 1024 * 1024) { fclose(f); printf("game: %s: bad size\n", rom); return 1; }
        data = malloc((size_t)len);
        if (fread(data, 1, (size_t)len, f) != (size_t)len) { fclose(f); return 1; }
        fclose(f);
        gi.data = data;
        gi.size = (size_t)len;
    }
    if (!retro_load_game(&gi)) { printf("game: %s %s could not load %s\n", si.library_name, si.library_version, rom); return 1; }
    struct retro_system_av_info av;
    memset(&av, 0, sizeof av);
    retro_get_system_av_info(&av);
    core_rate = av.timing.sample_rate > 1000 ? av.timing.sample_rate : 44100.0;
    if (av.geometry.aspect_ratio > 0.1f) aspect = av.geometry.aspect_ratio;
    else aspect = (float)av.geometry.base_width / (float)av.geometry.base_height;
    const double fps = av.timing.fps > 1 ? av.timing.fps : 60.0;
    printf("game: %s %s, %s, %.2f fps, %.0f Hz\n", si.library_name, si.library_version, rom, fps, core_rate);
    (void)rom_kind;
    srm_load();

    const uint64_t frame_us = (uint64_t)(1000000.0 / fps);
    uint64_t next = pio_now_us();
    uint64_t last_save = next;
    for (;;) {
        if (!pio_poll()) break;   // the VRX ends the game
        retro_run();
        // Paced by the clock, nudged by the sound: a full buffer slows the
        // game down a little, an empty one speeds it up.
        const int q = pio_audio_queued();
        uint64_t step = frame_us;
        if (q > PIO_RATE / 8) step += frame_us / 50;
        else if (q < PIO_RATE / 40) step -= frame_us / 50;
        next += step;
        const uint64_t now = pio_now_us();
        if (next + 100000 < now) next = now;   // far behind: do not race to catch up
        pio_sleep_until(next);
        if (now - last_save > 30000000ull) { srm_save(0); last_save = now; }
    }
    srm_save(1);
    retro_unload_game();
    retro_deinit();
    printf("game: ended\n");
    return 0;
}
