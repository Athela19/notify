import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { authKeys } from './useMe.ts'
import { tenantApi } from '../services/tenant.ts'
import type { Tenant, TenantUpdateInput } from '../types/auth.ts'

export const tenantKeys = {
  detail: ['tenant'] as const,
}

export function useTenant() {
  return useQuery<Tenant>({
    queryKey: tenantKeys.detail,
    queryFn: tenantApi.get,
    staleTime: 5 * 60_000,
  })
}

export function useUpdateTenant() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: TenantUpdateInput) => tenantApi.update(input),
    onSuccess: (tenant) => {
      queryClient.setQueryData(tenantKeys.detail, tenant)
      queryClient.invalidateQueries({ queryKey: authKeys.me })
    },
  })
}
