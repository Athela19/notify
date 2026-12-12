import type { KeyboardEvent as ReactKeyboardEvent, ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import Card from './Card.tsx'

type Props = {
  children: ReactNode
  header?: ReactNode
  footer?: ReactNode
  className?: string
  bodyClassName?: string
  ariaLabel?: string
  busy?: boolean
  role?: string
}

export default function DataList({
  children,
  header,
  footer,
  className,
  bodyClassName,
  ariaLabel,
  busy,
  role,
}: Props) {
  return (
    <Card padding="none" className={cn('flex min-h-0 flex-1 flex-col overflow-hidden', className)}>
      {header}
      <div
        className={cn('ui-scroll relative min-h-0 flex-1 overflow-auto', bodyClassName)}
        role={role}
        aria-label={ariaLabel}
        aria-busy={busy || undefined}
      >
        {children}
      </div>
      {footer}
    </Card>
  )
}

export type DataListColumn = {
  label: ReactNode
  className?: string
}

export function DataListHeader({
  gridCols,
  columns,
  className,
}: {
  gridCols: string
  columns: DataListColumn[]
  className?: string
}) {
  return (
    <div
      className={cn(
        gridCols,
        'h-11 shrink-0 items-center border-b border-neutral-200 px-5 text-xs font-semibold text-neutral-500',
        className,
      )}
      role="row"
    >
      {columns.map((column, index) => (
        <span key={index} role="columnheader" className={column.className}>
          {column.label}
        </span>
      ))}
    </div>
  )
}

export function DataListRow({
  gridCols,
  children,
  className,
  onClick,
}: {
  gridCols: string
  children: ReactNode
  className?: string
  onClick?: () => void
}) {
  const interactive = onClick
    ? {
        tabIndex: 0,
        onClick,
        onKeyDown: (event: ReactKeyboardEvent<HTMLDivElement>) => {
          if (event.target !== event.currentTarget) {
            return
          }
          if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault()
            onClick()
          }
        },
      }
    : {}
  return (
    <div
      className={cn(
        gridCols,
        'h-12 items-center border-b border-neutral-200 px-5 text-sm last:border-b-0',
        onClick && 'cursor-pointer transition-colors hover:bg-neutral-50',
        className,
      )}
      role="row"
      {...interactive}
    >
      {children}
    </div>
  )
}

export function DataListCard({
  children,
  className,
}: {
  children: ReactNode
  className?: string
}) {
  return (
    <div className={cn('space-y-3 rounded-lg border border-neutral-200 bg-white p-4', className)}>
      {children}
    </div>
  )
}
