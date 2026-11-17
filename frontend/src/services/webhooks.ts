import { apiRequest, apiRequestWithMeta } from './http.ts'
import type {
  DeliveryListMeta,
  DeliveryListParams,
  WebhookCreateResult,
  WebhookDelivery,
  WebhookEndpoint,
  WebhookInput,
  WebhookListMeta,
  WebhookListParams,
  WebhookRotateResult,
  WebhookTestResult,
} from '../types/webhook.ts'

function qs(params: Record<string, string | number | undefined>): string {
  const query = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      query.set(key, String(value))
    }
  }
  const raw = query.toString()
  return raw ? `?${raw}` : ''
}

export const webhooksApi = {
  list: (params: WebhookListParams = {}) =>
    apiRequestWithMeta<{ endpoints: WebhookEndpoint[] }, WebhookListMeta>(
      `/webhooks${qs(params)}`,
    ),

  create: (input: WebhookInput) =>
    apiRequest<WebhookCreateResult>('/webhooks', { method: 'POST', body: input }),

  update: (id: string, input: WebhookInput) =>
    apiRequest<{ endpoint: WebhookEndpoint }>(`/webhooks/${id}`, {
      method: 'PUT',
      body: input,
    }),

  remove: (id: string) =>
    apiRequest<void>(`/webhooks/${id}`, { method: 'DELETE' }),

  rotate: (id: string) =>
    apiRequest<WebhookRotateResult>(`/webhooks/${id}/rotate-secret`, { method: 'POST' }),

  test: (id: string) =>
    apiRequest<WebhookTestResult>(`/webhooks/${id}/test`, { method: 'POST' }),

  deliveries: (id: string, params: DeliveryListParams = {}) =>
    apiRequestWithMeta<{ deliveries: WebhookDelivery[] }, DeliveryListMeta>(
      `/webhooks/${id}/deliveries${qs(params)}`,
    ),

  redeliver: (deliveryId: string) =>
    apiRequest<{ delivery: WebhookDelivery }>(
      `/webhooks/deliveries/${deliveryId}/redeliver`,
      { method: 'POST' },
    ),
}
