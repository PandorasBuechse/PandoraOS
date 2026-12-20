#!/bin/sh
# PandoraOS 1.11: the trick counter's scoring as WebAssembly for the online
# highscore server (score.wasm). Needs clang and wasm-ld (LLVM 15 or newer).
# usage: tools/highscore/build_wasm.sh OUT.wasm   (run from kestrel-gnd's folder)
set -e
out=${1:-score.wasm}
clang++ --target=wasm32 -std=c++17 -O2 -ffreestanding -nostdlib -fno-exceptions -fno-rtti -fno-builtin \
    -I. -Wall -Wextra \
    -Wl,--no-entry -Wl,-z,stack-size=1048576 -Wl,--strip-all \
    motion/trick_core.cpp tools/highscore/replay.cpp tools/highscore/wasm_api.cpp -o "$out"
echo "built $out"
