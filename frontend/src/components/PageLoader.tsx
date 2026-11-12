import { Loader2 } from 'lucide-react'
import { cn } from '../lib/cn.ts'

type Props = {
  label?: string
  className?: string
}

export default function PageLoader({ label = 'Memuat', className }: Props) {
  return (
    <div
      role="status"
      aria-live="polite"
      className={cn(
        'flex min-h-[240px] w-full flex-1 items-center justify-center self-stretch',
        className,
      )}
    >
      <Loader2 className="h-6 w-6 animate-spin text-brand-500" aria-hidden="true" />
      <span className="sr-only">{label}</span>
    </div>
  )
}
