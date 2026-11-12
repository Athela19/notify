import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { formatDateTime } from '../../lib/format.ts'
import type { Broadcast, BroadcastRecipient, BroadcastStatus, RecipientStatus } from '../../types/broadcast.ts'

const statusLabel: Record<BroadcastStatus, string> = {
  draft: 'Draft',
  queued: 'Antrian',
  running: 'Berjalan',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
  failed: 'Gagal',
}

const recipientLabel: Record<RecipientStatus, string> = {
  pending: 'Pending',
  queued: 'Antrian',
  sent: 'Terkirim',
  failed: 'Gagal',
  skipped: 'Dilewati',
}

function tone(status: BroadcastStatus | RecipientStatus): 'neutral' | 'success' | 'warning' | 'error' | 'info' {
  switch (status) {
    case 'completed':
    case 'sent':
      return 'success'
    case 'failed':
      return 'error'
    case 'cancelled':
    case 'skipped':
      return 'warning'
    case 'queued':
    case 'running':
    case 'pending':
      return 'info'
    default:
      return 'neutral'
  }
}

type Props = {
  open: boolean
  broadcast: Broadcast | null
  recipients: BroadcastRecipient[]
  loadingCancel?: boolean
  onClose: () => void
  onCancel: () => void
}

export default function BroadcastDetailDialog({
  open,
  broadcast,
  recipients,
  loadingCancel,
  onClose,
  onCancel,
}: Props) {
  if (!broadcast) {
    return null
  }
  const done = broadcast.sent + broadcast.failed + broadcast.skipped
  const pct = broadcast.total > 0 ? Math.min(100, Math.round((done / broadcast.total) * 100)) : 0
  const canCancel = broadcast.status === 'queued' || broadcast.status === 'running'

  return (
    <Dialog
      open={open}
      title={broadcast.name || 'Detail broadcast'}
      description={`${broadcast.device_name ?? broadcast.device_id} · ${formatDateTime(broadcast.created_at)}`}
      onClose={onClose}
      className="max-w-2xl"
    >
      <div className="space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          <Badge tone={tone(broadcast.status)}>{statusLabel[broadcast.status]}</Badge>
          <span className="text-[13px] text-neutral-500">
            {broadcast.sent} terkirim · {broadcast.failed} gagal · {broadcast.skipped} dilewati · {broadcast.queued}{' '}
            antre
          </span>
        </div>

        <div>
          <div className="mb-1 flex justify-between text-[12px] text-neutral-500">
            <span>Progress</span>
            <span>
              {done}/{broadcast.total} ({pct}%)
            </span>
          </div>
          <div className="h-2 overflow-hidden rounded-full bg-neutral-100">
            <div className="h-full rounded-full bg-brand-500 transition-all" style={{ width: `${pct}%` }} />
          </div>
        </div>

        {broadcast.content?.text && (
          <p className="rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2 text-sm text-neutral-700 whitespace-pre-wrap">
            {broadcast.content.text}
          </p>
        )}

        <div className="max-h-64 overflow-y-auto rounded-md border border-neutral-200 [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]">
          <table className="w-full text-left text-sm">
            <thead className="sticky top-0 bg-neutral-50 text-[12px] text-neutral-500">
              <tr>
                <th className="px-3 py-2 font-medium">Nomor</th>
                <th className="px-3 py-2 font-medium">Status</th>
                <th className="px-3 py-2 font-medium">Keterangan</th>
              </tr>
            </thead>
            <tbody>
              {recipients.length === 0 && (
                <tr>
                  <td colSpan={3} className="px-3 py-6 text-center text-neutral-500">
                    Belum ada penerima
                  </td>
                </tr>
              )}
              {recipients.map((r) => (
                <tr key={r.id} className="border-t border-neutral-100">
                  <td className="px-3 py-2 font-mono text-[13px]">{r.phone_number}</td>
                  <td className="px-3 py-2">
                    <Badge tone={tone(r.status)}>{recipientLabel[r.status]}</Badge>
                  </td>
                  <td className="px-3 py-2 text-[13px] text-neutral-500">{r.failure_reason ?? '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={onClose}>
            Tutup
          </Button>
          {canCancel && (
            <Button variant="outline" loading={loadingCancel} onClick={onCancel}>
              Batalkan sisa
            </Button>
          )}
        </div>
      </div>
    </Dialog>
  )
}
