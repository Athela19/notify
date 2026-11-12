CREATE TABLE IF NOT EXISTS broadcasts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    device_id uuid NOT NULL,
    name text NOT NULL DEFAULT '',
    type text NOT NULL CHECK (type IN ('text', 'image', 'document', 'video', 'audio', 'location', 'unsupported')),
    content jsonb NOT NULL DEFAULT '{}'::jsonb,
    status text NOT NULL DEFAULT 'queued' CHECK (status IN (
        'draft', 'queued', 'running', 'completed', 'cancelled', 'failed'
    )),
    total integer NOT NULL DEFAULT 0 CHECK (total >= 0),
    queued integer NOT NULL DEFAULT 0 CHECK (queued >= 0),
    sent integer NOT NULL DEFAULT 0 CHECK (sent >= 0),
    failed integer NOT NULL DEFAULT 0 CHECK (failed >= 0),
    skipped integer NOT NULL DEFAULT 0 CHECK (skipped >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    finished_at timestamptz,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, device_id) REFERENCES devices (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS broadcasts_tenant_created_idx
    ON broadcasts (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS broadcasts_tenant_status_idx
    ON broadcasts (tenant_id, status);

CREATE TABLE IF NOT EXISTS broadcast_recipients (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    broadcast_id uuid NOT NULL,
    tenant_id uuid NOT NULL,
    phone_number text NOT NULL,
    message_id uuid,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN (
        'pending', 'queued', 'sent', 'failed', 'skipped'
    )),
    failure_code text,
    failure_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (broadcast_id, phone_number),
    FOREIGN KEY (tenant_id, broadcast_id) REFERENCES broadcasts (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, message_id) REFERENCES messages (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS broadcast_recipients_broadcast_idx
    ON broadcast_recipients (broadcast_id, status);
CREATE INDEX IF NOT EXISTS broadcast_recipients_message_idx
    ON broadcast_recipients (message_id)
    WHERE message_id IS NOT NULL;
