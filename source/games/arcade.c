// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2026 PandorasBuechse
// PandoraOS Arcade: five small games for the VRX, in PandoraOS colours.
//   blocks    falling blocks: lines that fill up go
//   snake     the snake that grows
//   bricks    a paddle, a ball and a wall of bricks
//   paddle    table tennis against the VRX
//   dronerun  a little drone hops over crates and gaps
// pandora-arcade GAME. 320 x 240, 60 frames a second, sound at 48 kHz.
// Keys: the pad's (pandora_io.h). GPL v2 or later.
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "pandora_io.h"

#define W 320
#define H 240
static uint32_t px[W * H];

// ---- colours (PandoraOS NEON) ---------------------------------------------
#define C_BG     0x0a0614
#define C_PANEL  0x1a1030
#define C_CYAN   0x19f5d3
#define C_PINK   0xff2bd6
#define C_VIOLET 0x8b5cf6
#define C_YELLOW 0xffd23f
#define C_QUIET  0xa99fd0
#define C_WHITE  0xedffff
#define C_RED    0xff4d4d
#define C_GREEN  0x5cff7a
#define C_ORANGE 0xff9a3c
#define C_BLUE   0x3c8cff

static uint32_t dim(uint32_t c, int pct) {
    const uint32_t r = ((c >> 16) & 255) * pct / 100, g = ((c >> 8) & 255) * pct / 100, b = (c & 255) * pct / 100;
    return r << 16 | g << 8 | b;
}

// ---- drawing ------------------------------------------------------------------
static void clear(uint32_t c) { for (int i = 0; i < W * H; i++) px[i] = c; }

static void rect(int x, int y, int w, int h, uint32_t c) {
    if (x < 0) { w += x; x = 0; }
    if (y < 0) { h += y; y = 0; }
    if (x + w > W) w = W - x;
    if (y + h > H) h = H - y;
    for (int j = 0; j < h; j++) {
        uint32_t* p = px + (y + j) * W + x;
        for (int i = 0; i < w; i++) p[i] = c;
    }
}

static void frame(int x, int y, int w, int h, uint32_t c) {
    rect(x, y, w, 1, c); rect(x, y + h - 1, w, 1, c);
    rect(x, y, 1, h, c); rect(x + w - 1, y, 1, h, c);
}

// A cell with a light top edge and a dark bottom edge.
static void cell(int x, int y, int s, uint32_t c) {
    rect(x, y, s, s, dim(c, 70));
    rect(x + 1, y + 1, s - 2, s - 2, c);
    rect(x + 1, y + 1, s - 2, 1, dim(c, 100) | 0x404040);
    rect(x + 1, y + s - 2, s - 2, 1, dim(c, 55));
}

static void disc(int cx, int cy, int r, uint32_t c) {
    for (int y = -r; y <= r; y++)
        for (int x = -r; x <= r; x++)
            if (x * x + y * y <= r * r + r) {
                const int X = cx + x, Y = cy + y;
                if (X >= 0 && X < W && Y >= 0 && Y < H) px[Y * W + X] = c;
            }
}

// 5 x 7 letters, a row a byte (bit 4 left).
static const struct { char c; unsigned char r[7]; } kFont[] = {
    {'A',{14,17,17,31,17,17,17}}, {'B',{30,17,17,30,17,17,30}}, {'C',{14,17,16,16,16,17,14}},
    {'D',{30,17,17,17,17,17,30}}, {'E',{31,16,16,30,16,16,31}}, {'F',{31,16,16,30,16,16,16}},
    {'G',{14,17,16,23,17,17,15}}, {'H',{17,17,17,31,17,17,17}}, {'I',{14,4,4,4,4,4,14}},
    {'J',{7,2,2,2,2,18,12}},      {'K',{17,18,20,24,20,18,17}}, {'L',{16,16,16,16,16,16,31}},
    {'M',{17,27,21,21,17,17,17}}, {'N',{17,17,25,21,19,17,17}}, {'O',{14,17,17,17,17,17,14}},
    {'P',{30,17,17,30,16,16,16}}, {'Q',{14,17,17,17,21,18,13}}, {'R',{30,17,17,30,20,18,17}},
    {'S',{15,16,16,14,1,1,30}},   {'T',{31,4,4,4,4,4,4}},       {'U',{17,17,17,17,17,17,14}},
    {'V',{17,17,17,17,17,10,4}},  {'W',{17,17,17,21,21,21,10}}, {'X',{17,17,10,4,10,17,17}},
    {'Y',{17,17,10,4,4,4,4}},     {'Z',{31,1,2,4,8,16,31}},
    {'0',{14,17,19,21,25,17,14}}, {'1',{4,12,4,4,4,4,14}},      {'2',{14,17,1,2,4,8,31}},
    {'3',{31,2,4,2,1,17,14}},     {'4',{2,6,10,18,31,2,2}},     {'5',{31,16,30,1,1,17,14}},
    {'6',{6,8,16,30,17,17,14}},   {'7',{31,1,2,4,8,8,8}},       {'8',{14,17,17,14,17,17,14}},
    {'9',{14,17,17,15,1,2,12}},   {':',{0,12,12,0,12,12,0}},    {'-',{0,0,0,31,0,0,0}},
    {'.',{0,0,0,0,0,12,12}},      {'!',{4,4,4,4,4,0,4}},        {'/',{1,1,2,4,8,16,16}},
    {'>',{8,4,2,1,2,4,8}},        {'<',{2,4,8,16,8,4,2}},       {'+',{0,4,4,31,4,4,0}},
    {'?',{14,17,1,2,4,0,4}},      {'\'',{4,4,8,0,0,0,0}},       {'%',{24,25,2,4,8,19,3}},
};

