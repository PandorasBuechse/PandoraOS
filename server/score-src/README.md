The source of `../src/score.wasm`: the trick counter's scoring from PandoraOS
(kestrel-gnd `motion/trick_core.*`, `tools/highscore/*`), the same files the VRX
is built with. Build: `cd score-src && tools/highscore/build_wasm.sh ../src/score.wasm`
(clang and wasm-ld, LLVM 15 or newer). GPL v3.
