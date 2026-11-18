import { AlertCircle, Check, CheckCheck, CircleSlash, Clock, type LucideIcon } from 'lucide-react'
import { cn } from '../../lib/cn.ts'

type Props = {
  status: string
  className?: string
}

const icons: Record<string, LucideIcon> = {
  queued: Clock,
  processing: Clock,
  sent: Check,
  delivered: CheckCheck,
  read: CheckCheck,
  failed: AlertCircle,
  cancelled: CircleSlash,
}

const titles: Record<string, string> = {
  queued: 'Belum terkirim',
  processing: 'Belum terkirim',
  sent: 'Terkirim ke server, menunggu perangkat penerima',
  delivered: 'Diterima perangkat penerima',
  read: 'Sudah dibaca',
  failed: 'Gagal terkirim',
  cancelled: 'Dibatalkan',
}

export default function MessageStatusIcon({ status, className }: Props) {
  const Icon = icons[status]
  if (!Icon) {
    return null
  }
  const title = titles[status] ?? status
  return (
    <span role="img" title={title} aria-label={title} className="inline-flex">
      <Icon
        aria-hidden="true"
        strokeWidth={2}
        className={cn(
          'h-3.5 w-3.5 shrink-0',
          status === 'read' && 'text-[#93C5FD]',
          className,
        )}
      />
    </span>
  )
}
