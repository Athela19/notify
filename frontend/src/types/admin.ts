import type { PageMeta } from './pagination.ts'

export type AdminTenant = {
  id: string
  name: string
  status: 'active' | 'suspended'
  timezone: string
  default_country_code: string
  created_at: string
  updated_at: string
  device_count: number
  user_count: number
}

export type AdminTenantDetail = AdminTenant & {
  outbound_today: number
  inbound_today: number
  outbound_successful_this_month: number
  outbound_cost_this_month_idr: number
}

export type AdminDevice = {
  id: string
  tenant_id: string
  tenant_name: string
  name: string
  phone_number?: string
  status: string
  last_connected_at?: string | null
  created_at: string
}

export type WebhookFailure = {
  id: string
  tenant_id: string
  tenant_name?: string
  endpoint_id: string
  event_type?: string
  status: string
  attempt: number
  http_status?: number | null
  created_at: string
  next_attempt_at?: string | null
}

export type AdminAuditLog = {
  id: string
  tenant_id?: string
  actor_type: string
  actor_id?: string
  action: string
  resource_type: string
  resource_id?: string
  ip?: string
  request_id?: string
  reason?: string
  created_at: string
}

export type SystemSettings = {
  price_per_message_idr: number
  apikey_rate_limit_per_minute: number
  apikey_read_rate_limit_per_minute: number
  public_rate_limit_per_minute: number
  device_limit: number
  apikey_active_limit: number
  webhook_endpoint_limit: number
}

export type SettingsValues = Partial<Record<keyof SystemSettings, number>>

export type AdminTenantsResponse = { tenants: AdminTenant[]; meta: PageMeta | null }
export type AdminDevicesResponse = { devices: AdminDevice[]; meta: PageMeta | null }
export type AdminWebhookFailuresResponse = { webhook_failures: WebhookFailure[]; meta: PageMeta | null }
export type AdminAuditLogsResponse = { audit_logs: AdminAuditLog[]; meta: PageMeta | null }
