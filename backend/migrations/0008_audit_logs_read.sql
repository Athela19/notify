-- Cursor pagination audit logs: tenant + newest first, id tie-breaker.
CREATE INDEX IF NOT EXISTS audit_logs_tenant_created_id_idx
    ON audit_logs (tenant_id, created_at DESC, id DESC);

-- Filter lookups within a tenant.
CREATE INDEX IF NOT EXISTS audit_logs_tenant_action_created_idx
    ON audit_logs (tenant_id, action, created_at DESC);
