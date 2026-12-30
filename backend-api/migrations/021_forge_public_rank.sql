-- Placar publico: UNICOS dados expostos sao user_id/score/title.
-- RLS ligado (sem FORCE): o owner escreve; policy de leitura publica explicita.
-- Cada usuario grava somente a propria linha, de dentro da tx com app.user_id setado,
-- onde o RLS de forge_points_ledger/forge_titles permite ler o proprio dado.
CREATE TABLE IF NOT EXISTS forge_public_rank (
  user_id    UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  score      BIGINT NOT NULL DEFAULT 0,
  title      TEXT,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE forge_public_rank ENABLE ROW LEVEL SECURITY;
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE tablename='forge_public_rank' AND policyname='forge_public_rank_read') THEN
    CREATE POLICY forge_public_rank_read ON forge_public_rank FOR SELECT USING (true);
  END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_ledger_dedup ON forge_points_ledger ((ref->>'dedup_key'));
