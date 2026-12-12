import { ArrowLeft, Loader2, MessageSquare, Paperclip, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { ChangeEvent } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import MediaPreview from '../components/messages/MediaPreview.tsx'
import MessageDetailDialog from '../components/messages/MessageDetailDialog.tsx'
import NewMessageButton from '../components/messages/NewMessageButton.tsx'
import MessageStatusIcon from '../components/messages/MessageStatusIcon.tsx'
import Avatar from '../components/ui/Avatar.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import DataList from '../components/ui/DataList.tsx'
import EmptyState from '../components/ui/EmptyState.tsx'
import FileInput from '../components/ui/FileInput.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import IconButton from '../components/ui/IconButton.tsx'
import Input from '../components/ui/Input.tsx'
import ListErrorState from '../components/ui/ListErrorState.tsx'
import ListRowButton from '../components/ui/ListRowButton.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import Pressable from '../components/ui/Pressable.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { useDevices } from '../hooks/useDevices.ts'
import {
  useConvMessages,
  useConversationsInfinite,
  useMarkRead,
  useReply,
} from '../hooks/useMessages.ts'
import { useFormatDateTime, useTenantTimezone } from '../hooks/useMe.ts'
import { getActiveConversationId, setActiveConversationId } from '../lib/activeConversation.ts'
import { cn } from '../lib/cn.ts'
import { errorMessage } from '../lib/errors.ts'
import { formatListTime } from '../lib/format.ts'
import { isMediaMessage, messagePreview } from '../lib/messageStatus.ts'
import type { Conversation } from '../types/message.ts'

const maxMediaBytes = 16 * 1024 * 1024

type ChatLocationState = {
  conversationId?: string
  deviceId?: string
}

function contactLabel(
  contact: Pick<Conversation, 'contact_name' | 'contact_phone' | 'contact_jid'>,
): string {
  return contact.contact_name || contact.contact_phone || contact.contact_jid || 'Kontak'
}

export default function Messages() {
  const location = useLocation()
  const navigate = useNavigate()
  const formatDateTime = useFormatDateTime()
  const timeZone = useTenantTimezone()
  const toast = useToast()
  const [deviceId, setDeviceId] = useState('')
  const [qInput, setQInput] = useState('')
  const [q, setQ] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const [selectedSnapshot, setSelectedSnapshot] = useState<Conversation | null>(null)
  const [detailId, setDetailId] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const fileInput = useRef<HTMLInputElement>(null)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQ(qInput.trim())
    }, 250)
    return () => window.clearTimeout(timer)
  }, [qInput])

  useEffect(() => {
    const state = location.state as ChatLocationState | null
    if (!state?.conversationId) {
      return
    }
    if (state.deviceId) {
      setDeviceId(state.deviceId)
    }
    setQInput('')
    setQ('')
    setSelected(state.conversationId)
    setSelectedSnapshot(null)
    navigate(location.pathname, { replace: true, state: null })
  }, [location.pathname, location.state, navigate])

  const devices = useDevices({ per_page: 50, page: 1 })
  const convs = useConversationsInfinite({
    device_id: deviceId || undefined,
    q: q || undefined,
  })
  const thread = useConvMessages(selected)
  const reply = useReply()
  const markRead = useMarkRead()
  const sentinelRef = useRef<HTMLDivElement | null>(null)
  const { hasNextPage, isFetchingNextPage, fetchNextPage, isError: convsIsError } = convs

  const conversations = useMemo(
    () => (convs.data?.pages ?? []).flatMap((page) => page.data.conversations ?? []),
    [convs.data],
  )
  const active = useMemo(() => {
    if (!selected) {
      return null
    }
    return conversations.find((c) => c.id === selected) ?? selectedSnapshot
  }, [conversations, selected, selectedSnapshot])
  const connected = active?.device_status === 'connected'
  const filePreview = useMemo(
    () => (file && file.type.startsWith('image/') ? URL.createObjectURL(file) : null),
    [file],
  )

  useEffect(() => {
    const node = sentinelRef.current
    if (!node || !hasNextPage) {
      return
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          void fetchNextPage()
        }
      },
      { rootMargin: '20% 0% 20% 0%' },
    )
    observer.observe(node)
    return () => observer.disconnect()
  }, [hasNextPage, fetchNextPage])

  useEffect(() => {
    if (!selected) {
      setSelectedSnapshot(null)
      return
    }
    const row = conversations.find((c) => c.id === selected)
    if (row) {
      setSelectedSnapshot(row)
    }
  }, [conversations, selected])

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
      .flatMap((page) => (page.data.messages ?? []).slice().reverse())
  }, [thread.data])

  useEffect(() => {
    setActiveConversationId(selected)
    if (selected) {
      markRead.mutate(selected)
    }
    return () => {
      if (getActiveConversationId() === selected) {
        setActiveConversationId(null)
      }
    }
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
          toast.push({ title: 'Pesan terkirim', tone: 'success' })
        },
        onError: (err) =>
          toast.push({ title: 'Gagal mengirim', message: errorMessage(err), tone: 'error' }),
      },
    )
  }

  const onPickFile = (event: ChangeEvent<HTMLInputElement>) => {
    const picked = event.target.files?.[0] ?? null
    if (picked && picked.size > maxMediaBytes) {
      event.target.value = ''
      toast.push({
        title: 'File terlalu besar',
        message: 'Ukuran file maksimal 16 MB.',
        tone: 'error',
      })
      return
    }
    setFile(picked)
  }

  const openConversation = (conversation: Conversation) => {
    setDeviceId(conversation.device_id)
    setQInput('')
    setQ('')
    setSelected(conversation.id)
    setSelectedSnapshot(conversation)
  }

  const openSentConversation = (conversationId: string, nextDeviceId: string) => {
    setDeviceId(nextDeviceId)
    setQInput('')
    setQ('')
    setSelected(conversationId)
    setSelectedSnapshot(null)
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-6">
      <PageHeader
        title="Percakapan"
        className="gap-4"
        actions={
          <NewMessageButton
            devices={devices.data?.devices ?? []}
            initialDeviceId={deviceId}
            onOpenChat={openConversation}
            onSent={openSentConversation}
            onError={(message) =>
              toast.push({ title: 'Gagal mengirim', message, tone: 'error' })
            }
            className="h-10 shrink-0 self-center"
          />
        }
      />

      {devices.isLoading || convs.isLoading ? (
        <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[320px_minmax(0,1fr)]">
          <Card padding="sm" className="space-y-3 overflow-hidden">
            <div className="flex flex-col gap-2 border-b border-neutral-200 pb-3">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="flex items-center gap-3">
                <Skeleton className="h-10 w-10 rounded-full" />
                <div className="flex-1 space-y-2">
                  <Skeleton className="h-3.5 w-2/3" />
                  <Skeleton className="h-3 w-full" />
                </div>
              </div>
            ))}
          </Card>
          <Card padding="sm" className="hidden min-h-0 flex-col gap-3 lg:flex">
            <Skeleton className="h-5 w-40" />
            <Skeleton className="min-h-[12.5rem] w-full flex-1" />
            <Skeleton className="h-10 w-full" />
          </Card>
        </div>
      ) : (
        <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[320px_minmax(0,1fr)]">
          <DataList
            className={cn('min-h-0', selected && 'hidden lg:flex')}
            bodyClassName="[scrollbar-width:thin] [scrollbar-color:var(--color-border-strong)_transparent]"
            header={
              <div className="flex shrink-0 flex-col gap-2 border-b border-neutral-200 p-3">
                <div className="min-w-0">
                  <SearchInput
                    label="Cari percakapan"
                    value={qInput}
                    onChange={(event) => setQInput(event.target.value)}
                    placeholder="Cari nomor atau nama…"
                  />
                </div>
                <FilterSelect
                  label="Filter perangkat"
                  className="w-full"
                  value={deviceId}
                  onValueChange={(next) => {
                    setDeviceId(next)
                    setSelected(null)
                    setSelectedSnapshot(null)
                  }}
                  options={[
                    { value: '', label: 'Semua perangkat' },
                    ...(devices.data?.devices ?? []).map((device) => ({
                      value: device.id,
                      label: device.name,
                    })),
                  ]}
                />
              </div>
            }
            busy={isFetchingNextPage}
          >
            {convs.isPlaceholderData && (
              <div className="space-y-3 p-3" role="status" aria-label="Memuat percakapan">
                {Array.from({ length: 6 }).map((_, i) => (
                  <div key={i} className="flex items-center gap-3">
                    <Skeleton className="h-10 w-10 shrink-0 rounded-full" />
                    <div className="min-w-0 flex-1 space-y-2">
                      <Skeleton className="h-3.5 w-2/3" />
                      <Skeleton className="h-3 w-full" />
                    </div>
                  </div>
                ))}
              </div>
            )}
            {!convs.isPlaceholderData && !convsIsError && conversations.length === 0 && (
              <EmptyState
                icon={MessageSquare}
                title="Belum ada percakapan"
                description="Kirim siaran atau terima pesan masuk untuk memulai chat."
                className="p-8"
              />
            )}
            {!convs.isPlaceholderData && convsIsError && (
              <ListErrorState
                message="Percakapan gagal dimuat. Periksa koneksi Anda, lalu coba lagi."
                onRetry={() => void convs.refetch()}
                className="p-8"
              />
            )}
            {!convs.isPlaceholderData && conversations.map((c) => {
              const label = contactLabel(c)
              return (
                <ListRowButton
                  key={c.id}
                  onClick={() => {
                    setSelected(c.id)
                    setSelectedSnapshot(c)
                  }}
                  selected={selected === c.id}
                  className="items-center gap-3 border-b border-neutral-100 px-4 py-3 hover:bg-neutral-50"
                >
                  <Avatar name={label} src={c.avatar_url} />
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center justify-between gap-2">
                      <span className="truncate text-sm font-semibold text-neutral-900">
                        {label}
                      </span>
                      {c.last_message_at && (
                        <span className="shrink-0 text-xs text-neutral-400">
                          {formatListTime(c.last_message_at, timeZone)}
                        </span>
                      )}
                    </div>
                    <div className="mt-0.5 flex items-center justify-between gap-2">
                      <p className="truncate text-[0.8125rem] text-neutral-500">
                        {c.preview || '—'}
                      </p>
                      {c.unread_count > 0 && selected !== c.id && (
                        <Badge tone="info">{c.unread_count}</Badge>
                      )}
                    </div>
                  </div>
                </ListRowButton>
              )
            })}
            {!convs.isPlaceholderData && hasNextPage && (
              <div
                ref={sentinelRef}
                className="flex items-center justify-center gap-2 px-4 py-3 text-[0.75rem] text-neutral-400"
              >
                {isFetchingNextPage && (
                  <Loader2 className="h-4 w-4 animate-spin" strokeWidth={1.75} aria-hidden="true" />
                )}
                Memuat lebih banyak…
              </div>
            )}
          </DataList>

          <Card
            padding="none"
            className={cn(
              'min-h-0 flex-col overflow-hidden',
              selected ? 'flex' : 'hidden lg:flex',
            )}
          >
            {!selected && (
              <EmptyState
                icon={MessageSquare}
                title="Pilih percakapan"
                description="Pilih kontak di panel kiri untuk melihat pesan."
                className="flex-1 p-8"
              />
            )}

            {selected && (
              <div className="flex min-h-0 flex-1 flex-col">
                <header className="flex items-center gap-3 border-b border-neutral-200 px-4 py-3">
                  <IconButton
                    label="Kembali ke daftar percakapan"
                    variant="ghost"
                    size="sm"
                    className="shrink-0 lg:hidden"
                    onClick={() => setSelected(null)}
                  >
                    <ArrowLeft className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                  </IconButton>
                  <Avatar
                    name={active ? contactLabel(active) : 'Percakapan'}
                    src={active?.avatar_url}
                    className="h-9 w-9 text-[0.6875rem]"
                  />
                  <p className="min-w-0 flex-1 truncate text-sm font-semibold text-neutral-900">
                    {active ? contactLabel(active) : 'Percakapan'}
                  </p>
                </header>

                {!connected && (
                  <div className="border-b border-neutral-200 bg-neutral-50 px-4 py-2 text-[0.8125rem] text-neutral-600">
                    Perangkat belum terhubung. Composer dinonaktifkan sampai status terhubung.
                  </div>
                )}

                <div className="ui-scroll min-h-0 flex-1 space-y-3 overflow-y-auto px-4 py-4">
                  {thread.isLoading && (
                    <div className="flex h-full min-h-[10rem] items-center justify-center">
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
                    <EmptyState
                      title="Belum ada pesan di percakapan ini"
                      description="Kirim pesan pertama dari kolom di bawah."
                      className="rounded-lg border border-dashed border-neutral-200 bg-white p-6 shadow-none"
                    />
                  )}
                  {messages.map((m) => {
                    const text = m.content?.text?.trim()
                    return (
                      <Pressable
                        key={m.id}
                        onPress={() => setDetailId(m.id)}
                        className={cn(
                          'w-fit max-w-[75%] rounded-md px-3 py-2 text-sm',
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
                        <div
                          className={cn(
                            'mt-1 flex items-center justify-end gap-1 text-xs',
                            m.direction === 'outbound' ? 'text-white/70' : 'text-neutral-400',
                          )}
                        >
                          <span>{formatDateTime(m.created_at)}</span>
                          {m.direction === 'outbound' && <MessageStatusIcon status={m.status} />}
                        </div>
                        {m.direction === 'outbound' && m.status === 'failed' && m.failure_reason && (
                          <p className="mt-1 text-xs text-white/80">{m.failure_reason}</p>
                        )}
                      </Pressable>
                    )
                  })}
                </div>

                <footer className="border-t border-neutral-200">
                  {file && (
                    <div className="flex items-center gap-2 border-b border-neutral-100 px-3 py-2 text-[0.8125rem] text-neutral-600">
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
                      <IconButton
                        label="Hapus lampiran"
                        variant="ghost"
                        size="none"
                        onClick={() => {
                          setFile(null)
                          if (fileInput.current) {
                            fileInput.current.value = ''
                          }
                        }}
                        className="rounded p-0.5 text-neutral-400 hover:text-neutral-600"
                      >
                        <X className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                      </IconButton>
                    </div>
                  )}
                  <div className="flex items-center gap-3 p-3">
                    <FileInput
                      ref={fileInput}
                      label="Lampiran"
                      hideLabel
                      containerClassName="hidden"
                      onChange={onPickFile}
                      accept="image/*,video/*,audio/*,.pdf,.doc,.docx,.xls,.xlsx,.csv,.txt"
                    />
                    <IconButton
                      label="Lampirkan file"
                      variant="ghost"
                      size="sm"
                      className="shrink-0"
                      disabled={!connected || reply.isPending}
                      onClick={() => fileInput.current?.click()}
                    >
                      <Paperclip className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                    </IconButton>
                    <div className="min-w-0 flex-1">
                      <Input
                        label="Balasan"
                        hideLabel
                        value={draft}
                        onChange={(event) => setDraft(event.target.value)}
                        disabled={!connected || reply.isPending}
                        placeholder={connected ? 'Tulis balasan…' : 'Perangkat tidak terhubung'}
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
              </div>
            )}
          </Card>
        </div>
      )}

      <MessageDetailDialog messageId={detailId} onClose={() => setDetailId(null)} />
    </section>
  )
}
