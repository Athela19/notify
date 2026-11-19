import type { DeliveryStatus, WebhookStatus } from '../types/webhook.ts'

export const webhookEvents = [
  { value: 'device.connected', label: 'Perangkat terhubung' },
  { value: 'device.disconnected', label: 'Perangkat terputus' },
  { value: 'device.logged_out', label: 'Perangkat logout' },
  { value: 'message.received', label: 'Pesan masuk' },
  { value: 'message.sent', label: 'Pesan terkirim' },
  { value: 'message.delivered', label: 'Pesan delivered' },
  { value: 'message.read', label: 'Pesan dibaca' },
  { value: 'message.failed', label: 'Pesan gagal' },
] as const

export const eventLabels: Record<string, string> = Object.fromEntries(
  webhookEvents.map((event) => [event.value, event.label]),
)

export const webhookStatusLabels: Record<WebhookStatus, string> = {
  active: 'Aktif',
  paused: 'Terhenti otomatis',
  disabled: 'Nonaktif',
}

export const deliveryStatusLabels: Record<DeliveryStatus, string> = {
  pending: 'Menunggu',
  success: 'Berhasil',
  failed: 'Gagal, akan dicoba lagi',
  exhausted: 'Gagal permanen',
}

export function webhookStatusTone(status: WebhookStatus): 'success' | 'warning' | 'neutral' {
  if (status === 'active') {
    return 'success'
  }
  if (status === 'paused') {
    return 'warning'
  }
  return 'neutral'
}

export function deliveryStatusTone(status: DeliveryStatus): 'success' | 'warning' | 'error' | 'neutral' {
  if (status === 'success') {
    return 'success'
  }
  if (status === 'pending') {
    return 'neutral'
  }
  if (status === 'failed') {
    return 'warning'
  }
  return 'error'
}
