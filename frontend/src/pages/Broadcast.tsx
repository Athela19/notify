import { ChevronDown, ChevronLeft, ChevronRight, Megaphone, Plus, Search } from 'lucide-react'
import { useMemo, useState } from 'react'
import BroadcastDetailDialog from '../components/broadcast/BroadcastDetailDialog.tsx'
import CreateBroadcastDialog from '../components/broadcast/CreateBroadcastDialog.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import PageLoader from '../components/PageLoader.tsx'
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
import type { Broadcast, BroadcastStatus } from '../types/broadcast.ts'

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

export default function BroadcastPage() {
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState('')
  const [q, setQ] = useState('')
  const [page, setPage] = useState(1)
  const [openCreate, setOpenCreate] = useState(false)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<{ title: string; message: string; tone: 'success' | 'error' } | null>(
    null,
  )

  const devices = useDevices({ per_page: 50, page: 1 })
  const list = useBroadcasts({
    device_id: deviceId || undefined,
    status: status || undefined,
    page,
    per_page: PER_PAGE,
  })
  const detail = useBroadcast(selectedId)
  const recipients = useBroadcastRecipients(selectedId)
  const create = useCreateBroadcast()
  const cancel = useCancelBroadcast()

  const deviceOptions = useMemo(() => devices.data?.devices ?? [], [devices.data])
  const rows = useMemo(() => {
    const items = list.data?.data.broadcasts ?? []
    const needle = q.trim().toLowerCase()
    if (!needle) {
      return items
    }
    return items.filter((b) => {
      const hay = `${b.name} ${b.device_name ?? ''} ${b.status}`.toLowerCase()
      return hay.includes(needle)
    })
  }, [list.data, q])
  const meta = list.data?.meta
  const totalPages = meta?.total_pages ?? 1

  if (devices.isLoading || list.isLoading) {
    return <PageLoader label="Memuat broadcast…" />
  }

  return (
    <section className="space-y-6">
      <header className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <h1 className="shrink-0 text-[28px] font-bold leading-9 text-neutral-900">Broadcast</h1>

        <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center lg:max-w-4xl lg:justify-end">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <label className="relative block min-w-0 flex-1">
              <span className="sr-only">Cari broadcast</span>
              <Search
                className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
                strokeWidth={1.75}
                aria-hidden="true"
              />
              <input
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Cari nama atau device…"
                className="h-10 w-full rounded-md border border-neutral-200 bg-white py-2 pl-9 pr-3 text-sm text-neutral-900 placeholder:text-neutral-400 transition duration-hover focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100"
              />
            </label>

            <label className="relative block w-full shrink-0 sm:w-44">
              <span className="sr-only">Filter device</span>
              <select
                value={deviceId}
                onChange={(e) => {
                  setDeviceId(e.target.value)
                  setPage(1)
                }}
                className="h-10 w-full cursor-pointer appearance-none rounded-md border border-neutral-200 bg-white py-2 pl-3 pr-9 text-center text-sm"
              >
                <option value="">Semua device</option>
                {deviceOptions.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.name}
                  </option>
                ))}
              </select>
              <ChevronDown
                className="pointer-events-none absolute right-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
                strokeWidth={1.75}
                aria-hidden="true"
              />
            </label>

            <label className="relative block w-full shrink-0 sm:w-40">
              <span className="sr-only">Filter status</span>
              <select
                value={status}
                onChange={(e) => {
                  setStatus(e.target.value)
                  setPage(1)
                }}
                className="h-10 w-full cursor-pointer appearance-none rounded-md border border-neutral-200 bg-white py-2 pl-3 pr-9 text-center text-sm"
              >
                <option value="">Semua status</option>
                {(Object.keys(statusLabel) as BroadcastStatus[]).map((s) => (
                  <option key={s} value={s}>
                    {statusLabel[s]}
                  </option>
                ))}
              </select>
              <ChevronDown
                className="pointer-events-none absolute right-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
                strokeWidth={1.75}
                aria-hidden="true"
              />
            </label>
          </div>

          <Button className="h-10 shrink-0 self-center" onClick={() => setOpenCreate(true)}>
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Broadcast
          </Button>
        </div>
      </header>

      {rows.length === 0 && (
        <Card className="border-dashed p-10 text-center">
          <Megaphone className="mx-auto h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
          <p className="mt-3 text-sm font-medium text-neutral-700">Belum ada broadcast</p>
          <p className="mt-1 text-[13px] text-neutral-500">
            Kirim satu pesan ke banyak nomor sekaligus, lalu pantau progress-nya di sini.
          </p>
          <Button className="mt-4" onClick={() => setOpenCreate(true)}>
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Broadcast
          </Button>
        </Card>
      )}

      {rows.length > 0 && (
        <>
          <div className="hidden md:block">
            <div
              className={cn(
                gridCols,
                'rounded-lg border border-neutral-200 bg-white px-4 py-3 text-[13px] font-medium text-neutral-500',
              )}
            >
              <span>Nama / device</span>
              <span>Progress</span>
              <span>Status</span>
              <span>Dibuat</span>
              <span>Selesai</span>
              <span className="text-right">Aksi</span>
            </div>
            <div>
              {rows.map((b) => (
                <BroadcastRow key={b.id} broadcast={b} onOpen={() => setSelectedId(b.id)} />
              ))}
            </div>
          </div>

          <div className="grid gap-3 md:hidden">
            {rows.map((b) => (
              <Card key={b.id} className="space-y-2 p-4 shadow-none">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <p className="font-semibold text-neutral-900">{b.name || 'Broadcast'}</p>
                    <p className="mt-0.5 text-[13px] text-neutral-500">{b.device_name ?? b.device_id}</p>
                  </div>
                  <Badge tone={tone(b.status)}>{statusLabel[b.status]}</Badge>
                </div>
                <p className="text-[13px] text-neutral-600">
                  {b.sent}/{b.total} terkirim · {b.failed} gagal
                </p>
                <Button size="sm" variant="outline" onClick={() => setSelectedId(b.id)}>
                  Detail
                </Button>
              </Card>
            ))}
          </div>

          {totalPages > 1 && (
            <div className="flex items-center justify-end gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={page <= 1}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
              >
                <ChevronLeft className="h-4 w-4" />
              </Button>
              <span className="text-sm text-neutral-600">
                {page} / {totalPages}
              </span>
              <Button
                size="sm"
                variant="outline"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => p + 1)}
              >
                <ChevronRight className="h-4 w-4" />
              </Button>
            </div>
          )}
        </>
      )}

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
              setFeedback({ title: 'Gagal membuat broadcast', message: errorMessage(err), tone: 'error' }),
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

      {feedback && (
        <FeedbackDialog
          open
          title={feedback.title}
          message={feedback.message}
          tone={feedback.tone}
          onClose={() => setFeedback(null)}
        />
      )}
    </section>
  )
}

function BroadcastRow({ broadcast: b, onOpen }: { broadcast: Broadcast; onOpen: () => void }) {
  return (
    <div className={cn(gridCols, 'items-center border-b border-neutral-200 px-4 py-3 text-sm last:border-b-0')}>
      <div className="min-w-0">
        <p className="truncate font-medium text-neutral-900">{b.name || 'Broadcast'}</p>
        <p className="truncate text-[12px] text-neutral-400">{b.device_name ?? b.device_id}</p>
      </div>
      <p className="truncate text-neutral-700">
        {b.sent}/{b.total}
        {b.failed > 0 ? ` · ${b.failed} gagal` : ''}
      </p>
      <Badge tone={tone(b.status)}>{statusLabel[b.status]}</Badge>
      <span className="truncate text-neutral-600">{formatDateTime(b.created_at)}</span>
      <span className="truncate text-neutral-600">{formatDateTime(b.finished_at)}</span>
      <div className="flex justify-end">
        <Button size="sm" variant="outline" onClick={onOpen}>
          Detail
        </Button>
      </div>
    </div>
  )
}
