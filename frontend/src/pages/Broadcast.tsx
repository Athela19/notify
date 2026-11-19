import { Megaphone, Plus } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import BroadcastActionsMenu from '../components/broadcast/BroadcastActionsMenu.tsx'
import BroadcastDetailDialog from '../components/broadcast/BroadcastDetailDialog.tsx'
import CreateBroadcastDialog from '../components/broadcast/CreateBroadcastDialog.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import DataListSkeleton from '../components/ui/DataListSkeleton.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchFilterBar from '../components/ui/SearchFilterBar.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import {
  useBroadcast,
  useBroadcasts,
  useCancelBroadcast,
  useCreateBroadcast,
} from '../hooks/useBroadcasts.ts'
import { useDevices } from '../hooks/useDevices.ts'
import { useFormatDateTime } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import type { Broadcast, BroadcastStatus } from '../types/broadcast.ts'

const gridCols =
  'grid grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_minmax(0,1.1fr)_minmax(0,0.8fr)_minmax(0,0.95fr)_minmax(0,0.95fr)_minmax(0,3.5rem)] gap-3'

const skeletonColumns = [
  'h-4 w-32',
  'h-4 w-28',
  'h-4 w-28',
  'h-5 w-20 rounded-full',
  'h-4 w-24',
  'h-4 w-24',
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

export default function BroadcastPage() {
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState<'' | BroadcastStatus>('')
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const [openCreate, setOpenCreate] = useState(false)
  const [selectedId, setSelectedId] = useState<string | null>(null)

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

  function handleCancel(id: string) {
    cancel.mutate(id, {
      onSuccess: () =>
        toast.push({
          title: 'Siaran dibatalkan',
          message: 'Sisa antrean dihentikan.',
          tone: 'success',
        }),
      onError: (err) =>
        toast.push({ title: 'Gagal membatalkan', message: errorMessage(err), tone: 'error' }),
    })
  }

  const menuProps = {
    onDetail: (broadcast: Broadcast) => setSelectedId(broadcast.id),
    onCancel: (broadcast: Broadcast) => handleCancel(broadcast.id),
  }

  const emptyContent = hasActiveFilter ? (
    <EmptyState
      icon={Megaphone}
      title="Tidak ada siaran yang cocok"
      description="Ubah kata kunci, perangkat, atau status, lalu coba lagi."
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
      title="Belum ada siaran"
      description="Kirim satu pesan ke banyak nomor sekaligus, lalu pantau progress-nya di sini."
      action={
        <Button onClick={() => setOpenCreate(true)}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Siaran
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
      label="siaran"
      className="shrink-0"
    />
  )

  if (devices.isLoading && !devices.data) {
    return (
      <section className="flex min-h-0 flex-1 flex-col gap-4">
        <PageHeader title="Siaran" />
        <DataListSkeleton gridCols={gridCols} columns={skeletonColumns} />
      </section>
    )
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="Siaran"
        toolbar={
          <SearchFilterBar
            search={
              <SearchInput
                label="Cari siaran"
                value={queryInput}
                onChange={(event) => setQueryInput(event.target.value)}
                placeholder="Cari nama atau perangkat…"
                maxLength={100}
              />
            }
            filters={
              <>
                <FilterSelect
                  label="Filter perangkat"
                  className="w-full sm:w-44"
                  value={deviceId}
                  onValueChange={(next) => {
                    setDeviceId(next)
                    setPage(1)
                  }}
                  options={[
                    { value: '', label: 'Semua perangkat' },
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
            Tambah Siaran
          </Button>
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(broadcast) => broadcast.id}
        columns={[
          { label: 'Nama' },
          { label: 'Perangkat' },
          { label: 'Progress' },
          { label: 'Status' },
          { label: 'Waktu Dibuat' },
          { label: 'Waktu Pengiriman' },
          { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading}
        empty={showEmpty ? emptyContent : null}
        footer={pagination}
        ariaLabel="Daftar siaran"
        renderRow={(broadcast) => (
          <>
            <span className="truncate font-medium text-neutral-900" role="cell">
              {broadcast.name || 'Siaran'}
            </span>
            <span className="truncate text-neutral-700" role="cell">
              {broadcast.device_name ?? broadcast.device_id}
            </span>
            <span className="truncate text-neutral-700" role="cell">
              {broadcast.sent} dari {broadcast.total} terkirim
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
              <BroadcastActionsMenu broadcast={broadcast} {...menuProps} />
            </span>
          </>
        )}
        renderCard={(broadcast) => (
          <>
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="font-semibold text-neutral-900">
                  {broadcast.name || 'Siaran'}
                </p>
                <p className="mt-0.5 text-[13px] text-neutral-500">
                  {broadcast.device_name ?? broadcast.device_id}
                </p>
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <Badge tone={tone(broadcast.status)}>{statusLabel[broadcast.status]}</Badge>
                <BroadcastActionsMenu broadcast={broadcast} {...menuProps} />
              </div>
            </div>
            <dl className="grid grid-cols-2 gap-2 text-[13px] text-neutral-500">
              <div>
                <dt>Progress</dt>
                <dd className="text-neutral-700">
                  {broadcast.sent} dari {broadcast.total} terkirim
                </dd>
              </div>
              <div>
                <dt>Waktu Dibuat</dt>
                <dd className="text-neutral-700">{formatDateTime(broadcast.created_at)}</dd>
              </div>
              <div>
                <dt>Waktu Pengiriman</dt>
                <dd className="text-neutral-700">{formatDateTime(broadcast.finished_at)}</dd>
              </div>
            </dl>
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
              toast.push({
                title: 'Siaran dibuat',
                message: 'Pesan masuk antrean pengiriman.',
                tone: 'success',
              })
            },
            onError: (err) =>
              toast.push({
                title: 'Gagal membuat siaran',
                message: errorMessage(err),
                tone: 'error',
              }),
          })
        }}
      />

      <BroadcastDetailDialog
        open={!!selectedId}
        broadcast={detail.data?.broadcast ?? null}
        loadingCancel={cancel.isPending}
        onClose={() => setSelectedId(null)}
        onCancel={() => {
          if (selectedId) {
            handleCancel(selectedId)
          }
        }}
      />
    </section>
  )
}
