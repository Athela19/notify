CREATE TABLE IF NOT EXISTS contact_avatars (
    contact_id uuid PRIMARY KEY REFERENCES contacts (id) ON DELETE CASCADE,
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    url text NOT NULL DEFAULT '',
    picture_id text NOT NULL DEFAULT '',
    not_found boolean NOT NULL DEFAULT false,
    fetched_at timestamptz,
    requested_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS contact_avatars_tenant_idx ON contact_avatars (tenant_id);
