import { test } from "node:test";
import assert from "node:assert/strict";
import { generateKeyPairSync, createSign } from "node:crypto";
import { actionAuth } from "../src/oidc.js";

const { privateKey, publicKey } = generateKeyPairSync("rsa", { modulusLength: 2048 });
const jwk = { ...publicKey.export({ format: "jwk" }), kid: "k1", alg: "RS256", use: "sig" };
const b64 = o => Buffer.from(JSON.stringify(o)).toString("base64url");
function token(claims, kid = "k1") {
  const h = b64({ alg: "RS256", kid, typ: "JWT" }), p = b64(claims);
  const s = createSign("RSA-SHA256").update(`${h}.${p}`).sign(privateKey).toString("base64url");
  return `${h}.${p}.${s}`;
}
const now = Math.floor(Date.now() / 1000);
const good = { iss: "https://token.actions.githubusercontent.com", aud: "pandoraos-highscores", repository: "PandorasBuechse/PandoraOS",
  workflow_ref: "PandorasBuechse/PandoraOS/.github/workflows/video-check.yml@refs/heads/main", exp: now + 300, nbf: now - 5 };
const env = {};
const req = t => new Request("https://x/api/video/pending", { headers: { Authorization: `Bearer ${t}` } });
const jwks = async () => ({ keys: [jwk] });

test("the workflow's token passes", async () => assert.equal(await actionAuth(env, req(token(good)), jwks), true));
test("another repository, workflow, audience or an old token fail", async () => {
  for (const bad of [{ repository: "someone/else" }, { workflow_ref: "PandorasBuechse/PandoraOS/.github/workflows/other.yml@refs/heads/main" },
                     { aud: "x" }, { exp: now - 10 }, { iss: "https://evil" }])
    assert.equal(await actionAuth(env, req(token({ ...good, ...bad })), jwks), false, JSON.stringify(bad));
});
test("a changed token fails", async () => {
  const t = token(good).split(".");
  t[1] = b64({ ...good, repository: "PandorasBuechse/PandoraOS", aud: "pandoraos-highscores", sub: "x" });
  assert.equal(await actionAuth(env, req(t.join(".")), jwks), false);
  assert.equal(await actionAuth(env, new Request("https://x"), jwks), false);
});
