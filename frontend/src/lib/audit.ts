import type { AuditActorType } from '../types/audit.ts'

export const auditActionLabels: Record<string, string> = {
  'apikey.create': 'API key dibuat',
  'apikey.revoke': 'API key dicabut',
  'auth.email_change_requested': 'Perubahan email diminta',
  'auth.email_changed': 'Email diubah',
  'auth.google_claim': 'Akun Google diklaim',
  'auth.google_login': 'Login dengan Google',
  'auth.google_register': 'Daftar dengan Google',
  'auth.login': 'Login',
  'auth.logout': 'Logout',
  'auth.password_change': 'Password diubah',
  'auth.password_reset': 'Password direset',
  'auth.password_reset_requested': 'Reset password diminta',
  'auth.profile_update': 'Profil diperbarui',
  'auth.refresh_reuse': 'Refresh token dipakai ulang',
  'auth.register': 'Akun didaftarkan',
  'auth.session_revoke': 'Sesi dikeluarkan',
  'auth.verify_email': 'Email diverifikasi',
  'broadcast.cancel': 'Siaran dibatalkan',
  'broadcast.create': 'Siaran dibuat',
  'device.activate': 'Perangkat diaktifkan',
  'device.connect': 'Koneksi perangkat dimulai',
  'device.connected': 'Perangkat terhubung',
  'device.create': 'Perangkat ditambahkan',
  'device.deactivate': 'Perangkat dinonaktifkan',
  'device.delete': 'Perangkat dihapus',
  'device.disconnect': 'Perangkat diputuskan',
  'device.logout': 'Perangkat logout',
  'device.reconnect': 'Perangkat disambungkan ulang',
  'message.reply': 'Balasan dikirim',
  'message.resend': 'Pesan dikirim ulang',
  'message.send': 'Pesan dikirim',
  'tenant.update': 'Workspace diperbarui',
  'webhook.create': 'Endpoint webhook dibuat',
  'webhook.delete': 'Endpoint webhook dihapus',
  'webhook.redeliver': 'Delivery dikirim ulang',
  'webhook.rotate_secret': 'Secret webhook dirotasi',
  'webhook.test': 'Test webhook dikirim',
  'webhook.update': 'Endpoint webhook diperbarui',
}

export const auditActionOptions = Object.entries(auditActionLabels)
  .map(([value, label]) => ({ value, label }))
  .sort((a, b) => a.label.localeCompare(b.label, 'id'))

export const auditResourceLabels: Record<string, string> = {
  api_key: 'API key',
  auth_session: 'Sesi auth',
  broadcast: 'Siaran',
  device: 'Perangkat',
  message: 'Pesan',
  tenant: 'Workspace',
  user: 'User',
  webhook_delivery: 'Delivery webhook',
  webhook_endpoint: 'Endpoint webhook',
}

export const auditResourceOptions = Object.entries(auditResourceLabels)
  .map(([value, label]) => ({ value, label }))
  .sort((a, b) => a.label.localeCompare(b.label, 'id'))

export const auditActorLabels: Record<AuditActorType, string> = {
  user: 'User',
  api_key: 'API key',
  admin: 'Admin',
  system: 'Sistem',
}

export function auditActionLabel(action: string): string {
  return auditActionLabels[action] ?? action
}

export function auditResourceLabel(resource: string): string {
  return auditResourceLabels[resource] ?? resource
}
