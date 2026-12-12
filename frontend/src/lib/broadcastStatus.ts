import type { BroadcastStatus } from '../types/broadcast.ts'
import type { StatusTone } from './status.ts'

export const broadcastStatusLabels: Record<BroadcastStatus, string> = {
  draft: 'Draft',
  scheduled: 'Terjadwal',
  queued: 'Antrian',
  running: 'Berjalan',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
  failed: 'Gagal',
}

export function broadcastStatusTone(status: BroadcastStatus): StatusTone {
  switch (status) {
    case 'completed':
      return 'success'
    case 'failed':
      return 'error'
    case 'cancelled':
      return 'warning'
    case 'scheduled':
    case 'queued':
    case 'running':
      return 'info'
    default:
      return 'neutral'
  }
}

export const broadcastStatusOptions: BroadcastStatus[] = [
  'scheduled',
  'queued',
  'running',
  'completed',
  'cancelled',
  'failed',
  'draft',
]
