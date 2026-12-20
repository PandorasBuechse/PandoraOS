#pragma once
// PandoraOS 1.11: the trick counter's scoring, on its own - one piece of code
// for the VRX and for the online highscores (built to WebAssembly for the
// server, tools/highscore/). Whole numbers only: the gyro in tenths of a deg/s,
// the time in microseconds, the angles in tenths of a deg/s times a microsecond
// (1e-7 deg), the acceleration in hundredths of a g. So the VRX and the server
// come to the very same points from the very same readings, on any processor.
//
// Points (scoring 2): a kind's points (more for a Rubik's cube of more than 4
// half turns and a triple of more than 3), less for one landed again within a
// minute - the same kind landed n times in the 60 s before: 100, 75, 50, then
// 25 % - and a quarter more for each in a row (within 2.5 s of the one before,
// twice at most). A flight's score is its BEST MINUTE: the most points of the
// tricks that ended within any 60 s of it. A battery that lasts longer gives
// no more.
//
// No libraries: it builds freestanding for wasm32 too.
#include <stdint.h>

namespace tcore {

constexpr int kScoring = 2;
constexpr int kKinds = 16;
constexpr int kMaxSegs = 1024;
constexpr int kMaxTricks = 1024;
constexpr int64_t kMinuteUs = 60000000;

struct Trick {
    int64_t t0 = 0, t1 = 0;   // the turn's start and end (end: the quiet began)
    int32_t kind = -1;
    int32_t base = 0;         // the kind's points (with a big cube's or triple's extra)
    int32_t rep = 0;          // the same kind landed in the 60 s before
    int32_t combo = 0;        // in a row so far (2: the second within 2.5 s)
    int32_t points = 0;       // what it counts
};

// What happened at a turn's end - for the log, it changes nothing.
enum Outcome : int32_t { kOutNone = 0, kOutTrick, kOutNoTrick, kOutCrash, kOutTooFast, kOutTumble, kOutGap };
struct TurnReport {
    int32_t seq = 0;          // counts up with each report
    int32_t outcome = kOutNone;
    int32_t kind = -1;
    int64_t ang[3] = {0, 0, 0};   // pitch, yaw, roll (1e-7 deg)
    int64_t dur_us = 0, dtmax_us = 0, gap_us = 0;
    int32_t pieces = 0, readings = 0, wmax = 0, acc_max_cg = 0, points = 0, combo = 0;
};

struct State {
    bool armed = false;
    bool have_last = false;
    int64_t last_t = 0;
    // the turn under way
    bool in_turn = false;
    int64_t turn_t0 = 0;
    bool quiet = false;
    int64_t quiet_since = 0;
    int64_t ang[3] = {0, 0, 0};
    int32_t acc_max = 0;
    int32_t seg_axis[kMaxSegs] = {};
    int64_t seg_ang[kMaxSegs] = {};
    int32_t nsegs = 0;
    int32_t turn_n = 0, turn_wmax = 0;
    int64_t turn_dtmax = 0;
    // found, not yet counted (a disarm within 0.8 s after it takes it away)
    bool pending = false;
    Trick pend;
    int64_t pend_commit = 0;
    bool have_trick_end = false;
    int64_t last_trick_end = 0;
    int32_t combo = 0;
    // counted
    Trick tricks[kMaxTricks];
    int32_t ntricks = 0;
    int32_t taken = 0;        // handed out by take()
    TurnReport report;
};

void reset(State* s);
void arm(State* s, int64_t t);
// Disarmed: true if the trick that had just ended was taken as a crash.
bool disarm(State* s, int64_t t);
// One reading: x pitch (+ nose up), y yaw (+ right), z roll (+ right side
// down), tenths of a deg/s; acc_cg hundredths of a g, < 0 unknown.
void sample(State* s, int64_t t, int16_t w0, int16_t w1, int16_t w2, int16_t acc_cg);
// Counts a found trick once its crash window is past (only how soon the HUD
// shows it - the points are the same without it).
void tick(State* s, int64_t t);
// The next counted trick the HUD has not shown yet.
bool take(State* s, Trick* out);

int32_t total(const State* s);
// The best minute: its points, and the end of its first trick (t_start).
int32_t best_minute(const State* s, int64_t* t_start = nullptr);
int32_t combo_max(const State* s);
int32_t kinds_landed(const State* s);   // how many different kinds
int32_t best_trick(const State* s);     // index into tricks, -1 none

const char* kind_name(int32_t k);
int32_t kind_points(int32_t k);
int32_t kind_of(const char* name);      // -1 unknown

// Quantising the VRX's readings the one way both sides use.
int16_t q_rate(double dps);             // tenths of a deg/s, clamped
int16_t q_acc(double g);                // hundredths of a g, < 0 unknown

}  // namespace tcore
