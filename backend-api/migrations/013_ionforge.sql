-- IonForge P1: atributos dinamicos, ledger append-only, titulos, leaderboard
CREATE TABLE IF NOT EXISTS forge_attributes (
  id SERIAL PRIMARY KEY,
  key TEXT UNIQUE NOT NULL,
  label TEXT NOT NULL,
  created_by TEXT NOT NULL DEFAULT 'agent',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS forge_user_attributes (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  attribute_id INT NOT NULL REFERENCES forge_attributes(id) ON DELETE CASCADE,
  xp INT NOT NULL DEFAULT 0,
  level INT NOT NULL DEFAULT 1,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, attribute_id)
);
CREATE TABLE IF NOT EXISTS forge_points_ledger (
  id BIGSERIAL PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  attribute_id INT REFERENCES forge_attributes(id),
  delta INT NOT NULL,
  reason TEXT NOT NULL,
  source TEXT NOT NULL DEFAULT 'self_report',
  ref JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ledger_user ON forge_points_ledger(user_id);
CREATE TABLE IF NOT EXISTS forge_quests (
  id SERIAL PRIMARY KEY,
  key TEXT UNIQUE NOT NULL,
  title TEXT NOT NULL,
  description TEXT,
  kind TEXT NOT NULL CHECK (kind IN ('daily','weekly','story')),
  attribute_key TEXT,
  xp_reward INT NOT NULL DEFAULT 10,
  weight NUMERIC NOT NULL DEFAULT 1,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_by TEXT NOT NULL DEFAULT 'agent'
);
CREATE TABLE IF NOT EXISTS forge_quest_completions (
  id BIGSERIAL PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  quest_id INT NOT NULL REFERENCES forge_quests(id) ON DELETE CASCADE,
  verified BOOLEAN NOT NULL DEFAULT FALSE,
  completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS forge_titles (
  id SERIAL PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  attribute_key TEXT,
  source_work TEXT,
  season INT NOT NULL DEFAULT 1,
  coined_by TEXT NOT NULL DEFAULT 'agent',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id, season, title)
);
CREATE MATERIALIZED VIEW IF NOT EXISTS forge_leaderboard AS
  SELECT user_id, SUM(delta)::BIGINT AS score
  FROM forge_points_ledger GROUP BY user_id;
CREATE UNIQUE INDEX IF NOT EXISTS idx_leaderboard_user ON forge_leaderboard(user_id);
