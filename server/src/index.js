// PandoraOS online highscores - a Cloudflare Worker with a D1 database.
// Flight files from the VRX's card (PandoraOS/Flights/*.pflight) come in,
// are checked (signature, scored again with the VRX's own code, looked at as
// real readings) and go on the lists: the best minute, the best single
// trick, the longest combo, the most different tricks; all time and this week.
// The page is on the PandoraOS website (docs/highscores/).
import scoreWasm from "./score.wasm";
import { checkFlight, FlightError, KINDS, MAX_FILE } from "./flight.js";
import { actionAuth } from "./oidc.js";

const wasm = new WebAssembly.Instance(scoreWasm, {});
const MAX_STORED = 1900000;          // D1 keeps a value up to 2 MB
const MAX_CLIP = 8 * 1024 * 1024;
const LISTS = { minute: "best", trick: "best_trick_pts", combo: "combo_max", kinds: "kinds" };

function cors(env, req) {
  const origin = req.headers.get("Origin") || "";
  const allowed = String(env.ALLOWED_ORIGINS || "").split(",").map(s => s.trim()).filter(Boolean);
  const ok = allowed.includes(origin) || allowed.includes("*");
  return {
    "Access-Control-Allow-Origin": ok ? origin : (allowed[0] || "*"),
    "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type, Authorization",
    "Access-Control-Max-Age": "86400",
    "Vary": "Origin",
  };
}

function json(env, req, data, status = 200, extra = {}) {
  return new Response(JSON.stringify(data), {
    status, headers: { "Content-Type": "application/json; charset=utf-8", ...cors(env, req), ...extra },
  });
}

function fail(env, req, status, code, message) { return json(env, req, { error: code, message }, status); }

const now = () => Math.floor(Date.now() / 1000);

function weekStart(t = now()) {     // Monday 00:00 UTC
  const d = new Date(t * 1000);
  const day = (d.getUTCDay() + 6) % 7;
  return Math.floor(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate() - day) / 1000);
}

