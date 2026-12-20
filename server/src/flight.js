// PandoraOS online highscores: one flight file checked and scored again.
// The file is written by the VRX (kestrel-gnd motion/flight_file.cpp); the
// points come from the very code the VRX used (score.wasm, built from
// motion/trick_core.cpp with tools/highscore/build_wasm.sh).

export const KINDS = ["FRONT FLIP", "BACK FLIP", "ROLL", "DOUBLE FLIP", "DOUBLE ROLL", "TRIPLE FLIP", "TRIPLE ROLL",
  "POWER LOOP", "SPLIT-S", "MATTY FLIP", "YAW SPIN", "DOUBLE YAW SPIN", "TORNADO", "CORKSCREW", "JUICY FLIP", "RUBIK'S CUBE"];

const MAGIC = "PFLIGHT1";
const OUT_HEAD = 16, OUT_PER = 7;
export const MAX_FILE = 16 * 1024 * 1024;

export class FlightError extends Error {
  constructor(code, message) { super(message); this.code = code; }
}

const td = new TextDecoder();

export function hex(bytes) {
  let s = "";
  for (const b of bytes) s += b.toString(16).padStart(2, "0");
  return s;
}

function fromHex(s) {
  if (!/^[0-9a-f]*$/.test(s) || s.length % 2) return null;
  const b = new Uint8Array(s.length / 2);
  for (let i = 0; i < b.length; i++) b[i] = parseInt(s.substr(2 * i, 2), 16);
  return b;
}

// The file's parts; throws FlightError when it is no flight file.
export function parseFlight(bytes) {
  if (!(bytes instanceof Uint8Array)) bytes = new Uint8Array(bytes);
  if (bytes.length < 8 + 12 + 64 || bytes.length > MAX_FILE) throw new FlightError("size", "not a flight file (size)");
  if (td.decode(bytes.subarray(0, 8)) !== MAGIC) throw new FlightError("magic", "not a PandoraOS flight file");
  const dv = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  let p = 8;
  const u32 = () => { if (p + 4 > bytes.length - 64) throw new FlightError("short", "the file is cut off"); const v = dv.getUint32(p, true); p += 4; return v; };
  const hlen = u32();
  if (p + hlen > bytes.length - 64) throw new FlightError("short", "the file is cut off");
  const headerText = td.decode(bytes.subarray(p, p + hlen)); p += hlen;
  const nEvents = u32();
  const evStart = p;
  // walk the readings to find their end
  for (let i = 0; i < nEvents; i++) {
    if (p + 5 > bytes.length - 64) throw new FlightError("short", "the file is cut off");
    const k = bytes[p];
    p += 5;
    if (k === 0x53) p += 8; else if (k !== 0x41 && k !== 0x44) throw new FlightError("kind", "unknown reading in the file");
  }
  if (p > bytes.length - 64) throw new FlightError("short", "the file is cut off");
  const events = bytes.subarray(evStart, p);
  const slen = u32();
  if (p + slen !== bytes.length - 64) throw new FlightError("short", "the file's length does not fit");
  const summaryText = td.decode(bytes.subarray(p, p + slen));
  let header, summary;
  try { header = JSON.parse(headerText); summary = JSON.parse(summaryText); }
  catch { throw new FlightError("json", "the file's header is damaged"); }
  return { bytes, header, headerText, events, nEvents, summary, summaryText,
           signed: bytes.subarray(0, bytes.length - 64), signature: bytes.subarray(bytes.length - 64) };
}

export async function verifySignature(f) {
  const pk = fromHex(String(f.header.key || ""));
  if (!pk || pk.length !== 32) return false;
  try {
    const key = await crypto.subtle.importKey("raw", pk, { name: "Ed25519" }, false, ["verify"]);
    return await crypto.subtle.verify({ name: "Ed25519" }, key, f.signature, f.signed);
  } catch { return false; }
}

export async function fileHash(bytes) {
  return hex(new Uint8Array(await crypto.subtle.digest("SHA-512", bytes)).subarray(0, 32));
}

