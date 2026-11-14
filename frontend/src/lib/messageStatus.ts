import type { Message } from '../types/message.ts'

type BadgeTone = 'success' | 'warning' | 'error' | 'info' | 'neutral'

const statusLabels: Record<string, string> = {
  queued: 'Antre',
  processing: 'Diproses',
  sent: 'Terkirim',
  delivered: 'Diterima',
  read: 'Dibaca',
  failed: 'Gagal',
  cancelled: 'Dibatalkan',
  received: 'Masuk',
}

const typeLabels: Record<string, string> = {
  text: 'Teks',
  image: 'Gambar',
  video: 'Video',
  audio: 'Audio',
  document: 'Dokumen',
  sticker: 'Stiker',
  location: 'Lokasi',
  unsupported: 'Tidak didukung',
}

export function statusLabel(status: string): string {
  return statusLabels[status] ?? status
}

export function statusTone(status: string): BadgeTone {
  switch (status) {
    case 'sent':
    case 'delivered':
    case 'read':
      return 'success'
    case 'failed':
      return 'error'
    case 'cancelled':
      return 'warning'
    case 'queued':
    case 'processing':
    case 'received':
      return 'info'
    default:
      return 'neutral'
  }
}

export function directionLabel(direction: string): string {
  return direction === 'outbound' ? 'Keluar' : 'Masuk'
}

export function typeLabel(type: string): string {
  return typeLabels[type] ?? type
}

const mediaTypes = new Set(['image', 'video', 'audio', 'document', 'sticker'])

export function isMediaMessage(message: Pick<Message, 'type' | 'content'>): boolean {
  return (
    mediaTypes.has(message.type) ||
    Boolean(message.content?.media_path) ||
    Boolean(message.content?.media_name)
  )
}

export function messagePreview(message: Pick<Message, 'content' | 'type'>): string {
  const text = message.content?.text?.trim()
  if (text) {
    return text
  }
  return typeLabels[message.type] ?? message.content?.note ?? '—'
}
