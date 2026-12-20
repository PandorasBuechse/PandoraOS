-- PandoraOS online highscores (Cloudflare D1). Apply: wrangler d1 execute pandoraos-highscores --remote --file schema.sql
CREATE TABLE IF NOT EXISTS pilots (
  key      TEXT PRIMARY KEY,                -- the VRX's Ed25519 public key (hex): the pilot's ID
  name     TEXT NOT NULL UNIQUE COLLATE NOCASE,
  created  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS flights (
  id         TEXT PRIMARY KEY,              -- SHA-512 of the file, its first 32 bytes (hex)
  key        TEXT NOT NULL REFERENCES pilots(key),
  seq        INTEGER NOT NULL,
  prev       TEXT,
  started    INTEGER,                       -- unix seconds, from the VRX's clock (NULL unknown)
  uploaded   INTEGER NOT NULL,
  fw         TEXT, air TEXT,
  best       INTEGER NOT NULL,              -- the best minute
  best_at    INTEGER NOT NULL,              -- ms after the arm
  total      INTEGER NOT NULL,
  combo_max  INTEGER NOT NULL,
  kinds      INTEGER NOT NULL,
  best_trick_pts  INTEGER NOT NULL,
  best_trick_kind INTEGER NOT NULL,
  ntricks    INTEGER NOT NULL,
  armed_ms   INTEGER NOT NULL,
  tricks     TEXT NOT NULL,                 -- JSON [[t0,t1,kind,points,combo,rep,base], ...]
  checks     TEXT NOT NULL,                 -- JSON {flags, stats}
  status     TEXT NOT NULL,                 -- ok | flagged
  video      TEXT,                          -- NULL none | pending | ok | fail
  video_note TEXT
);
CREATE INDEX IF NOT EXISTS flights_key_best ON flights(key, status, best DESC);
CREATE INDEX IF NOT EXISTS flights_status_best ON flights(status, best DESC);
CREATE INDEX IF NOT EXISTS flights_key_seq ON flights(key, seq);

-- the file itself (readings and all), for the video check and checking again later
CREATE TABLE IF NOT EXISTS flight_files (
  id    TEXT PRIMARY KEY REFERENCES flights(id),
  bytes BLOB NOT NULL
);

-- video checks: one row per clip sent in
CREATE TABLE IF NOT EXISTS videos (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  flight    TEXT NOT NULL REFERENCES flights(id),
  uploaded  INTEGER NOT NULL,
  bytes     INTEGER NOT NULL,
  state     TEXT NOT NULL,                  -- pending | ok | fail
  result    TEXT                            -- JSON from the check
);
CREATE INDEX IF NOT EXISTS videos_state ON videos(state, uploaded);
