-- Automatic package re-sync tracking fields on sync_state and soft unavailability on packages.
-- Keeps admin is_hidden strictly separate from automated missing-repo/manifest detection.

ALTER TABLE sync_state
    ADD COLUMN IF NOT EXISTS last_checked_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_changed_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_commit_sha  TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS last_sync_status TEXT NOT NULL DEFAULT 'pending';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'sync_state_status_chk'
    ) THEN
        ALTER TABLE sync_state
            ADD CONSTRAINT sync_state_status_chk
            CHECK (last_sync_status IN ('pending', 'ok', 'unchanged', 'error', 'missing'));
    END IF;
END $$;

UPDATE sync_state ss
SET last_checked_at = ss.updated_at,
    last_commit_sha = coalesce(v.resolved_commit_sha, ''),
    last_sync_status = CASE
        WHEN ss.consecutive_failures > 0 OR ss.last_error <> '' THEN 'error'
        ELSE 'ok'
    END
FROM packages p
LEFT JOIN versions v ON v.id = p.latest_version_id
WHERE ss.package_id = p.id
  AND ss.last_checked_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_sync_state_due
    ON sync_state (next_sync_at ASC);

ALTER TABLE packages
    ADD COLUMN IF NOT EXISTS is_unavailable     BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS unavailable_reason TEXT NOT NULL DEFAULT '';
