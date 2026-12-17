-- actor_id aceita device_id (text) e user_id (uuid as text); tabela vazia => conversao lossless
DO $$ BEGIN
  IF (SELECT count(*) FROM audit_log) = 0 THEN
    ALTER TABLE audit_log ALTER COLUMN actor_id TYPE TEXT USING actor_id::text;
  END IF;
END $$;
