#pragma once
// PandoraOS 1.11: a flight file's readings scored again (motion/trick_core.hpp)
// - on the highscore server (built to WebAssembly, wasm_api.cpp) and in the
// tests. The readings: see motion/flight_file.hpp.
#include <stdint.h>

#include "motion/trick_core.hpp"

namespace tcore {

// out (whole numbers): [0] 0 or an error (< 0), [1] tricks, [2] best minute,
// [3] its start (ms after the arm), [4] all points, [5] the longest combo,
// [6] different kinds, [7] 1 if the last trick was a crash, [8] armed ms,
// [9] readings, [10] the first reading's ms, [11] the last reading's ms,
// [12..15] 0; from [16] 7 for each trick: start ms, end ms, kind, points,
// combo, repeats, the kind's points.
constexpr int kOutHead = 16, kOutPer = 7;
enum : int32_t { kErrShort = -1, kErrKind = -2, kErrNoArm = -3, kErrNoDisarm = -4, kErrAfter = -5, kErrSpace = -6 };

int32_t replay(const uint8_t* ev, uint32_t len, uint32_t n_events, State* s, int32_t* out, int32_t out_cap);

}  // namespace tcore
