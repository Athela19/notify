import { useEffect, useState } from 'react'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import DataTable from '../ui/DataTable.tsx'
import Dialog from '../ui/Dialog.tsx'
import FilterSelect from '../ui/FilterSelect.tsx'
import Pagination from '../ui/Pagination.tsx'
import SearchInput from '../ui/SearchInput.tsx'
import { useBroadcastRecipients } from '../../hooks/useBroadcasts.ts'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import type { Broadcast, BroadcastStatus, RecipientStatus } from '../../types/broadcast.ts'

const statusLabel: Record<BroadcastStatus, string> = {
  draft: 'Draft',
  queued: 'Antrian',
  running: 'Berjalan',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
  failed: 'Gagal',
}

const recipientLabel: Record<RecipientStatus, string> = {
  pending: 'Pending',
  queued: 'Antrian',
  sent: 'Terkirim',
  failed: 'Gagal',
  skipped: 'Dilewati',
}

const recipientOptions: Array<{ value: '' | RecipientStatus; label: string }> = [
  { value: '', label: 'Semua status' },
  { value: 'pending', label: recipientLabel.pending },
  { value: 'queued', label: recipientLabel.queued },
  { value: 'sent', label: recipientLabel.sent },
  { value: 'failed', label: recipientLabel.failed },
  { value: 'skipped', label: recipientLabel.skipped },
]

const RECIPIENTS_PER_PAGE = 50

function tone(status: BroadcastStatus | RecipientStatus): 'neutral' | 'success' | 'warning' | 'error' | 'info' {
  switch (status) {
    case 'completed':
    case 'sent':
      return 'success'
    case 'failed':
      return 'error'
    case 'cancelled':
    case 'skipped':
      return 'warning'
    case 'queued':
    case 'running':
    case 'pending':
      return 'info'
    default:
      return 'neutral'
  }
}

type Props = {
  open: boolean
  broadcast: Broadcast | null
  loadingCancel?: boolean
  onClose: () => void
  onCancel: () => void
}

export default function BroadcastDetailDialog({
  open,
  broadcast,
  loadingCancel,
  onClose,
  onCancel,
}: Props) {
  const formatDateTime = useFormatDateTime()
  const [status, setStatus] = useState<'' | RecipientStatus>('')
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)

  const active = broadcast?.status === 'queued' || broadcast?.status === 'running'
  const recipients = useBroadcastRecipients(broadcast?.id ?? null, active, {
    page,
    per_page: RECIPIENTS_PER_PAGE,
    status: status || undefined,
    q: query || undefined,
  })

  useEffect(() => {
    setStatus('')
    setQueryInput('')
    setQuery('')
    setPage(1)
  }, [broadcast?.id])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(queryInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [queryInput])

  if (!broadcast) {
    return null
  }

  const done = broadcast.sent + broadcast.failed + broadcast.skipped
  const pct = broadcast.total > 0 ? Math.min(100, Math.round((done / broadcast.total) * 100)) : 0
  const canCancel = broadcast.status === 'queued' || broadcast.status === 'running'

  const rows = recipients.data?.data.recipients ?? []
  const meta = recipients.data?.meta
  const total = meta?.total ?? 0
  const perPage = meta?.per_page ?? RECIPIENTS_PER_PAGE
  const currentPage = meta?.page ?? page
  const from = total === 0 ? 0 : Math.min((currentPage - 1) * perPage + 1, total)
  const to = total === 0 ? 0 : Math.min(currentPage * perPage, total)
  const hasFilter = status !== '' || query !== ''

  function resetFilters() {
    setStatus('')
    setQueryInput('')
    setQuery('')
    setPage(1)
  }

  const empty = hasFilter ? (
    <div className="space-y-1">
      <p>Tidak ada penerima yang cocok dengan filter ini.</p>
      <Button size="sm" variant="ghost" onClick={resetFilters}>
        Reset filter
      </Button>
    </div>
  ) : (
    'Belum ada penerima'
  )

  return (
    <Dialog
      open={open}
      title={broadcast.name || 'Detail broadcast'}
      description={`${broadcast.device_name ?? broadcast.device_id} · ${formatDateTime(broadcast.created_at)}`}
      onClose={onClose}
      className="max-w-3xl"
      header={
        <div className="flex flex-col gap-2 sm:flex-row">
          <div className="min-w-0 flex-1">
            <SearchInput
              label="Cari penerima"
              value={queryInput}
              onChange={(event) => setQueryInput(event.target.value)}
              placeholder="Cari nomor penerima…"
              maxLength={100}
            />
          </div>
          <FilterSelect
            label="Filter status penerima"
            className="w-full sm:w-44"
            value={status}
            onValueChange={(next) => {
              setStatus(next as '' | RecipientStatus)
              setPage(1)
            }}
            options={recipientOptions}
          />
        </div>
      }
    >
      <div className="space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          <Badge tone={tone(broadcast.status)}>{statusLabel[broadcast.status]}</Badge>
          <span className="text-[13px] text-neutral-500">
            {broadcast.sent} terkirim · {broadcast.failed} gagal · {broadcast.skipped} dilewati · {broadcast.queued}{' '}
            antre
          </span>
        </div>

        <div>
          <div className="mb-1 flex justify-between text-[12px] text-neutral-500">
            <span>Progress</span>
            <span>
              {done}/{broadcast.total} ({pct}%)
            </span>
          </div>
          <div className="h-2 overflow-hidden rounded-full bg-neutral-100">
            <div className="h-full rounded-full bg-brand-500 transition-all" style={{ width: `${pct}%` }} />
          </div>
        </div>

        {broadcast.content?.text && (
          <p className="rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2 text-sm text-neutral-700 whitespace-pre-wrap">
            {broadcast.content.text}
          </p>
        )}

        <div className="overflow-hidden rounded-md border border-neutral-200">
          <div className="max-h-64 overflow-y-auto [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]">
            <DataTable
              rows={rows}
              rowKey={(recipient) => recipient.id}
              empty={empty}
              columns={[
                {
                  key: 'phone',
                  header: 'Nomor',
                  cell: (recipient) => (
                    <span className="font-mono text-[13px]">{recipient.phone_number}</span>
                  ),
                },
                {
                  key: 'status',
                  header: 'Status',
                  cell: (recipient) => (
                    <Badge tone={tone(recipient.status)}>{recipientLabel[recipient.status]}</Badge>
                  ),
                },
                {
                  key: 'reason',
                  header: 'Keterangan',
                  className: 'max-w-[16rem] truncate text-[13px] text-neutral-500',
                  cell: (recipient) => (
                    <span title={recipient.failure_reason ?? undefined}>
                      {recipient.failure_reason ?? '—'}
                    </span>
                  ),
                },
              ]}
            />
          </div>
          <div className="flex items-center justify-between gap-3 px-3 py-2 text-[12px] text-neutral-500">
            <span>
              Menampilkan {from}–{to} dari {total} penerima
            </span>
            {recipients.isFetching && <span>Memuat…</span>}
          </div>
        </div>

        <Pagination
          compact
          meta={meta}
          page={page}
          loading={recipients.isFetching}
          onChange={setPage}
          label="penerima"
        />

        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={onClose}>
            Tutup
          </Button>
          {canCancel && (
            <Button variant="outline" loading={loadingCancel} onClick={onCancel}>
              Batalkan sisa
            </Button>
          )}
        </div>
      </div>
    </Dialog>
  )
}
