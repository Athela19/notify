import {
  AlertCircle,
  Inbox,
  Loader2,
  MessageSquare,
  Smartphone,
  Wallet,
} from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import Card from '../components/ui/Card.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import ListEmptyState from '../components/ui/ListEmptyState.tsx'
import ListErrorState from '../components/ui/ListErrorState.tsx'
import ListRow from '../components/ui/ListRow.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import SectionHeader from '../components/ui/SectionHeader.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
import StatCard, { type StatTone } from '../components/ui/StatCard.tsx'
import {
  useDashboardActivities,
  useDashboardStats,
  useOverview,
  useUsage,
} from '../hooks/useDashboard.ts'
import { useFormatDateTime } from '../hooks/useMe.ts'
import type { Activity, StatsPeriod } from '../types/dashboard.ts'

const periodOptions = [
  { value: 'today', label: 'Hari ini' },
  { value: '7d', label: '7 hari' },
  { value: '30d', label: '30 hari' },
]

const numberFmt = new Intl.NumberFormat('id-ID')

function formatCount(value: number | undefined): string {
  if (value == null) {
    return '—'
  }
  return numberFmt.format(value)
}

function formatRupiah(value: number): string {
  return `Rp${numberFmt.format(value)}`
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
      <div className="flex h-full items-end gap-2 px-1">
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
      <div className="flex h-full flex-col items-center justify-center gap-2 text-center">
        <MessageSquare className="h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
        <p className="text-sm font-medium text-neutral-700">Belum ada data periode ini</p>
        <p className="max-w-sm text-[0.8125rem] text-neutral-500">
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
              <span className="h-3 shrink-0 truncate text-[0.6875rem] text-neutral-400">
                {showLabel ? row.date.slice(5) : ''}
              </span>
            </div>
          )
        })}
      </div>
      <div className="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-2 text-xs text-neutral-500">
        <span className="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap">
          <span className="h-2 w-2 rounded-sm bg-brand-500" aria-hidden="true" />
          Terkirim
        </span>
        <span className="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap">
          <span className="h-2 w-2 rounded-sm bg-danger" aria-hidden="true" />
          Gagal
        </span>
        <span className="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap">
          <span className="h-2 w-2 rounded-sm bg-success" aria-hidden="true" />
          Diterima
        </span>
      </div>
    </div>
  )
}

function ActivityRow({ item }: { item: Activity }) {
  const formatDateTime = useFormatDateTime()
  return (
    <ListRow className="px-5 py-3">
      <p className="min-w-0 truncate text-sm font-medium text-neutral-800">{item.title}</p>
      <time className="shrink-0 text-xs text-neutral-400" dateTime={item.occurred_at}>
        {formatDateTime(item.occurred_at)}
      </time>
    </ListRow>
  )
}

