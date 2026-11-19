import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import Card from './Card.tsx'
import PageTitle from './PageTitle.tsx'
import SearchFilterBar from './SearchFilterBar.tsx'

type Props = {
  title: string
  description?: string
  search?: ReactNode
  filters?: ReactNode
  toolbar?: ReactNode
  actions?: ReactNode
  className?: string
  titleClassName?: string
}

export default function PageHeader({
  title,
  description,
  search,
  filters,
  toolbar,
  actions,
  className,
  titleClassName,
}: Props) {
  const hasToolbar = Boolean(toolbar || search || filters)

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
      {hasToolbar && (
        <Card className="shrink-0">
          <div className="flex flex-col gap-3">
            {toolbar}
            {(search || filters) && <SearchFilterBar search={search} filters={filters} />}
          </div>
        </Card>
      )}
    </>
  )
}
