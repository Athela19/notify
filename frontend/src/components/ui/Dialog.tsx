import { X } from 'lucide-react'
import { useEffect, useId, useRef } from 'react'
import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import IconButton from './IconButton.tsx'

type Props = {
  open: boolean
  title: string
  description?: string
  header?: ReactNode
  onClose: () => void
  children: ReactNode
  className?: string
}

export default function Dialog({ open, title, description, header, onClose, children, className }: Props) {
  const titleId = useId()
  const descriptionId = useId()
  const panelRef = useRef<HTMLDivElement>(null)
  const bodyRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) {
      return
    }
    const previous = document.activeElement as HTMLElement | null
    const body = bodyRef.current
    const focusable =
      body?.querySelector<HTMLElement>(
        'input:not([disabled]), select:not([disabled]), textarea:not([disabled]), button:not([disabled]), [href], [tabindex]:not([tabindex="-1"])',
      ) ??
      panelRef.current?.querySelector<HTMLElement>(
        'button:not([disabled]), [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
      )
    focusable?.focus()

    function onKey(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        onClose()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('keydown', onKey)
      previous?.focus()
    }
  }, [open, onClose])

  if (!open) {
    return null
  }

  return (
    <div className="fixed inset-0 z-[70] flex items-center justify-center p-4">
      <IconButton
        label="Tutup dialog"
        variant="unstyled"
        size="none"
        className="absolute inset-0 bg-neutral-900/40"
        onClick={onClose}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={description ? descriptionId : undefined}
        className={cn(
          'relative z-10 max-h-[calc(100dvh-2rem)] w-full max-w-md overflow-y-auto rounded-xl border border-neutral-200 bg-white p-6 shadow-dropdown',
          className,
        )}
      >
        <div className="mb-4 flex items-start justify-between gap-3">
          <div className="space-y-1">
            <h2 id={titleId} className="text-lg font-semibold text-neutral-900">
              {title}
            </h2>
            {description && (
              <p id={descriptionId} className="text-sm text-neutral-500">
                {description}
              </p>
            )}
          </div>
          <IconButton
            label="Tutup"
            variant="ghost"
            size="sm"
            onClick={onClose}
          >
            <X className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
          </IconButton>
        </div>
        <div ref={bodyRef}>
          {header && <div className="mb-4">{header}</div>}
          {children}
        </div>
      </div>
    </div>
  )
}
