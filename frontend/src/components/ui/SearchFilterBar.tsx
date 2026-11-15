import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = {
  search: ReactNode
  filters?: ReactNode
  className?: string
}

export default function SearchFilterBar({ search, filters, className }: Props) {
  return (
    <div
      className={cn(
        'flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center',
        className,
      )}
    >
      <div className="min-w-0 flex-1">{search}</div>
      {filters && (
        <div className="flex w-full shrink-0 flex-col gap-2 sm:w-auto sm:flex-row sm:items-center">
          {filters}
        </div>
      )}
    </div>
  )
}