static const unsigned char* glyph(char c) {
    if (c >= 'a' && c <= 'z') c -= 32;
    for (size_t i = 0; i < sizeof kFont / sizeof kFont[0]; i++)
        if (kFont[i].c == c) return kFont[i].r;
    return NULL;
}

static int text_w(const char* s, int sc) { return (int)strlen(s) * 6 * sc - sc; }

static void text(int x, int y, const char* s, int sc, uint32_t c) {
    for (; *s; s++, x += 6 * sc) {
        const unsigned char* g = glyph(*s);
        if (!g) continue;
        for (int r = 0; r < 7; r++)
            for (int b = 0; b < 5; b++)
                if (g[r] & (16 >> b)) rect(x + b * sc, y + r * sc, sc, sc, c);
    }
}

static void textc(int y, const char* s, int sc, uint32_t c) { text((W - text_w(s, sc)) / 2, y, s, sc, c); }

static void textf(int x, int y, int sc, uint32_t c, const char* fmt, int v) {
    char b[48];
    snprintf(b, sizeof b, fmt, v);
    text(x, y, b, sc, c);
}

// ---- keys -------------------------------------------------------------------
static int hold[256];
static void keys_frame(void) {
    static const int ks[] = { PIO_UP, PIO_DOWN, PIO_LEFT, PIO_RIGHT, PIO_A, PIO_B, PIO_START, PIO_SELECT, PIO_ESC };
    for (size_t i = 0; i < sizeof ks / sizeof ks[0]; i++) hold[ks[i]] = pio_held(ks[i]) ? hold[ks[i]] + 1 : 0;
}
static int held(int k) { return hold[k] > 0 || pio_pressed(k); }
static int hit(int k) { return pio_pressed(k) || hold[k] == 1; }
// Pressed, then again every few frames while held.
static int rep(int k, int first, int every) {
    if (hit(k)) return 1;
    return hold[k] > first && (hold[k] - first) % every == 0;
}
static int go(void) { return hit(PIO_A) || hit(PIO_START); }

// ---- sound --------------------------------------------------------------------
typedef struct { float f, df, t, vol, phase; int noise, on; } Voice;
static Voice vo[6];
static uint32_t rng_state = 12345;
static uint32_t rnd(void) { rng_state = rng_state * 1664525u + 1013904223u; return rng_state >> 8; }
static int rndn(int n) { return (int)(rnd() % (uint32_t)n); }

// A tone of `hz` for `ms`, sliding to `to` Hz; noise for hits and crashes.
static void beep(float hz, float to, int ms, float vol, int noise) {
    int k = 0;
    for (int i = 0; i < 6; i++) if (!vo[i].on) { k = i; break; } else if (vo[i].t < vo[k].t) k = i;
    Voice* v = &vo[k];
    v->f = hz; v->t = ms / 1000.0f; v->df = (to - hz) / v->t; v->vol = vol; v->noise = noise; v->on = 1; v->phase = 0;
}

static void sound_frame(int frames) {
    static int16_t out[1600 * 2];
    if (frames > 1600) frames = 1600;
    const float dt = 1.0f / PIO_RATE;
    for (int i = 0; i < frames; i++) {
        float s = 0;
        for (int k = 0; k < 6; k++) {
            Voice* v = &vo[k];
            if (!v->on) continue;
            float env = v->t < 0.03f ? v->t / 0.03f : 1.0f;
            if (v->noise) {
                v->phase += v->f * dt;
                static float held_n = 0;
                if (v->phase >= 1) { v->phase -= 1; held_n = (rnd() & 1) ? 1.f : -1.f; }
                s += held_n * v->vol * env;
            } else {
                v->phase += v->f * dt;
                if (v->phase >= 1) v->phase -= 1;
                s += (v->phase < 0.5f ? 1.f : -1.f) * v->vol * env;
            }
            v->f += v->df * dt;
            if (v->f < 20) v->f = 20;
            v->t -= dt;
            if (v->t <= 0) v->on = 0;
        }
        int x = (int)(s * 7000);
        if (x > 32767) x = 32767;
        if (x < -32768) x = -32768;
        out[2 * i] = out[2 * i + 1] = (int16_t)x;
    }
    pio_audio(out, frames);
}

