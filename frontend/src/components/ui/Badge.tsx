import type { HTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'
import type { StatusTone } from '../../lib/status.ts'

type Props = HTMLAttributes<HTMLSpanElement> & {
  tone?: StatusTone
}

const tones: Record<StatusTone, string> = {
  success: 'bg-success-bg text-success',
  warning: 'bg-warning-bg text-warning',
  error: 'bg-danger-bg text-danger',
  info: 'bg-info-bg text-info',
  neutral: 'bg-neutral-100 text-neutral-600',
}

export default function Badge({ tone = 'neutral', className, children, ...rest }: Props) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 rounded-sm px-2.5 py-1 text-xs font-medium',
        tones[tone],
        className,
      )}
      {...rest}
    >
      {children}
    </span>
  )
}
