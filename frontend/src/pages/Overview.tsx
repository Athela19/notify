import { useQuery } from '@tanstack/react-query'
import {
  AlertCircle,
  Inbox,
  MessageSquare,
  Smartphone,
  Wallet,
} from 'lucide-react'
import { useMemo, useState } from 'react'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import Dialog from '../components/ui/Dialog.tsx'
import Select from '../components/ui/Select.tsx'
import {
  useDashboardActivities,
  useDashboardStats,
  useOverview,
} from '../hooks/useDashboard.ts'
import { formatDateTime } from '../lib/format.ts'
import { apiRequest } from '../services/http.ts'
import type { Activity, StatsPeriod } from '../types/dashboard.ts'

type Health = { status: string }

const periodOptions = [
  { value: 'today', label: 'Hari ini' },
  { value: '7d', label: '7 hari' },
  { value: '30d', label: '30 hari' },
]

const PREVIEW_LIMIT = 5

const numberFmt = new Intl.NumberFormat('id-ID')

function formatCount(value: number | undefined): string {
  if (value == null) {
    return '—'
  }
  return numberFmt.format(value)
}

function activityTone(type: string): 'success' | 'error' | 'info' | 'warning' | 'neutral' {
  switch (type) {
    case 'device.connected':
    case 'message.sent':
    case 'message.received':
      return 'success'
    case 'device.disconnected':
      return 'warning'
    case 'message.failed':
      return 'error'
    default:
      return 'neutral'
  }
}

function PeriodChart({
  series,
  loading,
}: {
  series: { date: string; sent: number; failed: number; received: number }[]
  loading: boolean
}) {
  const max = useMemo(() => {
    let m = 0
    for (const row of series) {
      m = Math.max(m, row.sent, row.failed, row.received)
    }
    return Math.max(m, 1)
  }, [series])

  if (loading) {
    return (
      <div className="flex h-full min-h-[140px] items-end gap-2 px-1">
        {Array.from({ length: 7 }).map((_, i) => (
          <div key={i} className="flex flex-1 flex-col items-center gap-1">
            <div className="h-20 w-full animate-pulse rounded bg-neutral-100" />
            <div className="h-3 w-8 animate-pulse rounded bg-neutral-100" />
          </div>
        ))}
      </div>
    )
  }

  if (series.length === 0) {
    return (
      <div className="flex h-full min-h-[140px] flex-col items-center justify-center gap-2 text-center">
        <MessageSquare className="h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
        <p className="text-sm font-medium text-neutral-700">Belum ada data periode ini</p>
        <p className="max-w-sm text-[13px] text-neutral-500">
          Grafik akan terisi setelah pesan mulai dikirim atau diterima.
        </p>
      </div>
    )
  }

  const labelEvery = series.length > 14 ? 5 : series.length > 7 ? 2 : 1

  return (
    <div className="flex h-full min-h-0 flex-col gap-3">
      <div className="flex min-h-0 flex-1 items-end gap-1.5 sm:gap-2">
        {series.map((row, index) => {
          const sentH = Math.round((row.sent / max) * 100)
          const failedH = Math.round((row.failed / max) * 100)
          const receivedH = Math.round((row.received / max) * 100)
          const showLabel = index % labelEvery === 0 || index === series.length - 1
          return (
            <div key={row.date} className="flex h-full min-w-0 flex-1 flex-col items-center gap-1.5">
              <div
                className="flex min-h-0 w-full flex-1 items-end justify-center gap-0.5"
                title={`${row.date}: terkirim ${row.sent}, gagal ${row.failed}, diterima ${row.received}`}
              >
                <span
                  className="w-[28%] max-h-full rounded-t bg-brand-500/90"
                  style={{ height: `${Math.max(sentH, row.sent > 0 ? 4 : 0)}%` }}
                />
                <span
                  className="w-[28%] max-h-full rounded-t bg-danger/80"
                  style={{ height: `${Math.max(failedH, row.failed > 0 ? 4 : 0)}%` }}
                />
                <span
                  className="w-[28%] max-h-full rounded-t bg-success/80"
                  style={{ height: `${Math.max(receivedH, row.received > 0 ? 4 : 0)}%` }}
                />
              </div>
              <span className="h-3 shrink-0 truncate text-[10px] text-neutral-400">
                {showLabel ? row.date.slice(5) : ''}
              </span>
            </div>
          )
        })}
      </div>
      <div className="flex shrink-0 flex-wrap items-center gap-4 text-[12px] text-neutral-500">
        <span className="inline-flex items-center gap-1.5">
          <span className="h-2 w-2 rounded-sm bg-brand-500" aria-hidden="true" />
          Terkirim
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span className="h-2 w-2 rounded-sm bg-danger" aria-hidden="true" />
          Gagal
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span className="h-2 w-2 rounded-sm bg-success" aria-hidden="true" />
          Diterima
        </span>
      </div>
    </div>
  )
}

