import { AlertCircle, CheckCircle2, Info, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type Tone = 'error' | 'success' | 'warning' | 'info'

type Props = {
  tone?: Tone
  title?: string
  children: ReactNode
  className?: string
}

const tones: Record<Tone, string> = {
  error: 'border-red-200 bg-danger-bg text-danger',
  success: 'border-green-200 bg-success-bg text-success',
  warning: 'border-amber-200 bg-warning-bg text-warning',
  info: 'border-blue-200 bg-info-bg text-info',
}

const icons = {
  error: AlertCircle,
  success: CheckCircle2,
  warning: TriangleAlert,
  info: Info,
}

export default function Alert({ tone = 'info', title, children, className }: Props) {
  const Icon = icons[tone]
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      className={cn('flex gap-3 rounded-md border p-3 text-sm', tones[tone], className)}
    >
      <Icon className="mt-0.5 h-[1.125rem] w-[1.125rem] shrink-0" strokeWidth={1.75} aria-hidden="true" />
      <div className="space-y-0.5">
        {title && <p className="font-semibold">{title}</p>}
        <div className="leading-relaxed">{children}</div>
      </div>
    </div>
  )
}
