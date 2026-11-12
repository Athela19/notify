import { ChevronDown, Loader2, MessageSquare, Search } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import PageLoader from '../components/PageLoader.tsx'
import { useDevices } from '../hooks/useDevices.ts'
import {
  useConvMessages,
  useConversations,
  useMarkRead,
  useReply,
} from '../hooks/useMessages.ts'
import { cn } from '../lib/cn.ts'
import { errorMessage } from '../lib/errors.ts'
import { formatDateTime } from '../lib/format.ts'

const selectClass = cn(
  'h-10 w-full cursor-pointer appearance-none rounded-md border border-neutral-200 bg-white py-2 pl-3 pr-9 text-sm text-neutral-900 transition duration-hover',
  'hover:border-neutral-300 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100',
)

function previewText(raw?: string | null, type?: string, note?: string): string {
  if (raw?.trim()) {
    return raw
  }
  switch (type || note) {
    case 'image':
      return 'Gambar'
    case 'document':
      return 'Dokumen'
    case 'video':
      return 'Video'
    case 'audio':
      return 'Audio'
    case 'location':
      return 'Lokasi'
    case 'sticker':
      return 'Stiker'
    case 'unsupported':
      return 'Pesan tidak didukung'
    default:
      return '—'
  }
}

export default function Messages() {
  const [deviceId, setDeviceId] = useState('')
  const [qInput, setQInput] = useState('')
  const [q, setQ] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [feedback, setFeedback] = useState<{ title: string; message: string; tone: 'success' | 'error' } | null>(
    null,
  )

  useEffect(() => {
    const timer = window.setTimeout(() => setQ(qInput.trim()), 250)
    return () => window.clearTimeout(timer)
  }, [qInput])

  const devices = useDevices({ per_page: 50, page: 1 })
  const convs = useConversations({
    device_id: deviceId || undefined,
    q: q || undefined,
    limit: 40,
  })
  const thread = useConvMessages(selected)
  const reply = useReply()
  const markRead = useMarkRead()

  const conversations = convs.data?.data.conversations ?? []
  const active = conversations.find((c) => c.id === selected) ?? null
  const connected = active?.device_status === 'connected'
  const messages = useMemo(() => {
    const rows = thread.data?.data.messages ?? []
    return [...rows].reverse()
  }, [thread.data])

  useEffect(() => {
    if (!selected) {
      return
    }
    markRead.mutate(selected)
  }, [selected])

  const onReply = () => {
    if (!selected || !draft.trim()) {
      return
    }
    reply.mutate(
      { id: selected, text: draft.trim() },
      {
        onSuccess: () => setDraft(''),
        onError: (err) =>
          setFeedback({ title: 'Gagal mengirim', message: errorMessage(err), tone: 'error' }),
      },
    )
  }

  if (devices.isLoading) {
    return <PageLoader label="Memuat messages…" />
  }

  return (
    <section className="flex h-[calc(100vh-7rem)] flex-col gap-6">
      <header className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <h1 className="shrink-0 text-[28px] font-bold leading-9 text-neutral-900">Messages</h1>

        <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center lg:max-w-3xl lg:justify-end">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <label className="relative block min-w-0 flex-1">
              <span className="sr-only">Cari percakapan</span>
              <Search
                className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-400"
                strokeWidth={1.75}
                aria-hidden="true"
              />
              <input
                type="search"
                value={qInput}
                onChange={(e) => setQInput(e.target.value)}
                placeholder="Cari nomor atau nama…"
                className="h-10 w-full rounded-md border border-neutral-200 bg-white py-2 pl-9 pr-3 text-sm text-neutral-900 placeholder:text-neutral-400 transition duration-hover focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100"
              />
            </label>

            <label className="relative block w-full shrink-0 sm:w-48">
              <span className="sr-only">Filter device</span>
              <select
                value={deviceId}
                onChange={(e) => {
                  setDeviceId(e.target.value)
                  setSelected(null)
                }}
                className={cn(selectClass, 'text-center')}
              >
                <option value="">Semua device</option>
                {(devices.data?.devices ?? []).map((d) => (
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
          </div>
        </div>
      </header>

      {convs.isLoading ? (
        <PageLoader label="Memuat percakapan…" />
      ) : (
        <div className="flex min-h-0 flex-1 overflow-hidden rounded-lg border border-neutral-200 bg-white">
          <aside className="flex w-full max-w-sm flex-col border-r border-neutral-200">
            <div className="min-h-0 flex-1 overflow-y-auto">
              {conversations.length === 0 && (
                <div className="p-8 text-center">
                  <MessageSquare
                    className="mx-auto h-8 w-8 text-neutral-300"
                    strokeWidth={1.5}
                    aria-hidden="true"
                  />
                  <p className="mt-3 text-sm font-medium text-neutral-700">Belum ada percakapan</p>
                  <p className="mt-1 text-[13px] text-neutral-500">
                    Kirim broadcast atau terima pesan masuk untuk memulai chat.
                  </p>
                </div>
              )}
              {conversations.map((c) => (
                <button
                  key={c.id}
                  type="button"
                  onClick={() => setSelected(c.id)}
                  className={cn(
                    'flex w-full flex-col gap-1 border-b border-neutral-100 px-4 py-3 text-left transition duration-hover hover:bg-neutral-50',
                    selected === c.id && 'bg-neutral-50',
                  )}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="truncate text-sm font-medium text-neutral-900">
                      {c.contact_name || c.contact_phone || c.contact_jid || 'Kontak'}
                    </span>
                    {c.unread_count > 0 && <Badge tone="info">{c.unread_count}</Badge>}
                  </div>
                  <p className="truncate text-[13px] text-neutral-500">{previewText(c.preview)}</p>
                  <div className="flex items-center justify-between gap-2 text-[11px] text-neutral-400">
                    <span className="truncate">{c.device_name}</span>
                    <span className="shrink-0">
                      {c.last_message_at ? formatDateTime(c.last_message_at) : ''}
                    </span>
                  </div>
                </button>
              ))}
            </div>
          </aside>

          <section className="flex min-w-0 flex-1 flex-col">
            {!selected && (
              <div className="flex flex-1 flex-col items-center justify-center p-8 text-center">
                <MessageSquare className="h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
                <p className="mt-3 text-sm font-medium text-neutral-700">Pilih percakapan</p>
                <p className="mt-1 text-[13px] text-neutral-500">
                  Pilih kontak di sebelah kiri untuk melihat pesan.
                </p>
              </div>
            )}

            {selected && (
              <>
                <header className="flex items-center justify-between gap-3 border-b border-neutral-200 px-4 py-3">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-semibold text-neutral-900">
                      {active?.contact_name || active?.contact_phone || 'Percakapan'}
                    </p>
                    <p className="truncate text-[13px] text-neutral-500">
                      {active?.device_name}
                      {active?.contact_phone ? ` · ${active.contact_phone}` : ''}
                    </p>
                  </div>
                  {active?.device_status && (
                    <Badge tone={active.device_status === 'connected' ? 'success' : 'warning'}>
                      {active.device_status === 'connected' ? 'Terhubung' : 'Tidak terhubung'}
                    </Badge>
                  )}
                </header>

                {!connected && (
                  <div className="border-b border-neutral-200 bg-neutral-50 px-4 py-2 text-[13px] text-neutral-600">
                    Device belum terhubung. Composer dinonaktifkan sampai status terhubung.
                  </div>
                )}

                <div className="min-h-0 flex-1 space-y-3 overflow-y-auto bg-white px-4 py-4">
                  {thread.isLoading && (
                    <div className="flex h-full min-h-[160px] items-center justify-center">
                      <Loader2 className="h-6 w-6 animate-spin text-brand-500" aria-hidden="true" />
                      <span className="sr-only">Memuat pesan…</span>
                    </div>
                  )}
                  {!thread.isLoading && messages.length === 0 && (
                    <Card className="border-dashed p-6 text-center shadow-none">
                      <p className="text-sm text-neutral-500">Belum ada pesan di percakapan ini.</p>
                    </Card>
                  )}
                  {messages.map((m) => {
                    const body = previewText(m.content?.text, m.type, m.content?.note)
                    return (
                      <div
                        key={m.id}
                        className={cn(
                          'max-w-[75%] rounded-md px-3 py-2 text-sm',
                          m.direction === 'outbound'
                            ? 'ml-auto bg-brand-500 text-white'
                            : 'border border-neutral-200 bg-white text-neutral-800',
                        )}
                      >
                        <p className="whitespace-pre-wrap break-words">{body}</p>
                        <p
                          className={cn(
                            'mt-1 text-[11px]',
                            m.direction === 'outbound' ? 'text-white/70' : 'text-neutral-400',
                          )}
                        >
                          {formatDateTime(m.created_at)}
                          {m.direction === 'outbound' ? ` · ${m.status}` : ''}
                        </p>
                      </div>
                    )
                  })}
                </div>

                <footer className="flex gap-3 border-t border-neutral-200 p-3">
                  <input
                    value={draft}
                    onChange={(e) => setDraft(e.target.value)}
                    disabled={!connected || reply.isPending}
                    placeholder={connected ? 'Tulis balasan…' : 'Device tidak terhubung'}
                    className="h-10 flex-1 rounded-md border border-neutral-200 px-3 text-sm text-neutral-900 placeholder:text-neutral-400 transition duration-hover focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100 disabled:bg-neutral-50"
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && !e.shiftKey) {
                        e.preventDefault()
                        onReply()
                      }
                    }}
                  />
                  <Button onClick={onReply} disabled={!connected || !draft.trim()} loading={reply.isPending}>
                    Kirim
                  </Button>
                </footer>
              </>
            )}
          </section>
        </div>
      )}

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
