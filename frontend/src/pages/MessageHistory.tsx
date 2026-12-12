import { MessageSquare } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import MessageActionsMenu from '../components/messages/MessageActionsMenu.tsx'
import MessageDetailDialog from '../components/messages/MessageDetailDialog.tsx'
import NewMessageButton from '../components/messages/NewMessageButton.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import ListEmptyState from '../components/ui/ListEmptyState.tsx'
import ListErrorState from '../components/ui/ListErrorState.tsx'
import ListRowButton from '../components/ui/ListRowButton.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import ResponsiveDataList from '../components/ui/ResponsiveDataList.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import StatusBadge from '../components/ui/StatusBadge.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { useDevices } from '../hooks/useDevices.ts'
import { useListState, useMobileRows } from '../hooks/useListState.ts'
import { useMetaList } from '../hooks/useMeta.ts'
import {
  useHideMessage,
  useMessageHistoryPage,
  useResendMessage,
} from '../hooks/useMessages.ts'
import { useFormatDateTime } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import { messagePreview, statusLabel, statusTone } from '../lib/messageStatus.ts'
import type { Message } from '../types/message.ts'

const fallbackStatusValues = [
  'queued',
  'processing',
  'sent',
  'delivered',
  'read',
  'failed',
  'received',
]

const directionOptions = [
  { value: '', label: 'Semua arah' },
  { value: 'outbound', label: 'Keluar' },
  { value: 'inbound', label: 'Masuk' },
]

const rangeOptions = [
  { value: '7', label: '7 hari terakhir' },
  { value: '30', label: '30 hari terakhir' },
  { value: '90', label: '90 hari terakhir' },
  { value: 'all', label: 'Semua waktu' },
]

const defaultRange = '30'

const perPage = 10

const gridCols =
  'grid grid-cols-[minmax(0,0.85fr)_minmax(0,1.5fr)_minmax(0,0.62fr)_minmax(0,0.75fr)_minmax(0,0.95fr)_minmax(0,0.95fr)_3rem] gap-3'

const skeletonColumns = [
  'h-4 w-24',
  'h-4 w-40',
  'h-5 w-16 rounded-full',
  'h-3 w-16',
  'h-4 w-24',
  'h-4 w-24',
  'ml-auto h-8 w-8',
]

function preview(message: Message): { text: string; danger: boolean } {
  if (message.failure_reason) {
    return { text: message.failure_reason, danger: true }
  }
  return { text: messagePreview(message), danger: false }
}