// ---- high scores --------------------------------------------------------------
static const char* game_name;
static int best;
static void best_load(void) {
    best = 0;
    FILE* f = fopen("arcade-scores.txt", "r");
    if (!f) return;
    char n[32]; int v;
    while (fscanf(f, "%31s %d", n, &v) == 2) if (!strcmp(n, game_name)) best = v;
    fclose(f);
}
static void best_save(int score) {
    if (score <= best) return;
    best = score;
    char names[16][32]; int vals[16]; int n = 0, found = 0;
    FILE* f = fopen("arcade-scores.txt", "r");
    if (f) { while (n < 16 && fscanf(f, "%31s %d", names[n], &vals[n]) == 2) n++; fclose(f); }
    for (int i = 0; i < n; i++) if (!strcmp(names[i], game_name)) { vals[i] = score; found = 1; }
    if (!found && n < 16) { snprintf(names[n], 32, "%s", game_name); vals[n] = score; n++; }
    f = fopen("arcade-scores.txt", "w");
    if (!f) return;
    for (int i = 0; i < n; i++) fprintf(f, "%s %d\n", names[i], vals[i]);
    fclose(f);
}

// ---- the frame around every game ----------------------------------------------
enum { TITLE, PLAY, PAUSE, OVER };
static int state = TITLE, score = 0, tick = 0;

static void backdrop(void) {
    clear(C_BG);
    for (int y = 0; y < H; y += 4) rect(0, y, W, 1, 0x0c0818);   // scan lines
}

static void title_screen(const char* name, const char* how1, const char* how2) {
    backdrop();
    textc(40, "PANDORA ARCADE", 1, C_QUIET);
    textc(64, name, 4, C_CYAN);
    rect((W - text_w(name, 4)) / 2, 100, text_w(name, 4), 2, C_PINK);
    textc(124, how1, 1, C_WHITE);
    textc(138, how2, 1, C_WHITE);
    if ((tick / 30) % 2 == 0) textc(176, "A OR START: PLAY", 2, C_PINK);
    char b[32];
    snprintf(b, sizeof b, "BEST %d", best);
    textc(212, b, 1, C_YELLOW);
}

static void over_screen(void) {
    rect(60, 80, 200, 80, C_PANEL);
    frame(60, 80, 200, 80, C_PINK);
    textc(92, "GAME OVER", 3, C_PINK);
    char b[40];
    snprintf(b, sizeof b, "SCORE %d   BEST %d", score, best);
    textc(124, b, 1, C_WHITE);
    if ((tick / 30) % 2 == 0) textc(142, "A: AGAIN", 1, C_CYAN);
}

static void pause_screen(void) {
    rect(100, 100, 120, 40, C_PANEL);
    frame(100, 100, 120, 40, C_CYAN);
    textc(108, "PAUSE", 2, C_CYAN);
    textc(126, "START: ON", 1, C_QUIET);
}

// ==== BLOCKS =====================================================================
#define BW 10
#define BH 20
#define CS 10
static uint8_t board[BH][BW];
static const uint16_t kShapes[7][4] = {   // 4 x 4 bitmaps, four turns
    {0x0F00, 0x2222, 0x00F0, 0x4444}, {0x8E00, 0x6440, 0x0E20, 0x44C0}, {0x2E00, 0x4460, 0x0E80, 0xC440},
    {0x6600, 0x6600, 0x6600, 0x6600}, {0x6C00, 0x4620, 0x06C0, 0x8C40}, {0x4E00, 0x4640, 0x0E40, 0x4C40},
    {0xC600, 0x2640, 0x0C60, 0x4C80},
};
static const uint32_t kShapeCol[7] = { C_CYAN, C_BLUE, C_ORANGE, C_YELLOW, C_GREEN, C_VIOLET, C_PINK };
static int bp, br, bx, by, bnext, blines, blevel, bfall, block_delay, bflash;
static int bag[7], bag_n;

