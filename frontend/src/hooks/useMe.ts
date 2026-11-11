import { useQuery } from '@tanstack/react-query'
import { authApi } from '../services/auth.ts'
import type { SessionData } from '../types/auth.ts'

export const authKeys = {
  me: ['auth', 'me'] as const,
}

export function useMe() {
  return useQuery<SessionData>({
    queryKey: authKeys.me,
    queryFn: authApi.me,
    retry: false,
    staleTime: 5 * 60_000,
  })
}
