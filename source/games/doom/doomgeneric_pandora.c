// PandoraOS Doom: doomgeneric on the Ascent VRX Pro.
//
// Doom runs as a child process of kestrel-gnd, so whatever it does (its own
// exit(), an I_Error, a crash) never takes the VRX down with it.
//   picture  320 x 200 BGRA into a shared file (PANDORA_DOOM_FB); a byte on
//            fd 3 for every frame, so the HUD draws it at once
//   keys     pairs of bytes on stdin: 1/0 (down/up), then the Doom key
//   sound    effects and OPL music (chocolate-doom's player on Nuked OPL3),
//            mixed here at 48 kHz and played on the HDMI audio (tinyalsa)
// GPL v2, like Doom.
#include "doomgeneric.h"
#include "doomkeys.h"
#include "i_sound.h"
#include "i_system.h"
#include "m_misc.h"
#include "w_wad.h"
#include "z_zone.h"
#include "deh_str.h"
#include "sounds.h"

#include <ctype.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <time.h>
#include <unistd.h>

#include <tinyalsa/pcm.h>

void OPL_Pandora_Mix(int16_t *out, unsigned int frames, float gain);

// ---- picture ------------------------------------------------------------------

typedef struct {
    uint32_t magic;   // 'PDOO'
    uint32_t w, h;
    volatile uint32_t seq;
    uint32_t aspect_w, aspect_h, max_w, max_h;
    uint32_t pixels[];
} SharedFrame;

static SharedFrame *fb = NULL;

void DG_Init(void);