static int next_piece(void) {
    if (bag_n == 0) {
        for (int i = 0; i < 7; i++) bag[i] = i;
        for (int i = 6; i > 0; i--) { int j = rndn(i + 1), t = bag[i]; bag[i] = bag[j]; bag[j] = t; }
        bag_n = 7;
    }
    return bag[--bag_n];
}
static int fits(int p, int r, int x, int y) {
    const uint16_t s = kShapes[p][r & 3];
    for (int i = 0; i < 16; i++) {
        if (!(s & (0x8000 >> i))) continue;
        const int cx = x + i % 4, cy = y + i / 4;
        if (cx < 0 || cx >= BW || cy >= BH) return 0;
        if (cy >= 0 && board[cy][cx]) return 0;
    }
    return 1;
}
static void blocks_spawn(void) {
    bp = bnext; bnext = next_piece(); br = 0; bx = 3; by = -1; bfall = 0; block_delay = 0;
    if (!fits(bp, br, bx, by)) { state = OVER; best_save(score); beep(220, 60, 600, 0.5f, 0); }
}
static void blocks_init(void) {
    memset(board, 0, sizeof board);
    bag_n = 0; bnext = next_piece(); blines = 0; blevel = 0; score = 0; bflash = 0;
    blocks_spawn();
}
static void blocks_lock(void) {
    const uint16_t s = kShapes[bp][br & 3];
    for (int i = 0; i < 16; i++)
        if (s & (0x8000 >> i)) {
            const int cx = bx + i % 4, cy = by + i / 4;
            if (cy >= 0) board[cy][cx] = (uint8_t)(bp + 1);
        }
    int n = 0;
    for (int y = BH - 1; y >= 0; y--) {
        int full = 1;
        for (int x = 0; x < BW; x++) if (!board[y][x]) full = 0;
        if (full) {
            for (int yy = y; yy > 0; yy--) memcpy(board[yy], board[yy - 1], BW);
            memset(board[0], 0, BW);
            n++; y++;
        }
    }
    static const int kPts[5] = { 0, 100, 300, 500, 800 };
    if (n) {
        score += kPts[n] * (blevel + 1); blines += n; blevel = blines / 10; bflash = 8;
        beep(523, 1046, 120 + 60 * n, 0.35f, 0);
    } else {
        beep(110, 80, 40, 0.3f, 1);
    }
    blocks_spawn();
}
static void blocks_update(void) {
    if (rep(PIO_LEFT, 10, 3) && fits(bp, br, bx - 1, by)) { bx--; beep(880, 880, 15, 0.1f, 0); }
    if (rep(PIO_RIGHT, 10, 3) && fits(bp, br, bx + 1, by)) { bx++; beep(880, 880, 15, 0.1f, 0); }
    if (hit(PIO_A) || hit(PIO_B)) {
        const int nr = br + (hit(PIO_A) ? 1 : 3);
        static const int kicks[] = { 0, -1, 1, -2, 2 };
        for (int k = 0; k < 5; k++)
            if (fits(bp, nr, bx + kicks[k], by)) { br = nr & 3; bx += kicks[k]; beep(660, 990, 40, 0.15f, 0); break; }
    }
    if (hit(PIO_UP)) {   // hard drop
        int d = 0;
        while (fits(bp, br, bx, by + 1)) { by++; d++; }
        score += 2 * d;
        blocks_lock();
        return;
    }
    const int speed = blevel < 15 ? 48 - blevel * 3 : 3;
    const int step = held(PIO_DOWN) ? 2 : speed;
    if (++bfall >= step) {
        bfall = 0;
        if (fits(bp, br, bx, by + 1)) { by++; if (held(PIO_DOWN)) score += 1; block_delay = 0; }
        else if (++block_delay >= 2) blocks_lock();
    }
}
static void blocks_draw(void) {
    backdrop();
    const int ox = 110, oy = 20;
    rect(ox - 2, oy - 2, BW * CS + 4, BH * CS + 4, bflash ? C_WHITE : C_VIOLET);
    rect(ox, oy, BW * CS, BH * CS, 0x07040f);
    if (bflash) bflash--;
    for (int y = 0; y < BH; y++)
        for (int x = 0; x < BW; x++)
            if (board[y][x]) cell(ox + x * CS, oy + y * CS, CS, kShapeCol[board[y][x] - 1]);
    if (state == PLAY || state == PAUSE) {
        int gy = by;
        while (fits(bp, br, bx, gy + 1)) gy++;
        const uint16_t s = kShapes[bp][br & 3];
        for (int i = 0; i < 16; i++)
            if (s & (0x8000 >> i)) {
                const int cx = bx + i % 4;
                if (gy + i / 4 >= 0) frame(ox + cx * CS, oy + (gy + i / 4) * CS, CS, CS, dim(kShapeCol[bp], 50));
                if (by + i / 4 >= 0) cell(ox + cx * CS, oy + (by + i / 4) * CS, CS, kShapeCol[bp]);
            }
    }
    text(16, 24, "SCORE", 1, C_QUIET); textf(16, 36, 2, C_WHITE, "%d", score);
    text(16, 70, "LINES", 1, C_QUIET); textf(16, 82, 2, C_WHITE, "%d", blines);
    text(16, 116, "LEVEL", 1, C_QUIET); textf(16, 128, 2, C_WHITE, "%d", blevel + 1);
    text(16, 162, "BEST", 1, C_QUIET); textf(16, 174, 1, C_YELLOW, "%d", best);
    text(230, 24, "NEXT", 1, C_QUIET);
    rect(228, 36, 48, 36, 0x07040f);
    const uint16_t s = kShapes[bnext][0];
    for (int i = 0; i < 16; i++)
        if (s & (0x8000 >> i)) cell(232 + (i % 4) * CS, 40 + (i / 4) * CS, CS, kShapeCol[bnext]);
    text(222, 190, "A/B TURN", 1, C_QUIET);
    text(222, 202, "UP DROP", 1, C_QUIET);
}

