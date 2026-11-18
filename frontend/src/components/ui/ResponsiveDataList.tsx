import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import DataList, {
  DataListCard,
  DataListHeader,
  DataListRow,
  type DataListColumn,
} from './DataList.tsx'
import { ListCardsSkeleton, ListRowsSkeleton } from './DataListSkeleton.tsx'

type Props<T> = {
  items: T[]
  itemKey: (item: T) => string
  columns: DataListColumn[]
  gridCols: string
  skeletonColumns: string[]
  renderRow: (item: T) => ReactNode
  renderCard: (item: T) => ReactNode
  empty: ReactNode
  footer?: ReactNode
  loading?: boolean
  busy?: boolean
  ariaLabel: string
  mobileBodyClassName?: string
}

export default function ResponsiveDataList<T>({
  items,
  itemKey,
  columns,
  gridCols,
  skeletonColumns,
  renderRow,
  renderCard,
  empty,
  footer,
  loading = false,
  busy,
  ariaLabel,
  mobileBodyClassName,
}: Props<T>) {
  const isEmpty = !loading && items.length === 0
  const isBusy = busy ?? loading

  return (
    <>
      <DataList
        className="hidden md:flex"
        header={<DataListHeader gridCols={gridCols} columns={columns} />}
        footer={footer}
        busy={isBusy}
        role="rowgroup"
        ariaLabel={ariaLabel}
      >
        {loading && <ListRowsSkeleton gridCols={gridCols} columns={skeletonColumns} />}
        {isEmpty && empty}
        {!loading &&
          !isEmpty &&
          items.map((item) => (
            <DataListRow key={itemKey(item)} gridCols={gridCols}>
              {renderRow(item)}
            </DataListRow>
          ))}
      </DataList>

      <div className="flex min-h-0 flex-1 flex-col md:hidden">
        <DataList
          bodyClassName={cn('space-y-3 p-4', mobileBodyClassName)}
          footer={footer}
          busy={isBusy}
          ariaLabel={ariaLabel}
        >
          {loading && <ListCardsSkeleton />}
          {isEmpty && empty}
          {!loading &&
            !isEmpty &&
            items.map((item) => (
              <DataListCard key={itemKey(item)}>{renderCard(item)}</DataListCard>
            ))}
        </DataList>
      </div>
    </>
  )
}
