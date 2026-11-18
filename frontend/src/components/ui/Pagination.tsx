import { ChevronLeft, ChevronRight } from 'lucide-react'
import { cn } from '../../lib/cn.ts'
import type { PageMeta } from '../../types/pagination.ts'
import IconButton from './IconButton.tsx'

type Props = {
  meta?: PageMeta | null
  page: number
  loading?: boolean
  onChange: (page: number) => void
  label?: string
  compact?: boolean
  className?: string
}

export default function Pagination({
  meta,
  page,
  loading = false,
  onChange,
  label,
  compact = false,
  className,
}: Props) {
  const totalPages = Math.max(meta?.total_pages ?? 0, 1)
  const current = meta?.page ?? page

  return (
    <div
      className={cn(
        'flex items-center justify-between gap-3 border-t border-neutral-200',
        compact ? 'h-11 px-3' : 'h-11 px-5',
        className,
      )}
    >
      <p className="min-w-0 truncate text-xs font-semibold text-neutral-500">
        {meta
          ? `Halaman ${current} dari ${totalPages}${label ? ` · ${meta.total} ${label}` : ''}`
          : '—'}
      </p>
      <div className="flex shrink-0 items-center gap-1.5">
        <IconButton
          label="Halaman sebelumnya"
          size="sm"
          variant="ghost"
          disabled={loading || current <= 1}
          onClick={() => onChange(current - 1)}
        >
          <ChevronLeft className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
        <span
          className={cn(
            'text-center text-xs font-semibold text-neutral-500',
            compact ? 'min-w-[2rem]' : 'min-w-[3rem]',
          )}
        >
          {current}
        </span>
        <IconButton
          label="Halaman berikutnya"
          size="sm"
          variant="ghost"
          disabled={loading || current >= totalPages}
          onClick={() => onChange(current + 1)}
        >
          <ChevronRight className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
      </div>
    </div>
  )
}
