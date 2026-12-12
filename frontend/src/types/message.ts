export type MessageStatus =
  | 'queued'
  | 'processing'
  | 'sent'
  | 'delivered'
  | 'read'
  | 'failed'
  | 'cancelled'
  | 'received'

export type Message = {
  id: string
  tenant_id: string
  device_id: string
  conversation_id: string
  direction: 'inbound' | 'outbound'
  type: string
  content: {
    text?: string
    note?: string
    media_name?: string
    media_mime?: string
    media_path?: string
    media_size?: number
    media_error?: string
    media_pending?: boolean
  }
  status: MessageStatus
  allowed_actions?: ('resend' | 'hide')[]
  provider_message_id?: string | null
  client_reference?: string | null
  source: string
  failure_code?: string | null
  failure_reason?: string | null
  created_at: string
  sent_at?: string | null
  delivered_at?: string | null
  read_at?: string | null
  to?: string | null
  device_name?: string | null
  device_phone?: string | null
}

export type StatusEvent = {
  id: string
  message_id: string
  status: string
  occurred_at: string
}

export type Conversation = {
  id: string
  tenant_id: string
  device_id: string
  contact_id: string
  last_message_id?: string | null
  last_message_at?: string | null
  unread_count: number
  contact_phone?: string | null
  contact_name?: string | null
  contact_jid?: string | null
  preview?: string | null
  device_name?: string | null
  device_status?: string | null
  avatar_url?: string | null
}

export type CursorMeta = {
  next_cursor?: string | null
  limit: number
}

export type SendMessageInput = {
  device_id: string
  to: string
  text: string
  client_reference?: string
  idempotency_key?: string
  file?: File | null
}
