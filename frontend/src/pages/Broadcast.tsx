import { Megaphone, Plus } from 'lucide-react'
import { useEffect, useState } from 'react'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import BroadcastActionsMenu from '../components/broadcast/BroadcastActionsMenu.tsx'
import BroadcastDetailDialog from '../components/broadcast/BroadcastDetailDialog.tsx'
import CreateBroadcastDialog from '../components/broadcast/CreateBroadcastDialog.tsx'
import EditScheduleDialog from '../components/broadcast/EditScheduleDialog.tsx'
import Button from '../components/ui/Button.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import ListEmptyState from '../components/ui/ListEmptyState.tsx'
import ListErrorState from '../components/ui/ListErrorState.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import StatusBadge from '../components/ui/StatusBadge.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import {
  useBroadcast,
  useBroadcasts,
  useCancelBroadcast,
  useCreateBroadcast,
  useUpdateBroadcastSchedule,
} from '../hooks/useBroadcasts.ts'
import { useDevices } from '../hooks/useDevices.ts'
import { useListState, useMobileRows } from '../hooks/useListState.ts'
import { useMetaList } from '../hooks/useMeta.ts'
import { useFormatDateTime } from '../hooks/useMe.ts'
import {
  broadcastStatusLabels,
  broadcastStatusOptions,
  broadcastStatusTone,
} from '../lib/broadcastStatus.ts'
import { errorMessage } from '../lib/errors.ts'
import type { Broadcast, BroadcastStatus } from '../types/broadcast.ts'

const gridCols =
  'grid grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_minmax(0,1.1fr)_minmax(0,0.8fr)_minmax(0,0.95fr)_minmax(0,0.95fr)_3rem] gap-3'

const skeletonColumns = [
  'h-4 w-32',
  'h-4 w-28',
  'h-4 w-28',
  'h-5 w-20 rounded-full',
  'h-4 w-24',
  'h-4 w-24',
  'ml-auto h-8 w-8',
]

const PER_PAGE = 10

