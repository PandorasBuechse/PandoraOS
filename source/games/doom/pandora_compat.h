// PandoraOS Doom: what chocolate-doom's newer OPL music code expects from
// headers doomgeneric's older copy does not have.
#pragma once
#ifndef PACKED_STRUCT
#define PACKED_STRUCT(...) struct __VA_ARGS__ __attribute__((packed))
#endif
typedef enum { opl_doom1_1_666, opl_doom2_1_666, opl_doom_1_9 } opl_driver_ver_t;
void I_SetOPLDriverVer(opl_driver_ver_t ver);
extern char *snd_dmxoption;
#include <stdio.h>
#include <stdlib.h>
#define SDL_SwapBE32(x) __builtin_bswap32(x)
#define SDL_SwapBE16(x) __builtin_bswap16(x)
#define M_fopen fopen
#define M_remove remove
void *I_Realloc(void *ptr, size_t size);
