import { apiRequest, apiRequestWithMeta } from './http.ts'
import type {
  Broadcast,
  BroadcastListMeta,
  BroadcastRecipient,
  CreateBroadcastInput,
} from '../types/broadcast.ts'

export type BroadcastListParams = {
  device_id?: string
  status?: string
  q?: string
  page?: number
  per_page?: number
}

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

export const broadcastsApi = {
  list: (params: BroadcastListParams = {}) =>
    apiRequestWithMeta<{ broadcasts: Broadcast[] }, BroadcastListMeta>(`/broadcasts${qs(params)}`),

  get: (id: string) => apiRequest<{ broadcast: Broadcast }>(`/broadcasts/${id}`),

  recipients: (
    id: string,
    params: { page?: number; per_page?: number; status?: string; q?: string } = {},
  ) =>
    apiRequestWithMeta<{ recipients: BroadcastRecipient[] }, BroadcastListMeta>(
      `/broadcasts/${id}/recipients${qs(params)}`,
    ),

  create: (input: CreateBroadcastInput) => {
    const form = new FormData()
    form.set('device_id', input.device_id)
    if (input.name) {
      form.set('name', input.name)
    }
    form.set('text', input.text ?? '')
    form.set('recipients', JSON.stringify(input.recipients ?? []))
    if (input.scheduled_at) {
      form.set('scheduled_at', input.scheduled_at)
    }
    if (input.file) {
      form.set('file', input.file)
    }
    if (input.csv) {
      form.set('csv', input.csv)
    }
    return apiRequest<{ broadcast: Broadcast }>('/broadcasts', {
      method: 'POST',
      formData: form,
    })
  },

  cancel: (id: string) =>
    apiRequest<{ broadcast: Broadcast }>(`/broadcasts/${id}/cancel`, { method: 'POST' }),

  updateSchedule: (id: string, input: { scheduled_at?: string; text?: string; name?: string }) =>
    apiRequest<{ broadcast: Broadcast }>(`/broadcasts/${id}`, { method: 'PATCH', body: input }),
}
