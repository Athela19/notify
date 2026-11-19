import { useCallback, useEffect, useRef, useState } from 'react'
import type { PageMeta } from '../types/pagination.ts'

type Options = {
  initialFilters?: Record<string, string>
  searchDelay?: number
}

export function useListState({ initialFilters = {}, searchDelay = 300 }: Options = {}) {
  const initial = useRef(initialFilters)
  const [queryInput, setQueryInput] = useState('')
  const [query, setQuery] = useState('')
  const [filters, setFilters] = useState<Record<string, string>>(initial.current)
  const [page, setPage] = useState(1)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(queryInput.trim())
      setPage(1)
    }, searchDelay)
    return () => window.clearTimeout(timer)
  }, [queryInput, searchDelay])

  const setFilter = useCallback((key: string, value: string) => {
    setFilters((prev) => ({ ...prev, [key]: value }))
    setPage(1)
  }, [])

  const clearFilters = useCallback(() => {
    setQueryInput('')
    setQuery('')
    setFilters(initial.current)
    setPage(1)
  }, [])

  return {
    queryInput,
    setQueryInput,
    query,
    filters,
    setFilter,
    clearFilters,
    page,
    setPage,
  }
}

type MobileRowsOptions<T> = {
  items: T[]
  page: number
  meta?: PageMeta | null
  itemKey: (item: T) => string
}

export function useMobileRows<T>({ items, page, meta, itemKey }: MobileRowsOptions<T>) {
  const keyRef = useRef(itemKey)
  keyRef.current = itemKey
  const pageRows = useRef(new Map<number, T[]>())
  const [rows, setRows] = useState<T[]>([])

  useEffect(() => {
    if (!meta || meta.page !== page) {
      return
    }
    if (page === 1) {
      pageRows.current = new Map([[1, items]])
      setRows(items)
      return
    }

    pageRows.current.set(page, items)
    const merged = new Map<string, T>()
    const pages = [...pageRows.current.entries()].sort(([a], [b]) => a - b)
    for (const [, pageItems] of pages) {
      for (const item of pageItems) {
        merged.set(keyRef.current(item), item)
      }
    }
    setRows([...merged.values()])
  }, [items, page, meta])

  return {
    items: rows,
    hasMore: Boolean(meta && meta.page < meta.total_pages),
  }
}
