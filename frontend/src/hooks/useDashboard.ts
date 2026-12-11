import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { dashboardApi } from '../services/dashboard.ts'
import type { StatsPeriod } from '../types/dashboard.ts'

const ACTIVITY_PAGE_SIZE = 20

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

export function useUsage() {
  return useQuery({
    queryKey: dashboardKeys.usage(),
    queryFn: async () => (await dashboardApi.usage()).usage,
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
  return useInfiniteQuery({
    queryKey: dashboardKeys.activities(),
    queryFn: async ({ pageParam }) =>
      (await dashboardApi.activities(ACTIVITY_PAGE_SIZE, pageParam)).activities,
    initialPageParam: 0,
    getNextPageParam: (lastPage, pages) =>
      lastPage.length < ACTIVITY_PAGE_SIZE
        ? undefined
        : pages.reduce((total, page) => total + page.length, 0),
    refetchInterval: 60_000,
  })
}


