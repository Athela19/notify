import { MessageSquare } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import ConfirmActionDialog from '../components/devices/ConfirmActionDialog.tsx'
import MessageActionsMenu from '../components/messages/MessageActionsMenu.tsx'
import MessageDetailDialog from '../components/messages/MessageDetailDialog.tsx'
import NewMessageButton from '../components/messages/NewMessageButton.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import DataList, {
  DataListCard,
  DataListHeader,
  DataListRow,
} from '../components/ui/DataList.tsx'
import { ListCardsSkeleton, ListRowsSkeleton } from '../components/ui/DataListSkeleton.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pagination from '../components/ui/Pagination.tsx'
import SearchFilterBar from '../components/ui/SearchFilterBar.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import {
  useHideMessage,
  useMessageHistoryPage,
  useResendMessage,
} from '../hooks/useMessages.ts'
import { useDevices } from '../hooks/useDevices.ts'
import { useFormatDateTime } from '../hooks/useMe.ts'
import { errorMessage } from '../lib/errors.ts'
import {
  messagePreview,
  statusLabel,
  statusTone,
} from '../lib/messageStatus.ts'
import type { Message } from '../types/message.ts'

const statusOptions = [
  { value: '', label: 'Semua status' },
  { value: 'queued', label: 'Antre' },
  { value: 'processing', label: 'Diproses' },
  { value: 'sent', label: 'Terkirim' },
  { value: 'delivered', label: 'Diterima' },
  { value: 'read', label: 'Dibaca' },
  { value: 'failed', label: 'Gagal' },
  { value: 'received', label: 'Masuk' },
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

const perPage = 10

const gridCols =
  'grid grid-cols-[minmax(0,0.85fr)_minmax(0,1.5fr)_minmax(0,0.62fr)_minmax(0,0.75fr)_minmax(0,0.95fr)_minmax(0,0.95fr)_minmax(0,3.5rem)] gap-3'

const skeletonColumns = [
  'h-4 w-24',
  'h-4 w-40',
  'h-5 w-16 rounded-full',
  'h-3 w-16',
  'h-4 w-24',
  'h-4 w-24',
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
  const [qInput, setQInput] = useState('')
  const [q, setQ] = useState('')
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState('')
  const [direction, setDirection] = useState('')
  const [range, setRange] = useState('30')
  const [page, setPage] = useState(1)
  const [mobileRows, setMobileRows] = useState<Message[]>([])
  const sentinelRef = useRef<HTMLDivElement>(null)
  const devices = useDevices({ per_page: 50, page: 1 })

  const resend = useResendMessage()
  const hide = useHideMessage()

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQ(qInput.trim())
      setPage(1)
      setMobileRows([])
    }, 300)
    return () => window.clearTimeout(timer)
  }, [qInput])

  const from = useMemo(() => {
    if (range === 'all') {
      return undefined
    }
    return new Date(Date.now() - Number(range) * 86_400_000).toISOString()
  }, [range])

  const query = useMessageHistoryPage({
    device_id: deviceId || undefined,
    status: status || undefined,
    direction: direction || undefined,
    q: q || undefined,
    from,
    page,
    per_page: perPage,
  })

  const rows = query.data?.data.messages ?? []
  const meta = query.data?.meta
  const loading = query.isLoading
  const hasActiveFilter = q.length > 0 || deviceId !== '' || status !== '' || direction !== ''
  const showEmpty = query.isSuccess && rows.length === 0
  const hasMore = Boolean(meta && meta.page < meta.total_pages)

  useEffect(() => {
    if (!query.data) return
    const dataPage = query.data.meta?.page ?? 1
    if (dataPage !== page) return
    const pageMessages = query.data.data.messages
    if (page === 1) {
      setMobileRows(pageMessages)
      return
    }
    setMobileRows((prev) => {
      const seen = new Set(prev.map((item) => item.id))
      const next = [...prev]
      for (const message of pageMessages) {
        if (!seen.has(message.id)) next.push(message)
      }
      return next
    })
  }, [query.data, page])

  useEffect(() => {
    if (!hasMore) return
    const el = sentinelRef.current
    if (!el) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && !query.isFetching) {
          setPage((current) => current + 1)
        }
      },
      { rootMargin: '150px', threshold: 0 },
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [hasMore, query.isFetching])

  useEffect(() => {
    if (query.isError) {
      toast.push({
        title: 'Gagal memuat',
        message: errorMessage(query.error),
        tone: 'error',
      })
    }
  }, [query.isError, query.error, toast])

  function resetFilter<T>(setter: (value: T) => void) {
    return (next: T) => {
      setter(next)
      setPage(1)
      setMobileRows([])
    }
  }

  function clearFilters() {
    setQInput('')
    setQ('')
    setDeviceId('')
    setStatus('')
    setDirection('')
    setRange('30')
    setPage(1)
    setMobileRows([])
  }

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
        setMobileRows((prev) => prev.filter((item) => item.id !== id))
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

  const emptyContent = hasActiveFilter ? (
    <EmptyState
      icon={MessageSquare}
      title="Tidak ada pesan yang cocok"
      description="Ubah kata kunci atau filter, lalu coba lagi."
      action={
        <Button size="sm" variant="outline" onClick={clearFilters}>
          Reset filter
        </Button>
      }
      className="h-full"
    />
  ) : (
    <EmptyState
      icon={MessageSquare}
      title="Belum ada pesan"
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
      className="h-full"
    />
  )

  const pagination = (
    <Pagination
      meta={meta}
      page={page}
      loading={loading || query.isFetching}
      onChange={setPage}
      label="pesan"
      className="shrink-0"
    />
  )

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-4">
      <PageHeader
        title="Riwayat Pesan"
        toolbar={
          <SearchFilterBar
            search={
              <SearchInput
                label="Cari pesan"
                value={qInput}
                onChange={(event) => setQInput(event.target.value)}
                placeholder="Cari nomor atau isi pesan…"
              />
            }
            filters={
              <>
                <FilterSelect
                  label="Filter perangkat"
                  className="w-full sm:w-40"
                  value={deviceId}
                  onValueChange={resetFilter(setDeviceId)}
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
                  value={status}
                  onValueChange={resetFilter(setStatus)}
                  options={statusOptions}
                />
                <FilterSelect
                  label="Filter arah"
                  className="w-full sm:w-32"
                  value={direction}
                  onValueChange={resetFilter(setDirection)}
                  options={directionOptions}
                />
                <FilterSelect
                  label="Rentang waktu"
                  className="w-full sm:w-40"
                  value={range}
                  onValueChange={resetFilter(setRange)}
                  options={rangeOptions}
                />
              </>
            }
          />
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

      <DataList
        className="hidden md:flex"
        header={
          <DataListHeader
            gridCols={gridCols}
            columns={[
              { label: 'Kontak' },
              { label: 'Pesan' },
              { label: 'Status' },
              { label: 'Perangkat' },
              { label: 'Waktu Dibuat', className: 'truncate' },
              { label: 'Waktu Pengiriman', className: 'truncate' },
              { label: <span className="sr-only">Aksi</span>, className: 'text-center' },
            ]}
          />
        }
        footer={pagination}
        busy={loading || query.isFetching}
        role="rowgroup"
        ariaLabel="Daftar riwayat pesan"
      >
        {loading && <ListRowsSkeleton gridCols={gridCols} columns={skeletonColumns} />}
        {showEmpty && emptyContent}
        {!loading &&
          !showEmpty &&
          rows.map((message) => {
            const previewText = preview(message)
            return (
              <DataListRow
                key={message.id}
                gridCols={gridCols}
                onClick={() => setDetailId(message.id)}
              >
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
                  <Badge tone={statusTone(message.status)}>{statusLabel(message.status)}</Badge>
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
                <span role="cell" className="flex items-center justify-center">
                  <MessageActionsMenu message={message} {...menuProps} />
                </span>
              </DataListRow>
            )
          })}
      </DataList>

      <div className="flex min-h-0 flex-1 flex-col space-y-3 overflow-y-auto md:hidden">
        {loading && mobileRows.length === 0 && <ListCardsSkeleton />}
        {showEmpty && emptyContent}
        {!loading &&
          mobileRows.map((message) => {
            const previewText = preview(message)
            return (
              <DataListCard key={message.id}>
                <div className="flex items-start justify-between gap-3">
                  <button
                    type="button"
                    onClick={() => setDetailId(message.id)}
                    className="min-w-0 flex-1 text-left focus-visible:outline-none"
                  >
                    <p className="truncate font-semibold text-neutral-900">
                      {message.to || 'Kontak'}
                    </p>
                    <p
                      className={`mt-0.5 truncate text-[13px] ${
                        previewText.danger ? 'text-danger' : 'text-neutral-600'
                      }`}
                    >
                      {previewText.text}
                    </p>
                    <p className="mt-0.5 text-[11px] text-neutral-400">
                      {message.device_name ?? '—'}
                    </p>
                  </button>
                  <div className="flex shrink-0 items-center gap-2">
                    <Badge tone={statusTone(message.status)}>{statusLabel(message.status)}</Badge>
                    <MessageActionsMenu message={message} {...menuProps} />
                  </div>
                </div>
                <div className="space-y-1 text-[13px]">
                  <div className="flex items-center justify-between gap-3">
                    <span className="text-[11px] font-medium uppercase tracking-wide text-neutral-400">
                      Job dibuat
                    </span>
                    <span className="text-neutral-700">{formatDateTime(message.created_at)}</span>
                  </div>
                  <div className="flex items-center justify-between gap-3">
                    <span className="text-[11px] font-medium uppercase tracking-wide text-neutral-400">
                      Pengiriman
                    </span>
                    <span className="text-neutral-700">
                      {message.sent_at ? formatDateTime(message.sent_at) : '—'}
                    </span>
                  </div>
                </div>
              </DataListCard>
            )
          })}
        {hasMore && (
          <div
            ref={sentinelRef}
            className="flex items-center justify-center py-2 text-[12px] text-neutral-400"
          >
            {query.isFetching ? 'Memuat…' : ''}
          </div>
        )}
      </div>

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
