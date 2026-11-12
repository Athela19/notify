export type BroadcastStatus =
  | 'draft'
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
  total: number
  queued: number
  sent: number
  failed: number
  skipped: number
  created_at: string
  started_at?: string | null
  finished_at?: string | null
  device_name?: string | null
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

export type BroadcastListMeta = {
  page: number
  per_page: number
  total: number
  total_pages: number
}

export type CreateBroadcastInput = {
  device_id: string
  name?: string
  text: string
  recipients: string[]
  file?: File | null
  csv?: File | null
}