function cleanName(s) {
  s = String(s || "").normalize("NFC").replace(/[\u0000-\u001f\u007f<>"'`\\]/g, "").trim().replace(/\s+/g, " ");
  return [...s].slice(0, 24).join("");
}

async function readBody(req, max) {
  const len = Number(req.headers.get("Content-Length") || 0);
  if (len > max) return null;
  const buf = new Uint8Array(await req.arrayBuffer());
  return buf.length > max ? null : buf;
}

// ---- upload ----
async function upload(env, req) {
  const body = await readBody(req, MAX_FILE);
  if (!body) return fail(env, req, 413, "size", "file too large");
  let r;
  try { r = await checkFlight(wasm, body); }
  catch (e) {
    if (e instanceof FlightError) return fail(env, req, 400, e.code, e.message);
    throw e;
  }
  const { id, f, score, plausibility } = r;
  const db = env.DB;
  const have = await db.prepare("SELECT f.id, f.best, f.status, p.name FROM flights f JOIN pilots p ON p.key=f.key WHERE f.id=?").bind(id).first();
  if (have) return json(env, req, { status: "duplicate", id, pilot: have.name, best: have.best, flight_status: have.status });
  const key = String(f.header.key);
  const name = cleanName(f.header.pilot);
  if (!name) return fail(env, req, 400, "noname", "no pilot name in the flight - set it on the VRX (SYSTEM > Pilot Name) before the next flight");
  const t = now();
  let pilot = await db.prepare("SELECT key, name FROM pilots WHERE key=?").bind(key).first();
  const owner = await db.prepare("SELECT key FROM pilots WHERE name=? COLLATE NOCASE").bind(name).first();
  let note = null;
  if (!pilot) {
    if (owner) return fail(env, req, 409, "name_taken", `the name "${name}" belongs to another VRX - choose another pilot name on the VRX`);
    await db.prepare("INSERT INTO pilots(key, name, created) VALUES(?,?,?)").bind(key, name, t).run();
    pilot = { key, name };
  } else if (pilot.name !== name) {
    if (!owner || owner.key === key) {
      await db.prepare("UPDATE pilots SET name=? WHERE key=?").bind(name, key).run();
      pilot.name = name;
    } else note = "name_taken_kept_old";
  }
  const today = await db.prepare("SELECT COUNT(*) AS n FROM flights WHERE key=? AND uploaded>?").bind(key, t - 86400).first();
  if (today && today.n >= 300) return fail(env, req, 429, "limit", "too many flights today from this VRX");
  const flags = [...plausibility.flags];
  const fork = await db.prepare("SELECT id FROM flights WHERE key=? AND seq=? AND id<>?").bind(key, f.header.seq | 0, id).first();
  if (fork) flags.push("chain");
  let started = null;
  if (f.header.start) {
    const s = Math.floor(Date.parse(f.header.start) / 1000);
    if (Number.isFinite(s) && s > 1704067200 && s < t + 86400) started = s;
  }
  const best = score.tricks.reduce((b, x) => (!b || x.points > b.points ? x : b), null);
  const status = flags.length ? "flagged" : "ok";
  const tricks = score.tricks.map(x => [x.t0, x.t1, x.kind, x.points, x.combo, x.rep, x.base]);
  await db.batch([
    db.prepare(`INSERT INTO flights(id,key,seq,prev,started,uploaded,fw,air,best,best_at,total,combo_max,kinds,best_trick_pts,best_trick_kind,
                ntricks,armed_ms,tricks,checks,status) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
      .bind(id, key, f.header.seq | 0, String(f.header.prev || ""), started, t, String(f.header.fw || ""), String(f.header.air || ""),
            score.best, score.best_at, score.total, score.combo_max, score.kinds, best ? best.points : 0, best ? best.kind : -1,
            score.tricks.length, score.armed_ms, JSON.stringify(tricks), JSON.stringify({ flags, stats: plausibility.stats }), status),
    ...(body.length <= MAX_STORED ? [db.prepare("INSERT INTO flight_files(id, bytes) VALUES(?,?)").bind(id, body)] : []),
  ]);
  // the pilot's place on the best-minute list now, and whether this flight is their best
  let rank = null, personal_best = false;
  const mine = await db.prepare("SELECT MAX(best) AS b FROM flights WHERE key=? AND status='ok'").bind(key).first();
  if (mine && mine.b != null) {
    const ahead = await db.prepare(`SELECT COUNT(*) AS n FROM (SELECT key, MAX(best) AS b FROM flights WHERE status='ok' GROUP BY key) WHERE b > ? AND key <> ?`)
      .bind(mine.b, key).first();
    rank = (ahead ? ahead.n : 0) + 1;
    personal_best = status === "ok" && score.best >= mine.b;
  }
  return json(env, req, { status: "new", id, pilot: pilot.name, best: score.best, total: score.total, tricks: score.tricks.length,
                          flight_status: status, flags, rank, personal_best, note });
}

// ---- lists ----
async function board(env, req, url) {
  const list = LISTS[url.searchParams.get("list")] ? url.searchParams.get("list") : "minute";
  const col = LISTS[list];
  const week = url.searchParams.get("period") === "week";
  const limit = Math.min(200, Math.max(1, Number(url.searchParams.get("limit")) || 100));
  const since = week ? weekStart() : 0;
  const when = "COALESCE(g.started, g.uploaded)";
  const sql = `SELECT f.id, p.name AS pilot, f.${col} AS score, f.best, f.best_trick_kind, f.best_trick_pts, f.combo_max, f.kinds, f.ntricks,
                      COALESCE(f.started, f.uploaded) AS at, f.video
               FROM flights f JOIN pilots p ON p.key = f.key
               WHERE f.id = (SELECT g.id FROM flights g WHERE g.key = f.key AND g.status = 'ok' AND ${when} >= ?1
                             ORDER BY g.${col} DESC, g.best DESC, g.uploaded ASC LIMIT 1)
               ORDER BY score DESC, f.best DESC, f.uploaded ASC LIMIT ?2`;
  const rows = (await env.DB.prepare(sql).bind(since, limit).all()).results || [];
  const out = rows.map((r, i) => ({
    rank: i + 1, id: r.id, pilot: r.pilot, score: r.score, best: r.best, best_trick: KINDS[r.best_trick_kind] || "",
    best_trick_pts: r.best_trick_pts, combo_max: r.combo_max, kinds: r.kinds, tricks: r.ntricks, at: r.at,
    video: r.video || null,
  }));
  return json(env, req, { list, period: week ? "week" : "all", since, rows: out }, 200, { "Cache-Control": "public, max-age=30" });
}

async function flight(env, req, id) {
  if (!/^[0-9a-f]{64}$/.test(id)) return fail(env, req, 400, "id", "no such flight");
  const r = await env.DB.prepare(`SELECT f.*, p.name AS pilot FROM flights f JOIN pilots p ON p.key=f.key WHERE f.id=?`).bind(id).first();
  if (!r) return fail(env, req, 404, "id", "no such flight");
  const tricks = JSON.parse(r.tricks).map(([t0, t1, kind, points, combo, rep, base]) => ({
    t0, t1, name: KINDS[kind] || "?", points, combo, rep, base, in_best: t1 >= r.best_at && t1 - r.best_at < 60000,
  }));
  const checks = JSON.parse(r.checks);
  const has_file = !!(await env.DB.prepare("SELECT 1 AS x FROM flight_files WHERE id=?").bind(id).first());
  return json(env, req, {
    id, pilot: r.pilot, seq: r.seq, at: r.started || r.uploaded, clock: !!r.started, uploaded: r.uploaded, fw: r.fw, air: r.air,
    best: r.best, best_at: r.best_at, total: r.total, combo_max: r.combo_max, kinds: r.kinds, armed_ms: r.armed_ms,
    status: r.status, flags: checks.flags, stats: checks.stats, video: r.video, video_note: r.video_note, has_file, tricks,
  }, 200, { "Cache-Control": "public, max-age=30" });
}

async function pilotPage(env, req, name) {
  const p = await env.DB.prepare("SELECT key, name, created FROM pilots WHERE name=? COLLATE NOCASE").bind(name).first();
  if (!p) return fail(env, req, 404, "pilot", "no such pilot");
  const rows = (await env.DB.prepare(`SELECT id, best, total, ntricks, combo_max, kinds, best_trick_kind, status, video,
                                      COALESCE(started, uploaded) AS at FROM flights WHERE key=? ORDER BY best DESC LIMIT 100`).bind(p.key).all()).results || [];
  return json(env, req, { pilot: p.name, since: p.created, flights: rows.map(r => ({ ...r, best_trick: KINDS[r.best_trick_kind] || "" })) });
}

async function flightFile(env, req, id) {
  if (!/^[0-9a-f]{64}$/.test(id)) return fail(env, req, 400, "id", "no such flight");
  const r = await env.DB.prepare("SELECT bytes FROM flight_files WHERE id=?").bind(id).first();
  if (!r) return fail(env, req, 404, "id", "no file for this flight");
  return new Response(new Uint8Array(r.bytes), { headers: { "Content-Type": "application/octet-stream",
    "Content-Disposition": `attachment; filename="${id.slice(0, 12)}.pflight"`, ...cors(env, req) } });
}

// ---- the video check (the clip compared with the gyro by a GitHub Action) ----
async function videoUpload(env, req, id) {
  if (!env.CLIPS) return fail(env, req, 503, "novideo", "the video check is not set up yet");
  if (!/^[0-9a-f]{64}$/.test(id)) return fail(env, req, 400, "id", "no such flight");
  const f = await env.DB.prepare("SELECT f.id, f.video, f.status, (SELECT 1 FROM flight_files x WHERE x.id=f.id) AS has FROM flights f WHERE f.id=?").bind(id).first();
  if (!f) return fail(env, req, 404, "id", "no such flight");
  if (!f.has) return fail(env, req, 400, "nofile", "this flight's readings were not kept - no video check possible");
  if (f.video === "ok") return json(env, req, { status: "already_ok" });
  const t = now();
  const n = await env.DB.prepare("SELECT COUNT(*) AS n FROM videos WHERE flight=? AND uploaded>?").bind(id, t - 86400).first();
  if (n && n.n >= 5) return fail(env, req, 429, "limit", "five clips a day for one flight at most");
  const body = await readBody(req, MAX_CLIP);
  if (!body || body.length < 1000) return fail(env, req, 413, "size", "the clip is too large or empty");
  const ins = await env.DB.prepare("INSERT INTO videos(flight, uploaded, bytes, state) VALUES(?,?,?, 'pending')").bind(id, t, body.length).run();
  const vid = ins.meta.last_row_id;
  await env.CLIPS.put(`clip:${vid}`, body, { expirationTtl: 60 * 60 * 24 * 30 });
  await env.DB.prepare("UPDATE flights SET video='pending' WHERE id=? AND (video IS NULL OR video='fail')").bind(id).run();
  return json(env, req, { status: "pending", video: vid });
}

async function videoPending(env, req) {
  if (!(await actionAuth(env, req))) return fail(env, req, 401, "auth", "not allowed");
  const rows = (await env.DB.prepare("SELECT id, flight FROM videos WHERE state='pending' ORDER BY uploaded LIMIT 10").all()).results || [];
  return json(env, req, { videos: rows });
}

async function videoClip(env, req, vid, needAuth) {
  if (needAuth && !(await actionAuth(env, req))) return fail(env, req, 401, "auth", "not allowed");
  if (!env.CLIPS) return fail(env, req, 503, "novideo", "the video check is not set up yet");
  const v = await env.DB.prepare("SELECT id, state FROM videos WHERE id=?").bind(Number(vid) | 0).first();
  if (!v || (!needAuth && v.state !== "ok")) return fail(env, req, 404, "video", "no such clip");
  const b = await env.CLIPS.get(`clip:${v.id}`, "arrayBuffer");
  if (!b) return fail(env, req, 404, "video", "the clip is gone");
  return new Response(b, { headers: { "Content-Type": "video/webm", "Cache-Control": "public, max-age=3600", ...cors(env, req) } });
}

async function videoResult(env, req, vid) {
  if (!(await actionAuth(env, req))) return fail(env, req, 401, "auth", "not allowed");
  const v = await env.DB.prepare("SELECT id, flight FROM videos WHERE id=?").bind(Number(vid) | 0).first();
  if (!v) return fail(env, req, 404, "video", "no such clip");
  const res = await req.json();
  const ok = res.ok === true;
  await env.DB.prepare("UPDATE videos SET state=?, result=? WHERE id=?").bind(ok ? "ok" : "fail", JSON.stringify(res).slice(0, 4000), v.id).run();
  if (ok) {
    const clip = await env.CLIPS.get(`clip:${v.id}`, "arrayBuffer");
    if (clip) await env.CLIPS.put(`clip:${v.id}`, clip);   // a clip that passed stays (to watch on the page)
    await env.DB.prepare("UPDATE flights SET video='ok', video_note=? WHERE id=?").bind(String(v.id), v.flight).run();
  } else {
    await env.CLIPS.delete(`clip:${v.id}`);
    const other = await env.DB.prepare("SELECT COUNT(*) AS n FROM videos WHERE flight=? AND state IN ('pending','ok')").bind(v.flight).first();
    if (!other || !other.n) await env.DB.prepare("UPDATE flights SET video='fail', video_note=? WHERE id=? AND video<>'ok'")
      .bind(String(res.note || "").slice(0, 200), v.flight).run();
  }
  return json(env, req, { ok: true });
}

export default {
  async fetch(req, env) {
    const url = new URL(req.url);
    if (req.method === "OPTIONS") return new Response(null, { status: 204, headers: cors(env, req) });
    const path = url.pathname.replace(/\/+$/, "");
    try {
      let m;
      if (path === "/api/health") return json(env, req, { ok: true, scoring: wasm.exports.scoring() });
      if (path === "/api/upload" && req.method === "POST") return await upload(env, req);
      if (path === "/api/board" && req.method === "GET") return await board(env, req, url);
      if (path === "/api/kinds") return json(env, req, { kinds: KINDS.map((n, i) => ({ name: n, points: wasm.exports.kind_points(i) })) });
      if ((m = path.match(/^\/api\/flight\/([0-9a-f]+)$/)) && req.method === "GET") return await flight(env, req, m[1]);
      if ((m = path.match(/^\/api\/flight\/([0-9a-f]+)\/file$/)) && req.method === "GET") return await flightFile(env, req, m[1]);
      if ((m = path.match(/^\/api\/flight\/([0-9a-f]+)\/video$/)) && req.method === "POST") return await videoUpload(env, req, m[1]);
      if ((m = path.match(/^\/api\/pilot\/(.+)$/)) && req.method === "GET") return await pilotPage(env, req, decodeURIComponent(m[1]));
      if (path === "/api/video/pending" && req.method === "GET") return await videoPending(env, req);
      if (path === "/api/video/count" && req.method === "GET") {
        const n = await env.DB.prepare("SELECT COUNT(*) AS n FROM videos WHERE state='pending'").first();
        return json(env, req, { pending: n ? n.n : 0 });
      }
      if ((m = path.match(/^\/api\/video\/(\d+)\/clip$/)) && req.method === "GET") return await videoClip(env, req, m[1], true);
      if ((m = path.match(/^\/api\/video\/(\d+)\/watch$/)) && req.method === "GET") return await videoClip(env, req, m[1], false);
      if ((m = path.match(/^\/api\/video\/(\d+)\/result$/)) && req.method === "POST") return await videoResult(env, req, m[1]);
      if (path === "" || path === "/") return Response.redirect("https://pandorasbuechse.github.io/PandoraOS/highscores/", 302);
      return fail(env, req, 404, "route", "not found");
    } catch (e) {
      console.log("error", e && e.stack || e);
      return fail(env, req, 500, "server", "something went wrong on the server");
    }
  },
};
