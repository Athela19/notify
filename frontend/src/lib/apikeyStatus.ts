import type { ApiKeyStatus } from '../types/apikey.ts'
import type { StatusTone } from './status.ts'

export const apiKeyStatusLabels: Record<ApiKeyStatus, string> = {
  active: 'Aktif',
  revoked: 'Dicabut',
}

export function apiKeyStatusTone(status: ApiKeyStatus): StatusTone {
  return status === 'active' ? 'success' : 'neutral'
}

export const apiKeyStatusOptions: ApiKeyStatus[] = ['active', 'revoked']