// ==== SNAKE ======================================================================
#define SC 8
#define SW 40
#define SH 27
static int sx[SW * SH], sy[SW * SH], slen, sdir, sq[2], sqn, sfood_x, sfood_y, sspeed, sstep, sgrow, sbonus;
static void snake_food(void) {
    for (;;) {
        sfood_x = rndn(SW); sfood_y = rndn(SH);
        int ok = 1;
        for (int i = 0; i < slen; i++) if (sx[i] == sfood_x && sy[i] == sfood_y) ok = 0;
        if (ok) return;
    }
}
static void snake_init(void) {
    slen = 4; sdir = 1; sqn = 0; sspeed = 8; sstep = 0; sgrow = 0; score = 0; sbonus = 0;
    for (int i = 0; i < slen; i++) { sx[i] = 10 - i; sy[i] = SH / 2; }
    snake_food();
}
static void snake_update(void) {
    static const int dx[4] = { 0, 1, 0, -1 }, dy[4] = { -1, 0, 1, 0 };
    const int want = hit(PIO_UP) ? 0 : hit(PIO_RIGHT) ? 1 : hit(PIO_DOWN) ? 2 : hit(PIO_LEFT) ? 3 : -1;
    if (want >= 0 && sqn < 2) {
        const int last = sqn ? sq[sqn - 1] : sdir;
        if (want != last && (want + 2) % 4 != last) sq[sqn++] = want;
    }
    if (++sstep < sspeed) return;
    sstep = 0;
    if (sqn) { sdir = sq[0]; sq[0] = sq[1]; sqn--; }
    const int nx = sx[0] + dx[sdir], ny = sy[0] + dy[sdir];
    int dead = nx < 0 || nx >= SW || ny < 0 || ny >= SH;
    for (int i = 0; i < slen - 1 && !dead; i++) if (sx[i] == nx && sy[i] == ny) dead = 1;
    if (dead) { state = OVER; best_save(score); beep(300, 60, 700, 0.5f, 1); return; }
    if (sgrow) { slen++; sgrow--; }
    for (int i = slen - 1; i > 0; i--) { sx[i] = sx[i - 1]; sy[i] = sy[i - 1]; }
    sx[0] = nx; sy[0] = ny;
    if (nx == sfood_x && ny == sfood_y) {
        score += 10 + sbonus; sgrow += 3; sbonus++;
        if (sspeed > 3 && sbonus % 5 == 0) sspeed--;
        beep(700, 1400, 70, 0.3f, 0);
        snake_food();
    }
}
static void snake_draw(void) {
    backdrop();
    const int oy = 16;
    frame(0, oy - 1, W, SH * SC + 2, C_VIOLET);
    textf(4, 4, 1, C_WHITE, "SCORE %d", score);
    textf(240, 4, 1, C_YELLOW, "BEST %d", best);
    const int pulse = (tick / 8) % 2;
    rect(sfood_x * SC + 1 - pulse, oy + sfood_y * SC + 1 - pulse, SC - 2 + 2 * pulse, SC - 2 + 2 * pulse, C_PINK);
    for (int i = slen - 1; i >= 0; i--)
        rect(sx[i] * SC, oy + sy[i] * SC, SC - 1, SC - 1, i == 0 ? C_WHITE : (i % 2 ? C_CYAN : dim(C_CYAN, 80)));
}

// ==== BRICKS =====================================================================
#define KC 10
#define KR 6
static int bricks[KR][KC], krow_pts[KR] = { 60, 50, 40, 30, 20, 10 };
static float pxp, ballx, bally, bvx, bvy, bspeed;
static int lives, stuck, klevel;
static const uint32_t kRowCol[KR] = { C_PINK, C_ORANGE, C_YELLOW, C_GREEN, C_CYAN, C_VIOLET };
static void bricks_wall(void) {
    for (int r = 0; r < KR; r++)
        for (int c = 0; c < KC; c++) bricks[r][c] = (klevel % 2 && (r + c) % 5 == 0) ? 2 : 1;
}
static void bricks_init(void) {
    score = 0; lives = 3; klevel = 0; pxp = 140; stuck = 1; bspeed = 2.6f;
    bricks_wall();
}
static void bricks_update(void) {
    const float pw = 40;
    if (held(PIO_LEFT)) pxp -= 4.5f;
    if (held(PIO_RIGHT)) pxp += 4.5f;
    if (pxp < 0) pxp = 0;
    if (pxp > W - pw) pxp = W - pw;
    if (stuck) {
        ballx = pxp + pw / 2; bally = 216;
        if (go()) { stuck = 0; bvx = bspeed * 0.6f; bvy = -bspeed; beep(440, 880, 60, 0.2f, 0); }
        return;
    }
    for (int sub = 0; sub < 2; sub++) {
        ballx += bvx / 2; bally += bvy / 2;
        if (ballx < 3) { ballx = 3; bvx = -bvx; beep(300, 300, 20, 0.15f, 0); }
        if (ballx > W - 3) { ballx = W - 3; bvx = -bvx; beep(300, 300, 20, 0.15f, 0); }
        if (bally < 19) { bally = 19; bvy = -bvy; beep(300, 300, 20, 0.15f, 0); }
        if (bvy > 0 && bally >= 218 && bally <= 224 && ballx >= pxp - 3 && ballx <= pxp + pw + 3) {
            const float hitp = (ballx - (pxp + pw / 2)) / (pw / 2);   // -1 .. 1
            const float sp = sqrtf(bvx * bvx + bvy * bvy);
            bvx = sp * 0.85f * hitp; bvy = -sqrtf(sp * sp - bvx * bvx);
            bally = 217;
            beep(520, 520, 30, 0.2f, 0);
        }
        // bricks: 30 x 10, from y 30
        const int c = (int)((ballx - 10) / 30), r = (int)((bally - 30) / 12);
        if (r >= 0 && r < KR && c >= 0 && c < KC && bricks[r][c]) {
            if (--bricks[r][c] == 0) score += krow_pts[r] * (klevel + 1);
            bvy = -bvy;
            beep(800 - r * 80, 600 - r * 60, 50, 0.25f, 0);
            int left = 0;
            for (int rr = 0; rr < KR; rr++) for (int cc = 0; cc < KC; cc++) left += bricks[rr][cc] > 0;
            if (!left) {
                klevel++; bspeed += 0.4f; stuck = 1; bricks_wall();
                beep(523, 1568, 400, 0.3f, 0);
                return;
            }
        }
        if (bally > H + 4) {
            if (--lives <= 0) { state = OVER; best_save(score); beep(200, 50, 800, 0.5f, 0); }
            else { stuck = 1; beep(300, 100, 300, 0.4f, 0); }
            return;
        }
    }
}
static void bricks_draw(void) {
    backdrop();
    textf(4, 4, 1, C_WHITE, "SCORE %d", score);
    textf(136, 4, 1, C_QUIET, "LEVEL %d", klevel + 1);
    for (int i = 0; i < lives; i++) rect(280 + i * 12, 5, 8, 5, C_CYAN);
    rect(0, 15, W, 1, C_VIOLET);
    for (int r = 0; r < KR; r++)
        for (int c = 0; c < KC; c++)
            if (bricks[r][c]) {
                const int x = 10 + c * 30, y = 30 + r * 12;
                rect(x + 1, y + 1, 28, 10, bricks[r][c] > 1 ? C_WHITE : dim(kRowCol[r], 75));
                rect(x + 1, y + 1, 28, 3, kRowCol[r]);
            }
    rect((int)pxp, 220, 40, 6, C_CYAN);
    rect((int)pxp + 4, 220, 32, 2, C_WHITE);
    disc((int)ballx, (int)bally, 3, C_WHITE);
    if (stuck && state == PLAY) textc(150, "A: LAUNCH", 1, C_PINK);
}

