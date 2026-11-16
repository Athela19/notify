import { apiRequest } from './http.ts'
import type { Tenant, TenantUpdateInput } from '../types/auth.ts'

export const tenantApi = {
  get: () => apiRequest<Tenant>('/tenant'),

  update: (input: TenantUpdateInput) =>
    apiRequest<Tenant>('/tenant', { method: 'PATCH', body: input }),
}
