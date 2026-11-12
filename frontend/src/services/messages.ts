import { apiRequest, apiRequestWithMeta } from './http.ts'
import type {
  Conversation,
  CursorMeta,
  Message,
  SendMessageInput,
  StatusEvent,
} from '../types/message.ts'

export type MessageListParams = {
  device_id?: string
  direction?: string
  status?: string
  cursor?: string
  limit?: number
  from?: string
  to?: string
}

export type ConversationListParams = {
  device_id?: string
  q?: string
  cursor?: string
  limit?: number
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

export const messagesApi = {
  send: (input: SendMessageInput) =>
    apiRequest<{ message: Message }>('/messages', {
      method: 'POST',
      body: input,
      headers: input.idempotency_key
        ? { 'Idempotency-Key': input.idempotency_key }
        : undefined,
    }),
  list: (params: MessageListParams = {}) =>
    apiRequestWithMeta<{ messages: Message[] }, CursorMeta>(`/messages${qs(params)}`),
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
  messages: (id: string, params: { cursor?: string; limit?: number } = {}) =>
    apiRequestWithMeta<{ messages: Message[] }, CursorMeta>(
      `/conversations/${id}/messages${qs(params)}`,
    ),
  reply: (id: string, text: string) =>
    apiRequest<{ message: Message }>(`/conversations/${id}/messages`, {
      method: 'POST',
      body: { text },
    }),
  read: (id: string) =>
    apiRequest<void>(`/conversations/${id}/read`, { method: 'POST' }),
}
