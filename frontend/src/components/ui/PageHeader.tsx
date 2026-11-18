import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import Card from './Card.tsx'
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
    <>
      <header
        className={cn(
          'flex shrink-0 flex-row items-center justify-between gap-3',
          className,
        )}
      >
        <PageTitle
          title={title}
          description={description}
          className="shrink-0"
          titleClassName={titleClassName}
        />
        {actions && <div className="flex shrink-0 items-center justify-end">{actions}</div>}
      </header>
      {(toolbar || filters) && (
        <Card className="shrink-0">
          <div className="flex flex-col gap-3">
            {toolbar}
            {filters}
          </div>
        </Card>
      )}
    </>
  )
}
