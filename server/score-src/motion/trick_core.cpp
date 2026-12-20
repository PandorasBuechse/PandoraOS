// PandoraOS 1.11: the trick counter's scoring (motion/trick_core.hpp).
// Freestanding: no library calls, whole numbers only.
#include "motion/trick_core.hpp"

namespace tcore {

namespace {
constexpr int64_t D = 10000000;                      // 1 deg in the angles' unit (1e-7 deg)
constexpr int32_t kStartPR = 3200, kStartYaw = 4500; // tenths of a deg/s: a turn starts
constexpr int32_t kQuiet = 1600, kQuietYaw = 2240;   // under them ...
constexpr int64_t kQuietUs = 120000;                 // ... this long: the turn has ended
constexpr int64_t kMaxTurnUs = 3000000;              // longer: tumbling, no trick
constexpr int32_t kSegRate = 2500;                   // a reading counts for its axis's piece
constexpr int32_t kBadRate = 21000;                  // over the gyro's 2000 deg/s: damaged on the way
constexpr int32_t kCrashCg = 700;                    // 7 g
constexpr int64_t kCrashWindowUs = 800000;           // a disarm this soon after: a crash
constexpr int64_t kComboUs = 2500000;
constexpr int64_t kGapUs = 300000;                   // a gap: what was under way cannot be judged
constexpr int64_t kDtMaxUs = 80000;                  // two readings late at most (~28 a second)
constexpr int64_t kDtFirstUs = 40000;                // the first reading's share of a turn

struct Kind { const char* name; int32_t points; };
const Kind kKindsTab[kKinds] = {
    {"FRONT FLIP", 100}, {"BACK FLIP", 120}, {"ROLL", 100}, {"DOUBLE FLIP", 250}, {"DOUBLE ROLL", 220},
    {"TRIPLE FLIP", 450}, {"TRIPLE ROLL", 400}, {"POWER LOOP", 200}, {"SPLIT-S", 80}, {"MATTY FLIP", 90},
    {"YAW SPIN", 80}, {"DOUBLE YAW SPIN", 180}, {"TORNADO", 300}, {"CORKSCREW", 300},
    {"JUICY FLIP", 400}, {"RUBIK'S CUBE", 500},
};
enum : int32_t { kFrontFlip = 0, kBackFlip, kRoll, kDoubleFlip, kDoubleRoll, kTripleFlip, kTripleRoll, kPowerLoop,
                 kSplitS, kMattyFlip, kYawSpin, kDoubleYawSpin, kTornado, kCorkscrew, kJuicyFlip, kRubiksCube };

inline int64_t iabs(int64_t v) { return v < 0 ? -v : v; }
inline int32_t iabs32(int32_t v) { return v < 0 ? -v : v; }
inline int64_t imax(int64_t a, int64_t b) { return a > b ? a : b; }
inline int64_t imin(int64_t a, int64_t b) { return a < b ? a : b; }

bool str_eq(const char* a, const char* b) {
    while (*a && *a == *b) { a++; b++; }
    return *a == *b;
}

void commit(State* s, const Trick& t) {
    s->pending = false;
    if (s->ntricks < kMaxTricks) s->tricks[s->ntricks++] = t;
}

void report(State* s, int32_t outcome, int32_t kind, int64_t dur, int32_t pieces) {
    TurnReport& r = s->report;
    r.seq++;
    r.outcome = outcome; r.kind = kind;
    for (int i = 0; i < 3; i++) r.ang[i] = s->ang[i];
    r.dur_us = dur; r.dtmax_us = s->turn_dtmax; r.gap_us = 0;
    r.pieces = pieces; r.readings = s->turn_n; r.wmax = s->turn_wmax; r.acc_max_cg = s->acc_max;
    r.points = 0; r.combo = 0;
}

void classify(State* s, int64_t t0, int64_t t1) {
    const int64_t p = iabs(s->ang[0]), y = iabs(s->ang[1]), r = iabs(s->ang[2]);
    const int64_t dur = t1 - t0;
    // The pieces of at least 110 deg, neighbours about the same axis joined.
    int32_t ax[kMaxSegs];
    int64_t an[kMaxSegs];
    int32_t n = 0;
    for (int32_t i = 0; i < s->nsegs; i++) {
        if (iabs(s->seg_ang[i]) < 110 * D) continue;
        if (n && ax[n - 1] == s->seg_axis[i]) an[n - 1] += s->seg_ang[i];
        else { ax[n] = s->seg_axis[i]; an[n] = s->seg_ang[i]; n++; }
    }
    int32_t halves = 0;
    for (int32_t i = 0; i < n; i++) if (iabs(an[i]) >= 120 * D && iabs(an[i]) <= 260 * D) halves++;
    int32_t kind = -1;
    if (n >= 3 && halves >= 3 && dur <= 1800000) kind = kRubiksCube;
    else if (p >= 290 * D && y >= 130 * D && r < 150 * D) kind = kJuicyFlip;
    else if (p >= 290 * D && r >= 290 * D) kind = kCorkscrew;
    else if (n == 2 && iabs(an[0]) >= 150 * D && iabs(an[0]) <= 230 * D && iabs(an[1]) >= 150 * D && iabs(an[1]) <= 230 * D)
        kind = ax[0] == 2 ? kSplitS : kMattyFlip;
    else if (p >= 290 * D) {
        const int64_t k = (p + 70 * D) / (360 * D);
        if (k == 1 && dur >= 500000 && p < 6500 * imax(dur, 10000)) kind = kPowerLoop;   // slow: a loop, not a flip
        else if (k == 1) kind = s->ang[0] < 0 ? kFrontFlip : kBackFlip;
        else if (k == 2) kind = kDoubleFlip;
        else kind = kTripleFlip;
    } else if (r >= 290 * D) {
        const int64_t k = (r + 70 * D) / (360 * D);
        kind = k == 1 ? kRoll : k == 2 ? kDoubleRoll : kTripleRoll;
    } else if (y >= 330 * D && p < 120 * D && r < 120 * D) {
        const int64_t k = (y + 60 * D) / (360 * D);
        kind = k >= 3 ? kTornado : k == 2 ? kDoubleYawSpin : kYawSpin;
    }
    if (kind >= 0 && imax(p, imax(r, y)) > 20000 * imax(dur, 50000)) {   // faster than the gyro measures
        report(s, kOutTooFast, kind, dur, n);
        return;
    }
    if (kind < 0) { report(s, kOutNoTrick, -1, dur, n); return; }
    int32_t base = kKindsTab[kind].points;
    if (kind == kRubiksCube && n > 4) base += 100 * (n - 4);
    if (kind == kTripleFlip || kind == kTripleRoll) {
        const int64_t k = (imax(p, r) + 70 * D) / (360 * D) - 3;
        base += 200 * (int32_t)imin(2, imax(0, k));
    }
    // In a row: within 2.5 s of the one before.
    const int32_t combo = s->have_trick_end && t0 - s->last_trick_end <= kComboUs ? s->combo + 1 : 1;
    if (s->pending) commit(s, s->pend);   // the one before: no crash came, it counts
    // The same kind in the minute before: 100, 75, 50, then 25 %.
    int32_t rep = 0;
    for (int32_t i = 0; i < s->ntricks; i++)
        if (s->tricks[i].kind == kind && t1 - s->tricks[i].t1 < kMinuteUs) rep++;
    const int32_t dq = 4 - (rep < 3 ? rep : 3);
    const int32_t mq = 3 + combo < 8 ? 3 + combo : 8;
    Trick t;
    t.t0 = t0; t.t1 = t1; t.kind = kind; t.base = base; t.rep = rep; t.combo = combo;
    t.points = (base * dq * mq + 8) / 16;
    s->pend = t;
    s->pending = true;
    s->pend_commit = t1 + kCrashWindowUs;
    s->combo = combo;
    s->have_trick_end = true;
    s->last_trick_end = t1;
    report(s, kOutTrick, kind, dur, n);
    s->report.points = t.points; s->report.combo = combo;
}

void end_turn(State* s, int64_t t) {
    s->in_turn = false;
    const int64_t t1 = s->quiet ? s->quiet_since : t;
    if (s->acc_max > kCrashCg) report(s, kOutCrash, -1, t1 - s->turn_t0, 0);
    else classify(s, s->turn_t0, t1);
    s->nsegs = 0;
}
}  // namespace

void reset(State* s) {
    s->armed = false;
    s->have_last = false; s->last_t = 0;
    s->in_turn = false; s->quiet = false; s->nsegs = 0;
    s->pending = false; s->have_trick_end = false; s->combo = 0;
    s->ntricks = 0; s->taken = 0;
}

void arm(State* s, int64_t t) {
    (void)t;
    if (s->armed) return;
    const int32_t seq = s->report.seq;
    reset(s);
    s->report.seq = seq;
    s->armed = true;
}

bool disarm(State* s, int64_t t) {
    if (!s->armed) return false;
    bool crash = false;
    if (s->pending && t < s->pend_commit) crash = true;   // the trick that just ended: a crash
    else if (s->pending) commit(s, s->pend);
    s->pending = false;
    s->in_turn = false;
    s->armed = false;
    return crash;
}

void sample(State* s, int64_t t, int16_t w0, int16_t w1, int16_t w2, int16_t acc_cg) {
    if (!s->armed) return;
    const int32_t w[3] = {w0, w1, w2};
    if (iabs32(w[0]) > kBadRate || iabs32(w[1]) > kBadRate || iabs32(w[2]) > kBadRate) return;
    int64_t dt = s->have_last && t > s->last_t ? t - s->last_t : 0;
    s->have_last = true;
    s->last_t = t;
    if (dt > kGapUs) {
        if (s->in_turn) {
            s->in_turn = false; s->nsegs = 0;
            report(s, kOutGap, -1, t - s->turn_t0, 0);
            s->report.gap_us = dt;
        }
        dt = 0;
    }
    if (dt > kDtMaxUs) dt = kDtMaxUs;
    const int32_t pr = iabs32(w[0]) > iabs32(w[2]) ? iabs32(w[0]) : iabs32(w[2]);
    if (!s->in_turn) {
        if (pr < kStartPR && iabs32(w[1]) < kStartYaw) return;
        s->in_turn = true;
        s->turn_t0 = t;
        s->quiet = false; s->quiet_since = 0;
        s->ang[0] = s->ang[1] = s->ang[2] = 0;
        s->acc_max = 0;
        s->nsegs = 0;
        s->turn_n = 0; s->turn_wmax = 0; s->turn_dtmax = 0;
        if (dt > kDtFirstUs) dt = kDtFirstUs;
    }
    s->turn_n++;
    const int32_t wm = pr > iabs32(w[1]) ? pr : iabs32(w[1]);
    if (wm > s->turn_wmax) s->turn_wmax = wm;
    if (dt > s->turn_dtmax) s->turn_dtmax = dt;
    for (int i = 0; i < 3; i++) s->ang[i] += (int64_t)w[i] * dt;
    if (acc_cg > s->acc_max) s->acc_max = acc_cg;
    if (pr > kSegRate) {
        const int32_t axis = iabs32(w[0]) >= iabs32(w[2]) ? 0 : 2;
        if (s->nsegs == 0 || s->seg_axis[s->nsegs - 1] != axis) {
            if (s->nsegs < kMaxSegs) { s->seg_axis[s->nsegs] = axis; s->seg_ang[s->nsegs] = 0; s->nsegs++; }
            else s->seg_ang[s->nsegs - 1] = 0;   // more pieces than a trick has: nothing to name
        }
    }
    if (s->nsegs) s->seg_ang[s->nsegs - 1] += (int64_t)w[s->seg_axis[s->nsegs - 1]] * dt;
    // ended?
    if (pr < kQuiet && iabs32(w[1]) < kQuietYaw) {
        if (!s->quiet) { s->quiet = true; s->quiet_since = t; }
        else if (t - s->quiet_since >= kQuietUs) end_turn(s, t);
    } else {
        s->quiet = false;
    }
    if (s->in_turn && t - s->turn_t0 > kMaxTurnUs) {
        report(s, kOutTumble, -1, t - s->turn_t0, s->nsegs);
        s->in_turn = false; s->nsegs = 0;
    }
}

void tick(State* s, int64_t t) {
    if (s->pending && t >= s->pend_commit) commit(s, s->pend);
}

bool take(State* s, Trick* out) {
    if (s->taken >= s->ntricks) return false;
    *out = s->tricks[s->taken++];
    return true;
}

int32_t total(const State* s) {
    int32_t sum = 0;
    for (int32_t i = 0; i < s->ntricks; i++) sum += s->tricks[i].points;
    return sum;
}

int32_t best_minute(const State* s, int64_t* t_start) {
    int32_t best = 0, sum = 0, j = 0;
    int64_t at = 0;
    // The tricks end one after another; each window starts at a trick's end.
    for (int32_t i = 0; i < s->ntricks; i++) {
        while (j < s->ntricks && s->tricks[j].t1 - s->tricks[i].t1 < kMinuteUs) { sum += s->tricks[j].points; j++; }
        if (sum > best) { best = sum; at = s->tricks[i].t1; }
        sum -= s->tricks[i].points;
    }
    if (t_start) *t_start = at;
    return best;
}

int32_t combo_max(const State* s) {
    int32_t m = 0;
    for (int32_t i = 0; i < s->ntricks; i++) if (s->tricks[i].combo > m) m = s->tricks[i].combo;
    return m;
}

int32_t kinds_landed(const State* s) {
    bool seen[kKinds] = {};
    int32_t n = 0;
    for (int32_t i = 0; i < s->ntricks; i++) {
        const int32_t k = s->tricks[i].kind;
        if (k >= 0 && k < kKinds && !seen[k]) { seen[k] = true; n++; }
    }
    return n;
}

int32_t best_trick(const State* s) {
    int32_t b = -1;
    for (int32_t i = 0; i < s->ntricks; i++) if (b < 0 || s->tricks[i].points > s->tricks[b].points) b = i;
    return b;
}

const char* kind_name(int32_t k) { return k >= 0 && k < kKinds ? kKindsTab[k].name : ""; }
int32_t kind_points(int32_t k) { return k >= 0 && k < kKinds ? kKindsTab[k].points : 0; }
int32_t kind_of(const char* name) {
    for (int32_t k = 0; k < kKinds; k++) if (str_eq(name, kKindsTab[k].name)) return k;
    return -1;
}

int16_t q_rate(double dps) {
    double v = dps * 10.0;
    if (v > 32767.0) v = 32767.0;
    if (v < -32767.0) v = -32767.0;
    return (int16_t)(v >= 0 ? (int32_t)(v + 0.5) : -(int32_t)(-v + 0.5));
}

int16_t q_acc(double g) {
    if (g < 0) return -1;
    double v = g * 100.0;
    if (v > 32767.0) v = 32767.0;
    return (int16_t)(int32_t)(v + 0.5);
}

}  // namespace tcore
