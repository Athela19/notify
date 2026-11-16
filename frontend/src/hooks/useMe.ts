import { useQuery } from '@tanstack/react-query'
import { formatDateTime } from '../lib/format.ts'
import { authApi } from '../services/auth.ts'
import type { SessionData } from '../types/auth.ts'

export const authKeys = {
  me: ['auth', 'me'] as const,
  sessions: ['auth', 'sessions'] as const,
}

export function useMe() {
  return useQuery<SessionData>({
    queryKey: authKeys.me,
    queryFn: authApi.me,
    retry: false,
    staleTime: 5 * 60_000,
  })
}

export function useTenantTimezone(): string | undefined {
  const { data } = useMe()
  return data?.tenant.timezone
}

export function useFormatDateTime() {
  const timeZone = useTenantTimezone()
  return (value: string | null | undefined) => formatDateTime(value, timeZone)
}
