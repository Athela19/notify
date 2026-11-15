import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = {
  children: ReactNode
  className?: string
  as?: 'li' | 'div'
}

export default function ListRow({ children, className, as: Tag = 'li' }: Props) {
  return (
    <Tag
      className={cn(
        'flex items-start justify-between gap-3 border-b border-neutral-100 px-5 py-3 last:border-b-0',
        className,
      )}
    >
      {children}
    </Tag>
  )
}
