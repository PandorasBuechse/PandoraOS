// Test files: an example flight with another pilot, key, number - signed anew.
import { readFileSync, writeFileSync } from "node:fs";
import { generateKeyPairSync, sign } from "node:crypto";
const [src, out, pilot, seq, keyfile] = process.argv.slice(2);
const b = new Uint8Array(readFileSync(src));
const dv = new DataView(b.buffer, b.byteOffset, b.byteLength);
const hlen = dv.getUint32(8, true);
const header = JSON.parse(new TextDecoder().decode(b.subarray(12, 12 + hlen)));
let priv, pubRaw;
try { const k = JSON.parse(readFileSync(keyfile, "utf8")); priv = { key: Buffer.from(k.priv, "base64"), format: "der", type: "pkcs8" }; pubRaw = k.pub; }
catch {
  const kp = generateKeyPairSync("ed25519");
  const pubDer = kp.publicKey.export({ format: "der", type: "spki" });
  pubRaw = pubDer.subarray(pubDer.length - 32).toString("hex");
  const pd = kp.privateKey.export({ format: "der", type: "pkcs8" });
  writeFileSync(keyfile, JSON.stringify({ priv: pd.toString("base64"), pub: pubRaw }));
  priv = { key: pd, format: "der", type: "pkcs8" };
}
header.pilot = pilot; header.key = pubRaw; header.seq = Number(seq);
const h = new TextEncoder().encode(JSON.stringify(header));
const rest = b.subarray(12 + hlen, b.length - 64);
const body = new Uint8Array(12 + h.length + rest.length);
body.set(b.subarray(0, 8)); new DataView(body.buffer).setUint32(8, h.length, true); body.set(h, 12); body.set(rest, 12 + h.length);
const sig = sign(null, body, priv);
writeFileSync(out, Buffer.concat([Buffer.from(body), sig]));
