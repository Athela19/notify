-- Plan 03: tarif per pesan, limit paket, dan rate limit terdistribusi.
-- Konfigurasi limit/harga disimpan di database agar dapat diubah tanpa deploy.
CREATE TABLE IF NOT EXISTS system_settings (
    key        text PRIMARY KEY,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tenant_settings (
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    key        text NOT NULL,
    value      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, key)
);

CREATE TABLE IF NOT EXISTS rate_limit_counters (
    bucket       text NOT NULL,
    window_start timestamptz NOT NULL,
    count        integer NOT NULL DEFAULT 0,
    PRIMARY KEY (bucket, window_start)
);

CREATE INDEX IF NOT EXISTS rate_limit_counters_window_idx
    ON rate_limit_counters (window_start);

INSERT INTO system_settings (key, value) VALUES
    ('price_per_message_idr', '500'),
    ('apikey_rate_limit_per_minute', '120'),
    ('apikey_read_rate_limit_per_minute', '300'),
    ('public_rate_limit_per_minute', '300'),
    ('device_limit', '10'),
    ('apikey_active_limit', '5'),
    ('webhook_endpoint_limit', '3')
ON CONFLICT (key) DO NOTHING;
