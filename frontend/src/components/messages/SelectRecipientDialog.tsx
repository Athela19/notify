import { MessageSquare, Phone } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useConversations } from '../../hooks/useMessages.ts'
import type { Conversation } from '../../types/message.ts'
import type { Device } from '../../types/device.ts'
import Badge from '../ui/Badge.tsx'
import Dialog from '../ui/Dialog.tsx'
import EmptyState from '../ui/EmptyState.tsx'
import ListRowButton from '../ui/ListRowButton.tsx'
import SearchInput from '../ui/SearchInput.tsx'
import Select from '../ui/Select.tsx'

export type NewRecipient = {
  deviceId: string
  to: string
  display: string
}

type Props = {
  open: boolean
  devices: Device[]
  initialDeviceId?: string
  onClose: () => void
  onOpenChat: (conversation: Conversation) => void
  onComposeNew: (recipient: NewRecipient) => void
}

function digits(value: string): string {
  return value.replace(/\D/g, '')
}

function canonicalPhone(value: string): string {
  let phone = digits(value)
  if (phone.startsWith('0')) {
    phone = `62${phone.slice(1)}`
  }
  return phone
}

function samePhone(a: string, b: string): boolean {
  const left = canonicalPhone(a)
  const right = canonicalPhone(b)
  return left.length >= 8 && left === right
}

function mergeConversations(groups: Conversation[][]): Conversation[] {
  const seen = new Set<string>()
  const out: Conversation[] = []
  for (const group of groups) {
    for (const item of group) {
      if (seen.has(item.id)) {
        continue
      }
      seen.add(item.id)
      out.push(item)
    }
  }
  return out
}

export default function SelectRecipientDialog({
  open,
  devices,
  initialDeviceId = '',
  onClose,
  onOpenChat,
  onComposeNew,
}: Props) {
  const [deviceId, setDeviceId] = useState('')
  const [query, setQuery] = useState('')
  const wasOpen = useRef(false)

  useEffect(() => {
    if (!open) {
      wasOpen.current = false
      return
    }
    if (wasOpen.current) {
      return
    }
    wasOpen.current = true
    const fallback = devices.find((device) => device.status === 'connected')?.id ?? ''
    setDeviceId(initialDeviceId || fallback)
    setQuery('')
  }, [open, initialDeviceId, devices])

  const trimmed = query.trim()
  const phone = canonicalPhone(trimmed)
  const rawDigits = digits(trimmed)
  const lookupPhone = phone.length >= 8 && phone !== rawDigits ? phone : ''

  const listed = useConversations(
    {
      device_id: deviceId || undefined,
      q: trimmed || undefined,
      limit: 40,
    },
    open,
  )
  const lookup = useConversations(
    {
      device_id: deviceId || undefined,
      q: lookupPhone || undefined,
      limit: 20,
    },
    open && lookupPhone.length >= 8,
  )

  const withChat = useMemo(
    () => mergeConversations([listed.data?.data.conversations ?? [], lookup.data?.data.conversations ?? []]),
    [listed.data, lookup.data],
  )
  const hasExactChat = withChat.some(
    (conversation) =>
      samePhone(conversation.contact_phone ?? '', trimmed) ||
      samePhone(conversation.contact_jid ?? '', trimmed),
  )
  const loading = listed.isLoading || lookup.isLoading
  const canStartNew = !loading && phone.length >= 8 && phone.length <= 16 && !hasExactChat
  const selectedDevice = devices.find((device) => device.id === deviceId)
  const deviceReady = selectedDevice?.status === 'connected'

  return (
    <Dialog
      open={open}
      title="Pilih nomor"
      description="Pilih chat yang sudah ada, atau lanjut dengan nomor baru."
      onClose={onClose}
      className="max-w-lg"
      header={
        <div className="space-y-3">
          <Select
            label="Perangkat"
            value={deviceId}
            onValueChange={setDeviceId}
            placeholder="Pilih perangkat"
            hint={
              deviceId && !deviceReady
                ? 'Perangkat ini belum terhubung. Chat yang sudah ada tetap bisa dibuka.'
                : undefined
            }
            options={[
              { value: '', label: 'Semua perangkat' },
              ...devices.map((device) => ({
                value: device.id,
                label: `${device.name}${device.phone_number ? ` · ${device.phone_number}` : ''}`,
              })),
            ]}
          />

          <SearchInput
            label="Cari atau ketik nomor"
            hideLabel={false}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Nama atau nomor, contoh 0812…"
            autoComplete="off"
          />
        </div>
      }
    >
      <div className="space-y-4">
        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-wide text-neutral-500">Sudah ada chat</p>
          <div className="max-h-52 space-y-1 overflow-y-auto [scrollbar-width:thin] [scrollbar-color:var(--color-border-strong)_transparent]">
            {loading && <p className="px-2 py-3 text-sm text-neutral-500">Memuat nomor…</p>}
            {!loading && withChat.length === 0 && (
              <EmptyState
                icon={MessageSquare}
                title="Tidak ada chat untuk filter ini"
                description="Ketik nomor lengkap untuk memulai percakapan baru."
                className="py-6"
              />
            )}
            {!loading &&
              withChat.map((conversation) => {
                const title =
                  conversation.contact_name ||
                  conversation.contact_phone ||
                  conversation.contact_jid ||
                  'Kontak'
                const phoneLabel = conversation.contact_phone || conversation.contact_jid
                return (
                  <ListRowButton
                    key={conversation.id}
                    onClick={() => onOpenChat(conversation)}
                    className="items-center gap-3 rounded-md px-2 py-2 hover:bg-neutral-50"
                  >
                    <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-info-bg text-info">
                      <MessageSquare className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-medium text-neutral-900">{title}</span>
                      <span className="block truncate text-[0.8125rem] text-neutral-500">
                        {phoneLabel}
                        {conversation.device_name ? ` · ${conversation.device_name}` : ''}
                      </span>
                    </span>
                    <Badge tone="info">Ada chat</Badge>
                  </ListRowButton>
                )
              })}
          </div>
        </div>

        {canStartNew && (
          <div className="space-y-2">
            <p className="text-xs font-semibold uppercase tracking-wide text-neutral-500">Nomor baru</p>
            <ListRowButton
              onClick={() => {
                if (!deviceId || !deviceReady) {
                  return
                }
                onComposeNew({
                  deviceId,
                  to: trimmed,
                  display: phone !== rawDigits ? `${trimmed} → ${phone}` : trimmed,
                })
              }}
              disabled={!deviceId || !deviceReady}
              className="items-center gap-3 rounded-md border border-dashed border-neutral-300 bg-neutral-50 px-2 py-2 hover:border-neutral-400"
            >
              <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-warning-bg text-warning">
                <Phone className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block truncate text-sm font-medium text-neutral-900">{trimmed}</span>
                <span className="block truncate text-[0.8125rem] text-neutral-500">
                  {!deviceId
                    ? 'Pilih satu perangkat terlebih dahulu'
                    : !deviceReady
                      ? 'Perangkat belum terhubung'
                      : phone !== rawDigits
                        ? `Lanjut tulis pesan · dikirim sebagai ${phone}`
                        : 'Lanjut tulis pesan'}
                </span>
              </span>
              <Badge tone="warning">Nomor baru</Badge>
            </ListRowButton>
          </div>
        )}
      </div>
    </Dialog>
  )
}
