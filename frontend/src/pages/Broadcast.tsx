import { ChevronLeft, ChevronRight, Megaphone, Plus, Search } from 'lucide-react'
import { useEffect, useMemo, useState, type ReactNode } from 'react'
import BroadcastDetailDialog from '../components/broadcast/BroadcastDetailDialog.tsx'
import CreateBroadcastDialog from '../components/broadcast/CreateBroadcastDialog.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import Input from '../components/ui/Input.tsx'
import Select from '../components/ui/Select.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
import {
  useBroadcast,
  useBroadcastRecipients,
  useBroadcasts,
  useCancelBroadcast,
  useCreateBroadcast,
} from '../hooks/useBroadcasts.ts'
import { useDevices } from '../hooks/useDevices.ts'
import { cn } from '../lib/cn.ts'
import { errorMessage } from '../lib/errors.ts'
import { formatDateTime } from '../lib/format.ts'
import type { BroadcastStatus } from '../types/broadcast.ts'

const gridCols =
  'grid grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_minmax(0,0.9fr)_minmax(0,1.1fr)_minmax(0,0.9fr)_5rem] gap-3'

const statusLabel: Record<BroadcastStatus, string> = {
  draft: 'Draft',
  queued: 'Antrian',
  running: 'Berjalan',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
  failed: 'Gagal',
}

const statusOptions: BroadcastStatus[] = [
  'queued',
  'running',
  'completed',
  'cancelled',
  'failed',
  'draft',
]

function tone(status: BroadcastStatus): 'neutral' | 'success' | 'warning' | 'error' | 'info' {
  switch (status) {
    case 'completed':
      return 'success'
    case 'failed':
      return 'error'
    case 'cancelled':
      return 'warning'
    case 'queued':
    case 'running':
      return 'info'
    default:
      return 'neutral'
  }
}

const PER_PAGE = 10

type Feedback = {
  title: string
  message: string
  tone: 'success' | 'error' | 'info'
}

function GridEmpty({
  title,
  description,
  action,
}: {
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <div className="flex h-full flex-col items-center justify-center px-6 text-center">
      <Megaphone className="h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
      <p className="mt-3 text-sm font-medium text-neutral-700">{title}</p>
      <p className="mt-1 max-w-sm text-[13px] text-neutral-500">{description}</p>
      {action && <div className="mt-4">{action}</div>}
    </div>
  )
}

