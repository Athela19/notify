import { Loader2, MessageSquare, Paperclip, Plus, Search, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { ChangeEvent } from 'react'
import ComposeMessageDialog from '../components/messages/ComposeMessageDialog.tsx'
import MediaPreview from '../components/messages/MediaPreview.tsx'
import MessageDetailDialog from '../components/messages/MessageDetailDialog.tsx'
import MessageHistory from '../components/messages/MessageHistory.tsx'
import SelectRecipientDialog, {
  type NewRecipient,
} from '../components/messages/SelectRecipientDialog.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import Input from '../components/ui/Input.tsx'
import Select from '../components/ui/Select.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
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
import { isMediaMessage, messagePreview, statusLabel } from '../lib/messageStatus.ts'

const maxMediaBytes = 16 * 1024 * 1024

export default function Messages() {
  const [tab, setTab] = useState<'chats' | 'history'>('chats')
  const [deviceId, setDeviceId] = useState('')
  const [qInput, setQInput] = useState('')
  const [q, setQ] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const [detailId, setDetailId] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [pickOpen, setPickOpen] = useState(false)
  const [composeRecipient, setComposeRecipient] = useState<NewRecipient | null>(null)
  const [feedback, setFeedback] = useState<{ title: string; message: string; tone: 'success' | 'error' } | null>(
    null,
  )
  const fileInput = useRef<HTMLInputElement>(null)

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
  const filePreview = useMemo(
    () => (file && file.type.startsWith('image/') ? URL.createObjectURL(file) : null),
    [file],
  )
  useEffect(
    () => () => {
      if (filePreview) {
        URL.revokeObjectURL(filePreview)
      }
    },
    [filePreview],
  )
  const messages = useMemo(() => {
    const pages = thread.data?.pages ?? []
    return pages
      .slice()
      .reverse()
      .flatMap((page) => page.data.messages.slice().reverse())
  }, [thread.data])

  useEffect(() => {
    if (!selected) {
      return
    }
    markRead.mutate(selected)
  }, [selected])

  useEffect(() => {
    setFile(null)
    if (fileInput.current) {
      fileInput.current.value = ''
    }
  }, [selected])

  const onReply = () => {
    if (!selected || (!draft.trim() && !file)) {
      return
    }
    reply.mutate(
      { id: selected, text: draft.trim(), file },
      {
        onSuccess: () => {
          setDraft('')
          setFile(null)
          if (fileInput.current) {
            fileInput.current.value = ''
          }
        },
        onError: (err) =>
          setFeedback({ title: 'Gagal mengirim', message: errorMessage(err), tone: 'error' }),
      },
    )
  }

  const onPickFile = (event: ChangeEvent<HTMLInputElement>) => {
    const picked = event.target.files?.[0] ?? null
    if (picked && picked.size > maxMediaBytes) {
      event.target.value = ''
      setFeedback({
        title: 'File terlalu besar',
        message: 'Ukuran file maksimal 16 MB.',
        tone: 'error',
      })
      return
    }
    setFile(picked)
  }

  if (devices.isLoading) {
    return (
      <section className="flex h-[calc(100vh-7rem)] flex-col gap-6">
        <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Messages</h1>
        <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[320px_minmax(0,1fr)]">
          <Card className="space-y-3 p-4">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="flex gap-3">
                <Skeleton className="h-10 w-10 rounded-full" />
                <div className="flex-1 space-y-2">
                  <Skeleton className="h-3.5 w-2/3" />
                  <Skeleton className="h-3 w-full" />
                </div>
              </div>
            ))}
          </Card>
          <Card className="flex flex-col gap-3 p-4">
            <Skeleton className="h-5 w-40" />
            <Skeleton className="h-full min-h-[240px] w-full flex-1" />
            <Skeleton className="h-10 w-full" />
          </Card>
        </div>
      </section>
    )
  }

  return (
    <section className="flex h-[calc(100vh-7rem)] flex-col gap-4">
      <header className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex flex-wrap items-center gap-4">
          <h1 className="shrink-0 text-[28px] font-bold leading-9 text-neutral-900">Messages</h1>
          <div
            role="tablist"
            aria-label="Tampilan pesan"
            className="inline-flex rounded-md border border-neutral-200 bg-white p-0.5"
          >
            <button
              type="button"
              role="tab"
              aria-selected={tab === 'chats'}
              onClick={() => setTab('chats')}
              className={cn(
                'rounded px-3 py-1.5 text-[13px] font-medium transition duration-hover',
                tab === 'chats'
                  ? 'bg-brand-500 text-white'
                  : 'text-neutral-600 hover:bg-neutral-100',
              )}
            >
              Percakapan
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={tab === 'history'}
              onClick={() => setTab('history')}
              className={cn(
                'rounded px-3 py-1.5 text-[13px] font-medium transition duration-hover',
                tab === 'history'
                  ? 'bg-brand-500 text-white'
                  : 'text-neutral-600 hover:bg-neutral-100',
              )}
            >
              Riwayat
            </button>
          </div>
        </div>

        <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center lg:max-w-3xl lg:justify-end">
          {tab === 'chats' && (
            <div className="flex min-w-0 flex-1 items-center gap-3">
              <div className="min-w-0 flex-1 self-center">
                <Input
                  label="Cari percakapan"
                  hideLabel
                  type="search"
                  value={qInput}
                  onChange={(event) => setQInput(event.target.value)}
                  placeholder="Cari nomor atau nama…"
                  leading={<Search className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />}
                />
              </div>
              <div className="w-full shrink-0 self-center sm:w-48">
                <Select
                  label="Filter device"
                  hideLabel
                  value={deviceId}
                  onValueChange={(next) => {
                    setDeviceId(next)
                    setSelected(null)
                  }}
                  options={[
                    { value: '', label: 'Semua device' },
                    ...(devices.data?.devices ?? []).map((device) => ({
                      value: device.id,
                      label: device.name,
                    })),
                  ]}
                />
              </div>
            </div>
          )}
          <Button
            onClick={() => {
              setComposeRecipient(null)
              setPickOpen(true)
            }}
            className="h-10 shrink-0 self-center"
          >
            <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Pesan baru
          </Button>
        </div>
      </header>

      {tab === 'history' ? (
        <MessageHistory devices={devices.data?.devices ?? []} onOpenMessage={setDetailId} />
      ) : convs.isLoading ? (
        <div className="grid min-h-0 flex-1 gap-0 overflow-hidden rounded-lg border border-neutral-200 bg-white lg:grid-cols-[320px_minmax(0,1fr)]">
          <div className="space-y-3 border-r border-neutral-200 p-4">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="flex gap-3">
                <Skeleton className="h-10 w-10 rounded-full" />
                <div className="flex-1 space-y-2">
                  <Skeleton className="h-3.5 w-2/3" />
                  <Skeleton className="h-3 w-full" />
                </div>
              </div>
            ))}
          </div>
          <div className="hidden flex-col gap-3 p-4 lg:flex">
            <Skeleton className="h-5 w-40" />
            <Skeleton className="min-h-[200px] flex-1 w-full" />
            <Skeleton className="h-10 w-full" />
          </div>
        </div>
      ) : (
        <div className="flex min-h-0 flex-1 overflow-hidden rounded-lg border border-neutral-200 bg-white">
          <aside className="flex w-full max-w-sm flex-col border-r border-neutral-200">
            <div className="min-h-0 flex-1 overflow-y-auto [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]">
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
                  <p className="truncate text-[13px] text-neutral-500">{c.preview || '—'}</p>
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

                <div className="min-h-0 flex-1 space-y-3 overflow-y-auto bg-white px-4 py-4 [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]">
                  {thread.isLoading && (
                    <div className="flex h-full min-h-[160px] items-center justify-center">
                      <Loader2 className="h-6 w-6 animate-spin text-brand-500" aria-hidden="true" />
                      <span className="sr-only">Memuat pesan…</span>
                    </div>
                  )}

                  {!thread.isLoading && thread.hasNextPage && (
                    <div className="flex justify-center">
                      <Button
                        variant="ghost"
                        size="sm"
                        loading={thread.isFetchingNextPage}
                        onClick={() => void thread.fetchNextPage()}
                      >
                        Muat pesan sebelumnya
                      </Button>
                    </div>
                  )}

                  {!thread.isLoading && messages.length === 0 && (
                    <Card className="border-dashed p-6 text-center shadow-none">
                      <p className="text-sm text-neutral-500">Belum ada pesan di percakapan ini.</p>
                    </Card>
                  )}
                  {messages.map((m) => {
                    const text = m.content?.text?.trim()
                    return (
                      <div
                        key={m.id}
                        role="button"
                        tabIndex={0}
                        onClick={(event) => {
                          const target = event.target as HTMLElement
                          if (target.closest('audio, video, a, button')) {
                            return
                          }
                          setDetailId(m.id)
                        }}
                        onKeyDown={(event) => {
                          if (event.key === 'Enter' || event.key === ' ') {
                            event.preventDefault()
                            setDetailId(m.id)
                          }
                        }}
                        className={cn(
                          'max-w-[75%] cursor-pointer rounded-md px-3 py-2 text-sm transition duration-hover',
                          m.direction === 'outbound'
                            ? 'ml-auto bg-brand-500 text-white hover:bg-brand-600'
                            : 'border border-neutral-200 bg-white text-neutral-800 hover:bg-neutral-50',
                        )}
                      >
                        <MediaPreview message={m} />
                        {text && <p className="whitespace-pre-wrap break-words">{text}</p>}
                        {!text && !isMediaMessage(m) && (
                          <p className="whitespace-pre-wrap break-words italic opacity-80">
                            {messagePreview(m)}
                          </p>
                        )}
                        <p
                          className={cn(
                            'mt-1 text-[11px]',
                            m.direction === 'outbound' ? 'text-white/70' : 'text-neutral-400',
                          )}
                        >
                          {formatDateTime(m.created_at)}
                          {m.direction === 'outbound' ? ` · ${statusLabel(m.status)}` : ''}
                        </p>
                        {m.direction === 'outbound' && m.status === 'failed' && m.failure_reason && (
                          <p className="mt-1 text-[11px] text-white/80">{m.failure_reason}</p>
                        )}
                      </div>
                    )
                  })}
                </div>

                <footer className="border-t border-neutral-200">
                  {file && (
                    <div className="flex items-center gap-2 border-b border-neutral-100 px-3 py-2 text-[13px] text-neutral-600">
                      {filePreview ? (
                        <img
                          src={filePreview}
                          alt={file.name}
                          className="h-10 w-10 shrink-0 rounded object-cover"
                        />
                      ) : (
                        <Paperclip className="h-4 w-4 shrink-0" strokeWidth={1.75} aria-hidden="true" />
                      )}
                      <span className="min-w-0 flex-1 truncate">{file.name}</span>
                      <button
                        type="button"
                        aria-label="Hapus lampiran"
                        onClick={() => {
                          setFile(null)
                          if (fileInput.current) {
                            fileInput.current.value = ''
                          }
                        }}
                        className="rounded p-0.5 text-neutral-400 hover:bg-neutral-100 hover:text-neutral-600"
                      >
                        <X className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                      </button>
                    </div>
                  )}
                  <div className="flex items-center gap-3 p-3">
                    <input
                      ref={fileInput}
                      type="file"
                      className="hidden"
                      onChange={onPickFile}
                      accept="image/*,video/*,audio/*,.pdf,.doc,.docx,.xls,.xlsx,.csv,.txt"
                    />
                    <Button
                      variant="ghost"
                      size="sm"
                      className="shrink-0"
                      aria-label="Lampirkan file"
                      disabled={!connected || reply.isPending}
                      onClick={() => fileInput.current?.click()}
                    >
                      <Paperclip className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                    </Button>
                    <div className="min-w-0 flex-1">
                      <Input
                        label="Balasan"
                        hideLabel
                        value={draft}
                        onChange={(event) => setDraft(event.target.value)}
                        disabled={!connected || reply.isPending}
                        placeholder={connected ? 'Tulis balasan…' : 'Device tidak terhubung'}
                        onKeyDown={(event) => {
                          if (event.key === 'Enter' && !event.shiftKey) {
                            event.preventDefault()
                            onReply()
                          }
                        }}
                      />
                    </div>
                    <Button
                      className="shrink-0"
                      onClick={onReply}
                      disabled={!connected || (!draft.trim() && !file)}
                      loading={reply.isPending}
                    >
                      Kirim
                    </Button>
                  </div>
                </footer>
              </>
            )}
          </section>
        </div>
      )}

      <SelectRecipientDialog
        open={pickOpen}
        devices={devices.data?.devices ?? []}
        initialDeviceId={deviceId}
        onClose={() => setPickOpen(false)}
        onOpenChat={(conversation) => {
          setDeviceId(conversation.device_id)
          setQInput('')
          setQ('')
          setSelected(conversation.id)
          setPickOpen(false)
          setTab('chats')
        }}
        onComposeNew={(recipient) => {
          setPickOpen(false)
          setComposeRecipient(recipient)
        }}
      />

      <ComposeMessageDialog
        open={!!composeRecipient}
        devices={devices.data?.devices ?? []}
        recipient={composeRecipient}
        onClose={() => setComposeRecipient(null)}
        onBack={() => {
          setComposeRecipient(null)
          setPickOpen(true)
        }}
        onSent={(conversationId, nextDeviceId) => {
          setDeviceId(nextDeviceId)
          setQInput('')
          setQ('')
          setSelected(conversationId)
          setComposeRecipient(null)
          setTab('chats')
        }}
        onError={(message) =>
          setFeedback({ title: 'Gagal mengirim', message, tone: 'error' })
        }
      />

      <MessageDetailDialog messageId={detailId} onClose={() => setDetailId(null)} />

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
