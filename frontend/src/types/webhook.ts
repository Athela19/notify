import type { PageMeta } from './pagination.ts'

export type WebhookStatus = 'active' | 'paused' | 'disabled'
export type DeliveryStatus = 'pending' | 'success' | 'failed' | 'exhausted'

export type WebhookEndpoint = {
  id: string
  tenant_id: string
  url: string
  events: string[]
  status: WebhookStatus
  consecutive_failures: number
  secret_rotated_at?: string | null
  created_at: string
  updated_at: string
  last_delivery_at?: string | null
  success_rate: number
  has_secret: boolean
}

export type WebhookDelivery = {
  id: string
  tenant_id: string
  endpoint_id: string
  event_id: string
  event_type: string
  attempt: number
  http_status?: number | null
  response_ms?: number | null
  response_snippet: string
  status: DeliveryStatus
  next_attempt_at?: string | null
  created_at: string
}

export type WebhookCreateResult = {
  endpoint: WebhookEndpoint
  secret: string
}

export type WebhookRotateResult = {
  secret: string
}

export type WebhookTestResult = {
  event_id: string
  delivery_id: string
}

export type WebhookInput = {
  url: string
  events: string[]
  status?: WebhookStatus
}

export type WebhookListParams = {
  q?: string
  status?: WebhookStatus | ''
  page?: number
  per_page?: number
}

export type DeliveryListParams = {
  status?: DeliveryStatus | ''
  event_type?: string
  page?: number
  per_page?: number
}

export type WebhookListMeta = PageMeta
export type DeliveryListMeta = PageMeta
