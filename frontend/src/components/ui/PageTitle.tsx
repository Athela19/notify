import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type Size = 'page' | 'section' | 'auth'

type Props = {
  title: ReactNode
  description?: ReactNode
  as?: 'h1' | 'h2' | 'h3'
  size?: Size
  className?: string
  titleClassName?: string
  descriptionClassName?: string
}

const sizes: Record<Size, string> = {
  page: 'text-[1.75rem] font-bold leading-9',
  section: 'text-[1.25rem] font-semibold leading-7',
  auth: 'text-[1.375rem] font-semibold leading-[1.875rem]',
}

export default function PageTitle({
  title,
  description,
  as: Tag = 'h1',
  size = 'page',
  className,
  titleClassName,
  descriptionClassName,
}: Props) {
  return (
    <div className={cn('min-w-0 space-y-1', className)}>
      <Tag className={cn(sizes[size], 'text-neutral-900', titleClassName)}>{title}</Tag>
      {description && (
        <p className={cn('text-[0.8125rem] leading-5 text-neutral-500', descriptionClassName)}>
          {description}
        </p>
      )}
    </div>
  )
}
