-- Blood Package Registry (bloodpkg.com) — Phase 1 Initial Schema
-- Canonical identity is Git coordinate (github:owner/repo or github:owner/repo//subpath),
-- NOT manifest_name, because multiple repositories can declare the same package name.

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS packages (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    canonical_coord   TEXT NOT NULL UNIQUE,
    source_host       TEXT NOT NULL DEFAULT 'github',
    owner             TEXT NOT NULL,
    repo              TEXT NOT NULL,
    subpath           TEXT NOT NULL DEFAULT '',
    manifest_name     TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',
    repo_url          TEXT NOT NULL,
    homepage_url      TEXT NOT NULL DEFAULT '',
    license_spdx      TEXT NOT NULL DEFAULT '',
    default_branch    TEXT NOT NULL DEFAULT 'main',
    topics            TEXT[] NOT NULL DEFAULT '{}',
    stars             INTEGER NOT NULL DEFAULT 0,
    forks             INTEGER NOT NULL DEFAULT 0,
    open_issues       INTEGER NOT NULL DEFAULT 0,
    repo_created_at   TIMESTAMPTZ,
    last_commit_at    TIMESTAMPTZ,
    is_archived       BOOLEAN NOT NULL DEFAULT FALSE,
    is_official       BOOLEAN NOT NULL DEFAULT FALSE,
    is_hidden         BOOLEAN NOT NULL DEFAULT FALSE,
    latest_version_id UUID,
    latest_caps_mode  TEXT NOT NULL DEFAULT 'parse_failed',
    latest_has_ffi    BOOLEAN NOT NULL DEFAULT FALSE,
    trust_flags       JSONB NOT NULL DEFAULT '[]'::jsonb,
    discovery_source  TEXT NOT NULL DEFAULT 'manual',
    readme_markdown   TEXT NOT NULL DEFAULT '',
    readme_path       TEXT NOT NULL DEFAULT '',
    last_synced_at    TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    search_tsv        TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(manifest_name, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(owner, '') || ' ' || coalesce(repo, '') || ' ' || coalesce(subpath, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'C')
    ) STORED,
    CONSTRAINT packages_coord_unique UNIQUE (source_host, owner, repo, subpath),
    CONSTRAINT packages_caps_mode_chk CHECK (
        latest_caps_mode IN ('explicit_list', 'empty_restricted', 'omitted_all_local_none_fetched', 'parse_failed')
    )
);

CREATE INDEX IF NOT EXISTS idx_packages_search_tsv ON packages USING GIN (search_tsv);
CREATE INDEX IF NOT EXISTS idx_packages_manifest_name_trgm ON packages USING GIN (manifest_name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_packages_repo_trgm ON packages USING GIN (repo gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_packages_manifest_name ON packages (manifest_name);
CREATE INDEX IF NOT EXISTS idx_packages_stars_desc ON packages (stars DESC) WHERE NOT is_hidden;
CREATE INDEX IF NOT EXISTS idx_packages_updated_desc ON packages (last_commit_at DESC NULLS LAST) WHERE NOT is_hidden;
CREATE INDEX IF NOT EXISTS idx_packages_official ON packages (is_official) WHERE NOT is_hidden;
CREATE INDEX IF NOT EXISTS idx_packages_caps_mode ON packages (latest_caps_mode) WHERE NOT is_hidden;
CREATE INDEX IF NOT EXISTS idx_packages_ffi ON packages (latest_has_ffi) WHERE NOT is_hidden;

CREATE TABLE IF NOT EXISTS versions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id              UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    version_label           TEXT NOT NULL,
    git_ref                 TEXT NOT NULL,
    resolved_commit_sha     CHAR(40) NOT NULL,
    published_at            TIMESTAMPTZ,
    entry_point             TEXT NOT NULL DEFAULT '',
    src_dir                 TEXT NOT NULL DEFAULT '',
    compiler_compat         TEXT NOT NULL DEFAULT '',
    manifest_schema_version TEXT NOT NULL DEFAULT 'v1',
    parse_status            TEXT NOT NULL DEFAULT 'ok',
    parse_error             TEXT NOT NULL DEFAULT '',
    doc_warnings            JSONB NOT NULL DEFAULT '[]'::jsonb,
    unloaded_globs          JSONB NOT NULL DEFAULT '[]'::jsonb,
    raw_manifest            TEXT NOT NULL,
    manifest_sha256         CHAR(64) NOT NULL,
    caps_mode               TEXT NOT NULL DEFAULT 'parse_failed',
    has_ffi                 BOOLEAN NOT NULL DEFAULT FALSE,
    ffi_summary             JSONB NOT NULL DEFAULT '{}'::jsonb,
    trust_flags             JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_yanked               BOOLEAN NOT NULL DEFAULT FALSE,
    is_tag_mutated          BOOLEAN NOT NULL DEFAULT FALSE,
    -- Reserved nullable hooks for Phase 2/3 object storage & checksums
    source_sha256           CHAR(64),
    object_key              TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT versions_pkg_ref_unique UNIQUE (package_id, git_ref),
    CONSTRAINT versions_parse_status_chk CHECK (parse_status IN ('ok', 'partial', 'failed')),
    CONSTRAINT versions_caps_mode_chk CHECK (
        caps_mode IN ('explicit_list', 'empty_restricted', 'omitted_all_local_none_fetched', 'parse_failed')
    )
);

CREATE INDEX IF NOT EXISTS idx_versions_package_published ON versions (package_id, published_at DESC NULLS LAST, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_versions_commit_sha ON versions (resolved_commit_sha);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'packages_latest_version_fk'
    ) THEN
        ALTER TABLE packages
            ADD CONSTRAINT packages_latest_version_fk
            FOREIGN KEY (latest_version_id) REFERENCES versions(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS version_capabilities (
    version_id UUID NOT NULL REFERENCES versions(id) ON DELETE CASCADE,
    capability TEXT NOT NULL,
    scope      TEXT NOT NULL DEFAULT 'runtime',
    PRIMARY KEY (version_id, capability, scope),
    CONSTRAINT version_capabilities_scope_chk CHECK (scope IN ('runtime', 'test'))
);

CREATE INDEX IF NOT EXISTS idx_version_capabilities_cap ON version_capabilities (capability, scope);

CREATE TABLE IF NOT EXISTS dependencies (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version_id   UUID NOT NULL REFERENCES versions(id) ON DELETE CASCADE,
    dep_name     TEXT NOT NULL,
    dep_scope    TEXT NOT NULL DEFAULT 'runtime',
    source_kind  TEXT NOT NULL DEFAULT 'workspace',
    dep_coord    TEXT NOT NULL DEFAULT '',
    dep_url      TEXT NOT NULL DEFAULT '',
    dep_ref      TEXT NOT NULL DEFAULT '',
    dep_subpath  TEXT NOT NULL DEFAULT '',
    caps_mode    TEXT NOT NULL DEFAULT 'omitted_all_local_none_fetched',
    granted_caps JSONB NOT NULL DEFAULT '[]'::jsonb,
    CONSTRAINT dependencies_scope_chk CHECK (dep_scope IN ('runtime', 'test')),
    CONSTRAINT dependencies_source_chk CHECK (source_kind IN ('blood', 'git', 'path', 'workspace', 'unknown'))
);

CREATE INDEX IF NOT EXISTS idx_dependencies_version ON dependencies (version_id);
CREATE INDEX IF NOT EXISTS idx_dependencies_dep_name ON dependencies (dep_name);
CREATE INDEX IF NOT EXISTS idx_dependencies_dep_coord ON dependencies (dep_coord) WHERE dep_coord <> '';

CREATE TABLE IF NOT EXISTS version_grants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version_id      UUID NOT NULL REFERENCES versions(id) ON DELETE CASCADE,
    via_path        JSONB NOT NULL DEFAULT '[]'::jsonb,
    caps            JSONB NOT NULL DEFAULT '[]'::jsonb,
    allow_ffi       BOOLEAN NOT NULL DEFAULT FALSE,
    allow_callbacks BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_version_grants_version ON version_grants (version_id);

CREATE TABLE IF NOT EXISTS tag_mutations (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id   UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    git_ref      TEXT NOT NULL,
    previous_sha CHAR(40) NOT NULL,
    new_sha      CHAR(40) NOT NULL,
    detected_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tag_mutations_pkg ON tag_mutations (package_id, detected_at DESC);

CREATE TABLE IF NOT EXISTS sync_state (
    package_id           UUID PRIMARY KEY REFERENCES packages(id) ON DELETE CASCADE,
    etag                 TEXT NOT NULL DEFAULT '',
    last_http_status     INTEGER NOT NULL DEFAULT 0,
    consecutive_failures INTEGER NOT NULL DEFAULT 0,
    next_sync_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error           TEXT NOT NULL DEFAULT '',
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS submission_requests (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    repo_url        TEXT NOT NULL,
    canonical_coord TEXT NOT NULL,
    subpath         TEXT NOT NULL DEFAULT '',
    note            TEXT NOT NULL DEFAULT '',
    submitter_hash  TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'queued',
    error_message   TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at    TIMESTAMPTZ,
    CONSTRAINT submissions_status_chk CHECK (status IN ('queued', 'processing', 'indexed', 'failed', 'rejected'))
);

CREATE INDEX IF NOT EXISTS idx_submissions_status ON submission_requests (status, created_at ASC);

CREATE TABLE IF NOT EXISTS reports (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id     UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    version_ref    TEXT NOT NULL DEFAULT '',
    commit_sha     TEXT NOT NULL DEFAULT '',
    reason         TEXT NOT NULL,
    details        TEXT NOT NULL DEFAULT '',
    reporter_hash  TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'open',
    moderator_note TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at    TIMESTAMPTZ,
    CONSTRAINT reports_reason_chk CHECK (reason IN ('malware', 'typosquatting', 'tag_tampering', 'broken_manifest', 'license_violation', 'other')),
    CONSTRAINT reports_status_chk CHECK (status IN ('open', 'reviewing', 'resolved', 'dismissed'))
);

CREATE INDEX IF NOT EXISTS idx_reports_status ON reports (status, created_at DESC);
