import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

export type DataTableColumn<T> = {
  key: string
  header: ReactNode
  cell: (row: T) => ReactNode
  className?: string
  headerClassName?: string
}

type Props<T> = {
  columns: DataTableColumn<T>[]
  rows: T[]
  rowKey: (row: T) => string
  empty?: ReactNode
  className?: string
}

export default function DataTable<T>({
  columns,
  rows,
  rowKey,
  empty = 'Belum ada data',
  className,
}: Props<T>) {
  return (
    <table className={cn('w-full text-left text-sm', className)}>
      <thead className="sticky top-0 bg-neutral-50 text-[12px] text-neutral-500">
        <tr>
          {columns.map((column) => (
            <th key={column.key} className={cn('px-3 py-2 font-medium', column.headerClassName)}>
              {column.header}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.length === 0 ? (
          <tr>
            <td colSpan={columns.length} className="px-3 py-6 text-center text-neutral-500">
              {empty}
            </td>
          </tr>
        ) : (
          rows.map((row) => (
            <tr key={rowKey(row)} className="border-t border-neutral-100">
              {columns.map((column) => (
                <td key={column.key} className={cn('px-3 py-2', column.className)}>
                  {column.cell(row)}
                </td>
              ))}
            </tr>
          ))
        )}
      </tbody>
    </table>
  )
}