export default function BroadcastPage() {
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const list = useListState({ initialFilters: { device_id: '', status: '' } })
  const [openCreate, setOpenCreate] = useState(false)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [editTarget, setEditTarget] = useState<Broadcast | null>(null)
  const [cancelTarget, setCancelTarget] = useState<Broadcast | null>(null)
  const metaBroadcastStatuses = useMetaList('broadcast_statuses', broadcastStatusOptions)
  const statusFilter = list.filters.status as '' | BroadcastStatus
  const hasActiveFilter =
    list.query.length > 0 || list.filters.device_id !== '' || statusFilter !== ''

  const devices = useDevices({ per_page: 50, page: 1 })
  const broadcasts = useBroadcasts(
    {
      device_id: list.filters.device_id || undefined,
      status: statusFilter || undefined,
      q: list.query || undefined,
      page: list.page,
      per_page: PER_PAGE,
    },
    { refetchInterval: openCreate ? false : undefined },
  )
  const detail = useBroadcast(selectedId)
  const create = useCreateBroadcast()
  const cancel = useCancelBroadcast()
  const updateSchedule = useUpdateBroadcastSchedule()

  const deviceOptions = devices.data?.devices ?? []
  const rows = broadcasts.data?.data.broadcasts ?? []
  const meta = broadcasts.data?.meta
  const loading = broadcasts.isLoading
  const showEmpty = broadcasts.isSuccess && rows.length === 0
  const mobile = useMobileRows({
    items: rows,
    page: list.page,
    meta,
    itemKey: (broadcast) => broadcast.id,
  })

  useEffect(() => {
    if (broadcasts.isError) {
      toast.push({
        title: 'Gagal memuat siaran',
        message: errorMessage(broadcasts.error),
        tone: 'error',
      })
    }
  }, [broadcasts.isError, broadcasts.error, toast])

  function handleCancel(broadcast: Broadcast) {
    cancel.mutate(broadcast.id, {
      onSuccess: () =>
        toast.push({
          title: 'Dibatalkan',
          message:
            broadcast.status === 'scheduled'
              ? 'Jadwal dibatalkan. Tidak ada pesan terkirim.'
              : 'Sisa antrean dihentikan.',
          tone: 'success',
        }),
      onError: (err) =>
        toast.push({ title: 'Gagal', message: errorMessage(err), tone: 'error' }),
    })
  }

  function requestCancel(broadcast: Broadcast) {
    if (broadcast.status === 'scheduled') {
      setCancelTarget(broadcast)
      return
    }
    handleCancel(broadcast)
  }

  const menuProps = {
    onDetail: (broadcast: Broadcast) => setSelectedId(broadcast.id),
    onCancel: (broadcast: Broadcast) => requestCancel(broadcast),
    onEditSchedule: (broadcast: Broadcast) => setEditTarget(broadcast),
  }

  const emptyContent = showEmpty ? (
    <ListEmptyState
      icon={Megaphone}
      entity="siaran"
      hasFilter={hasActiveFilter}
      onReset={list.clearFilters}
      description="Kirim satu pesan ke banyak nomor sekaligus, lalu pantau progress-nya di sini."
      action={
        <Button onClick={() => setOpenCreate(true)}>
          <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          Tambah Siaran
        </Button>
      }
    />
  ) : null

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-6">
      <PageHeader
        title="Siaran"
        search={
          <SearchInput
            label="Cari siaran"
            value={list.queryInput}
            onChange={(event) => list.setQueryInput(event.target.value)}
            placeholder="Cari nama atau perangkat…"
            maxLength={100}
          />
        }
        filters={
          <>
            <FilterSelect
              label="Filter perangkat"
              className="w-full sm:w-44"
              value={list.filters.device_id}
              onValueChange={(next) => list.setFilter('device_id', next)}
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
              value={statusFilter}
              onValueChange={(next) => list.setFilter('status', next)}
              options={[
                { value: '', label: 'Semua status' },
                ...metaBroadcastStatuses.map((option) => ({
                  value: option,
                  label: broadcastStatusLabels[option as BroadcastStatus] ?? option,
                })),
              ]}
            />
          </>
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
        busy={loading || broadcasts.isFetching}
        empty={emptyContent}
        error={
          broadcasts.isError ? (
            <ListErrorState onRetry={() => void broadcasts.refetch()} />
          ) : undefined
        }
        footer={
          <Pagination
            meta={meta}
            page={list.page}
            loading={loading || broadcasts.isFetching}
            onChange={list.setPage}
            className="shrink-0"
          />
        }
        mobile={{
          items: mobile.items,
          hasMore: mobile.hasMore,
          loadingMore: broadcasts.isFetching,
          onLoadMore: () => list.setPage((page) => page + 1),
        }}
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
              <StatusBadge tone={broadcastStatusTone(broadcast.status)}>
                {broadcastStatusLabels[broadcast.status]}
              </StatusBadge>
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {formatDateTime(broadcast.created_at)}
            </span>
            <span className="truncate text-neutral-600" role="cell">
              {broadcast.status === 'scheduled' && broadcast.scheduled_at
                ? formatDateTime(broadcast.scheduled_at)
                : formatDateTime(broadcast.finished_at)}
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
                <p className="mt-0.5 text-[0.8125rem] text-neutral-500">
                  {broadcast.device_name ?? broadcast.device_id}
                </p>
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <StatusBadge tone={broadcastStatusTone(broadcast.status)}>
                  {broadcastStatusLabels[broadcast.status]}
                </StatusBadge>
                <BroadcastActionsMenu broadcast={broadcast} {...menuProps} />
              </div>
            </div>
            <dl className="grid grid-cols-2 gap-2 text-[0.8125rem] text-neutral-500">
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
                <dd className="text-neutral-700">
                  {broadcast.status === 'scheduled' && broadcast.scheduled_at
                    ? formatDateTime(broadcast.scheduled_at)
                    : formatDateTime(broadcast.finished_at)}
                </dd>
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
                title: res.broadcast.status === 'scheduled' ? 'Terjadwal' : 'Siaran dibuat',
                message:
                  res.broadcast.status === 'scheduled'
                    ? 'Akan dikirim sesuai jadwal.'
                    : 'Pesan masuk antrean pengiriman.',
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
          if (detail.data?.broadcast) {
            requestCancel(detail.data.broadcast)
          }
        }}
      />

      <ConfirmActionDialog
        open={!!cancelTarget}
        title="Batalkan jadwal?"
        description="Siaran terjadwal dibatalkan dan tidak ada pesan yang dikirim."
        confirmLabel="Batalkan jadwal"
        destructive
        loading={cancel.isPending}
        onClose={() => setCancelTarget(null)}
        onConfirm={() => {
          if (!cancelTarget) {
            return
          }
          handleCancel(cancelTarget)
          setCancelTarget(null)
        }}
      />

      <EditScheduleDialog
        open={!!editTarget}
        broadcast={editTarget}
        loading={updateSchedule.isPending}
        onClose={() => setEditTarget(null)}
        onSubmit={(input) => {
          if (!editTarget) {
            return
          }
          updateSchedule.mutate(
            { id: editTarget.id, input },
            {
              onSuccess: () => {
                setEditTarget(null)
                toast.push({ title: 'Tersimpan', message: 'Jadwal diperbarui.', tone: 'success' })
              },
              onError: (err) =>
                toast.push({ title: 'Gagal', message: errorMessage(err), tone: 'error' }),
            },
          )
        }}
      />
    </section>
  )
}
