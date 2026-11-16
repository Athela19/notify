import { MessageSquare } from 'lucide-react'
import { useMessageHistoryPage } from '../../hooks/useMessages.ts'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import { errorMessage } from '../../lib/errors.ts'
import { messagePreview, statusLabel, statusTone, typeLabel } from '../../lib/messageStatus.ts'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import DataList from '../ui/DataList.tsx'
import EmptyState from '../ui/EmptyState.tsx'
import ListRowButton from '../ui/ListRowButton.tsx'
import Pagination from '../ui/Pagination.tsx'
import Skeleton from '../ui/Skeleton.tsx'

export type MessageHistoryFilters = {
  q: string
  deviceId: string
  status: string
  direction: string
  from?: string
}

type Props = {
  filters: MessageHistoryFilters
  page: number
  onPageChange: (page: number) => void
  onOpenMessage: (id: string) => void
}

const PER_PAGE = 20

export default function MessageHistory({
  filters,
  page,
  onPageChange,
  onOpenMessage,
}: Props) {
  const formatDateTime = useFormatDateTime()
  const query = useMessageHistoryPage({
    device_id: filters.deviceId || undefined,
    status: filters.status || undefined,
    direction: filters.direction || undefined,
    q: filters.q || undefined,
    from: filters.from,
    page,
    per_page: PER_PAGE,
  })

  const messages = query.data?.data.messages ?? []
  const meta = query.data?.meta
  const loading = query.isLoading

  return (
    <DataList
      footer={
        <Pagination
          meta={meta}
          page={page}
          loading={query.isFetching}
          onChange={onPageChange}
          label="pesan"
          className="shrink-0"
        />
      }
      bodyClassName="[scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]"
      busy={query.isFetching}
    >
      {loading && (
        <div className="space-y-4 p-4">
          {Array.from({ length: 6 }).map((_, index) => (
            <div key={index} className="flex items-center gap-3">
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-40" />
                <Skeleton className="h-3 w-2/3" />
              </div>
              <Skeleton className="h-4 w-24" />
            </div>
          ))}
        </div>
      )}

      {query.isError && (
        <div className="flex flex-col items-center justify-center gap-3 p-8 text-center">
          <p className="text-sm text-danger">{errorMessage(query.error)}</p>
          <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
            Coba lagi
          </Button>
        </div>
      )}

      {!loading && !query.isError && messages.length === 0 && (
        <EmptyState
          icon={MessageSquare}
          title="Belum ada pesan"
          description="Ubah filter atau kirim pesan untuk melihat riwayat di sini."
          className="p-8"
        />
      )}

      {messages.map((message) => (
        <ListRowButton
          key={message.id}
          onClick={() => onOpenMessage(message.id)}
          className="flex items-start gap-3 border-b border-neutral-100 px-4 py-3 hover:bg-neutral-50"
        >
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <span className="truncate text-sm font-medium text-neutral-900">
                {message.to || 'Kontak'}
              </span>
              <Badge tone={statusTone(message.status)}>{statusLabel(message.status)}</Badge>
              <span className="text-[11px] text-neutral-400">
                {message.direction === 'outbound' ? 'Keluar' : 'Masuk'} · {typeLabel(message.type)}
              </span>
            </div>
            <p className="mt-1 truncate text-[13px] text-neutral-600">{messagePreview(message)}</p>
            {message.failure_reason && (
              <p className="mt-1 truncate text-[12px] text-danger">{message.failure_reason}</p>
            )}
          </div>
          <div className="shrink-0 text-right text-[11px] text-neutral-400">
            <div>{formatDateTime(message.created_at)}</div>
            <div className="max-w-[140px] truncate">{message.device_name ?? ''}</div>
          </div>
        </ListRowButton>
      ))}
    </DataList>
  )
}
