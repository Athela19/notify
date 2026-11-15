import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = {
  children: ReactNode
  variant?: 'inline' | 'grid' | 'header'
  className?: string
}

const variants = {
  inline: 'flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center',
  grid: 'grid shrink-0 gap-3 border-b border-neutral-200 p-3 sm:grid-cols-2 lg:grid-cols-5',
  header: 'grid min-w-0 flex-1 shrink-0 gap-3 sm:grid-cols-2 lg:grid-cols-5',
}

export default function ListToolbar({ children, variant = 'inline', className }: Props) {
  return <div className={cn(variants[variant], className)}>{children}</div>
}
