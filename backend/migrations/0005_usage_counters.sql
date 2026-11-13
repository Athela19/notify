CREATE TABLE IF NOT EXISTS usage_counters (
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    date date NOT NULL,
    outbound_count integer NOT NULL DEFAULT 0 CHECK (outbound_count >= 0),
    inbound_count integer NOT NULL DEFAULT 0 CHECK (inbound_count >= 0),
    PRIMARY KEY (tenant_id, date)
);