static void open_fb(void)
{
    const char *path = getenv("PANDORA_DOOM_FB");
    if (!path) return;
    const size_t size = sizeof(SharedFrame) + DOOMGENERIC_RESX * DOOMGENERIC_RESY * 4;
    int fd = open(path, O_RDWR);
    if (fd < 0) { perror("doom: frame file"); return; }
    void *p = mmap(NULL, size, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
    close(fd);
    if (p == MAP_FAILED) { perror("doom: mmap"); return; }
    fb = (SharedFrame *) p;
}

void DG_DrawFrame(void)
{
    if (!fb) return;
    // Doom draws as often as it is asked; its world moves 35 times a second,
    // and the HUD needs no more than that.
    static uint32_t last = 0;
    const uint32_t now = DG_GetTicksMs();
    if (last && now - last < 14) return;
    last = now;
    const uint32_t *src = (const uint32_t *) DG_ScreenBuffer;
    const int n = DOOMGENERIC_RESX * DOOMGENERIC_RESY;
    for (int i = 0; i < n; i++) fb->pixels[i] = src[i] | 0xff000000u;
    fb->w = DOOMGENERIC_RESX; fb->h = DOOMGENERIC_RESY;
    fb->aspect_w = 4; fb->aspect_h = 3;   // Doom's 320 x 200 was made for a 4:3 screen
    __sync_synchronize();
    fb->seq++;
    static const char b = 'f';
    if (write(3, &b, 1) < 0) { /* the HUD is busy: it takes the next one */ }
}

// ---- keys ---------------------------------------------------------------------

static unsigned char key_q[256][2];
static unsigned int key_head = 0, key_tail = 0;

static void read_keys(void)
{
    unsigned char buf[64];
    static unsigned char half[2];
    static int have_half = 0;
    for (;;) {
        ssize_t n = read(0, buf, sizeof buf);
        if (n <= 0) {
            if (n == 0) {
                // The VRX ends Doom: as its own Quit does, settings saved.
                printf("doom: the VRX closed the key pipe, quitting\n");
                I_Quit();
            }
            return;
        }
        for (ssize_t i = 0; i < n; i++) {
            half[have_half++] = buf[i];
            if (have_half == 2) {
                have_half = 0;
                if (((key_head + 1) & 255) == key_tail) continue;   // full: drop
                key_q[key_head][0] = half[0];
                key_q[key_head][1] = half[1];
                key_head = (key_head + 1) & 255;
            }
        }
    }
}

int DG_GetKey(int *pressed, unsigned char *key)
{
    read_keys();
    if (key_tail == key_head) return 0;
    *pressed = key_q[key_tail][0];
    *key = key_q[key_tail][1];
    key_tail = (key_tail + 1) & 255;
    return 1;
}

// ---- time ---------------------------------------------------------------------

uint32_t DG_GetTicksMs(void)
{
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (uint32_t) (ts.tv_sec * 1000ull + ts.tv_nsec / 1000000);
}

void DG_SleepMs(uint32_t ms) { usleep(ms * 1000); }
void DG_SetWindowTitle(const char *title) { (void) title; }

// ---- sound --------------------------------------------------------------------

#define RATE      48000
#define PERIOD    480            // 10 ms
#define CHANNELS  16

typedef struct {
    const uint8_t *data;   // unsigned 8 bit, mono
    uint32_t len;          // samples
    uint32_t step;         // source samples per output sample, 16.16
    uint64_t pos;          // 48.16: a sound can be longer than 65535 samples (Freedoom's DSBRSSIT)
    float gl, gr;
    int active;
    int sfx_id;
} Voice;

static Voice voices[CHANNELS];
static pthread_mutex_t voice_mu = PTHREAD_MUTEX_INITIALIZER;
static boolean use_prefix = true;
static float music_gain = 0.0f;
static int sound_ok = 0;

static int hdmi_card(void)
{
    FILE *f = fopen("/proc/asound/cards", "r");
    if (!f) return -1;
    char line[256];
    int found = -1;
    while (found < 0 && fgets(line, sizeof line, f)) {
        int n = -1;
        if (sscanf(line, " %d [", &n) != 1 || n < 0) continue;
        for (char *p = line; *p; ++p) *p = (char) tolower((unsigned char) *p);
        if (strstr(line, "hdmi")) found = n;
    }
    fclose(f);
    return found;
}

static void mix_voices(int16_t *out, int frames)
{
    pthread_mutex_lock(&voice_mu);
    for (int c = 0; c < CHANNELS; c++) {
        Voice *v = &voices[c];
        if (!v->active) continue;
        for (int i = 0; i < frames; i++) {
            const uint64_t idx = v->pos >> 16;
            if (idx >= v->len) { v->active = 0; break; }
            const float s = ((int) v->data[idx] - 128) * 256.0f * 0.75f;
            int l = out[2 * i] + (int) (s * v->gl);
            int r = out[2 * i + 1] + (int) (s * v->gr);
            out[2 * i] = (int16_t) (l > 32767 ? 32767 : l < -32768 ? -32768 : l);
            out[2 * i + 1] = (int16_t) (r > 32767 ? 32767 : r < -32768 ? -32768 : r);
            v->pos += v->step;
        }
    }
    pthread_mutex_unlock(&voice_mu);
}

static struct pcm *open_hdmi(void)
{
    static int said = 0;   // why there is no sound: once
    struct pcm *pcm = NULL;
    const int card = hdmi_card();
    if (card >= 0) {
        struct pcm_config cfg;
        memset(&cfg, 0, sizeof cfg);
        cfg.channels = 2;
        cfg.rate = RATE;
        cfg.format = PCM_FORMAT_S16_LE;
        cfg.period_size = PERIOD;
        cfg.period_count = 4;
        pcm = pcm_open((unsigned) card, 0, PCM_OUT, &cfg);
        if (!pcm || !pcm_is_ready(pcm)) {
            if (!said) printf("doom: HDMI sound card %d not ready: %s - trying again\n", card, pcm ? pcm_get_error(pcm) : "?");
            said = 1;
            if (pcm) pcm_close(pcm);
            pcm = NULL;
        } else {
            printf("doom: sound on HDMI card %d, 48 kHz\n", card);
            sound_ok = 1;
            said = 0;
        }
    } else {
        if (!said) printf("doom: no HDMI sound card - no sound\n");
        said = 1;
    }
    return pcm;
}

// Runs from the start, sound card or not: the music's timers run on the
// samples this thread asks for, and Doom's music start waits for them.
static void *sound_thread(void *arg)
{
    (void) arg;
    int16_t buf[PERIOD * 2];
    struct pcm *pcm = open_hdmi();
    uint64_t next = 0;
    int waited = 0;   // periods without a card
    for (;;) {
        // Taken (a voice prompt holds it for 1.5 s) or gone: again each second.
        if (!pcm && ++waited >= RATE / PERIOD) { waited = 0; pcm = open_hdmi(); }
        memset(buf, 0, sizeof buf);
        mix_voices(buf, PERIOD);
        OPL_Pandora_Mix(buf, PERIOD, music_gain);
        if (pcm) {
            if (pcm_writei(pcm, buf, PERIOD) < 0) {
                // tinyalsa has already tried again after an underrun: the card
                // is gone. On without it, at the clock's pace.
                printf("doom: HDMI sound write failed: %s\n", pcm_get_error(pcm));
                pcm_close(pcm);
                pcm = NULL;
                next = 0;
                waited = 0;
            }
        } else {
            // No card: keep the music's clock going in real time. For tests
            // the mix can go to a file (raw, 48 kHz, stereo, 16 bit).
            static FILE *dump = NULL;
            static int dump_tried = 0;
            if (!dump_tried) { dump_tried = 1; const char *p = getenv("PANDORA_DOOM_PCM"); if (p) dump = fopen(p, "wb"); }
            if (dump) fwrite(buf, 4, PERIOD, dump);
            struct timespec ts;
            clock_gettime(CLOCK_MONOTONIC, &ts);
            const uint64_t now = ts.tv_sec * 1000000ull + ts.tv_nsec / 1000;
            if (!next) next = now;
            next += 10000;
            if (next > now) usleep((useconds_t) (next - now));
        }
    }
    return NULL;
}

static void GetSfxLumpName(sfxinfo_t *sfx, char *buf, size_t len)
{
    if (sfx->link != NULL) sfx = sfx->link;
    if (use_prefix) M_snprintf(buf, len, "ds%s", DEH_String(sfx->name));
    else M_StringCopy(buf, DEH_String(sfx->name), len);
}

static boolean Snd_Init(boolean use_sfx_prefix)
{
    use_prefix = use_sfx_prefix;
    return true;
}

static void Snd_Shutdown(void) {}

static int Snd_GetSfxLumpNum(sfxinfo_t *sfx)
{
    char name[9];
    GetSfxLumpName(sfx, name, sizeof name);
    return W_GetNumForName(name);
}

static void Snd_Update(void) {}

static void set_gain(Voice *v, int vol, int sep)
{
    // As Doom's SDL code pans: sep 0 left .. 254 right, vol 0..127.
    float l = (float) ((254 - sep) * vol) / 127.0f / 254.0f;
    float r = (float) (sep * vol) / 127.0f / 254.0f;
    v->gl = l * 1.4f > 1.0f ? 1.0f : l * 1.4f;
    v->gr = r * 1.4f > 1.0f ? 1.0f : r * 1.4f;
}

static void Snd_UpdateParams(int ch, int vol, int sep)
{
    if (ch < 0 || ch >= CHANNELS) return;
    pthread_mutex_lock(&voice_mu);
    set_gain(&voices[ch], vol, sep);
    pthread_mutex_unlock(&voice_mu);
}

static int Snd_Start(sfxinfo_t *sfxinfo, int ch, int vol, int sep)
{
    if (ch < 0 || ch >= CHANNELS) return -1;
    const int lump = sfxinfo->lumpnum;
    if (lump < 0) return -1;
    const uint8_t *data = W_CacheLumpNum(lump, PU_STATIC);
    const unsigned int lumplen = W_LumpLength(lump);
    // DMX: 3, 0, the rate (16 bits), the length (32 bits); DMX skips 16
    // bytes at either end of the samples.
    if (lumplen < 8 || data[0] != 0x03 || data[1] != 0x00) return -1;
    const unsigned int rate = (data[3] << 8) | data[2];
    unsigned int length = (data[7] << 24) | (data[6] << 16) | (data[5] << 8) | data[4];
    if (length > lumplen - 8 || length <= 48 || rate == 0) return -1;
    Voice v;
    memset(&v, 0, sizeof v);
    v.data = data + 8 + 16;
    v.len = length - 32;
    v.step = (uint32_t) (((uint64_t) rate << 16) / RATE);
    v.pos = 0;
    v.active = 1;
    set_gain(&v, vol, sep);
    pthread_mutex_lock(&voice_mu);
    voices[ch] = v;
    pthread_mutex_unlock(&voice_mu);
    return ch;
}

static void Snd_Stop(int ch)
{
    if (ch < 0 || ch >= CHANNELS) return;
    pthread_mutex_lock(&voice_mu);
    voices[ch].active = 0;
    pthread_mutex_unlock(&voice_mu);
}

static boolean Snd_IsPlaying(int ch)
{
    if (ch < 0 || ch >= CHANNELS) return false;
    pthread_mutex_lock(&voice_mu);
    const int a = voices[ch].active;
    pthread_mutex_unlock(&voice_mu);
    return a ? true : false;
}

static void Snd_Cache(sfxinfo_t *sounds, int n)
{
    // Lump numbers only: the sounds load when first played (from the SD card,
    // a few kilobytes each).
    for (int i = 0; i < n; i++) {
        char name[9];
        GetSfxLumpName(&sounds[i], name, sizeof name);
        sounds[i].lumpnum = W_CheckNumForName(name);
    }
}

static snddevice_t snd_devices[] = { SNDDEVICE_SB, SNDDEVICE_PAS, SNDDEVICE_GUS,
                                     SNDDEVICE_WAVEBLASTER, SNDDEVICE_SOUNDCANVAS, SNDDEVICE_AWE32 };

sound_module_t DG_sound_module = {
    snd_devices, arrlen(snd_devices),
    Snd_Init, Snd_Shutdown, Snd_GetSfxLumpNum, Snd_Update, Snd_UpdateParams,
    Snd_Start, Snd_Stop, Snd_IsPlaying, Snd_Cache,
};

// The OPL player's own volume handling sets the chip's levels; this is only
// the share of the mix the music gets.
void Pandora_SetMusicGain(float g) { music_gain = g; }

// ---- start --------------------------------------------------------------------

void DG_Init(void)
{
    open_fb();
    fcntl(0, F_SETFL, fcntl(0, F_GETFL) | O_NONBLOCK);
    fcntl(3, F_SETFL, fcntl(3, F_GETFL) | O_NONBLOCK);
    music_gain = 3.0f;
    pthread_t t;
    pthread_create(&t, NULL, sound_thread, NULL);
    printf("doom: PandoraOS backend up (%dx%d)\n", DOOMGENERIC_RESX, DOOMGENERIC_RESY);
}

int main(int argc, char **argv)
{
    setvbuf(stdout, NULL, _IOLBF, 0);
    doomgeneric_Create(argc, argv);
    for (;;) doomgeneric_Tick();
    return 0;
}

// ---- music --------------------------------------------------------------------
// chocolate-doom's OPL player (i_oplmusic.c) under doomgeneric's name for it.

extern music_module_t music_opl_module;

static boolean Mus_Init(void) { return music_opl_module.Init(); }
static void Mus_Shutdown(void) { music_opl_module.Shutdown(); }
static void Mus_SetVolume(int v) { music_opl_module.SetMusicVolume(v); }
static void Mus_Pause(void) { music_opl_module.PauseMusic(); }
static void Mus_Resume(void) { music_opl_module.ResumeMusic(); }
static void *Mus_Register(void *d, int len) { return music_opl_module.RegisterSong(d, len); }
static void Mus_Unregister(void *h) { music_opl_module.UnRegisterSong(h); }
static void Mus_Play(void *h, boolean loop) { music_opl_module.PlaySong(h, loop); }
static void Mus_Stop(void) { music_opl_module.StopSong(); }
static boolean Mus_IsPlaying(void) { return music_opl_module.MusicIsPlaying(); }
static void Mus_Poll(void) { if (music_opl_module.Poll) music_opl_module.Poll(); }

music_module_t DG_music_module = {
    NULL, 0,
    Mus_Init, Mus_Shutdown, Mus_SetVolume, Mus_Pause, Mus_Resume,
    Mus_Register, Mus_Unregister, Mus_Play, Mus_Stop, Mus_IsPlaying, Mus_Poll,
};

// i_sound.c binds these for its SDL sound code.
int use_libsamplerate = 0;
float libsamplerate_scale = 0.65f;

void *I_Realloc(void *ptr, size_t size)
{
    void *p = realloc(ptr, size);
    if (size != 0 && p == NULL) { printf("doom: out of memory (%zu bytes)\n", size); exit(1); }
    return p;
}
