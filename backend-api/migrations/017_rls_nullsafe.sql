-- policies null/empty-safe: GUC ausente/vazio => NULL => sem rows (fail-closed), nunca erro de cast
DROP POLICY IF EXISTS forge_ua_own ON forge_user_attributes;
CREATE POLICY forge_ua_own ON forge_user_attributes
  USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
DROP POLICY IF EXISTS forge_ledger_own ON forge_points_ledger;
CREATE POLICY forge_ledger_own ON forge_points_ledger
  USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
DROP POLICY IF EXISTS forge_qc_own ON forge_quest_completions;
CREATE POLICY forge_qc_own ON forge_quest_completions
  USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
DROP POLICY IF EXISTS forge_titles_own ON forge_titles;
CREATE POLICY forge_titles_own ON forge_titles
  USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
