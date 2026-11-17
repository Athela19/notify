import { apiRequestWithMeta } from './http.ts'
import type { AuditFilters, AuditListMeta, AuditLog } from '../types/audit.ts'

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

export const auditApi = {
  list: (params: AuditFilters & { cursor?: string; limit?: number }) =>
    apiRequestWithMeta<{ logs: AuditLog[] }, AuditListMeta>(`/audit-logs${qs(params)}`),
}
