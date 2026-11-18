import { RefreshCw } from 'lucide-react'
import { useMessage, useResendMessage } from '../../hooks/useMessages.ts'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import { errorMessage } from '../../lib/errors.ts'
import {
  directionLabel,
  statusLabel,
  statusTone,
  typeLabel,
} from '../../lib/messageStatus.ts'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Skeleton, { SkeletonLines } from '../ui/Skeleton.tsx'
import { useToast } from '../ui/Toast.tsx'
import MediaPreview from './MediaPreview.tsx'

type Props = {
  messageId: string | null
  onClose: () => void
}

function Meta({ label, value }: { label: string; value?: string | null }) {
  return (
    <div>
      <dt className="text-[12px] text-neutral-500">{label}</dt>
      <dd className="mt-0.5 break-words text-[13px] text-neutral-800">{value || '—'}</dd>
    </div>
  )
}

export default function MessageDetailDialog({ messageId, onClose }: Props) {
  const formatDateTime = useFormatDateTime()
  const toast = useToast()
  const query = useMessage(messageId)
  const resend = useResendMessage()
  const message = query.data?.message
  const events = query.data?.status_events ?? []
  const canResend =
    !!message && message.direction === 'outbound' && message.status === 'failed'

  return (
    <Dialog
      open={!!messageId}
      title="Detail pesan"
      description={
        message
          ? `${directionLabel(message.direction)} · ${typeLabel(message.type)} · ${formatDateTime(message.created_at)}`
          : undefined
      }
      onClose={onClose}
      className="max-w-lg"
    >
      {query.isLoading && (
        <div className="space-y-4">
          <Skeleton className="h-5 w-32" />
          <SkeletonLines rows={4} />
        </div>
      )}

      {query.isError && (
        <div className="space-y-4">
          <p className="text-sm text-danger">{errorMessage(query.error)}</p>
          <div className="flex justify-end">
            <Button variant="ghost" onClick={onClose}>
              Tutup
            </Button>
          </div>
        </div>
      )}

      {message && (
        <div className="space-y-4">
          <div className="flex flex-wrap items-center gap-2">
            <Badge tone={statusTone(message.status)}>{statusLabel(message.status)}</Badge>
            {message.failure_code && <Badge tone="error">{message.failure_code}</Badge>}
            {message.device_name && <span className="text-[13px] text-neutral-500">{message.device_name}</span>}
          </div>

          {message.failure_reason && (
            <p className="rounded-md border border-danger/20 bg-danger-bg px-3 py-2 text-[13px] text-danger">
              {message.failure_reason}
            </p>
          )}

          <div className="rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2 text-sm text-neutral-800">
            <MediaPreview message={message} />
            {message.content?.text?.trim() ? (
              <p className="whitespace-pre-wrap break-words">{message.content.text}</p>
            ) : (
              <p className="text-[13px] text-neutral-500">Tanpa teks.</p>
            )}
          </div>

          <dl className="grid grid-cols-2 gap-3">
            <Meta label="Tujuan / kontak" value={message.to} />
            <Meta label="Sumber" value={message.source} />
            <Meta label="Dibuat" value={formatDateTime(message.created_at)} />
            <Meta label="Terkirim" value={message.sent_at ? formatDateTime(message.sent_at) : null} />
            <Meta
              label="Diterima"
              value={message.delivered_at ? formatDateTime(message.delivered_at) : null}
            />
            <Meta label="Dibaca" value={message.read_at ? formatDateTime(message.read_at) : null} />
          </dl>

          <div>
            <p className="mb-2 text-[12px] font-medium text-neutral-600">Riwayat status</p>
            {events.length === 0 ? (
              <p className="text-[13px] text-neutral-500">Belum ada perubahan status.</p>
            ) : (
              <ol className="space-y-2">
                {[...events]
                  .sort(
                    (a, b) =>
                      new Date(a.occurred_at).getTime() - new Date(b.occurred_at).getTime(),
                  )
                  .map((event) => (
                    <li key={event.id} className="flex items-start gap-2 text-[13px]">
                      <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-brand-500" />
                      <span>
                        <span className="font-medium text-neutral-800">
                          {statusLabel(event.status)}
                        </span>
                        <span className="text-neutral-500"> · {formatDateTime(event.occurred_at)}</span>
                      </span>
                    </li>
                  ))}
              </ol>
            )}
          </div>

          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={onClose}>
              Tutup
            </Button>
            {canResend && (
              <Button
                loading={resend.isPending}
                disabled={resend.isPending}
                onClick={() =>
                  resend.mutate(message.id, {
                    onSuccess: () =>
                      toast.push({
                        title: 'Pesan dikirim ulang',
                        message: 'Pesan dimasukkan kembali ke antrean pengiriman.',
                        tone: 'success',
                      }),
                    onError: (err) =>
                      toast.push({
                        title: 'Gagal mengirim ulang',
                        message: errorMessage(err),
                        tone: 'error',
                      }),
                  })
                }
              >
                <RefreshCw className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
                Kirim ulang
              </Button>
            )}
          </div>
        </div>
      )}
    </Dialog>
  )
}
