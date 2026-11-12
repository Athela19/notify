import { useEffect, useMemo, useState } from 'react'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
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

export default function Inbox() {
  const [deviceId, setDeviceId] = useState('')
  const [q, setQ] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [feedback, setFeedback] = useState<{ title: string; message: string; tone: 'success' | 'error' } | null>(
    null,
  )

  const devices = useDevices({ per_page: 50, page: 1 })
  const convs = useConversations({
    device_id: deviceIDOrUndef(deviceId),
    q: q.trim() || undefined,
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

  if (devices.isLoading || convs.isLoading) {
    return <PageLoader label="Memuat inbox…" />
  }

  return (
    <div className="mx-auto flex h-[calc(100vh-7rem)] w-full max-w-6xl flex-col gap-4">
      <div>
        <h1 className="text-xl font-semibold text-neutral-900">Inbox</h1>
        <p className="mt-1 text-sm text-neutral-500">Percakapan WhatsApp 1:1 per device.</p>
      </div>

      <div className="flex min-h-0 flex-1 overflow-hidden rounded-lg border border-neutral-200 bg-white">
        <aside className="flex w-full max-w-sm flex-col border-r border-neutral-200">
          <div className="space-y-2 border-b border-neutral-100 p-3">
            <select
              value={deviceId}
              onChange={(e) => {
                setDeviceId(e.target.value)
                setSelected(null)
              }}
              className="h-9 w-full rounded-md border border-neutral-200 bg-white px-3 text-sm"
            >
              <option value="">Semua device</option>
              {(devices.data?.devices ?? []).map((d) => (
                <option key={d.id} value={d.id}>
                  {d.name}
                </option>
              ))}
            </select>
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder="Cari nomor / nama"
              className="h-9 w-full rounded-md border border-neutral-200 px-3 text-sm"
            />
          </div>
          <div className="min-h-0 flex-1 overflow-y-auto">
            {conversations.length === 0 && (
              <p className="p-4 text-sm text-neutral-500">Belum ada percakapan.</p>
            )}
            {conversations.map((c) => (
              <button
                key={c.id}
                type="button"
                onClick={() => setSelected(c.id)}
                className={cn(
                  'flex w-full flex-col gap-1 border-b border-neutral-50 px-4 py-3 text-left hover:bg-neutral-50',
                  selected === c.id && 'bg-neutral-50',
                )}
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="truncate text-sm font-medium text-neutral-900">
                    {c.contact_name || c.contact_phone || c.contact_jid || 'Kontak'}
                  </span>
                  {c.unread_count > 0 && <Badge tone="info">{c.unread_count}</Badge>}
                </div>
                <p className="truncate text-xs text-neutral-500">{c.preview || '—'}</p>
                <p className="text-[11px] text-neutral-400">
                  {c.last_message_at ? formatDateTime(c.last_message_at) : ''}
                </p>
              </button>
            ))}
          </div>
        </aside>

        <section className="flex min-w-0 flex-1 flex-col">
          {!selected && (
            <div className="flex flex-1 items-center justify-center p-6 text-sm text-neutral-500">
              Pilih percakapan untuk mulai.
            </div>
          )}
          {selected && (
            <>
              <header className="border-b border-neutral-100 px-4 py-3">
                <p className="text-sm font-medium text-neutral-900">
                  {active?.contact_name || active?.contact_phone || 'Percakapan'}
                </p>
                <p className="text-xs text-neutral-500">
                  {active?.device_name} · {active?.device_status}
                </p>
              </header>

              {!connected && (
                <div className="border-b border-amber-100 bg-amber-50 px-4 py-2 text-sm text-amber-800">
                  Device belum terhubung. Composer dinonaktifkan sampai status connected.
                </div>
              )}

              <div className="min-h-0 flex-1 space-y-3 overflow-y-auto bg-neutral-50 px-4 py-4">
                {thread.isLoading && <p className="text-sm text-neutral-500">Memuat pesan…</p>}
                {messages.map((m) => (
                  <div
                    key={m.id}
                    className={cn(
                      'max-w-[75%] rounded-lg px-3 py-2 text-sm shadow-sm',
                      m.direction === 'outbound'
                        ? 'ml-auto bg-brand-500 text-white'
                        : 'bg-white text-neutral-800',
                    )}
                  >
                    <p>{m.content?.text || m.content?.note || '—'}</p>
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
                ))}
              </div>

              <footer className="flex gap-2 border-t border-neutral-100 p-3">
                <input
                  value={draft}
                  onChange={(e) => setDraft(e.target.value)}
                  disabled={!connected || reply.isPending}
                  placeholder={connected ? 'Tulis balasan…' : 'Device tidak terhubung'}
                  className="h-10 flex-1 rounded-md border border-neutral-200 px-3 text-sm disabled:bg-neutral-50"
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault()
                      onReply()
                    }
                  }}
                />
                <Button onClick={onReply} disabled={!connected} loading={reply.isPending}>
                  Kirim
                </Button>
              </footer>
            </>
          )}
        </section>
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

function deviceIDOrUndef(id: string): string | undefined {
  return id || undefined
}