function ActivityRow({ item }: { item: Activity }) {
  return (
    <li className="flex items-start justify-between gap-3 border-b border-neutral-100 px-5 py-3 last:border-b-0">
      <div className="min-w-0 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <p className="truncate text-sm font-medium text-neutral-800">{item.title}</p>
          <Badge tone={activityTone(item.type)}>{item.type.replace('.', ' · ')}</Badge>
        </div>
        {item.description && (
          <p className="truncate text-[13px] text-neutral-500">{item.description}</p>
        )}
      </div>
      <time className="shrink-0 text-[12px] text-neutral-400" dateTime={item.occurred_at}>
        {formatDateTime(item.occurred_at)}
      </time>
    </li>
  )
}

export default function Overview() {
  const [period, setPeriod] = useState<StatsPeriod>('today')
  const [activityOpen, setActivityOpen] = useState(false)

  const health = useQuery({
    queryKey: ['health'],
    queryFn: () => apiRequest<Health>('/health/live'),
    refetchInterval: 30_000,
  })

  const overview = useOverview()
  const stats = useDashboardStats(period)
  const activities = useDashboardActivities()

  const tone = health.isSuccess ? 'success' : health.isError ? 'error' : 'neutral'
  const statusLabel = health.isSuccess ? 'Online' : health.isError ? 'Offline' : 'Memeriksa'

  const o = overview.data
  const kpi = [
    { label: 'Total Devices', value: o?.total_devices, empty: false as const, icon: Smartphone },
    { label: 'Failed Messages', value: o?.failed_messages, empty: false as const, icon: AlertCircle },
    { label: 'Received Messages', value: o?.received_messages, empty: false as const, icon: Inbox },
    { label: 'Total Pengeluaran', value: undefined, empty: true as const, icon: Wallet },
  ]

  const allActivities = activities.data ?? []
  const preview = allActivities.slice(0, PREVIEW_LIMIT)

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4 overflow-hidden">
      <header className="flex shrink-0 flex-wrap items-center justify-between gap-3">
        <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Overview</h1>
        <div className="flex items-center gap-2 rounded-md border border-neutral-200 bg-white px-3 py-2">
          <span className="text-[13px] text-neutral-500">Status API</span>
          <Badge tone={tone}>
            <span
              className={[
                'h-1.5 w-1.5 rounded-full',
                health.isSuccess ? 'bg-success' : health.isError ? 'bg-danger' : 'bg-neutral-400',
              ].join(' ')}
              aria-hidden="true"
            />
            {statusLabel}
          </Badge>
        </div>
      </header>

      <div className="grid shrink-0 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {kpi.map((item) => (
          <Card key={item.label} className="p-5">
            <div className="flex items-start justify-between gap-3">
              <p className="text-[13px] font-medium text-neutral-500">{item.label}</p>
              <span className="flex h-10 w-10 items-center justify-center rounded-lg bg-neutral-50">
                <item.icon className="h-5 w-5 text-neutral-400" strokeWidth={1.75} aria-hidden="true" />
              </span>
            </div>
            {item.empty ? (
              <>
                <p className="tabular mt-3 text-[30px] font-bold leading-9 text-neutral-900">—</p>
                <p className="mt-1 text-xs text-neutral-400">Belum tersedia</p>
              </>
            ) : overview.isLoading && !o ? (
              <div className="mt-3 h-8 w-20 animate-pulse rounded bg-neutral-100" />
            ) : (
              <p className="tabular mt-3 text-[30px] font-bold leading-9 text-neutral-900">
                {formatCount(item.value)}
              </p>
            )}
          </Card>
        ))}
      </div>

      <div className="grid min-h-0 flex-1 gap-4 overflow-hidden xl:grid-cols-3">
        <Card className="flex min-h-0 flex-col overflow-hidden p-0 xl:col-span-2">
          <div className="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-neutral-200 px-5 py-4">
            <div>
              <h2 className="text-[18px] font-semibold leading-[26px] text-neutral-900">
                Statistik periode
              </h2>
              <p className="text-[13px] text-neutral-500">
                Volume pesan
                {stats.data?.timezone ? ` · ${stats.data.timezone}` : ''}
              </p>
            </div>
            <Select
              label="Periode"
              hideLabel
              className="w-36"
              options={periodOptions}
              value={period}
              onValueChange={(value) => setPeriod(value as StatsPeriod)}
            />
          </div>
          <div className="flex min-h-0 flex-1 flex-col px-5 py-4">
            <div className="min-h-0 flex-1">
              <PeriodChart
                series={stats.data?.series ?? []}
                loading={stats.isLoading && !stats.data}
              />
            </div>
            {stats.data && (
              <div className="mt-3 flex shrink-0 flex-wrap gap-4 border-t border-neutral-100 pt-3 text-[13px] text-neutral-600">
                <span>
                  Terkirim{' '}
                  <strong className="tabular text-neutral-900">{formatCount(stats.data.sent)}</strong>
                </span>
                <span>
                  Gagal{' '}
                  <strong className="tabular text-neutral-900">{formatCount(stats.data.failed)}</strong>
                </span>
                <span>
                  Diterima{' '}
                  <strong className="tabular text-neutral-900">
                    {formatCount(stats.data.received)}
                  </strong>
                </span>
              </div>
            )}
          </div>
        </Card>

        <Card className="flex min-h-0 flex-col overflow-hidden p-0">
          <div className="flex shrink-0 items-start justify-between gap-3 border-b border-neutral-200 px-5 py-4">
            <div>
              <h2 className="text-[18px] font-semibold leading-[26px] text-neutral-900">
                Aktivitas terbaru
              </h2>
              <p className="text-[13px] text-neutral-500">Perangkat dan pesan</p>
            </div>
            {allActivities.length > 0 && (
              <Button
                type="button"
                size="sm"
                variant="ghost"
                className="shrink-0"
                onClick={() => setActivityOpen(true)}
              >
                Lihat semua
              </Button>
            )}
          </div>
          {activities.isLoading && !activities.data ? (
            <div className="space-y-3 px-5 py-5">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="h-10 animate-pulse rounded bg-neutral-100" />
              ))}
            </div>
          ) : preview.length > 0 ? (
            <ul className="min-h-0 flex-1 overflow-hidden">
              {preview.map((item) => (
                <ActivityRow key={item.id} item={item} />
              ))}
            </ul>
          ) : (
            <div className="flex flex-1 flex-col items-center justify-center gap-2 px-5 py-8 text-center">
              <MessageSquare className="h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
              <p className="text-sm font-medium text-neutral-700">Belum ada aktivitas</p>
              <p className="max-w-xs text-[13px] leading-5 text-neutral-500">
                Aktivitas muncul setelah perangkat terhubung dan pesan mulai dikirim.
              </p>
            </div>
          )}
        </Card>
      </div>

      <Dialog
        open={activityOpen}
        onClose={() => setActivityOpen(false)}
        title="Aktivitas terbaru"
        description="Perubahan perangkat dan status pengiriman pesan."
        className="max-w-lg"
      >
        <div className="ui-scroll max-h-[min(60vh,28rem)] overflow-y-auto rounded-md border border-neutral-200">
          {allActivities.length > 0 ? (
            <ul>
              {allActivities.map((item) => (
                <ActivityRow key={item.id} item={item} />
              ))}
            </ul>
          ) : (
            <div className="px-5 py-10 text-center text-sm text-neutral-500">
              Belum ada aktivitas.
            </div>
          )}
        </div>
      </Dialog>
    </section>
  )
}
