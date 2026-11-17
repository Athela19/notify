export type AuditActorType = 'user' | 'api_key' | 'admin' | 'system'

export type AuditLog = {
  id: string
  actor_type: AuditActorType
  actor_id?: string
  action: string
  resource_type: string
  resource_id?: string
  ip?: string
  request_id?: string
  reason?: string
  created_at: string
}

export type AuditListMeta = {
  next_cursor: string | null
}

export type AuditFilters = {
  action?: string
  resource_type?: string
  actor_type?: AuditActorType | ''
  from?: string
  to?: string
}
