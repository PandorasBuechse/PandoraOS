// PandoraOS online highscores: only this repository's video-check workflow may
// fetch clips and report results - checked by its GitHub Actions OIDC token.
const now = () => Math.floor(Date.now() / 1000);

export function b64url(s) {
  s = s.replace(/-/g, "+").replace(/_/g, "/");
  while (s.length % 4) s += "=";
  const bin = atob(s);
  const b = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) b[i] = bin.charCodeAt(i);
  return b;
}

// A GitHub Actions OIDC token from this repository's video workflow.
export async function actionAuth(env, req, fetchJwks = () => fetch("https://token.actions.githubusercontent.com/.well-known/jwks", { cf: { cacheTtl: 3600 } }).then(r => r.json())) {
  const m = (req.headers.get("Authorization") || "").match(/^Bearer (.+)$/);
  if (!m) return false;
  const parts = m[1].split(".");
  if (parts.length !== 3) return false;
  try {
    const head = JSON.parse(new TextDecoder().decode(b64url(parts[0])));
    const claims = JSON.parse(new TextDecoder().decode(b64url(parts[1])));
    if (head.alg !== "RS256") return false;
    if (claims.iss !== "https://token.actions.githubusercontent.com") return false;
    if (claims.aud !== (env.OIDC_AUDIENCE || "pandoraos-highscores")) return false;
    if (claims.repository !== (env.VIDEO_REPO || "PandorasBuechse/PandoraOS")) return false;
    if (!String(claims.workflow_ref || "").startsWith(`${env.VIDEO_REPO || "PandorasBuechse/PandoraOS"}/.github/workflows/video-check.yml@refs/heads/main`)) return false;
    if (!(claims.exp > now()) || (claims.nbf && claims.nbf > now() + 60)) return false;
    const jwks = await fetchJwks();
    const jwk = (jwks.keys || []).find(k => k.kid === head.kid);
    if (!jwk) return false;
    const key = await crypto.subtle.importKey("jwk", jwk, { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" }, false, ["verify"]);
    return await crypto.subtle.verify("RSASSA-PKCS1-v1_5", key, b64url(parts[2]), new TextEncoder().encode(`${parts[0]}.${parts[1]}`));
  } catch { return false; }
}

