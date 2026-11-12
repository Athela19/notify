import { ChevronDown } from 'lucide-react'
import { useMemo, useState } from 'react'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import PageLoader from '../components/PageLoader.tsx'
import { useDevices } from '../hooks/useDevices.ts'
import { useMessage, useMessages, useResendMessage, useSendMessage } from '../hooks/useMessages.ts'
import { cn } from '../lib/cn.ts'
import { errorMessage } from '../lib/errors.ts'
import { formatDateTime } from '../lib/format.ts'
import type { MessageStatus } from '../types/message.ts'

const selectClass = cn(
  'h-9 w-full cursor-pointer appearance-none truncate rounded-md border border-neutral-200 bg-white py-2 pl-3 pr-9 text-sm text-neutral-900 transition duration-hover',
  'hover:border-neutral-300 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100',
)

const statusLabel: Record<MessageStatus, string> = {
  queued: 'Antrian',
  processing: 'Diproses',
  sent: 'Terkirim',
  delivered: 'Diterima',
  read: 'Dibaca',
  failed: 'Gagal',
  cancelled: 'Dibatalkan',
  received: 'Diterima',
}

function tone(status: MessageStatus): 'neutral' | 'success' | 'warning' | 'error' | 'info' {
  switch (status) {
    case 'sent':
    case 'delivered':
    case 'read':
    case 'received':
      return 'success'
    case 'failed':
      return 'error'
    case 'queued':
    case 'processing':
      return 'info'
    default:
      return 'neutral'
  }
}

