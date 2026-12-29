// Attrappe des Highscore-Servers: prüft mit dem echten Prüfcode (flight.js, score.wasm), speichert nur im Speicher.
import http from 'node:http'; import { readFileSync } from 'node:fs';
const SRC = process.argv[3]; // server/src der Webseite
const { checkFlight, FlightError } = await import(`${SRC}/flight.js`);
const wasm = new WebAssembly.Instance(new WebAssembly.Module(readFileSync(`${SRC}/score.wasm`)), {});
const have = new Map(), names = new Map([['belegt', 'x']]);
http.createServer((q, r) => { const c = []; q.on('data', (x) => c.push(x)); q.on('end', async () => {
  const say = (s, o) => { console.log(q.method, q.url, q.headers['user-agent'], s, JSON.stringify(o)); r.writeHead(s, { 'Content-Type': 'application/json' }); r.end(JSON.stringify(o)); };
  if (q.method !== 'POST' || q.url !== '/api/upload') return say(404, { error: 'route' });
  await new Promise((x) => setTimeout(x, Number(process.env.WARTEN || 150)));
  try {
    const { id, f, score, plausibility: p } = await checkFlight(wasm, new Uint8Array(Buffer.concat(c)));
    if (have.has(id)) return say(200, { status: 'duplicate', id, flight_status: 'ok' });
    const n = f.header.pilot.toLowerCase(); if (names.has(n) && names.get(n) !== f.header.key) return say(409, { error: 'name_taken' });
    names.set(n, f.header.key); have.set(id, 1);
    say(200, { status: 'new', id, pilot: f.header.pilot, best: score.best, flight_status: p.flags.length ? 'flagged' : 'ok', flags: p.flags, rank: 4, personal_best: true });
  } catch (e) { if (e instanceof FlightError) return say(400, { error: e.code }); console.log(e); say(500, { error: 'server' }); }
}); }).listen(Number(process.argv[2]), '127.0.0.1');
