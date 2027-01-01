// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// Talking to the program behind the page. The browser sometimes drops a request although the program is
// fine: when the WLAN or a USB network comes or goes, all open connections end with "Failed to fetch".
//   reading (GET)   asked again for about 30 s. An answer with an error is an answer: never asked again.
//   writing (POST)  never sent twice blindly. Each has a number, and the program is asked what became of
//                   it (/api/answer, abruf.go). Only what touches no device and did not arrive is sent again.
const TOKEN = location.hash.slice(1);
const PATIENCE = 30000;
const sleep = (ms) => new Promise((r) => { setTimeout(r, ms); });

const GONE = 'Das Programm antwortet nicht mehr. Ist das Textfenster des Patchers noch offen? Wenn nicht, den Patcher neu starten und nochmal versuchen.';
const LOST = 'Die Verbindung zum Programm war kurz weg, der letzte Schritt kam dort nicht an. Bitte nochmal versuchen.';
const FILE = 'Die gewählte Datei lässt sich nicht lesen. Vielleicht wurde sie verschoben, geändert oder der Datenträger abgezogen. Bitte neu auswählen.';
const BROWSER = 'Das Programm läuft, aber der Browser konnte die Daten nicht übernehmen. Ist auf dem PC noch Speicherplatz frei? Platz schaffen und nochmal versuchen.';
const NOTHING = 'Auf das Gerät wurde dabei nichts geschrieben.';
const UNSURE = 'Ob schon etwas auf das Gerät oder die Karte geschrieben wurde, ist nicht sicher. Den Strom anlassen.';

// Only loads and builds on this PC.
const LOADS = /^\/api\/(use|upload|caddx\/(air|vrx)|nexus\/build|p1\/(build|cameras))\b/;
// Says nothing about whether the step before it wrote something.
const ASIDE = /^\/api\/(lang|stop|open|beta|air\/new|preset|backup|highscores|p1\/(detect|unit|camera))\b/;
let wrote = false; // may the step that is on, or was last, have written to a device?
export const writes = () => { wrote = true; }; // over the serial port, which does not go through here

const netError = (text) => Object.assign(new Error(text), { net: true });
const gone = (text = GONE) => netError(`${text} ${wrote ? UNSURE : NOTHING}`);

// A file the user picked that cannot be read (any more): said in words, everything else stays as it is.
export const readable = (e) => (['NotReadableError', 'NotFoundError'].includes(e?.name) ? netError(`${FILE} ${NOTHING}`) : e);
async function canRead(blob) {
  try { for (let i = 0; i < blob.size; i += 8 << 20) await blob.slice(i, i + (8 << 20)).arrayBuffer(); } catch (e) { throw readable(e); }
}

// One try, with the whole answer: it can end in the middle as well. null: dropped. In memory, without the browser's
// cache: a full disk must not end it. headers(): the program has answered, whatever becomes of the rest.
async function once(path, opt, raw, headers) {
  let r, b;
  try { r = await fetch(path, { ...opt, cache: 'no-store' }); headers?.(); b = new Blob([await r.arrayBuffer()]); } catch (e) { console.warn(path, e); return null; }
  if (!r.ok) {
    let msg = `${r.status}`;
    try { msg = JSON.parse(await b.text()).error ?? msg; } catch { /* not json */ }
    throw new Error(msg);
  }
  return { v: raw ? { headers: r.headers, blob: async () => b } : JSON.parse(await b.text()) };
}

async function read(path, opt, raw) {
  for (let spent = 0, pause = 200; ;) {
    let began = false;
    const t = Date.now(), a = await once(path, opt, raw, () => { began = true; });
    if (a) return a.v;
    if (spent >= PATIENCE) throw gone(began ? BROWSER : GONE);
    await sleep(pause);
    pause = Math.min(pause * 2, 2000);
    spent += Math.min(Date.now() - t, 5000); // the PC may have slept meanwhile: that does not count
  }
}

async function send(path, opt, raw) {
  const load = LOADS.test(path), file = opt.body instanceof Blob;
  if (load) wrote = false; else if (!ASIDE.test(path)) wrote = true;
  for (let n = 1; ; n++) {
    const id = crypto.randomUUID();
    const a = await once(path, { ...opt, headers: { ...opt.headers, 'X-Id': id } }, raw);
    if (a) return a.v;
    if (file) await canRead(opt.body);
    let was;
    do { // it may still be at it
      await sleep(400);
      was = await read(`/api/answer?id=${id}`, { headers: { 'X-Token': TOKEN } });
    } while (was.known && !was.done);
    if (was.known && !was.error) return was.value;
    if (was.known && !file) throw new Error(was.error);
    if (!load || n === 3) throw netError(file && was.known ? was.error : `${LOST}${load ? ` ${NOTHING}` : ''}`); // a file's error may only be the torn connection
  }
}

export async function api(path, { method = 'GET', body, raw = false } = {}) {
  const opt = { method, headers: { 'X-Token': TOKEN } };
  if (body instanceof Blob) { opt.body = body; opt.method = 'POST'; }
  else if (body !== undefined) { opt.body = JSON.stringify(body); opt.method = 'POST'; opt.headers['Content-Type'] = 'application/json'; }
  if (opt.method !== 'GET') return send(path, opt, raw);
  const v = await read(path, opt, raw);
  if (path === '/api/state' && (v.job && !v.job.finished && ['sd', 'p1'].includes(v.job.kind) || Object.values(v.writing ?? {}).some(Boolean))) wrote = true;
  return v;
}
