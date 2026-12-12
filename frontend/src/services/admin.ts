import { apiRequest, apiRequestWithMeta } from './http.ts'
import type { PageMeta } from '../types/pagination.ts'
import type {
  AdminAuditLog,
  AdminDevice,
  AdminTenant,
  AdminTenantDetail,
  SettingsValues,
  SystemSettings,
  WebhookFailure,
} from '../types/admin.ts'

type ListParams = Record<string, string | number | undefined>

function query(params: ListParams): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      search.set(key, String(value))
    }
  }
  const qs = search.toString()
  return qs ? `?${qs}` : ''
}

export const adminApi = {
  tenants: async (params: ListParams) => {
    const { data, meta } = await apiRequestWithMeta<{ tenants: AdminTenant[] }, PageMeta>(
      `/admin/tenants${query(params)}`,
    )
    return { tenants: data.tenants, meta }
  },
  tenant: (id: string) =>
    apiRequest<{ tenant: AdminTenantDetail; limits?: SystemSettings }>(`/admin/tenants/${id}`),
  setTenantStatus: (id: string, status: 'active' | 'suspended', reason: string) =>
    apiRequest<{ tenant: AdminTenant }>(`/admin/tenants/${id}`, {
      method: 'PATCH',
      body: { status, reason },
    }),
  devices: async (params: ListParams) => {
    const { data, meta } = await apiRequestWithMeta<{ devices: AdminDevice[] }, PageMeta>(
      `/admin/devices${query(params)}`,
    )
    return { devices: data.devices, meta }
  },
  webhookFailures: async (params: ListParams) => {
    const { data, meta } = await apiRequestWithMeta<{ webhook_failures: WebhookFailure[] }, PageMeta>(
      `/admin/webhooks${query(params)}`,
    )
    return { webhook_failures: data.webhook_failures, meta }
  },
  auditLogs: async (params: ListParams) => {
    const { data, meta } = await apiRequestWithMeta<{ audit_logs: AdminAuditLog[] }, PageMeta>(
      `/admin/audit-logs${query(params)}`,
    )
    return { audit_logs: data.audit_logs, meta }
  },
  settings: () => apiRequest<{ settings: SystemSettings }>('/admin/settings'),
  updateSettings: (values: SettingsValues, reason: string) =>
    apiRequest<{ settings: SystemSettings }>('/admin/settings', {
      method: 'PATCH',
      body: { values, reason },
    }),
  updateTenantSettings: (tenantId: string, values: SettingsValues, reason: string) =>
    apiRequest<{ settings: SystemSettings }>(`/admin/tenants/${tenantId}/settings`, {
      method: 'PATCH',
      body: { values, reason },
    }),
}
