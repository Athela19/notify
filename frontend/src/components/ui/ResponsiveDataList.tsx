import { useEffect, useRef } from 'react'
import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import DataList, {
  DataListCard,
  DataListHeader,
  DataListRow,
  type DataListColumn,
} from './DataList.tsx'
import { ListCardsSkeleton, ListRowsSkeleton } from './DataListSkeleton.tsx'

export type MobileInfinite<T> = {
  items: T[]
  hasMore: boolean
  loadingMore?: boolean
  onLoadMore: () => void
}

type Props<T> = {
  items: T[]
  itemKey: (item: T) => string
  columns: DataListColumn[]
  gridCols: string
  skeletonColumns: string[]
  renderRow: (item: T) => ReactNode
  renderCard: (item: T) => ReactNode
  empty: ReactNode
  error?: ReactNode
  footer?: ReactNode
  header?: ReactNode
  loading?: boolean
  busy?: boolean
  ariaLabel: string
  mobileBodyClassName?: string
  mobile?: MobileInfinite<T>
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
  error,
  footer,
  header,
  loading = false,
  busy,
  ariaLabel,
  mobileBodyClassName,
  mobile,
}: Props<T>) {
  const sentinelRef = useRef<HTMLDivElement>(null)
  const mobileItems = mobile?.items ?? items
  const hasError = Boolean(error)
  const isEmpty = !loading && !hasError && items.length === 0
  const mobileEmpty = !loading && !hasError && mobileItems.length === 0
  const isBusy = busy ?? loading
  const mobileBusy = busy ?? (loading || mobile?.loadingMore)

  useEffect(() => {
    if (!mobile?.hasMore) {
      return
    }
    const element = sentinelRef.current
    if (!element) {
      return
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && !mobile.loadingMore) {
          mobile.onLoadMore()
        }
      },
      { rootMargin: '20%', threshold: 0 },
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [mobile?.hasMore, mobile?.loadingMore, mobile?.onLoadMore])

  return (
    <>
      <DataList
        className="hidden md:flex"
        header={
          <>
            {header}
            <DataListHeader gridCols={gridCols} columns={columns} />
          </>
        }
        footer={footer}
        busy={isBusy}
        role="rowgroup"
        ariaLabel={ariaLabel}
      >
        {error}
        {!hasError && loading && <ListRowsSkeleton gridCols={gridCols} columns={skeletonColumns} />}
        {!hasError && isEmpty && empty}
        {!hasError &&
          !loading &&
          !isEmpty &&
          items.map((item) => (
            <DataListRow key={itemKey(item)} gridCols={gridCols}>
              {renderRow(item)}
            </DataListRow>
          ))}
      </DataList>

      <div className="flex min-h-0 flex-1 flex-col md:hidden">
        <DataList
          header={header}
          bodyClassName={cn('space-y-3 p-4', mobileBodyClassName)}
          footer={mobile ? undefined : footer}
          busy={mobileBusy}
          ariaLabel={ariaLabel}
        >
          {error}
          {!hasError && loading && mobileItems.length === 0 && <ListCardsSkeleton />}
          {!hasError && mobileEmpty && empty}
          {!hasError &&
            (!loading || mobileItems.length > 0) &&
            mobileItems.map((item) => (
              <DataListCard key={itemKey(item)}>{renderCard(item)}</DataListCard>
            ))}
          {!hasError && mobile?.hasMore && (
            <div
              ref={sentinelRef}
              className="flex items-center justify-center py-2 text-[0.75rem] text-neutral-400"
            >
              {mobile.loadingMore ? 'Memuat…' : ''}
            </div>
          )}
        </DataList>
      </div>
    </>
  )
}
