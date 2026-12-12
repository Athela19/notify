import type { DeviceStatus } from '../types/device.ts'
import type { StatusTone } from './status.ts'

export const deviceStatusLabels: Record<DeviceStatus, string> = {
  pending: 'Menunggu',
  connecting: 'Menghubungkan',
  qr_pending: 'Menunggu QR',
  connected: 'Terhubung',
  disconnected: 'Terputus',
  logged_out: 'Keluar',
  error: 'Error',
  suspended: 'Ditangguhkan',
}

export function deviceStatusTone(status: DeviceStatus): StatusTone {
  switch (status) {
    case 'connected':
      return 'success'
    case 'error':
    case 'suspended':
      return 'error'
    case 'connecting':
    case 'qr_pending':
      return 'info'
    case 'disconnected':
    case 'logged_out':
      return 'warning'
    default:
      return 'neutral'
  }
}

export function sendPausedLabel(untilIso: string, nowMs: number): string | null {
  const remainingMinutes = Math.ceil((new Date(untilIso).getTime() - nowMs) / 60000)
  if (!Number.isFinite(remainingMinutes) || remainingMinutes <= 0) {
    return null
  }
  if (remainingMinutes < 60) {
    return `${remainingMinutes} mnt lagi`
  }
  const hours = Math.floor(remainingMinutes / 60)
  const minutes = remainingMinutes % 60
  return minutes > 0 ? `${hours} jam ${minutes} mnt lagi` : `${hours} jam lagi`
}

export const deviceStatusOptions: DeviceStatus[] = [
  'connected',
  'disconnected',
  'pending',
  'qr_pending',
  'connecting',
  'logged_out',
  'suspended',
  'error',
]
