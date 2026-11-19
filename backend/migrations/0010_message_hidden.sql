ALTER TABLE messages ADD COLUMN IF NOT EXISTS hidden_at timestamptz;

CREATE INDEX IF NOT EXISTS messages_tenant_visible_created_idx
    ON messages (tenant_id, created_at DESC)
    WHERE hidden_at IS NULL;
