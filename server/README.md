# PandoraOS online highscores – the server

A Cloudflare Worker with a D1 database (free plan). The VRX keeps every flight
with tricks on its card (`PandoraOS/Flights/*.pflight`, written by kestrel-gnd
`motion/flight_file.cpp`); the highscore page (`docs/highscores/`) sends them here.

Each upload is checked:

1. **Signature** – the VRX signs each file with its own Ed25519 key
   (`PandoraOS/pilot.key`). The key is the pilot's ID: the first upload binds the
   pilot name to it.
2. **Scored again** – `src/score.wasm` is the VRX's own scoring code
   (kestrel-gnd `motion/trick_core.cpp`, built with
   `tools/highscore/build_wasm.sh`). The points must come out the same as in the file.
3. **Real readings** – timing, noise and rates as a real gyro over a radio link
   gives them (`src/flight.js`, `plausibility`).
4. **Video** (top 10) – the highlight clip, made small in the browser, is compared
   with the gyro by `video/check_video.py`, run by GitHub Actions
   (`.github/workflows/video-check.yml`). The server lets only that workflow fetch
   clips and report results (GitHub OIDC token, `src/oidc.js`).

## Files

| | |
|---|---|
| `src/index.js` | the Worker: upload, lists, flight, pilot, video |
| `src/flight.js` | reading, checking and scoring a flight file |
| `src/score.wasm` | the VRX's scoring code as WebAssembly |
| `schema.sql` | the D1 tables |
| `video/` | the video check (Python, OpenCV) and made-up test clips |
| `test/` | `node --test test/*.test.mjs`; `video/tests.sh` |

## Set up

```
npx wrangler d1 create pandoraos-highscores      # database_id into wrangler.toml
npx wrangler kv namespace create CLIPS           # id into wrangler.toml
npx wrangler d1 execute pandoraos-highscores --remote --file schema.sql
npx wrangler deploy
```

GPL v3, like PandoraOS.
