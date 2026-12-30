-- Store optional submitter email solely to send submission confirmation emails.
-- Never returned in public API responses.

ALTER TABLE submission_requests
    ADD COLUMN IF NOT EXISTS submitter_email TEXT NOT NULL DEFAULT '';
