import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type Size = 'page' | 'section' | 'auth'

type Props = {
  title: ReactNode
  as?: 'h1' | 'h2' | 'h3'
  size?: Size
  className?: string
  titleClassName?: string
}

const sizes: Record<Size, string> = {
  page: 'text-[1.75rem] font-bold leading-9',
  section: 'text-[1.25rem] font-semibold leading-7',
  auth: 'text-[1.375rem] font-semibold leading-[1.875rem]',
}

export default function PageTitle({
  title,
  as: Tag = 'h1',
  size = 'page',
  className,
  titleClassName,
}: Props) {
  return (
    <div className={cn('min-w-0', className)}>
      <Tag className={cn(sizes[size], 'text-neutral-900', titleClassName)}>{title}</Tag>
    </div>
  )
}
