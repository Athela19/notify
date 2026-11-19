import {
  Download,
  File,
  FileAudio,
  FileImage,
  FileText,
  FileVideo,
  Loader2,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useMessage } from '../../hooks/useMessages.ts'
import {
  isMediaMessage,
  statusLabel,
  statusTone,
  typeLabel,
} from '../../lib/messageStatus.ts'
import type { Message } from '../../types/message.ts'
import { messageMediaUrl } from '../../services/messages.ts'
import Badge from '../ui/Badge.tsx'
import Dialog from '../ui/Dialog.tsx'
import IconButton from '../ui/IconButton.tsx'
import { useToast } from '../ui/Toast.tsx'

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-4">
      <dt className="shrink-0 text-[12px] text-neutral-500">{label}</dt>
      <dd className="break-words text-right text-[13px] text-neutral-800">{children}</dd>
    </div>
  )
}

function attachmentIcon(message: Message): LucideIcon {
  const mime = message.content?.media_mime ?? ''
  const type = message.type
  if (type === 'image' || type === 'sticker' || mime.startsWith('image/')) {
    return FileImage
  }
  if (type === 'video' || mime.startsWith('video/')) {
    return FileVideo
  }
  if (type === 'audio' || mime.startsWith('audio/')) {
    return FileAudio
  }
  if (type === 'document' || mime) {
    return FileText
  }
  return File
}

function fileTypeLabel(message: Message): string {
  const kind = typeLabel(message.type)
  const name = message.content?.media_name ?? ''
  const ext = name.includes('.') ? name.split('.').pop()?.toUpperCase() : undefined
  if (ext && ext.length <= 5) {
    return `${kind} · ${ext}`
  }
  const mime = message.content?.media_mime
  return mime ? `${kind} · ${mime}` : kind
}

export default function MessageDetailDialog({ messageId, onClose }: { messageId: string | null; onClose: () => void }) {
  const query = useMessage(messageId)
  const message = query.data?.message
  const toast = useToast()
  const [downloading, setDownloading] = useState(false)

  async function downloadMedia() {
    if (!message) {
      return
    }
    const name = message.content?.media_name || 'lampiran'
    setDownloading(true)
    try {
      const response = await fetch(messageMediaUrl(message.id), {
        credentials: 'include',
      })
      if (!response.ok) {
        throw new Error(`download failed: ${response.status}`)
      }
      const blob = await response.blob()
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = name
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(url)
    } catch {
      toast.push({
        title: 'File gagal diunduh',
        message: 'File tidak bisa diunduh. Coba lagi nanti.',
        tone: 'error',
      })
    } finally {
      setDownloading(false)
    }
  }

  const content = message?.content
  const hasAttachment = message ? isMediaMessage(message) : false
  const AttachmentIcon = message ? attachmentIcon(message) : File
  const attachmentName = content?.media_name || 'Lampiran'

  return (
    <Dialog open={!!messageId} title="Detail" onClose={onClose} className="max-w-lg">
      {query.isLoading && (
        <div className="space-y-3">
          <div className="h-5 w-32 animate-pulse rounded bg-neutral-200" />
          <div className="h-5 w-40 animate-pulse rounded bg-neutral-200" />
        </div>
      )}

      {query.isError && (
        <p className="text-sm text-danger">Gagal memuat detail.</p>
      )}

      {message && (
        <dl className="space-y-4">
          <Row label="Dari">
            {message.direction === 'outbound'
              ? message.device_phone || message.device_name || '—'
              : message.to || '—'}
          </Row>
          <hr className="border-neutral-200" />
          <Row label="Kepada">
            {message.direction === 'outbound'
              ? message.to || '—'
              : message.device_phone || message.device_name || '—'}
          </Row>
          <hr className="border-neutral-200" />
          <Row label="Sumber">{message.source || 'platform'}</Row>
          <hr className="border-neutral-200" />
          <Row label="Status">
            <Badge tone={statusTone(message.status)}>{statusLabel(message.status)}</Badge>
          </Row>
          <hr className="border-neutral-200" />
          <div className="space-y-2">
            <dt className="text-[12px] text-neutral-500">Pesan</dt>
            <dd className="break-words text-[13px] text-neutral-800 whitespace-pre-wrap">
              {message.content?.text?.trim() || '—'}
            </dd>
          </div>
          {hasAttachment && (
            <>
              <hr className="border-neutral-200" />
              <div className="space-y-2">
                <dt className="text-[12px] text-neutral-500">Lampiran</dt>
                <dd>
                  <div className="flex items-center gap-3 rounded-lg border border-neutral-200 p-2">
                    <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-500">
                      <AttachmentIcon className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-[13px] font-medium text-neutral-800" title={attachmentName}>
                        {attachmentName}
                      </span>
                      <span className="block text-[11px] text-neutral-500">
                        {fileTypeLabel(message)}
                      </span>
                    </span>
                    <IconButton
                      label={`Download ${attachmentName}`}
                      variant="outline"
                      size="sm"
                      disabled={downloading}
                      onClick={downloadMedia}
                    >
                      {downloading ? (
                        <Loader2 className="h-4 w-4 animate-spin" strokeWidth={1.75} aria-hidden="true" />
                      ) : (
                        <Download className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                      )}
                    </IconButton>
                  </div>
                  {content?.media_error && (
                    <p className="mt-1 text-[11px] text-neutral-500">
                      Media gagal diproses di server.
                    </p>
                  )}
                </dd>
              </div>
            </>
          )}
        </dl>
      )}
    </Dialog>
  )
}