export default function Overview() {
  const [period, setPeriod] = useState<StatsPeriod>('today')

  const overview = useOverview()
  const usage = useUsage()
  const stats = useDashboardStats(period)
  const activities = useDashboardActivities()

  const o = overview.data
  const u = usage.data
  const kpi: Array<{
    label: string
    value: string
    hint?: string
    icon: typeof Smartphone
    tone: StatTone
    loading: boolean
  }> = [
    {
      label: 'Total Perangkat',
      value: formatCount(o?.total_devices),
      icon: Smartphone,
      tone: 'brand',
      loading: overview.isLoading && !o,
    },
    {
      label: 'Pesan Gagal',
      value: formatCount(o?.failed_messages),
      icon: AlertCircle,
      tone: 'danger',
      loading: overview.isLoading && !o,
    },
    {
      label: 'Pesan Diterima',
      value: formatCount(o?.received_messages),
      icon: Inbox,
      tone: 'success',
      loading: overview.isLoading && !o,
    },
    {
      label: 'Total Pengeluaran',
      value: u ? formatRupiah(u.cost_current_month_idr) : '—',
      hint:
        !u && usage.isError ? 'Biaya bulan ini belum bisa dimuat. Coba muat ulang halaman.' : undefined,
      icon: Wallet,
      tone: 'brand',
      loading: usage.isLoading && !u,
    },
  ]

  const flatActivities = useMemo(() => {
    const seen = new Set<string>()
    const out: Activity[] = []
    for (const page of activities.data?.pages ?? []) {
      for (const item of page) {
        if (!seen.has(item.id)) {
          seen.add(item.id)
          out.push(item)
        }
      }
    }
    return out
  }, [activities.data?.pages])

  const sentinelRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!activities.hasNextPage || activities.isFetchingNextPage) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0].isIntersecting) {
          activities.fetchNextPage()
        }
      },
      { rootMargin: '10%', threshold: 0 },
    )
    if (sentinelRef.current) observer.observe(sentinelRef.current)
    return () => observer.disconnect()
  }, [activities.hasNextPage, activities.isFetchingNextPage])

  return (
    <section className="ui-scroll flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto">
      <PageHeader title="Ringkasan" className="shrink-0" />

      {overview.isError ? (
        <Card className="shrink-0">
          <ListErrorState
            message="Ringkasan dashboard gagal dimuat. Periksa koneksi Anda, lalu coba lagi."
            onRetry={() => void overview.refetch()}
            className="py-6"
          />
        </Card>
      ) : (
        <div className="grid shrink-0 grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
          {kpi.map((item) => (
            <StatCard
              key={item.label}
              label={item.label}
              value={item.value}
              hint={item.hint}
              icon={item.icon}
              tone={item.tone}
              loading={item.loading}
            />
          ))}
        </div>
      )}

      <div className="grid min-h-72 flex-1 gap-4 lg:grid-cols-3">
        <Card
          padding="none"
          className="flex min-h-0 flex-col overflow-hidden lg:col-span-2"
        >
          <SectionHeader
            title="Statistik Periode"
            actions={
              <FilterSelect
                label="Periode"
                className="w-36"
                options={periodOptions}
                value={period}
                onValueChange={(value) => setPeriod(value as StatsPeriod)}
              />
            }
            className="items-center border-b border-neutral-200 px-5 py-4 shrink-0"
          />
          <div className="flex min-h-0 flex-1 flex-col px-5 py-4">
            {stats.isError ? (
              <ListErrorState
                message="Statistik periode gagal dimuat."
                onRetry={() => void stats.refetch()}
                className="py-6"
              />
            ) : (
              <div className="min-h-0 flex-1">
                <PeriodChart
                  series={stats.data?.series ?? []}
                  loading={stats.isLoading && !stats.data}
                />
              </div>
            )}
            {stats.data && !stats.isError && (
              <div className="mt-3 flex shrink-0 flex-wrap gap-x-4 gap-y-2 border-t border-neutral-100 pt-3 text-sm text-neutral-600">
                <span className="whitespace-nowrap">
                  Terkirim{' '}
                  <strong className="tabular text-neutral-900">{formatCount(stats.data.sent)}</strong>
                </span>
                <span className="whitespace-nowrap">
                  Gagal{' '}
                  <strong className="tabular text-neutral-900">{formatCount(stats.data.failed)}</strong>
                </span>
                <span className="whitespace-nowrap">
                  Diterima{' '}
                  <strong className="tabular text-neutral-900">
                    {formatCount(stats.data.received)}
                  </strong>
                </span>
              </div>
            )}
          </div>
        </Card>

        <Card padding="none" className="flex min-h-0 flex-col overflow-hidden">
          <SectionHeader
            title="Aktivitas terbaru"
            className="border-b border-neutral-200 px-5 py-4 shrink-0"
          />
          <div className="ui-scroll min-h-0 flex-1 overflow-y-auto pb-4">
            {activities.isLoading && !activities.data ? (
              <div className="space-y-3 py-5 mx-5">
                {Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-10 w-full" />
                ))}
              </div>
            ) : activities.isError ? (
              <ListErrorState
                message="Aktivitas terbaru gagal dimuat."
                onRetry={() => void activities.refetch()}
                className="py-8"
              />
            ) : flatActivities.length > 0 ? (
              <>
                <ul>
                  {flatActivities.map((item) => (
                    <ActivityRow key={item.id} item={item} />
                  ))}
                </ul>
                {activities.hasNextPage && (
                  <div ref={sentinelRef} className="flex items-center justify-center py-3">
                    {activities.isFetchingNextPage && (
                      <Loader2 className="h-5 w-5 animate-spin text-neutral-400" aria-hidden="true" />
                    )}
                  </div>
                )}
              </>
            ) : (
              <ListEmptyState
                icon={MessageSquare}
                entity="aktivitas"
                hasFilter={false}
                onReset={() => {}}
                description="Aktivitas muncul setelah perangkat terhubung dan pesan mulai dikirim."
                className="py-8"
              />
            )}
          </div>
        </Card>
      </div>
    </section>
  )
}
