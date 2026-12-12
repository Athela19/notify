ALTER TABLE broadcasts
    ADD COLUMN IF NOT EXISTS scheduled_at timestamptz;

ALTER TABLE broadcasts
    DROP CONSTRAINT IF EXISTS broadcasts_status_check;

ALTER TABLE broadcasts
    ADD CONSTRAINT broadcasts_status_check
    CHECK (status IN ('draft', 'scheduled', 'queued', 'running', 'completed', 'cancelled', 'failed'));

CREATE INDEX IF NOT EXISTS broadcasts_due_idx
    ON broadcasts (scheduled_at)
    WHERE status = 'scheduled';
