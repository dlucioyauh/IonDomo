-- RLS Fase 2b: isolamento por usuario nas tabelas IonForge (FORCE p/ owner nao bypassar)
ALTER TABLE forge_user_attributes ENABLE ROW LEVEL SECURITY;
ALTER TABLE forge_user_attributes FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS forge_ua_own ON forge_user_attributes;
CREATE POLICY forge_ua_own ON forge_user_attributes
  USING (user_id = current_setting('app.user_id', true)::uuid)
  WITH CHECK (user_id = current_setting('app.user_id', true)::uuid);
ALTER TABLE forge_points_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE forge_points_ledger FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS forge_ledger_own ON forge_points_ledger;
CREATE POLICY forge_ledger_own ON forge_points_ledger
  USING (user_id = current_setting('app.user_id', true)::uuid)
  WITH CHECK (user_id = current_setting('app.user_id', true)::uuid);
ALTER TABLE forge_quest_completions ENABLE ROW LEVEL SECURITY;
ALTER TABLE forge_quest_completions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS forge_qc_own ON forge_quest_completions;
CREATE POLICY forge_qc_own ON forge_quest_completions
  USING (user_id = current_setting('app.user_id', true)::uuid)
  WITH CHECK (user_id = current_setting('app.user_id', true)::uuid);
ALTER TABLE forge_titles ENABLE ROW LEVEL SECURITY;
ALTER TABLE forge_titles FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS forge_titles_own ON forge_titles;
CREATE POLICY forge_titles_own ON forge_titles
  USING (user_id = current_setting('app.user_id', true)::uuid)
  WITH CHECK (user_id = current_setting('app.user_id', true)::uuid);
