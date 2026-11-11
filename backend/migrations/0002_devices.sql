CREATE TABLE IF NOT EXISTS devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    name text NOT NULL,
    phone_number text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN (
        'pending','connecting','qr_pending','connected',
        'disconnected','logged_out','error','suspended'
    )),
    engine_instance_id text,
    lease_expires_at timestamptz,
    last_connected_at timestamptz,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX IF NOT EXISTS devices_tenant_name_uq
    ON devices (tenant_id, lower(name)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS devices_phone_uq
    ON devices (phone_number) WHERE phone_number IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS devices_tenant_status_idx ON devices (tenant_id, status);
CREATE INDEX IF NOT EXISTS devices_status_lease_idx ON devices (status, lease_expires_at);
