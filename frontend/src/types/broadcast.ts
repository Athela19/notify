import type { PageMeta } from './pagination.ts'

export type BroadcastStatus =
  | 'draft'
  | 'scheduled'
  | 'queued'
  | 'running'
  | 'completed'
  | 'cancelled'
  | 'failed'

export type RecipientStatus = 'pending' | 'queued' | 'sent' | 'failed' | 'skipped'

export type Broadcast = {
  id: string
  tenant_id: string
  device_id: string
  name: string
  type: string
  content: Record<string, string>
  status: BroadcastStatus
  allowed_actions?: ('edit_schedule' | 'cancel')[]
  total: number
  queued: number
  sent: number
  failed: number
  skipped: number
  created_at: string
  started_at?: string | null
  finished_at?: string | null
  scheduled_at?: string | null
  device_name?: string | null
  estimated_finish_at?: string | null
}

export type BroadcastRecipient = {
  id: string
  broadcast_id: string
  phone_number: string
  message_id?: string | null
  status: RecipientStatus
  failure_code?: string | null
  failure_reason?: string | null
  created_at: string
  updated_at: string
}

export type BroadcastListMeta = PageMeta

export type CreateBroadcastInput = {
  device_id: string
  name?: string
  text: string
  recipients: string[]
  file?: File | null
  csv?: File | null
  scheduled_at?: string
}

export type UpdateBroadcastScheduleInput = {
  scheduled_at?: string
  text?: string
  name?: string
}
