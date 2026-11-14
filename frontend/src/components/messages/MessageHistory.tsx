import { MessageSquare } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useMessageHistory } from '../../hooks/useMessages.ts'
import { errorMessage } from '../../lib/errors.ts'
import { formatDateTime } from '../../lib/format.ts'
import { messagePreview, statusLabel, statusTone, typeLabel } from '../../lib/messageStatus.ts'
import type { Device } from '../../types/device.ts'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import Select from '../ui/Select.tsx'
import Skeleton from '../ui/Skeleton.tsx'

type Props = {
  devices: Device[]
  onOpenMessage: (id: string) => void
}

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

export default function MessageHistory({ devices, onOpenMessage }: Props) {
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState('')
  const [direction, setDirection] = useState('')
  const [range, setRange] = useState('30')

  const from = useMemo(() => {
    if (range === 'all') {
      return undefined
    }
    return new Date(Date.now() - Number(range) * 86_400_000).toISOString()
  }, [range])

  const query = useMessageHistory({
    device_id: deviceId || undefined,
    status: status || undefined,
    direction: direction || undefined,
    from,
    limit: 50,
  })

  const messages = useMemo(
    () => query.data?.pages.flatMap((page) => page.data.messages) ?? [],
    [query.data],
  )

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border border-neutral-200 bg-white">
      <div className="grid gap-3 border-b border-neutral-200 p-3 sm:grid-cols-2 lg:grid-cols-4">
        <Select
          label="Filter device"
          hideLabel
          value={deviceId}
          onValueChange={setDeviceId}
          options={[
            { value: '', label: 'Semua device' },
            ...devices.map((device) => ({ value: device.id, label: device.name })),
          ]}
        />
        <Select
          label="Filter status"
          hideLabel
          value={status}
          onValueChange={setStatus}
          options={statusOptions}
        />
        <Select
          label="Filter arah"
          hideLabel
          value={direction}
          onValueChange={setDirection}
          options={directionOptions}
        />
        <Select
          label="Rentang waktu"
          hideLabel
          value={range}
          onValueChange={setRange}
          options={rangeOptions}
        />
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]">
        {query.isLoading && (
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

        {!query.isLoading && !query.isError && messages.length === 0 && (
          <div className="p-8 text-center">
            <MessageSquare
              className="mx-auto h-8 w-8 text-neutral-300"
              strokeWidth={1.5}
              aria-hidden="true"
            />
            <p className="mt-3 text-sm font-medium text-neutral-700">Belum ada pesan</p>
            <p className="mt-1 text-[13px] text-neutral-500">
              Ubah filter atau kirim pesan untuk melihat riwayat di sini.
            </p>
          </div>
        )}

        {messages.map((message) => (
          <button
            key={message.id}
            type="button"
            onClick={() => onOpenMessage(message.id)}
            className="flex w-full items-start gap-3 border-b border-neutral-100 px-4 py-3 text-left transition duration-hover hover:bg-neutral-50"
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
          </button>
        ))}

        {query.hasNextPage && (
          <div className="flex justify-center p-4">
            <Button
              variant="outline"
              size="sm"
              loading={query.isFetchingNextPage}
              onClick={() => void query.fetchNextPage()}
            >
              Muat pesan sebelumnya
            </Button>
          </div>
        )}
      </div>
    </div>
  )
}