export default function MessageHistoryPage() {
  const navigate = useNavigate()
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const [detailId, setDetailId] = useState<string | null>(null)
  const [pendingHide, setPendingHide] = useState<Message | null>(null)
  const list = useListState({
    initialFilters: { device_id: '', status: '', direction: '', range: defaultRange },
  })
  const devices = useDevices({ per_page: 50, page: 1 })
  const metaMessageStatuses = useMetaList('message_statuses', fallbackStatusValues)
  const statusOptions = [
    { value: '', label: 'Semua status' },
    ...metaMessageStatuses.map((value) => ({ value, label: statusLabel(value) })),
  ]

  const resend = useResendMessage()
  const hide = useHideMessage()

  const from = useMemo(() => {
    if (list.filters.range === 'all') {
      return undefined
    }
    return new Date(Date.now() - Number(list.filters.range) * 86_400_000).toISOString()
  }, [list.filters.range])

  const query = useMessageHistoryPage({
    device_id: list.filters.device_id || undefined,
    status: list.filters.status || undefined,
    direction: list.filters.direction || undefined,
    q: list.query || undefined,
    from,
    page: list.page,
    per_page: perPage,
  })

  const rows = query.data?.data.messages ?? []
  const meta = query.data?.meta
  const loading = query.isLoading
  const hasActiveFilter =
    list.query.length > 0 ||
    list.filters.device_id !== '' ||
    list.filters.status !== '' ||
    list.filters.direction !== '' ||
    list.filters.range !== defaultRange
  const showEmpty = query.isSuccess && rows.length === 0
  const mobile = useMobileRows({
    items: rows,
    page: list.page,
    meta,
    itemKey: (message) => message.id,
  })

  useEffect(() => {
    if (query.isError) {
      toast.push({
        title: 'Gagal memuat',
        message: errorMessage(query.error),
        tone: 'error',
      })
    }
  }, [query.isError, query.error, toast])

  function onResend(message: Message) {
    resend.mutate(message.id, {
      onSuccess: () =>
        toast.push({ title: 'Berhasil', message: 'Pesan dikirim ulang.', tone: 'success' }),
      onError: (err) =>
        toast.push({ title: 'Gagal mengirim ulang', message: errorMessage(err), tone: 'error' }),
    })
  }

  function runHide() {
    if (!pendingHide) {
      return
    }
    const id = pendingHide.id
    hide.mutate(id, {
      onSuccess: () => {
        setPendingHide(null)
        toast.push({
          title: 'Berhasil',
          message: 'Pesan disembunyikan dari riwayat.',
          tone: 'success',
        })
      },
      onError: (err) =>
        toast.push({
          title: 'Gagal menyembunyikan pesan',
          message: errorMessage(err),
          tone: 'error',
        }),
    })
  }

  const menuProps = {
    onDetail: (message: Message) => setDetailId(message.id),
    onResend,
    onHide: setPendingHide,
  }

  const emptyContent = showEmpty ? (
    <ListEmptyState
      icon={MessageSquare}
      entity="pesan"
      hasFilter={hasActiveFilter}
      onReset={list.clearFilters}
      description="Pesan yang masuk dan keluar akan tercatat di sini."
      action={
        <NewMessageButton
          devices={devices.data?.devices ?? []}
          onOpenChat={(conversation) =>
            navigate('/messages', {
              state: { conversationId: conversation.id, deviceId: conversation.device_id },
            })
          }
          onSent={(conversationId, deviceId) =>
            navigate('/messages', { state: { conversationId, deviceId } })
          }
          onError={(message) =>
            toast.push({ title: 'Gagal mengirim', message, tone: 'error' })
          }
        />
      }
    />
  ) : null

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-6">
      <PageHeader
        title="Riwayat Pesan"
        search={
          <SearchInput
            label="Cari pesan"
            value={list.queryInput}
            onChange={(event) => list.setQueryInput(event.target.value)}
            placeholder="Cari nomor atau isi pesan…"
          />
        }
        filters={
          <>
            <FilterSelect
              label="Filter perangkat"
              className="w-full sm:w-40"
              value={list.filters.device_id}
              onValueChange={(next) => list.setFilter('device_id', next)}
              options={[
                { value: '', label: 'Semua perangkat' },
                ...(devices.data?.devices ?? []).map((device) => ({
                  value: device.id,
                  label: device.name,
                })),
              ]}
            />
            <FilterSelect
              label="Filter status"
              className="w-full sm:w-36"
              value={list.filters.status}
              onValueChange={(next) => list.setFilter('status', next)}
              options={statusOptions}
            />
            <FilterSelect
              label="Filter arah"
              className="w-full sm:w-32"
              value={list.filters.direction}
              onValueChange={(next) => list.setFilter('direction', next)}
              options={directionOptions}
            />
            <FilterSelect
              label="Rentang waktu"
              className="w-full sm:w-40"
              value={list.filters.range}
              onValueChange={(next) => list.setFilter('range', next)}
              options={rangeOptions}
            />
          </>
        }
        actions={
          <NewMessageButton
            devices={devices.data?.devices ?? []}
            onOpenChat={(conversation) =>
              navigate('/messages', {
                state: { conversationId: conversation.id, deviceId: conversation.device_id },
              })
            }
            onSent={(conversationId, deviceId) =>
              navigate('/messages', { state: { conversationId, deviceId } })
            }
            onError={(message) =>
              toast.push({ title: 'Gagal mengirim', message, tone: 'error' })
            }
            className="h-10 shrink-0 self-center"
          />
        }
      />

      <ResponsiveDataList
        items={rows}
        itemKey={(message) => message.id}
        columns={[
          { label: 'Kontak' },
          { label: 'Pesan' },
          { label: 'Status' },
          { label: 'Perangkat' },
          { label: 'Waktu Dibuat', className: 'truncate' },
          { label: 'Waktu Pengiriman', className: 'truncate' },
          { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
        ]}
        gridCols={gridCols}
        skeletonColumns={skeletonColumns}
        loading={loading}
        busy={loading || query.isFetching}
        empty={emptyContent}
        error={
          query.isError ? (
            <ListErrorState onRetry={() => void query.refetch()} />
          ) : undefined
        }
        footer={
          <Pagination
            meta={meta}
            page={list.page}
            loading={loading || query.isFetching}
            onChange={list.setPage}
            className="shrink-0"
          />
        }
        mobile={{
          items: mobile.items,
          hasMore: mobile.hasMore,
          loadingMore: query.isFetching,
          onLoadMore: () => list.setPage((page) => page + 1),
        }}
        ariaLabel="Daftar riwayat pesan"
        renderRow={(message) => {
          const previewText = preview(message)
          return (
            <>
              <span className="truncate font-medium text-neutral-900" role="cell">
                {message.to || 'Kontak'}
              </span>
              <span
                className={`truncate ${previewText.danger ? 'text-danger' : 'text-neutral-600'}`}
                role="cell"
                title={previewText.text}
              >
                {previewText.text}
              </span>
              <span role="cell">
                <StatusBadge tone={statusTone(message.status)}>
                  {statusLabel(message.status)}
                </StatusBadge>
              </span>
              <span className="truncate text-neutral-600" role="cell" title={message.device_name ?? undefined}>
                {message.device_name ?? '—'}
              </span>
              <span
                className="truncate text-neutral-600"
                role="cell"
                title={message.created_at ? formatDateTime(message.created_at) : undefined}
              >
                {formatDateTime(message.created_at)}
              </span>
              <span
                className="truncate text-neutral-600"
                role="cell"
                title={message.sent_at ? formatDateTime(message.sent_at) : undefined}
              >
                {message.sent_at ? formatDateTime(message.sent_at) : '—'}
              </span>
              <span className="flex justify-end" role="cell">
                <MessageActionsMenu message={message} {...menuProps} />
              </span>
            </>
          )
        }}
        renderCard={(message) => {
          const previewText = preview(message)
          return (
            <>
              <div className="flex items-start justify-between gap-3">
                <ListRowButton
                  onClick={() => setDetailId(message.id)}
                  className="min-w-0 flex-1 rounded-md p-0 hover:bg-transparent"
                >
                  <p className="truncate font-semibold text-neutral-900">
                    {message.to || 'Kontak'}
                  </p>
                  <p
                    className={`mt-0.5 truncate text-[0.8125rem] ${
                      previewText.danger ? 'text-danger' : 'text-neutral-600'
                    }`}
                  >
                    {previewText.text}
                  </p>
                  <p className="mt-0.5 text-xs text-neutral-400">
                    {message.device_name ?? '—'}
                  </p>
                </ListRowButton>
                <div className="flex shrink-0 items-center gap-2">
                  <StatusBadge tone={statusTone(message.status)}>
                    {statusLabel(message.status)}
                  </StatusBadge>
                  <MessageActionsMenu message={message} {...menuProps} />
                </div>
              </div>
              <div className="space-y-1 text-[0.8125rem]">
                <div className="flex items-center justify-between gap-3">
                  <span className="text-xs font-medium uppercase tracking-wide text-neutral-400">
                    Job dibuat
                  </span>
                  <span className="text-neutral-700">{formatDateTime(message.created_at)}</span>
                </div>
                <div className="flex items-center justify-between gap-3">
                  <span className="text-xs font-medium uppercase tracking-wide text-neutral-400">
                    Pengiriman
                  </span>
                  <span className="text-neutral-700">
                    {message.sent_at ? formatDateTime(message.sent_at) : '—'}
                  </span>
                </div>
              </div>
            </>
          )
        }}
      />

      <MessageDetailDialog messageId={detailId} onClose={() => setDetailId(null)} />
      <ConfirmActionDialog
        open={pendingHide !== null}
        title="Hapus dari riwayat?"
        description="Pesan akan disembunyikan dari riwayat. Data tetap tersimpan untuk audit."
        confirmLabel="Hapus"
        destructive
        loading={hide.isPending}
        onConfirm={runHide}
        onClose={() => setPendingHide(null)}
      />
    </section>
  )
}