export default function Messages() {
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState('')
  const [direction, setDirection] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const [to, setTo] = useState('')
  const [text, setText] = useState('')
  const [feedback, setFeedback] = useState<{ title: string; message: string; tone: 'success' | 'error' } | null>(
    null,
  )

  const devices = useDevices({ per_page: 50, page: 1 })
  const list = useMessages({
    device_id: deviceId || undefined,
    status: status || undefined,
    direction: direction || undefined,
    limit: 30,
  })
  const detail = useMessage(selected)
  const send = useSendMessage()
  const resend = useResendMessage()

  const deviceOptions = useMemo(() => devices.data?.devices ?? [], [devices.data])
  const messages = list.data?.data.messages ?? []

  const onSend = () => {
    if (!deviceId || !to.trim() || !text.trim()) {
      setFeedback({ title: 'Lengkapi data', message: 'Device, nomor, dan pesan wajib diisi.', tone: 'error' })
      return
    }
    send.mutate(
      { device_id: deviceId, to: to.trim(), text: text.trim() },
      {
        onSuccess: () => {
          setText('')
          setFeedback({ title: 'Berhasil', message: 'Pesan masuk antrean pengiriman.', tone: 'success' })
        },
        onError: (err) => setFeedback({ title: 'Gagal mengirim', message: errorMessage(err), tone: 'error' }),
      },
    )
  }

  if (devices.isLoading || list.isLoading) {
    return <PageLoader label="Memuat pesan…" />
  }

  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <div>
        <h1 className="text-xl font-semibold text-neutral-900">Messages</h1>
        <p className="mt-1 text-sm text-neutral-500">Kirim pesan teks dan pantau status pengiriman.</p>
      </div>

      <Card className="p-4">
        <div className="grid gap-3 md:grid-cols-[1fr_1fr_1.4fr_auto]">
          <select
            value={deviceId}
            onChange={(e) => setDeviceId(e.target.value)}
            className="h-10 rounded-md border border-neutral-200 bg-white px-3 text-sm"
          >
            <option value="">Pilih device</option>
            {deviceOptions.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name} ({d.status})
              </option>
            ))}
          </select>
          <input
            value={to}
            onChange={(e) => setTo(e.target.value)}
            placeholder="Nomor tujuan (08… / 62…)"
            className="h-10 rounded-md border border-neutral-200 px-3 text-sm"
          />
          <input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="Isi pesan"
            className="h-10 rounded-md border border-neutral-200 px-3 text-sm"
          />
          <Button onClick={onSend} loading={send.isPending}>
            Kirim
          </Button>
        </div>
      </Card>

      <div className="flex flex-wrap gap-2">
        <label className="relative w-40">
          <span className="sr-only">Filter arah</span>
          <select value={direction} onChange={(e) => setDirection(e.target.value)} className={selectClass}>
            <option value="">Semua arah</option>
            <option value="outbound">Keluar</option>
            <option value="inbound">Masuk</option>
          </select>
          <ChevronDown
            className="pointer-events-none absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
            strokeWidth={1.75}
            aria-hidden="true"
          />
        </label>
        <label className="relative w-44">
          <span className="sr-only">Filter status</span>
          <select value={status} onChange={(e) => setStatus(e.target.value)} className={selectClass}>
            <option value="">Semua status</option>
            {(Object.keys(statusLabel) as MessageStatus[]).map((s) => (
              <option key={s} value={s}>
                {statusLabel[s]}
              </option>
            ))}
          </select>
          <ChevronDown
            className="pointer-events-none absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
            strokeWidth={1.75}
            aria-hidden="true"
          />
        </label>
      </div>

      <div className="grid gap-4 lg:grid-cols-[1.4fr_1fr]">
        <Card className="overflow-hidden">
          <div className="divide-y divide-neutral-100">
            {messages.length === 0 && (
              <p className="p-6 text-sm text-neutral-500">Belum ada pesan.</p>
            )}
            {messages.map((m) => (
              <button
                key={m.id}
                type="button"
                onClick={() => setSelected(m.id)}
                className={`flex w-full items-start justify-between gap-3 px-4 py-3 text-left hover:bg-neutral-50 ${
                  selected === m.id ? 'bg-neutral-50' : ''
                }`}
              >
                <div className="min-w-0">
                  <p className="truncate text-sm text-neutral-900">
                    {(m.content?.text || m.content?.note || '—').toString()}
                  </p>
                  <p className="mt-1 text-xs text-neutral-500">
                    {m.direction === 'outbound' ? 'Keluar' : 'Masuk'} · {formatDateTime(m.created_at)}
                  </p>
                </div>
                <Badge tone={tone(m.status)}>{statusLabel[m.status] ?? m.status}</Badge>
              </button>
            ))}
          </div>
        </Card>

        <Card className="p-4">
          {!selected && <p className="text-sm text-neutral-500">Pilih pesan untuk melihat detail.</p>}
          {selected && detail.isLoading && <p className="text-sm text-neutral-500">Memuat detail…</p>}
          {selected && detail.data && (
            <div className="space-y-4">
              <div>
                <p className="text-sm font-medium text-neutral-900">
                  {detail.data.message.content?.text || detail.data.message.content?.note || '—'}
                </p>
                <p className="mt-1 text-xs text-neutral-500">
                  Status: {statusLabel[detail.data.message.status]}
                </p>
                {detail.data.message.failure_reason && (
                  <p className="mt-2 text-sm text-danger">{detail.data.message.failure_reason}</p>
                )}
              </div>
              <div>
                <p className="mb-2 text-xs font-medium uppercase tracking-wide text-neutral-500">Timeline</p>
                <ul className="space-y-2">
                  {(detail.data.status_events ?? []).map((e) => (
                    <li key={e.id} className="text-sm text-neutral-700">
                      {statusLabel[e.status as MessageStatus] ?? e.status}
                      <span className="ml-2 text-xs text-neutral-400">{formatDateTime(e.occurred_at)}</span>
                    </li>
                  ))}
                </ul>
              </div>
              {detail.data.message.status === 'failed' && (
                <Button
                  variant="outline"
                  loading={resend.isPending}
                  onClick={() =>
                    resend.mutate(detail.data!.message.id, {
                      onSuccess: () =>
                        setFeedback({
                          title: 'Berhasil',
                          message: 'Pesan dijadwalkan ulang.',
                          tone: 'success',
                        }),
                      onError: (err) =>
                        setFeedback({ title: 'Gagal', message: errorMessage(err), tone: 'error' }),
                    })
                  }
                >
                  Kirim ulang
                </Button>
              )}
            </div>
          )}
        </Card>
      </div>

      {feedback && (
        <FeedbackDialog
          open
          title={feedback.title}
          message={feedback.message}
          tone={feedback.tone}
          onClose={() => setFeedback(null)}
        />
      )}
    </div>
  )
}
