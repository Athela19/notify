import { API_BASE, apiRequest, apiRequestWithMeta } from './http.ts'
import type {
  Conversation,
  CursorMeta,
  Message,
  SendMessageInput,
  StatusEvent,
} from '../types/message.ts'
import type { PageMeta } from '../types/pagination.ts'

export type MessageListParams = {
  device_id?: string
  direction?: string
  status?: string
  q?: string
  from?: string
  to?: string
  page?: number
  per_page?: number
}

export type ConversationListParams = {
  device_id?: string
  q?: string
  cursor?: string
  limit?: number
}

export type ConversationPageParams = {
  device_id?: string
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

export type ReplyInput = {
  text?: string
  file?: File | null
}

export function messageMediaUrl(id: string): string {
  return `${API_BASE}/messages/${id}/media`
}

export const messagesApi = {
  send: (input: SendMessageInput) => {
    const headers = input.idempotency_key
      ? { 'Idempotency-Key': input.idempotency_key }
      : undefined
    if (input.file) {
      const form = new FormData()
      form.set('device_id', input.device_id)
      form.set('to', input.to)
      form.set('text', input.text ?? '')
      if (input.client_reference) {
        form.set('client_reference', input.client_reference)
      }
      form.set('file', input.file)
      return apiRequest<{ message: Message }>('/messages', {
        method: 'POST',
        formData: form,
        headers,
      })
    }
    return apiRequest<{ message: Message }>('/messages', {
      method: 'POST',
      body: {
        device_id: input.device_id,
        to: input.to,
        text: input.text,
        client_reference: input.client_reference,
        idempotency_key: input.idempotency_key,
      },
      headers,
    })
  },
  listPage: (params: MessageListParams = {}) =>
    apiRequestWithMeta<{ messages: Message[] }, PageMeta>(`/messages/page${qs(params)}`),
  get: (id: string) =>
    apiRequest<{ message: Message; status_events: StatusEvent[] }>(`/messages/${id}`),
  resend: (id: string) =>
    apiRequest<{ message: Message }>(`/messages/${id}/resend`, { method: 'POST' }),
}

export const conversationsApi = {
  list: (params: ConversationListParams = {}) =>
    apiRequestWithMeta<{ conversations: Conversation[] }, CursorMeta>(
      `/conversations${qs(params)}`,
    ),
  listPage: (params: ConversationPageParams = {}) =>
    apiRequestWithMeta<{ conversations: Conversation[] }, PageMeta>(
      `/conversations/page${qs(params)}`,
    ),
  messages: (id: string, params: { cursor?: string; limit?: number } = {}) =>
    apiRequestWithMeta<{ messages: Message[] }, CursorMeta>(
      `/conversations/${id}/messages${qs(params)}`,
    ),
  reply: (id: string, input: ReplyInput) => {
    if (input.file) {
      const form = new FormData()
      form.set('text', input.text ?? '')
      form.set('file', input.file)
      return apiRequest<{ message: Message }>(`/conversations/${id}/messages`, {
        method: 'POST',
        formData: form,
      })
    }
    return apiRequest<{ message: Message }>(`/conversations/${id}/messages`, {
      method: 'POST',
      body: { text: input.text ?? '' },
    })
  },
  read: (id: string) =>
    apiRequest<void>(`/conversations/${id}/read`, { method: 'POST' }),
}
