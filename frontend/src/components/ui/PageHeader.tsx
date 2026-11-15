import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import PageTitle from './PageTitle.tsx'

type Props = {
  title: string
  description?: string
  toolbar?: ReactNode
  actions?: ReactNode
  filters?: ReactNode
  className?: string
  titleClassName?: string
}

export default function PageHeader({
  title,
  description,
  toolbar,
  actions,
  filters,
  className,
  titleClassName,
}: Props) {
  return (
    <header className={cn('flex shrink-0 flex-col gap-3', className)}>
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <PageTitle
          title={title}
          description={description}
          className="shrink-0"
          titleClassName={titleClassName}
        />
        {(toolbar || actions) && (
          <div className="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-center sm:justify-end lg:max-w-4xl">
            {toolbar}
            {actions}
          </div>
        )}
      </div>
      {filters && <div className="min-w-0">{filters}</div>}
    </header>
  )
}
