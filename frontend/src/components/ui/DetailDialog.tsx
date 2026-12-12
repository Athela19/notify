import type { ReactNode } from 'react'
import Dialog from './Dialog.tsx'

type Props = {
  open: boolean
  title?: string
  onClose: () => void
  loading?: boolean
  error?: ReactNode
  className?: string
  children?: ReactNode
}

export default function DetailDialog({
  open,
  title = 'Detail',
  onClose,
  loading = false,
  error,
  className,
  children,
}: Props) {
  return (
    <Dialog open={open} title={title} onClose={onClose} className={className}>
      {loading && (
        <div className="space-y-3">
          <div className="h-5 w-32 animate-pulse rounded bg-neutral-200" />
          <div className="h-5 w-40 animate-pulse rounded bg-neutral-200" />
        </div>
      )}
      {!loading &&
        error &&
        (typeof error === 'string' ? <p className="text-sm text-danger">{error}</p> : error)}
      {!loading && !error && children}
    </Dialog>
  )
}
