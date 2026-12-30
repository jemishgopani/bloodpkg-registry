-- Postgres-backed job queue (no Redis required in Phase 1).
-- Workers claim jobs using SELECT ... FOR UPDATE SKIP LOCKED.

CREATE TABLE IF NOT EXISTS crawl_jobs (
    id           BIGSERIAL PRIMARY KEY,
    kind         TEXT NOT NULL,
    payload      JSONB NOT NULL DEFAULT '{}'::jsonb,
    dedupe_key   TEXT,
    status       TEXT NOT NULL DEFAULT 'pending',
    attempts     INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 5,
    run_after    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    locked_at    TIMESTAMPTZ,
    locked_by    TEXT NOT NULL DEFAULT '',
    last_error   TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT crawl_jobs_kind_chk CHECK (kind IN ('sync_repo', 'seed_blood', 'seed_awesome', 'process_submission')),
    CONSTRAINT crawl_jobs_status_chk CHECK (status IN ('pending', 'running', 'done', 'failed'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_crawl_jobs_dedupe_active
    ON crawl_jobs (dedupe_key)
    WHERE dedupe_key IS NOT NULL AND status IN ('pending', 'running');

CREATE INDEX IF NOT EXISTS idx_crawl_jobs_claim
    ON crawl_jobs (run_after ASC, id ASC)
    WHERE status = 'pending';
