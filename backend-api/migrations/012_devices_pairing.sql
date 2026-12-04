BEGIN;

ALTER TABLE devices
    ADD COLUMN IF NOT EXISTS user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS auth_token TEXT,
    ADD COLUMN IF NOT EXISTS device_name TEXT,
    ADD COLUMN IF NOT EXISTS device_model TEXT,
    ADD COLUMN IF NOT EXISTS paired_at TIMESTAMPTZ;

CREATE UNIQUE INDEX IF NOT EXISTS idx_devices_auth_token_unique
    ON devices (auth_token)
    WHERE auth_token IS NOT NULL AND auth_token <> '';

CREATE INDEX IF NOT EXISTS idx_devices_user_id
    ON devices (user_id)
    WHERE user_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS device_pairing_codes (
    code TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_name TEXT NOT NULL DEFAULT '',
    device_model TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_device_pairing_codes_user_expires
    ON device_pairing_codes (user_id, expires_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE devices TO iondomo;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE device_pairing_codes TO iondomo;

COMMIT;
