import { Megaphone, Plus } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import BroadcastDetailDialog from '../components/broadcast/BroadcastDetailDialog.tsx'
import CreateBroadcastDialog from '../components/broadcast/CreateBroadcastDialog.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import DataListSkeleton from '../components/ui/DataListSkeleton.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchFilterBar from '../components/ui/SearchFilterBar.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import {
  useBroadcast,
  useBroadcastRecipients,
  useBroadcasts,
  useCancelBroadcast,
  useCreateBroadcast,
} from '../hooks/useBroadcasts.ts'
import { useDevices } from '../hooks/useDevices.ts'
import { useFormatDateTime } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import type { BroadcastStatus } from '../types/broadcast.ts'

const gridCols =
  'grid grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_minmax(0,0.9fr)_minmax(0,1.1fr)_minmax(0,0.9fr)_5rem] gap-3'

const skeletonColumns = [
  'h-4 w-36',
  'h-4 w-16',
  'h-5 w-20 rounded-full',
  'h-4 w-24',
  'h-4 w-24',
  'ml-auto h-8 w-16',
]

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

export default function BroadcastPage() {
  const formatDateTime = useFormatDateTime()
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
      q: query || undefined,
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
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [queryInput])

  const deviceOptions = useMemo(() => devices.data?.devices ?? [], [devices.data])
  const rows = list.data?.data.broadcasts ?? []

  const meta = list.data?.meta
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
    <EmptyState
      icon={Megaphone}
      title="Tidak ada broadcast yang cocok"
      description="Ubah kata kunci, device, atau status, lalu coba lagi."
      action={
        <Button size="sm" variant="outline" onClick={clearFilters}>
          Reset filter
        </Button>
      }
      className="h-full"
    />
  ) : (
    <EmptyState
      icon={Megaphone}
      title="Belum ada broadcast"
      description="Kirim satu pesan ke banyak nomor sekaligus, lalu pantau progress-nya di sini."
      action={
        <Button onClick={() => setOpenCreate(true)}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Broadcast
        </Button>
      }
      className="h-full"
    />
  )

  const pagination = (
    <Pagination
      meta={meta}
      page={page}
      loading={loading || list.isFetching}
      onChange={setPage}
      label="broadcast"
      className="shrink-0"
    />
  )

  if (devices.isLoading && !devices.data) {
    return (
      <section className="flex min-h-0 flex-1 flex-col gap-4">
        <PageHeader title="Broadcast" />
        <DataListSkeleton gridCols={gridCols} columns={skeletonColumns} />
      </section>
    )
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="Broadcast"
        toolbar={
          <SearchFilterBar
            search={
              <SearchInput
                label="Cari broadcast"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari nama atau device…"
              />
            }
            filters={
              <>
                <FilterSelect
                  label="Filter device"
                  className="w-full sm:w-44"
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
                <FilterSelect
                  label="Filter status"
                  className="w-full sm:w-40"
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
              </>
            }
          />
        }
        actions={
          <Button onClick={() => setOpenCreate(true)} className="h-10 shrink-0 self-center">
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Tambah Broadcast
          </Button>
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(broadcast) => broadcast.id}
        columns={[
          { label: 'Nama / device' },
          { label: 'Progress' },
          { label: 'Status' },
          { label: 'Dibuat' },
          { label: 'Selesai' },
          { label: 'Aksi', className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading}
        empty={showEmpty ? emptyContent : null}
        footer={pagination}
        ariaLabel="Daftar broadcast"
        renderRow={(broadcast) => (
          <>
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
          </>
        )}
        renderCard={(broadcast) => (
          <>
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
          </>
        )}
      />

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
