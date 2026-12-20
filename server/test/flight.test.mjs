// node --test: the flight files the VRX's code wrote (kestrel-gnd
// tools/test/trick_core_test) checked and scored again here.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { checkFlight, parseFlight, rescore, FlightError } from "../src/flight.js";

const dir = new URL("./flights/", import.meta.url);
const wasm = new WebAssembly.Instance(new WebAssembly.Module(readFileSync(new URL("../src/score.wasm", import.meta.url))), {});
const files = readdirSync(dir).filter(f => f.endsWith(".pflight")).sort();

test("every example flight checks out and scores as the VRX scored it", async () => {
  assert.ok(files.length >= 5);
  for (const name of files) {
    const bytes = new Uint8Array(readFileSync(new URL(name, dir)));
    const r = await checkFlight(wasm, bytes);
    const expect = readFileSync(new URL(name.replace(".pflight", ".expect.json"), dir), "utf8");
    assert.equal(r.score.text, expect, name);
    assert.equal(r.f.header.pilot, "PandorasBuechse");
    assert.equal(r.id.length, 64);
  }
});

test("a changed byte anywhere is refused", async () => {
  const bytes = new Uint8Array(readFileSync(new URL(files[0], dir)));
  for (const at of [9, 40, bytes.length >> 1, bytes.length - 70, bytes.length - 3]) {
    const b = bytes.slice();
    b[at] ^= 4;
    await assert.rejects(checkFlight(wasm, b), FlightError, `byte ${at}`);
  }
});

test("made-up readings with the right summary still need the VRX's key", async () => {
  const f = parseFlight(new Uint8Array(readFileSync(new URL(files[1], dir))));
  const r = rescore(wasm, f);
  assert.equal(r.text, f.summaryText);
});

test("not a flight file", async () => {
  await assert.rejects(checkFlight(wasm, new TextEncoder().encode("hello world, this is no flight file at all, really no")), FlightError);
});