export default function BroadcastPage() {
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState<'' | BroadcastStatus>('')
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const [openCreate, setOpenCreate] = useState(false)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<Feedback | null>(null)

  const devices = useDevices({ per_page: 50, page: 1 })
  const list = useBroadcasts(
    {
      device_id: deviceId || undefined,
      status: status || undefined,
      page,
      per_page: PER_PAGE,
    },
    { refetchInterval: openCreate ? false : undefined },
  )
  const detail = useBroadcast(selectedId)
  const detailStatus = detail.data?.broadcast.status
  const recipientsActive = detailStatus === 'queued' || detailStatus === 'running'
  const recipients = useBroadcastRecipients(selectedId, recipientsActive)
  const create = useCreateBroadcast()
  const cancel = useCancelBroadcast()

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(queryInput.trim())
    }, 300)
    return () => window.clearTimeout(timer)
  }, [queryInput])

  const deviceOptions = useMemo(() => devices.data?.devices ?? [], [devices.data])
  const rows = useMemo(() => {
    const items = list.data?.data.broadcasts ?? []
    const needle = query.toLowerCase()
    if (!needle) {
      return items
    }
    return items.filter((b) => {
      const hay = `${b.name} ${b.device_name ?? ''} ${b.status}`.toLowerCase()
      return hay.includes(needle)
    })
  }, [list.data, query])

  const meta = list.data?.meta
  const totalPages = Math.max(meta?.total_pages ?? 0, 1)
  const currentPage = meta?.page ?? page
  const loading = devices.isLoading || list.isLoading
  const showEmpty = list.isSuccess && rows.length === 0
  const hasActiveFilter = query.length > 0 || deviceId !== '' || status !== ''

  function clearFilters() {
    setQueryInput('')
    setQuery('')
    setDeviceId('')
    setStatus('')
    setPage(1)
  }

  const emptyContent = hasActiveFilter ? (
    <GridEmpty
      title="Tidak ada broadcast yang cocok"
      description="Ubah kata kunci, device, atau status, lalu coba lagi."
      action={
        <Button size="sm" variant="outline" onClick={clearFilters}>
          Reset filter
        </Button>
      }
    />
  ) : (
    <GridEmpty
      title="Belum ada broadcast"
      description="Kirim satu pesan ke banyak nomor sekaligus, lalu pantau progress-nya di sini."
      action={
        <Button onClick={() => setOpenCreate(true)}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Broadcast
        </Button>
      }
    />
  )

  const pagination = (
    <div className="flex items-center justify-between gap-3 border-t border-neutral-200 px-5 py-3">
      <p className="text-[13px] text-neutral-500">
        {meta ? `Halaman ${currentPage} dari ${totalPages} · ${meta.total} broadcast` : '—'}
      </p>
      <div className="flex items-center gap-2">
        <Button
          size="sm"
          variant="ghost"
          className="px-2"
          aria-label="Halaman sebelumnya"
          disabled={loading || currentPage <= 1 || list.isFetching}
          onClick={() => setPage(currentPage - 1)}
        >
          <ChevronLeft className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </Button>
        <span className="min-w-[3rem] text-center text-sm text-neutral-700">{currentPage}</span>
        <Button
          size="sm"
          variant="ghost"
          className="px-2"
          aria-label="Halaman berikutnya"
          disabled={loading || currentPage >= totalPages || list.isFetching || showEmpty}
          onClick={() => setPage(currentPage + 1)}
        >
          <ChevronRight className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </Button>
      </div>
    </div>
  )

  if (devices.isLoading && !devices.data) {
    return (
      <section className="flex min-h-0 flex-1 flex-col gap-4">
        <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Broadcast</h1>
        <Card className="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
          <div className="space-y-0">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="flex h-12 items-center gap-3 border-b border-neutral-200 px-5">
                <Skeleton className="h-4 w-40" />
                <Skeleton className="h-4 w-16" />
                <Skeleton className="h-5 w-20 rounded-full" />
                <Skeleton className="ml-auto h-4 w-28" />
              </div>
            ))}
          </div>
        </Card>
      </section>
    )
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <header className="flex shrink-0 flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <h1 className="shrink-0 text-[28px] font-bold leading-9 text-neutral-900">Broadcast</h1>

        <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center lg:max-w-4xl lg:justify-end">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <div className="min-w-0 flex-1 self-center">
              <Input
                label="Cari broadcast"
                hideLabel
                type="search"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari nama atau device…"
                leading={<Search className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />}
              />
            </div>
            <div className="w-full shrink-0 self-center sm:w-44">
              <Select
                label="Filter device"
                hideLabel
                value={deviceId}
                onValueChange={(next) => {
                  setDeviceId(next)
                  setPage(1)
                }}
                options={[
                  { value: '', label: 'Semua device' },
                  ...deviceOptions.map((device) => ({
                    value: device.id,
                    label: device.name,
                  })),
                ]}
              />
            </div>
            <div className="w-full shrink-0 self-center sm:w-40">
              <Select
                label="Filter status"
                hideLabel
                value={status}
                onValueChange={(next) => {
                  setStatus(next as '' | BroadcastStatus)
                  setPage(1)
                }}
                options={[
                  { value: '', label: 'Semua status' },
                  ...statusOptions.map((option) => ({
                    value: option,
                    label: statusLabel[option],
                  })),
                ]}
              />
            </div>
          </div>

          <Button onClick={() => setOpenCreate(true)} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Broadcast
          </Button>
        </div>
      </header>

      <Card className="hidden min-h-0 flex-1 flex-col overflow-hidden p-0 md:flex">
        <div
          className={cn(
            gridCols,
            'shrink-0 border-b border-neutral-200 px-5 py-3 text-xs font-semibold text-neutral-500',
          )}
          role="row"
        >
          <span role="columnheader">Nama / device</span>
          <span role="columnheader">Progress</span>
          <span role="columnheader">Status</span>
          <span role="columnheader">Dibuat</span>
          <span role="columnheader">Selesai</span>
          <span className="text-right" role="columnheader">
            Aksi
          </span>
        </div>

        <div
          className="relative min-h-0 flex-1 overflow-auto [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]"
          role="rowgroup"
          aria-label="Daftar broadcast"
          aria-busy={loading || undefined}
        >
          {loading &&
            Array.from({ length: 8 }).map((_, i) => (
              <div
                key={`sk-${i}`}
                className={cn(gridCols, 'h-12 items-center border-b border-neutral-200 px-5')}
              >
                <Skeleton className="h-4 w-36" />
                <Skeleton className="h-4 w-16" />
                <Skeleton className="h-5 w-20 rounded-full" />
                <Skeleton className="h-4 w-24" />
                <Skeleton className="h-4 w-24" />
                <Skeleton className="ml-auto h-8 w-16" />
              </div>
            ))}

          {!loading && showEmpty && emptyContent}

          {!loading &&
            !showEmpty &&
            rows.map((broadcast) => (
              <div
                key={broadcast.id}
                className={cn(
                  gridCols,
                  'h-12 items-center border-b border-neutral-200 px-5 text-sm last:border-b-0',
                )}
                role="row"
              >
                <div className="min-w-0" role="cell">
                  <p className="truncate font-medium text-neutral-900">
                    {broadcast.name || 'Broadcast'}
                  </p>
                  <p className="truncate text-[12px] text-neutral-400">
                    {broadcast.device_name ?? broadcast.device_id}
                  </p>
                </div>
                <span className="truncate text-neutral-700" role="cell">
                  {broadcast.sent}/{broadcast.total}
                  {broadcast.failed > 0 ? ` · ${broadcast.failed} gagal` : ''}
                </span>
                <span role="cell">
                  <Badge tone={tone(broadcast.status)}>{statusLabel[broadcast.status]}</Badge>
                </span>
                <span className="truncate text-neutral-600" role="cell">
                  {formatDateTime(broadcast.created_at)}
                </span>
                <span className="truncate text-neutral-600" role="cell">
                  {formatDateTime(broadcast.finished_at)}
                </span>
                <span className="flex justify-end" role="cell">
                  <Button size="sm" variant="outline" onClick={() => setSelectedId(broadcast.id)}>
                    Detail
                  </Button>
                </span>
              </div>
            ))}
        </div>

        <div className="shrink-0">{pagination}</div>
      </Card>

      <div className="flex min-h-0 flex-1 flex-col md:hidden">
        <Card className="flex min-h-0 flex-1 flex-col overflow-hidden p-0">
          <div className="min-h-0 flex-1 space-y-3 overflow-auto p-4 [scrollbar-width:thin]">
            {loading &&
              Array.from({ length: 6 }).map((_, i) => (
                <div key={`msk-${i}`} className="space-y-3 rounded-lg border border-neutral-200 p-4">
                  <Skeleton className="h-4 w-2/3" />
                  <Skeleton className="h-3 w-1/2" />
                  <Skeleton className="h-5 w-24 rounded-full" />
                </div>
              ))}

            {!loading && showEmpty && emptyContent}

            {!loading &&
              !showEmpty &&
              rows.map((broadcast) => (
                <div key={broadcast.id} className="space-y-3 rounded-lg border border-neutral-200 p-4">
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <p className="font-semibold text-neutral-900">
                        {broadcast.name || 'Broadcast'}
                      </p>
                      <p className="mt-0.5 text-[13px] text-neutral-500">
                        {broadcast.device_name ?? broadcast.device_id}
                      </p>
                    </div>
                    <Badge tone={tone(broadcast.status)}>{statusLabel[broadcast.status]}</Badge>
                  </div>
                  <dl className="grid grid-cols-2 gap-2 text-[13px] text-neutral-500">
                    <div>
                      <dt>Progress</dt>
                      <dd className="text-neutral-700">
                        {broadcast.sent}/{broadcast.total}
                        {broadcast.failed > 0 ? ` · ${broadcast.failed} gagal` : ''}
                      </dd>
                    </div>
                    <div>
                      <dt>Dibuat</dt>
                      <dd className="text-neutral-700">{formatDateTime(broadcast.created_at)}</dd>
                    </div>
                  </dl>
                  <Button size="sm" variant="outline" onClick={() => setSelectedId(broadcast.id)}>
                    Detail
                  </Button>
                </div>
              ))}
          </div>
          <div className="shrink-0">{pagination}</div>
        </Card>
      </div>

      <CreateBroadcastDialog
        open={openCreate}
        devices={deviceOptions}
        loading={create.isPending}
        onClose={() => setOpenCreate(false)}
        onSubmit={(input) => {
          create.mutate(input, {
            onSuccess: (res) => {
              setOpenCreate(false)
              setSelectedId(res.broadcast.id)
              setFeedback({
                title: 'Broadcast dibuat',
                message: 'Pesan masuk antrean pengiriman.',
                tone: 'success',
              })
            },
            onError: (err) =>
              setFeedback({
                title: 'Gagal membuat broadcast',
                message: errorMessage(err),
                tone: 'error',
              }),
          })
        }}
      />

      <BroadcastDetailDialog
        open={!!selectedId}
        broadcast={detail.data?.broadcast ?? null}
        recipients={recipients.data?.recipients ?? []}
        loadingCancel={cancel.isPending}
        onClose={() => setSelectedId(null)}
        onCancel={() => {
          if (!selectedId) {
            return
          }
          cancel.mutate(selectedId, {
            onSuccess: () =>
              setFeedback({
                title: 'Broadcast dibatalkan',
                message: 'Sisa antrean dihentikan.',
                tone: 'success',
              }),
            onError: (err) =>
              setFeedback({ title: 'Gagal membatalkan', message: errorMessage(err), tone: 'error' }),
          })
        }}
      />

      <FeedbackDialog
        open={feedback !== null}
        title={feedback?.title ?? ''}
        message={feedback?.message ?? ''}
        tone={feedback?.tone}
        onClose={() => setFeedback(null)}
      />
    </section>
  )
}