// ==== PADDLE =====================================================================
static float p1, p2, qx, qy, qvx, qvy;
static int s1, s2, serve_wait;
static void paddle_serve(int dir) {
    qx = W / 2; qy = H / 2; qvx = 3.0f * dir; qvy = (rndn(200) - 100) / 60.0f; serve_wait = 50;
}
static void paddle_init(void) { p1 = p2 = H / 2 - 20; s1 = s2 = 0; score = 0; paddle_serve(rndn(2) ? 1 : -1); }
static void paddle_update(void) {
    const float ph = 40;
    if (held(PIO_UP)) p1 -= 4.2f;
    if (held(PIO_DOWN)) p1 += 4.2f;
    if (p1 < 14) p1 = 14;
    if (p1 > H - ph) p1 = H - ph;
    // The VRX: follows the ball, a little slower than you, and late.
    const float target = (qvx > 0 ? qy : H / 2) - ph / 2;
    const float cpu_speed = 2.6f + s1 * 0.15f;
    if (p2 < target - 2) p2 += cpu_speed; else if (p2 > target + 2) p2 -= cpu_speed;
    if (p2 < 14) p2 = 14;
    if (p2 > H - ph) p2 = H - ph;
    if (serve_wait > 0) { serve_wait--; return; }
    qx += qvx; qy += qvy;
    if (qy < 17) { qy = 17; qvy = -qvy; beep(400, 400, 20, 0.15f, 0); }
    if (qy > H - 3) { qy = H - 3; qvy = -qvy; beep(400, 400, 20, 0.15f, 0); }
    if (qvx < 0 && qx <= 18 && qx >= 10 && qy >= p1 - 3 && qy <= p1 + ph + 3) {
        const float h = (qy - (p1 + ph / 2)) / (ph / 2);
        qvx = -qvx * 1.05f; if (qvx > 7) qvx = 7; qvy = h * 4.0f; qx = 18;
        beep(600, 600, 30, 0.25f, 0);
    }
    if (qvx > 0 && qx >= W - 18 && qx <= W - 10 && qy >= p2 - 3 && qy <= p2 + ph + 3) {
        const float h = (qy - (p2 + ph / 2)) / (ph / 2);
        qvx = -qvx * 1.05f; if (qvx < -7) qvx = -7; qvy = h * 4.0f; qx = W - 18;
        beep(500, 500, 30, 0.25f, 0);
    }
    if (qx < -6) { s2++; beep(250, 120, 300, 0.4f, 0); paddle_serve(1); }
    if (qx > W + 6) { s1++; score = s1 * 100; beep(700, 1400, 200, 0.4f, 0); paddle_serve(-1); }
    if (s1 >= 7 || s2 >= 7) {
        score = s1 * 100 + (s1 >= 7 ? 500 - s2 * 50 : 0);
        state = OVER; best_save(score);
        beep(s1 >= 7 ? 523 : 300, s1 >= 7 ? 1568 : 80, 700, 0.4f, 0);
    }
}
static void paddle_draw(void) {
    backdrop();
    for (int y = 18; y < H; y += 12) rect(W / 2 - 1, y, 2, 6, C_VIOLET);
    rect(0, 15, W, 1, C_VIOLET);
    textf(W / 2 - 50, 24, 3, C_CYAN, "%d", s1);
    textf(W / 2 + 34, 24, 3, C_PINK, "%d", s2);
    text(4, 4, "YOU", 1, C_CYAN);
    text(W - 28, 4, "VRX", 1, C_PINK);
    textf(130, 4, 1, C_YELLOW, "TO 7", 0);
    rect(10, (int)p1, 6, 40, C_CYAN);
    rect(W - 16, (int)p2, 6, 40, C_PINK);
    if (serve_wait == 0 || (tick / 6) % 2) rect((int)qx - 3, (int)qy - 3, 6, 6, C_WHITE);
}

