// PandoraOS 1.11: a flight file's readings scored again (replay.hpp).
#include "tools/highscore/replay.hpp"

namespace tcore {

namespace {
int32_t rd32(const uint8_t* p) { return (int32_t)((uint32_t)p[0] | ((uint32_t)p[1] << 8) | ((uint32_t)p[2] << 16) | ((uint32_t)p[3] << 24)); }
int16_t rd16(const uint8_t* p) { return (int16_t)(uint16_t)((uint32_t)p[0] | ((uint32_t)p[1] << 8)); }
}  // namespace

int32_t replay(const uint8_t* ev, uint32_t len, uint32_t n_events, State* s, int32_t* out, int32_t out_cap) {
    for (int32_t i = 0; i < kOutHead && i < out_cap; i++) out[i] = 0;
    if (out_cap < kOutHead) return kErrSpace;
    reset(s);
    uint32_t pos = 0;
    int64_t t = 0, t_arm = 0, t_disarm = 0, t_first = -1, t_last = 0;
    bool armed_seen = false, disarmed = false, crash = false;
    int32_t samples = 0;
    for (uint32_t i = 0; i < n_events; i++) {
        if (pos + 5 > len) { out[0] = kErrShort; return kErrShort; }
        const uint8_t k = ev[pos];
        t += rd32(ev + pos + 1);
        pos += 5;
        if (disarmed) { out[0] = kErrAfter; return kErrAfter; }
        if (k == 'A') {
            if (armed_seen) { out[0] = kErrKind; return kErrKind; }
            armed_seen = true; t_arm = t;
            arm(s, t);
        } else if (k == 'D') {
            if (!armed_seen) { out[0] = kErrNoArm; return kErrNoArm; }
            crash = disarm(s, t);
            disarmed = true; t_disarm = t;
        } else if (k == 'S') {
            if (pos + 8 > len) { out[0] = kErrShort; return kErrShort; }
            if (!armed_seen) { out[0] = kErrNoArm; return kErrNoArm; }
            sample(s, t, rd16(ev + pos), rd16(ev + pos + 2), rd16(ev + pos + 4), rd16(ev + pos + 6));
            pos += 8;
            samples++;
            if (t_first < 0) t_first = t;
            t_last = t;
        } else {
            out[0] = kErrKind; return kErrKind;
        }
    }
    if (!disarmed) { out[0] = kErrNoDisarm; return kErrNoDisarm; }
    if (pos != len) { out[0] = kErrShort; return kErrShort; }
    int64_t at = 0;
    const int32_t best = best_minute(s, &at);
    out[1] = s->ntricks;
    out[2] = best;
    out[3] = best ? (int32_t)((at - t_arm) / 1000) : 0;
    out[4] = total(s);
    out[5] = combo_max(s);
    out[6] = kinds_landed(s);
    out[7] = crash ? 1 : 0;
    out[8] = (int32_t)((t_disarm - t_arm) / 1000);
    out[9] = samples;
    out[10] = t_first < 0 ? 0 : (int32_t)((t_first - t_arm) / 1000);
    out[11] = (int32_t)((t_last - t_arm) / 1000);
    for (int32_t i = 0; i < s->ntricks; i++) {
        int32_t* o = out + kOutHead + kOutPer * i;
        if (kOutHead + kOutPer * (i + 1) > out_cap) { out[0] = kErrSpace; return kErrSpace; }
        const Trick& tr = s->tricks[i];
        o[0] = (int32_t)((tr.t0 - t_arm) / 1000);
        o[1] = (int32_t)((tr.t1 - t_arm) / 1000);
        o[2] = tr.kind; o[3] = tr.points; o[4] = tr.combo; o[5] = tr.rep; o[6] = tr.base;
    }
    return 0;
}

}  // namespace tcore
