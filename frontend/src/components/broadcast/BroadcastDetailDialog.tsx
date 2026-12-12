import { Fragment } from 'react'
import type { ReactNode } from 'react'
import { File, FileAudio, FileImage, FileText, FileVideo } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import DetailDialog from '../ui/DetailDialog.tsx'
import DetailRow from '../ui/DetailRow.tsx'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import { broadcastStatusLabels, broadcastStatusTone } from '../../lib/broadcastStatus.ts'
import type { Broadcast } from '../../types/broadcast.ts'

function attachmentName(content: Broadcast['content']): string | undefined {
  const name = content?.media_name?.trim()
  return name || undefined
}

function attachmentIcon(mime?: string, name?: string): LucideIcon {
  const m = (mime ?? '').toLowerCase()
  const ext = name?.split('.').pop()?.toLowerCase() ?? ''
  if (m.startsWith('image/') || ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg'].includes(ext)) {
    return FileImage
  }
  if (m.startsWith('video/') || ['mp4', 'mov', 'mkv', 'webm', 'avi'].includes(ext)) {
    return FileVideo
  }
  if (m.startsWith('audio/') || ['mp3', 'wav', 'ogg', 'm4a', 'aac'].includes(ext)) {
    return FileAudio
  }
  if (m.startsWith('text/') || ['pdf', 'txt', 'csv', 'doc', 'docx', 'xls', 'xlsx'].includes(ext)) {
    return FileText
  }
  return File
}

function attachmentLabel(mime?: string, name?: string): string {
  const ext = name?.split('.').pop()?.trim()
  if (ext && ext !== name) {
    return ext.toUpperCase()
  }
  return mime || 'File'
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

  if (!broadcast) {
    return null
  }

  const canCancel =
    broadcast.status === 'scheduled' || broadcast.status === 'queued' || broadcast.status === 'running'
  const fileName = attachmentName(broadcast.content)
  const hasFile = Boolean(fileName || broadcast.content?.media_path?.trim())
  const AttachmentIcon = attachmentIcon(broadcast.content?.media_mime, fileName)
  const fileLabel = attachmentLabel(broadcast.content?.media_mime, fileName)

  const rows: ReactNode[] = [
    <DetailRow key="status" label="Status">
      <Badge tone={broadcastStatusTone(broadcast.status)}>
        {broadcastStatusLabels[broadcast.status]}
      </Badge>
    </DetailRow>,
    <DetailRow key="perangkat" label="Perangkat">
      {broadcast.device_name ?? broadcast.device_id}
    </DetailRow>,
    ...(broadcast.scheduled_at
      ? [
          <DetailRow key="jadwal" label="Jadwal kirim">
            {formatDateTime(broadcast.scheduled_at)}
          </DetailRow>,
        ]
      : []),
    <DetailRow key="jumlah" label="Jumlah nomor">
      {broadcast.total} nomor
    </DetailRow>,
    ...(broadcast.estimated_finish_at
      ? [
          <DetailRow key="estimasi" label="Perkiraan selesai">
            {formatDateTime(broadcast.estimated_finish_at)}
          </DetailRow>,
        ]
      : []),
  ]
  if (broadcast.sent > 0) {
    rows.push(
      <DetailRow key="terkirim" label="Terkirim">
        {broadcast.sent} pesan
      </DetailRow>,
    )
  }
  if (broadcast.failed > 0) {
    rows.push(
      <DetailRow key="gagal" label="Gagal">
        {broadcast.failed} pesan
      </DetailRow>,
    )
  }
  if (broadcast.skipped > 0) {
    rows.push(
      <DetailRow key="dilewati" label="Dilewati">
        {broadcast.skipped} pesan
      </DetailRow>,
    )
  }
  if (broadcast.queued > 0) {
    rows.push(
      <DetailRow key="antre" label="Antre">
        {broadcast.queued} pesan
      </DetailRow>,
    )
  }
  rows.push(
    <DetailRow key="dibuat" label="Waktu dibuat">
      {formatDateTime(broadcast.created_at)}
    </DetailRow>,
    <DetailRow key="pengiriman" label="Waktu pengiriman">
      {formatDateTime(broadcast.finished_at)}
    </DetailRow>,
  )

  return (
    <DetailDialog
      open={open}
      title={broadcast.name ? `Detail ${broadcast.name}` : 'Detail Siaran'}
      onClose={onClose}
      className="max-w-lg"
    >
      <dl className="space-y-4">
        {rows.map((row, index) => (
          <Fragment key={index}>
            {index > 0 && <hr className="border-neutral-200" />}
            {row}
          </Fragment>
        ))}
        {broadcast.content?.text && (
          <>
            <hr className="border-neutral-200" />
            <div className="space-y-2">
              <dt className="text-[0.75rem] text-neutral-500">Pesan</dt>
              <dd className="break-words text-[0.8125rem] text-neutral-800 whitespace-pre-wrap">
                {broadcast.content.text}
              </dd>
            </div>
          </>
        )}
        {hasFile && (
          <>
            <hr className="border-neutral-200" />
            <div className="space-y-2">
              <dt className="text-[0.75rem] text-neutral-500">File</dt>
              <dd>
                <div className="flex items-center gap-3 rounded-lg border border-neutral-200 p-2">
                  <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-500">
                    <AttachmentIcon className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
                  </span>
                  <span className="min-w-0 flex-1">
                    <span
                      className="block truncate text-[0.8125rem] font-medium text-neutral-800"
                      title={fileName}
                    >
                      {fileName ?? 'Lampiran'}
                    </span>
                    <span className="block text-xs text-neutral-500">{fileLabel}</span>
                  </span>
                </div>
              </dd>
            </div>
          </>
        )}
      </dl>

      {canCancel && (
        <div className="mt-4 flex justify-end">
          <Button variant="outline" loading={loadingCancel} onClick={onCancel}>
            {broadcast.status === 'scheduled' ? 'Batalkan jadwal' : 'Batalkan sisa'}
          </Button>
        </div>
      )}
    </DetailDialog>
  )
}
