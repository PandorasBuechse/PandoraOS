// PandoraOS 1.11: the trick counter's scoring for the online highscore server
// - tools/highscore/build_wasm.sh builds this (with motion/trick_core.cpp and
// replay.cpp) to score.wasm: no libraries, whole numbers only, so it scores a
// flight exactly as the VRX did. The server copies the flight file's readings
// to in_ptr(), calls run(), and reads out_ptr() (replay.hpp).
#include "tools/highscore/replay.hpp"

extern "C" {
// What the compiler may call for copies and clearing (no C library here).
void* memset(void* d, int c, unsigned long n) { unsigned char* p = (unsigned char*)d; while (n--) *p++ = (unsigned char)c; return d; }
void* memcpy(void* d, const void* s, unsigned long n) { unsigned char* p = (unsigned char*)d; const unsigned char* q = (const unsigned char*)s; while (n--) *p++ = *q++; return d; }
void* memmove(void* d, const void* s, unsigned long n) {
    unsigned char* p = (unsigned char*)d; const unsigned char* q = (const unsigned char*)s;
    if (p < q) while (n--) *p++ = *q++; else { p += n; q += n; while (n--) *--p = *--q; }
    return d;
}
}

namespace {
constexpr unsigned kInCap = 16u << 20;
unsigned char g_in[kInCap];
int32_t g_out[tcore::kOutHead + tcore::kOutPer * tcore::kMaxTricks];
tcore::State g_state;
}

#define EXPORT(n) extern "C" __attribute__((export_name(n)))
EXPORT("in_ptr") unsigned char* in_ptr() { return g_in; }
EXPORT("in_cap") unsigned in_cap() { return kInCap; }
EXPORT("out_ptr") int32_t* out_ptr() { return g_out; }
EXPORT("out_cap") int32_t out_cap() { return (int32_t)(sizeof g_out / sizeof g_out[0]); }
EXPORT("run") int32_t run(unsigned len, unsigned n_events) {
    if (len > kInCap) return tcore::kErrShort;
    return tcore::replay(g_in, len, n_events, &g_state, g_out, out_cap());
}
EXPORT("kinds") int32_t kinds() { return tcore::kKinds; }
EXPORT("kind_name") const char* kind_name(int32_t k) { return tcore::kind_name(k); }
EXPORT("kind_points") int32_t kind_points(int32_t k) { return tcore::kind_points(k); }
EXPORT("scoring") int32_t scoring() { return tcore::kScoring; }
