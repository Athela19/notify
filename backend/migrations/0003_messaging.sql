CREATE TABLE IF NOT EXISTS contacts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    device_id uuid NOT NULL,
    jid text NOT NULL,
    lid text,
    phone_number text,
    display_name text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (device_id, jid),
    FOREIGN KEY (tenant_id, device_id) REFERENCES devices (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS contacts_tenant_phone_idx ON contacts (tenant_id, phone_number);
CREATE INDEX IF NOT EXISTS contacts_tenant_lid_idx ON contacts (tenant_id, lid);

CREATE TABLE IF NOT EXISTS conversations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    device_id uuid NOT NULL,
    contact_id uuid NOT NULL,
    last_message_id uuid,
    last_message_at timestamptz,
    unread_count integer NOT NULL DEFAULT 0 CHECK (unread_count >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, device_id, contact_id),
    FOREIGN KEY (tenant_id, device_id) REFERENCES devices (tenant_id, id),
    FOREIGN KEY (tenant_id, contact_id) REFERENCES contacts (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS conversations_tenant_last_idx
    ON conversations (tenant_id, last_message_at DESC NULLS LAST);

CREATE TABLE IF NOT EXISTS messages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    device_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    direction text NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    type text NOT NULL CHECK (type IN ('text', 'image', 'document', 'video', 'audio', 'location', 'unsupported')),
    content jsonb NOT NULL DEFAULT '{}'::jsonb,
    status text NOT NULL,
    provider_message_id text,
    client_reference text,
    source text NOT NULL DEFAULT 'platform' CHECK (source IN ('platform', 'external_device')),
    failure_code text,
    failure_reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at timestamptz,
    delivered_at timestamptz,
    read_at timestamptz,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, device_id) REFERENCES devices (tenant_id, id),
    FOREIGN KEY (tenant_id, conversation_id) REFERENCES conversations (tenant_id, id)
);

CREATE UNIQUE INDEX IF NOT EXISTS messages_provider_uq
    ON messages (device_id, provider_message_id)
    WHERE provider_message_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS messages_tenant_device_created_idx
    ON messages (tenant_id, device_id, created_at DESC);
CREATE INDEX IF NOT EXISTS messages_conversation_created_idx
    ON messages (conversation_id, created_at DESC);
CREATE INDEX IF NOT EXISTS messages_tenant_status_idx ON messages (tenant_id, status);
CREATE INDEX IF NOT EXISTS messages_client_reference_idx ON messages (client_reference);

CREATE TABLE IF NOT EXISTS message_status_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    status text NOT NULL,
    occurred_at timestamptz NOT NULL,
    raw_ref jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS message_status_events_msg_idx
    ON message_status_events (message_id, occurred_at);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    key text NOT NULL,
    request_hash text NOT NULL,
    message_id uuid,
    status text NOT NULL CHECK (status IN ('in_progress', 'completed')),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, key)
);

CREATE INDEX IF NOT EXISTS idempotency_keys_expires_idx ON idempotency_keys (expires_at);

CREATE TABLE IF NOT EXISTS jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    type text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'processing', 'done', 'failed', 'cancelled')),
    stage text CHECK (stage IS NULL OR stage IN ('claimed', 'dispatching', 'done')),
    attempts integer NOT NULL DEFAULT 0,
    max_attempts integer NOT NULL DEFAULT 5,
    run_at timestamptz NOT NULL DEFAULT now(),
    locked_by text,
    locked_until timestamptz,
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS jobs_status_run_idx ON jobs (status, run_at);
CREATE INDEX IF NOT EXISTS jobs_tenant_status_idx ON jobs (tenant_id, status);
CREATE INDEX IF NOT EXISTS jobs_locked_until_idx ON jobs (status, locked_until);
