// node tools/test_speicherplan.mjs - Ablehnung durch das Installationsprogramm am SteadyDigital und Draco VRX: "das andere von
// beiden" nur bei "wrong unit", der Rohtext des Geraets steht immer dabei, alles andere faellt nicht hierunter.
import assert from 'node:assert/strict'; import fs from 'node:fs';
import { layoutRefusal } from '../web/speicherplan.js';
const roh = (t) => `fpvOS refused reboot (status -1): ${t.slice(0, 59)}.`;
for (const [board, name, other] of [['draco', 'Draco', 'SteadyDigital'], ['steadydigital', 'SteadyDigital', 'Draco']]) {
  const a = roh(`wrong unit: flash is a ${other}'s, not a ${name}'s`), b = roh(`Unrecognized ${name} partition layout/selection`);
  assert.match(layoutRefusal(board, a), /das andere von beiden/); assert.ok(layoutRefusal(board, a).endsWith(a));
  assert.doesNotMatch(layoutRefusal(board, b), /andere von beiden/); assert.match(layoutRefusal(board, b), /Speicherplan .* anders als bei dem bekannten/);
  assert.ok(layoutRefusal(board, b).includes(name)); assert.ok(layoutRefusal(board, b).endsWith(b));
  assert.match(layoutRefusal(board, a, true), /Speicherplan .* anders als bei dem bekannten/); assert.ok(layoutRefusal(board, a, true).endsWith(a));
  for (const t of [`${name}: the GPT has an uncorrectable ECC error; the unit cannot boot past it`, `Unrecognized ${name} runtime`, 'flash in use: ubi0_0 on /factory'])
    assert.equal(layoutRefusal(board, roh(t)), null);
}
const p1 = fs.readFileSync(new URL('../web/p1.js', import.meta.url), 'utf8');
assert.ok(p1.includes('layoutRefusal(D.board, e.message, U.known)')); assert.ok(!/wrong unit\|partition/.test(p1));
console.log('ok');
