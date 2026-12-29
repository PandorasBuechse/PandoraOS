// The card that was confirmed is the only one that may be written to: runs the page's own handlers for
// formatting, settings and tracks with the card pulled out, and another drive left, while the question is open.
import { readFileSync } from 'node:fs';
const src = readFileSync(process.argv[2] ?? 'web/handy.js', 'utf8');
const cut = (from, to) => { const i = src.indexOf(from), j = src.indexOf(to, i); if (i < 0 || j < 0) throw new Error('not found: ' + from); return src.slice(i, j); };
const code = cut('async function onCard', "$('set-save')") + cut("$('set-back').onclick", "$('units').onclick");
const A = { number: 1, size: 64e9, name: 'SD' }, B = { number: 2, size: 500e9, name: 'SSD' };
const WRITES = ['/api/card/format', '/api/card/restore', '/api/card/tracks'];
async function run(button, after) {
  let now = A, error = null; const sent = [], el = {};
  const $ = (id) => (el[id] ??= {});
  const work = async (w, f) => { try { await f(); } catch (e) { error = e; } };
  const id = (x) => x;
  const api = async (p, o) => { if (WRITES.includes(p)) sent.push([p, o.body.disk, o.body.size]); return { files: ['a.yaml'] }; };
  const names = 'busy card ask pickFile work api waitJob status progress esc H T GB document'.split(' ');
  new Function('$', ...names, code)($, false, () => now, async () => { now = after; return true; }, async () => { now = after; return [{ name: 'a.json' }]; },
    work, api, async () => ({ text: '' }), id, id, id, id, id, id, { getElementsByName: () => [] });
  await el[button].onclick(); await new Promise((r) => setTimeout(r, 5));
  return { sent, error };
}
let bad = 0;
const check = (ok, t) => { console.log(ok ? 'ok  ' : 'BAD ', t); bad += !ok; };
for (const [i, b] of ['fmt-go', 'set-back', 'tracks-go'].entries()) {
  let r = await run(b, A); check(r.sent.length === 1 && r.sent[0].join() === [WRITES[i], 1, 64e9].join(), `${b}, same card: written`);
  r = await run(b, B); check(!r.sent.length && r.error, `${b}, other drive left: nothing sent`);
  r = await run(b, null); check(!r.sent.length && r.error, `${b}, no card left: nothing sent`);
  r = await run(b, { ...B, number: 1 }); check(!r.sent.length && r.error, `${b}, other drive with the same number: nothing sent`);
}
process.exit(bad ? 1 : 0);
