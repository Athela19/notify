import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import Card from './Card.tsx'
import Skeleton from './Skeleton.tsx'

export type StatTone = 'brand' | 'success' | 'warning' | 'danger' | 'neutral'

type Props = {
  label: string
  value: ReactNode
  icon: LucideIcon
  hint?: ReactNode
  tone?: StatTone
  loading?: boolean
  action?: ReactNode
  className?: string
}

const tones: Record<StatTone, string> = {
  brand: 'bg-brand-50 text-brand-600',
  success: 'bg-success-bg text-success',
  warning: 'bg-warning-bg text-warning',
  danger: 'bg-danger-bg text-danger',
  neutral: 'bg-neutral-100 text-neutral-500',
}

export default function StatCard({
  label,
  value,
  icon: Icon,
  hint,
  tone = 'brand',
  loading = false,
  action,
  className,
}: Props) {
  return (
    <Card
      className={cn('flex min-h-[8.75rem] flex-col', className)}
      aria-busy={loading || undefined}
    >
      <div className="flex items-start justify-between gap-3">
        <p className="text-[0.8125rem] font-medium text-neutral-500">{label}</p>
        <span
          className={cn(
            'flex h-12 w-12 shrink-0 items-center justify-center rounded-lg',
            tones[tone],
          )}
        >
          <Icon className="h-[1.375rem] w-[1.375rem]" strokeWidth={1.75} aria-hidden="true" />
        </span>
      </div>

      {loading ? (
        <Skeleton className="mt-3 h-8 w-20" />
      ) : (
        <p className="tabular mt-3 text-[1.875rem] font-bold leading-9 text-neutral-900">{value}</p>
      )}

      {hint && <p className="mt-1 text-xs text-neutral-400">{hint}</p>}
      {action && <div className="mt-auto pt-3">{action}</div>}
    </Card>
  )
}