// ==== DRONE RUN ==================================================================
// The ground is a list of columns 8 px wide: its height (0 = a gap), a crate
// on it or a battery above it.
#define GC 8
#define GN 64
static int gh[GN], gcrate[GN], gbat[GN];
static float cam, dy_, dvy, dspeed;
static int gfirst, dist, d_on_ground, coyote, dbats;
static int gap_left, flat_left, height;
static void run_column(int i, int idx) {
    // Gaps and crates get more frequent the farther you are.
    const int hard = dist / 400 > 8 ? 8 : dist / 400;
    gcrate[i] = 0; gbat[i] = 0;
    if (idx < 30) { gh[i] = 190; return; }
    if (gap_left > 0) { gh[i] = 0; gap_left--; if (!gap_left) flat_left = 6; return; }
    if (flat_left > 0) flat_left--;
    else {
        const int r = rndn(100);
        if (r < 12 + hard * 2) { gap_left = 3 + rndn(2 + hard / 3); gh[i] = 0; return; }
        if (r < 30 + hard * 3) { gcrate[i] = 1; flat_left = 5; }
        else if (r < 40) { height += rndn(2) ? 16 : -16; if (height < 150) height = 150; if (height > 206) height = 206; flat_left = 4; }
    }
    if (!gcrate[i] && rndn(12) == 0) gbat[i] = 1;
    gh[i] = height;
}
static void run_init(void) {
    cam = 0; gfirst = 0; dist = 0; score = 0; dy_ = 150; dvy = 0; dspeed = 2.2f; d_on_ground = 0; coyote = 0; dbats = 0;
    gap_left = 0; flat_left = 6; height = 190;
    for (int i = 0; i < GN; i++) run_column(i, i);
}
static int col_at(float wx) { const int c = (int)floorf(wx / GC); return c; }
static int ground_y(float wx) {   // the top under world x: ground or crate, 999 for a gap
    const int c = col_at(wx);
    if (c < gfirst || c >= gfirst + GN) return 999;
    const int i = c % GN;
    if (!gh[i]) return 999;
    return gh[i] - (gcrate[i] ? 14 : 0);
}
static void run_update(void) {
    // Faster with right, slower with left; it never stops.
    float sp = dspeed + (held(PIO_RIGHT) ? 1.2f : 0) - (held(PIO_LEFT) ? 0.9f : 0);
    cam += sp;
    dist = (int)(cam / 8);
    dspeed = 2.2f + dist / 1500.0f;
    if (dspeed > 4.5f) dspeed = 4.5f;
    while (col_at(cam) - 2 > gfirst) {   // a new column at the far end
        gfirst++;
        run_column((gfirst + GN - 1) % GN, gfirst + GN - 1);
    }
    const float x = cam + 60;   // the drone's left edge, world
    // A crate's side ahead at the drone's height: crash.
    const int ahead = col_at(x + 14);
    if (ahead >= gfirst && ahead < gfirst + GN) {
        const int i = ahead % GN;
        if (gh[i] && gcrate[i] && dy_ + 10 > gh[i] - 14 + 2 && dy_ < gh[i]) {
            state = OVER; best_save(score); beep(400, 60, 600, 0.5f, 1); return;
        }
    }
    const int floor_y = ground_y(x + 2) < ground_y(x + 12) ? ground_y(x + 2) : ground_y(x + 12);
    if (d_on_ground) coyote = 6; else if (coyote) coyote--;
    if (hit(PIO_A) && (d_on_ground || coyote)) { dvy = -6.4f; d_on_ground = 0; coyote = 0; beep(400, 900, 90, 0.25f, 0); }
    dvy += held(PIO_A) && dvy < 0 ? 0.24f : 0.5f;   // hold A to jump higher
    if (dvy > 8) dvy = 8;
    dy_ += dvy;
    d_on_ground = 0;
    if (floor_y != 999 && dy_ + 10 >= floor_y && dy_ + 10 - dvy <= floor_y + 4) {
        dy_ = (float)(floor_y - 10); dvy = 0; d_on_ground = 1;
    }
    if (dy_ > H + 20) { state = OVER; best_save(score); beep(500, 50, 800, 0.5f, 0); return; }
    // Batteries.
    for (int c = col_at(x); c <= col_at(x + 14); c++) {
        if (c < gfirst || c >= gfirst + GN) continue;
        const int i = c % GN;
        if (gbat[i] && dy_ < gh[i] - 20 && dy_ + 10 > gh[i] - 44) {
            gbat[i] = 0; dbats++; beep(988, 1976, 80, 0.3f, 0);
        }
    }
    score = dist + dbats * 50;
}
static void run_draw(void) {
    backdrop();
    // Far hills, slow.
    for (int x = 0; x < W; x++) {
        const int hgt = 40 + (int)(18 * sinf((x + cam * 0.2f) * 0.02f) + 10 * sinf((x + cam * 0.2f) * 0.051f));
        rect(x, 200 - hgt, 1, hgt, 0x140c26);
    }
    for (int c = gfirst; c < gfirst + GN; c++) {
        const int i = c % GN;
        const int sx = (int)(c * GC - cam);
        if (sx < -GC || sx > W) continue;
        if (gh[i]) {
            rect(sx, gh[i], GC, H - gh[i], 0x2a1450);
            rect(sx, gh[i], GC, 2, C_VIOLET);
            if (gcrate[i]) { rect(sx, gh[i] - 14, GC, 14, dim(C_PINK, 70)); frame(sx, gh[i] - 14, GC, 14, C_PINK); }
            if (gbat[i]) {
                const int by_ = gh[i] - 34 + (int)(3 * sinf((tick + c * 7) * 0.15f));
                rect(sx + 1, by_, 6, 10, C_GREEN); rect(sx + 3, by_ - 2, 2, 2, C_GREEN); rect(sx + 2, by_ + 2, 4, 3, C_BG);
            }
        }
    }
    // The drone: a body, four props spinning.
    const int x = 60, y = (int)dy_;
    rect(x + 3, y + 4, 8, 5, C_CYAN);
    rect(x + 5, y + 5, 4, 2, C_WHITE);
    rect(x + 1, y + 3, 12, 1, C_QUIET);
    const int spin = (tick / 2) % 2;
    rect(x - 2 + spin, y + 1, 5 - 2 * spin, 2, C_PINK);
    rect(x + 11 + spin, y + 1, 5 - 2 * spin, 2, C_PINK);
    if (!d_on_ground && dvy < 0) rect(x + 5, y + 10, 4, 2, C_ORANGE);
    textf(4, 4, 1, C_WHITE, "SCORE %d", score);
    textf(124, 4, 1, C_QUIET, "%d M", dist);
    textf(240, 4, 1, C_YELLOW, "BEST %d", best);
}

