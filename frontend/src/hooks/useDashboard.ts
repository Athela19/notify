import { useQuery } from '@tanstack/react-query'
import { dashboardApi } from '../services/dashboard.ts'
import type { StatsPeriod } from '../types/dashboard.ts'

export const dashboardKeys = {
  all: ['dashboard'] as const,
  overview: () => [...dashboardKeys.all, 'overview'] as const,
  stats: (period: StatsPeriod) => [...dashboardKeys.all, 'stats', period] as const,
  activities: () => [...dashboardKeys.all, 'activities'] as const,
  usage: () => [...dashboardKeys.all, 'usage'] as const,
}

export function useOverview() {
  return useQuery({
    queryKey: dashboardKeys.overview(),
    queryFn: async () => (await dashboardApi.overview()).overview,
    refetchInterval: 60_000,
  })
}

export function useDashboardStats(period: StatsPeriod) {
  return useQuery({
    queryKey: dashboardKeys.stats(period),
    queryFn: async () => (await dashboardApi.stats(period)).stats,
    refetchInterval: 60_000,
  })
}

export function useDashboardActivities() {
  return useQuery({
    queryKey: dashboardKeys.activities(),
    queryFn: async () => (await dashboardApi.activities(20)).activities,
    refetchInterval: 60_000,
  })
}

export function useUsage() {
  return useQuery({
    queryKey: dashboardKeys.usage(),
    queryFn: async () => (await dashboardApi.usage()).usage,
    refetchInterval: 60_000,
  })
}
