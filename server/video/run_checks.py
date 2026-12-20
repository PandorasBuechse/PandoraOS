#!/usr/bin/env python3
# PandoraOS online highscores: the video checks waiting on the server, run by
# GitHub Actions (.github/workflows/video-check.yml). The server lets in only
# this repository's workflow (its OIDC token), nothing else needs a secret.
import json
import os
import sys
import tempfile
import urllib.request

from check_video import check

API = os.environ.get("HIGHSCORE_API", "").rstrip("/")
AUD = "pandoraos-highscores"


def oidc_token():
    url = os.environ["ACTIONS_ID_TOKEN_REQUEST_URL"] + "&audience=" + AUD
    req = urllib.request.Request(url, headers={"Authorization": "Bearer " + os.environ["ACTIONS_ID_TOKEN_REQUEST_TOKEN"]})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.load(r)["value"]


def call(path, token=None, data=None):
    headers = {"User-Agent": "pandoraos-video-check"}
    if token:
        headers["Authorization"] = "Bearer " + token
    if data is not None:
        headers["Content-Type"] = "application/json"
        data = json.dumps(data).encode()
    req = urllib.request.Request(API + path, data=data, headers=headers, method="POST" if data is not None else "GET")
    with urllib.request.urlopen(req, timeout=120) as r:
        return r.read()


def main():
    if not API:
        print("HIGHSCORE_API is not set")
        return 1
    token = oidc_token()
    pending = json.loads(call("/api/video/pending", token)).get("videos", [])
    print(f"{len(pending)} clips to check")
    for v in pending:
        with tempfile.TemporaryDirectory() as d:
            clip = os.path.join(d, "clip.webm")
            with open(clip, "wb") as f:
                f.write(call(f"/api/video/{v['id']}/clip", token))
            flight = call(f"/api/flight/{v['flight']}/file")
            try:
                res = check(flight, clip)
            except Exception as e:  # a clip that cannot be read
                res = {"ok": False, "note": f"the clip cannot be read ({type(e).__name__})"}
            print(v["id"], v["flight"][:12], json.dumps(res)[:300])
            token = oidc_token()   # a fresh one: they last only minutes
            call(f"/api/video/{v['id']}/result", token, res)
    return 0


if __name__ == "__main__":
    sys.exit(main())