// ==== main =======================================================================
typedef struct {
    const char* id; const char* title; const char* how1; const char* how2;
    void (*init)(void); void (*update)(void); void (*draw)(void);
} Game;
static const Game kGames[] = {
    { "blocks", "BLOCKS", "LEFT/RIGHT MOVE   DOWN FASTER   UP DROP", "A / B TURN", blocks_init, blocks_update, blocks_draw },
    { "snake", "SNAKE", "THE ARROWS STEER", "EAT, GROW, DON'T BITE YOURSELF", snake_init, snake_update, snake_draw },
    { "bricks", "BRICKS", "LEFT/RIGHT MOVE THE PADDLE", "A LAUNCHES THE BALL", bricks_init, bricks_update, bricks_draw },
    { "paddle", "PADDLE", "UP/DOWN MOVE YOUR PADDLE", "FIRST TO 7 AGAINST THE VRX", paddle_init, paddle_update, paddle_draw },
    { "dronerun", "DRONE RUN", "A JUMPS - HOLD IT FOR HIGHER", "RIGHT FASTER, LEFT SLOWER", run_init, run_update, run_draw },
};

int main(int argc, char** argv) {
    const Game* g = &kGames[0];
    if (argc > 1)
        for (size_t i = 0; i < sizeof kGames / sizeof kGames[0]; i++)
            if (!strcmp(argv[1], kGames[i].id)) g = &kGames[i];
    game_name = g->id;
    pio_init("pandora-arcade");
    rng_state = (uint32_t)pio_now_us();
    best_load();
    state = TITLE;
    g->init();
    const uint64_t frame_us = 16667;
    uint64_t next = pio_now_us();
    for (;;) {
        if (!pio_poll()) break;
        keys_frame();
        tick++;
        switch (state) {
        case TITLE:
            if (go()) { g->init(); state = PLAY; beep(523, 1046, 150, 0.3f, 0); }
            break;
        case PLAY:
            if (hit(PIO_START) || hit(PIO_ESC)) { state = PAUSE; beep(440, 220, 80, 0.2f, 0); break; }
            g->update();
            break;
        case PAUSE:
            if (hit(PIO_START) || hit(PIO_A) || hit(PIO_ESC)) state = PLAY;
            break;
        case OVER:
            if (hit(PIO_A) || hit(PIO_START)) { g->init(); state = PLAY; beep(523, 1046, 150, 0.3f, 0); }
            break;
        }
        if (state == TITLE) title_screen(g->title, g->how1, g->how2);
        else {
            g->draw();
            if (state == PAUSE) pause_screen();
            if (state == OVER) over_screen();
        }
        pio_present(px, W, H, W, 4, 3);
        // About 800 samples a frame; a little more or less keeps the buffer at ~50 ms.
        const int q = pio_audio_queued();
        sound_frame(q < PIO_RATE / 30 ? 900 : q > PIO_RATE / 12 ? 700 : 800);
        next += frame_us;
        const uint64_t now = pio_now_us();
        if (next + 100000 < now) next = now;
        pio_sleep_until(next);
    }
    printf("pandora-arcade: ended\n");
    return 0;
}