// Scores the readings again with score.wasm (a WebAssembly.Instance).
export function rescore(wasm, f) {
  const x = wasm.exports;
  if (f.events.length > x.in_cap()) throw new FlightError("size", "the flight is too long");
  const mem = new Uint8Array(x.memory.buffer);
  mem.set(f.events, x.in_ptr());
  const rc = x.run(f.events.length, f.nEvents);
  const o = new Int32Array(x.memory.buffer, x.out_ptr(), x.out_cap());
  if (rc !== 0) return { error: rc };
  const r = { best: o[2], best_at: o[3], total: o[4], combo_max: o[5], kinds: o[6], crash: o[7], armed_ms: o[8],
              readings: o[9], first_ms: o[10], last_ms: o[11], tricks: [] };
  for (let i = 0; i < o[1]; i++) {
    const q = OUT_HEAD + OUT_PER * i;
    r.tricks.push({ t0: o[q], t1: o[q + 1], kind: o[q + 2], points: o[q + 3], combo: o[q + 4], rep: o[q + 5], base: o[q + 6] });
  }
  // the summary as the VRX writes it (motion/tricks.cpp summary_locked)
  r.text = `{"best":${r.best},"best_at":${r.best_at},"total":${r.total},"combo_max":${r.combo_max},"kinds":${r.kinds},"tricks":[` +
    r.tricks.map(t => `[${t.t1},${t.kind},${t.points},${t.combo},${t.rep}]`).join(",") +
    `],"crash":${r.crash},"armed_ms":${r.armed_ms}}`;
  return r;
}

function versionAtLeast(s, want) {
  const m = String(s || "").match(/(\d+)\.(\d+)(?:\.(\d+))?/);
  if (!m) return false;
  const v = [+m[1], +m[2], +(m[3] || 0)];
  for (let i = 0; i < 3; i++) { if (v[i] !== (want[i] || 0)) return v[i] > (want[i] || 0); }
  return true;
}

// The readings looked at as a real gyro on a real radio link gives them.
export function plausibility(f) {
  const ev = f.events, dv = new DataView(ev.buffer, ev.byteOffset, ev.byteLength);
  let p = 0, t = 0, lastT = null, prev = null, same = 0, n = 0, maxRate = 0, gaps = 0;
  const dts = [];
  for (let i = 0; i < f.nEvents; i++) {
    const k = ev[p];
    t += dv.getInt32(p + 1, true);
    p += 5;
    if (k !== 0x53) continue;
    const w = [dv.getInt16(p, true), dv.getInt16(p + 2, true), dv.getInt16(p + 4, true), dv.getInt16(p + 6, true)];
    p += 8;
    n++;
    if (lastT !== null) { const d = t - lastT; dts.push(d); if (d > 300000) gaps++; }
    lastT = t;
    if (prev && w[0] === prev[0] && w[1] === prev[1] && w[2] === prev[2]) same++;
    prev = w;
    maxRate = Math.max(maxRate, Math.abs(w[0]), Math.abs(w[1]), Math.abs(w[2]));
  }
  const sorted = dts.slice().sort((a, b) => a - b);
  const median = sorted.length ? sorted[sorted.length >> 1] : 0;
  const mean = dts.length ? dts.reduce((a, b) => a + b, 0) / dts.length : 0;
  const jitter = dts.length ? Math.sqrt(dts.reduce((a, b) => a + (b - mean) * (b - mean), 0) / dts.length) : 0;
  const h = f.header;
  const cam = (h.src && h.src.cam) || 0;
  const flags = [];
  if (h.v !== 1 || h.scoring !== 2) flags.push("format");
  if (!versionAtLeast(h.fw, [1, 11])) flags.push("fw");
  if (!/^pandora-/.test(String(h.air || "")) || !versionAtLeast(h.air, [1, 9])) flags.push("air");
  if (n < 28 * 10) flags.push("short");                                  // under ~10 s of readings
  if (!cam && (median < 25000 || median > 60000)) flags.push("rate");    // the air unit reads the gyro ~28 a second
  if (jitter < 300) flags.push("timing");                                // a radio link never delivers to the microsecond
  if (n > 100 && same / n > 0.2) flags.push("still");                    // a real gyro is never that quiet
  if (maxRate < 3200) flags.push("rates");
  return { ok: flags.length === 0, flags, stats: { readings: n, median_us: median, jitter_us: Math.round(jitter), same, gaps, max_dps: maxRate / 10 } };
}

// Everything about one upload: throws FlightError when it cannot be taken.
export async function checkFlight(wasm, bytes) {
  const f = parseFlight(bytes);
  if (!(await verifySignature(f))) throw new FlightError("signature", "the signature does not fit - the file was changed after the flight");
  const r = rescore(wasm, f);
  if (r.error) throw new FlightError("replay", `the readings cannot be scored (${r.error})`);
  if (r.text !== f.summaryText) throw new FlightError("score", "the points in the file are not what its readings give");
  const pl = plausibility(f);
  const id = await fileHash(f.bytes);
  return { id, f, score: r, plausibility: pl };
}
