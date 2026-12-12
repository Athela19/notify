import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '../services/admin.ts'
import type { SettingsValues } from '../types/admin.ts'

export const adminKeys = {
  all: ['admin'] as const,
  tenants: (params: object) => [...adminKeys.all, 'tenants', params] as const,
  tenant: (id: string) => [...adminKeys.all, 'tenant', id] as const,
  devices: (params: object) => [...adminKeys.all, 'devices', params] as const,
  webhookFailures: (params: object) => [...adminKeys.all, 'webhook-failures', params] as const,
  auditLogs: (params: object) => [...adminKeys.all, 'audit-logs', params] as const,
  settings: () => [...adminKeys.all, 'settings'] as const,
}

type PageParams = {
  q?: string
  status?: string
  page: number
  per_page: number
}

export function useAdminTenants(params: PageParams) {
  return useQuery({
    queryKey: adminKeys.tenants(params),
    queryFn: () => adminApi.tenants(params),
    refetchInterval: 60_000,
  })
}

export function useAdminTenant(id: string) {
  return useQuery({
    queryKey: adminKeys.tenant(id),
    queryFn: () => adminApi.tenant(id),
    enabled: Boolean(id),
    refetchInterval: 60_000,
  })
}

export function useAdminDevices(params: PageParams & { tenant_id?: string }) {
  return useQuery({
    queryKey: adminKeys.devices(params),
    queryFn: () => adminApi.devices(params),
    refetchInterval: 60_000,
  })
}

export function useAdminWebhookFailures(params: { q?: string; status?: string; page: number; per_page: number }) {
  return useQuery({
    queryKey: adminKeys.webhookFailures(params),
    queryFn: () => adminApi.webhookFailures(params),
    refetchInterval: 60_000,
  })
}

export function useAdminAuditLogs(params: {
  action?: string
  actor_type?: string
  page: number
  per_page: number
}) {
  return useQuery({
    queryKey: adminKeys.auditLogs(params),
    queryFn: () => adminApi.auditLogs(params),
    refetchInterval: 60_000,
  })
}

export function useAdminSettings() {
  return useQuery({
    queryKey: adminKeys.settings(),
    queryFn: async () => (await adminApi.settings()).settings,
  })
}

export function useSetTenantStatus() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ id, status, reason }: { id: string; status: 'active' | 'suspended'; reason: string }) =>
      adminApi.setTenantStatus(id, status, reason),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: [...adminKeys.all, 'tenants'] })
      void client.invalidateQueries({ queryKey: adminKeys.tenant(variables.id) })
      void client.invalidateQueries({ queryKey: [...adminKeys.all, 'audit-logs'] })
    },
  })
}

export function useUpdateSettings() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ values, reason }: { values: SettingsValues; reason: string }) =>
      adminApi.updateSettings(values, reason),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: adminKeys.settings() })
    },
  })
}

export function useUpdateTenantSettings() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ tenantId, values, reason }: { tenantId: string; values: SettingsValues; reason: string }) =>
      adminApi.updateTenantSettings(tenantId, values, reason),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: adminKeys.tenant(variables.tenantId) })
      void client.invalidateQueries({ queryKey: [...adminKeys.all, 'audit-logs'] })
    },
  })
}
