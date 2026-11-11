import { MessageSquare } from 'lucide-react'
import { Link } from 'react-router-dom'
import { cn } from '../lib/cn.ts'
import { APP_NAME } from '../lib/env.ts'

type Props = {
  to?: string
  compact?: boolean
  className?: string
}

export default function Logo({ to = '/', compact = false, className }: Props) {
  const content = (
    <>
      <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-brand-500 text-white">
        <MessageSquare className="h-[18px] w-[18px]" strokeWidth={2} aria-hidden="true" />
      </span>
      {!compact && (
        <span className="text-lg font-bold tracking-tight text-neutral-900">{APP_NAME}</span>
      )}
    </>
  )

  return (
    <Link
      to={to}
      aria-label={APP_NAME}
      className={cn('inline-flex items-center gap-2 rounded-md', className)}
    >
      {content}
    </Link>
  )
}
