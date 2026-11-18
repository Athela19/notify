import { cn } from '../../lib/cn.ts'
import Card from './Card.tsx'
import Skeleton from './Skeleton.tsx'

type RowsProps = {
  gridCols: string
  columns: string[]
  rows?: number
}

type CardsProps = {
  cards?: number
}

export function ListRowsSkeleton({ gridCols, columns, rows = 8 }: RowsProps) {
  return (
    <>
      {Array.from({ length: rows }).map((_, i) => (
        <div
          key={i}
          className={cn(gridCols, 'h-12 items-center border-b border-neutral-200 px-5')}
        >
          {columns.map((width, j) => (
            <Skeleton key={j} className={width} />
          ))}
        </div>
      ))}
    </>
  )
}

export function ListCardsSkeleton({ cards = 6 }: CardsProps) {
  return (
    <>
      {Array.from({ length: cards }).map((_, i) => (
        <div key={i} className="space-y-3 rounded-lg border border-neutral-200 bg-white p-4">
          <Skeleton className="h-4 w-2/3" />
          <Skeleton className="h-3 w-1/2" />
          <Skeleton className="h-5 w-24 rounded-full" />
        </div>
      ))}
    </>
  )
}

export default function DataListSkeleton({ gridCols, columns, rows, cards }: RowsProps & CardsProps) {
  return (
    <>
      <Card padding="none" className="hidden min-h-0 flex-1 flex-col overflow-hidden md:flex">
        <div className="min-h-0 flex-1 overflow-hidden" aria-hidden="true">
          <ListRowsSkeleton gridCols={gridCols} columns={columns} rows={rows} />
        </div>
      </Card>
      <div className="flex min-h-0 flex-1 flex-col md:hidden">
        <Card padding="none" className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <div className="min-h-0 flex-1 space-y-3 overflow-hidden p-4" aria-hidden="true">
            <ListCardsSkeleton cards={cards} />
          </div>
        </Card>
      </div>
    </>
  )
}
