ALTER TABLE contacts
    ADD COLUMN IF NOT EXISTS is_on_wa boolean,
    ADD COLUMN IF NOT EXISTS wa_checked_at timestamptz;

ALTER TABLE devices
    ADD COLUMN IF NOT EXISTS send_paused_until timestamptz;
