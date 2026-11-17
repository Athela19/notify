import { useInfiniteQuery } from '@tanstack/react-query'
import { auditApi } from '../services/audit.ts'
import type { AuditFilters } from '../types/audit.ts'

export const auditKeys = {
  all: ['audit'] as const,
  list: (filters: AuditFilters) => [...auditKeys.all, 'list', filters] as const,
}

export function useAuditLogs(filters: AuditFilters) {
  return useInfiniteQuery({
    queryKey: auditKeys.list(filters),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      const result = await auditApi.list({ ...filters, cursor: pageParam, limit: 50 })
      return { logs: result.data.logs, meta: result.meta }
    },
    getNextPageParam: (lastPage) => lastPage.meta?.next_cursor ?? undefined,
    staleTime: 10_000,
  })
}
