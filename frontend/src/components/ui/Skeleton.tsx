import { cn } from '../../lib/cn.ts'

type Props = {
  className?: string
}

export default function Skeleton({ className }: Props) {
  return (
    <div
      className={cn('animate-pulse rounded-md bg-neutral-100', className)}
      aria-hidden="true"
    />
  )
}

export function SkeletonLines({
  rows = 3,
  className,
}: {
  rows?: number
  className?: string
}) {
  return (
    <div className={cn('space-y-3', className)}>
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton key={i} className="h-4 w-full" />
      ))}
    </div>
  )
}
