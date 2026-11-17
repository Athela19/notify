import { apiRequest } from './http.ts'
import type {
  ActivitiesResponse,
  OverviewResponse,
  StatsPeriod,
  StatsResponse,
  UsageResponse,
} from '../types/dashboard.ts'

export const dashboardApi = {
  overview: () => apiRequest<OverviewResponse>('/dashboard/overview'),
  stats: (period: StatsPeriod) =>
    apiRequest<StatsResponse>(`/dashboard/stats?period=${encodeURIComponent(period)}`),
  activities: (limit = 20, offset = 0) =>
    apiRequest<ActivitiesResponse>(
      `/dashboard/activities?limit=${limit}&offset=${offset}`,
    ),
  usage: () => apiRequest<UsageResponse>('/usage'),
}
