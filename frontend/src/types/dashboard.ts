export type OverviewStats = {
  total_devices: number
  connected_devices: number
  disconnected_devices: number
  total_messages: number
  sent_messages: number
  failed_messages: number
  received_messages: number
}

export type StatsPeriod = 'today' | '7d' | '30d'

export type DayStat = {
  date: string
  sent: number
  failed: number
  received: number
}

export type PeriodStats = {
  period: StatsPeriod
  timezone: string
  from: string
  to: string
  series: DayStat[]
  sent: number
  failed: number
  received: number
}

export type ActivityType =
  | 'device.connected'
  | 'device.disconnected'
  | 'message.sent'
  | 'message.received'
  | 'message.failed'
  | string

export type Activity = {
  id: string
  type: ActivityType
  title: string
  description?: string
  resource_id?: string | null
  occurred_at: string
}

export type UsageStats = {
  date: string
  timezone: string
  outbound_count: number
  inbound_count: number
  price_per_message_idr: number
  outbound_month_count: number
  cost_current_month_idr: number
  month_start: string
}

export type OverviewResponse = { overview: OverviewStats }
export type StatsResponse = { stats: PeriodStats }
export type ActivitiesResponse = { activities: Activity[] }
export type UsageResponse = { usage: UsageStats }
