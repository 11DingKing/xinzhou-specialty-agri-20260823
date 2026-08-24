ALTER TABLE outbox_jobs ADD COLUMN lease_owner TEXT NOT NULL DEFAULT '';
ALTER TABLE outbox_jobs ADD COLUMN lease_until TEXT;
ALTER TABLE outbox_jobs ADD COLUMN terminal_at TEXT;
CREATE INDEX outbox_claim_idx ON outbox_jobs(processed_at, terminal_at, available_at, lease_until);
