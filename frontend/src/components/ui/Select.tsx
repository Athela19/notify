import { ChevronDown } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'
import { cn } from '../../lib/cn.ts'

export type SelectOption = {
  value: string
  label: string
}

export type SelectProps = {
  label: string
  options: SelectOption[]
  value: string
  onValueChange: (value: string) => void
  error?: string
  hint?: string
  id?: string
  hideLabel?: boolean
  disabled?: boolean
  placeholder?: string
  className?: string
}

export default function Select({
  label,
  options,
  value,
  onValueChange,
  error,
  hint,
  id,
  hideLabel = false,
  disabled = false,
  placeholder = 'Pilih…',
  className,
}: SelectProps) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const autoId = useId()
  const triggerId = id ?? autoId
  const listId = `${triggerId}-listbox`
  const messageId = `${triggerId}-message`
  const message = error ?? hint

  const selected = options.find((option) => option.value === value)
  const display = selected?.label ?? placeholder

  useEffect(() => {
    if (!open) {
      return
    }
    const onPointer = (event: MouseEvent) => {
      if (!root.current?.contains(event.target as Node)) {
        setOpen(false)
      }
    }
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  return (
    <div
      ref={root}
      className={cn(
        'relative',
        (!hideLabel || message) && 'space-y-1.5',
        open && 'z-50',
        className,
      )}
    >
      {!hideLabel && (
        <label
          id={`${triggerId}-label`}
          htmlFor={triggerId}
          className="block text-sm font-medium text-neutral-700"
        >
          {label}
        </label>
      )}

      <button
        id={triggerId}
        type="button"
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        aria-label={hideLabel ? label : undefined}
        aria-labelledby={hideLabel ? undefined : `${triggerId}-label`}
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? messageId : undefined}
        onClick={() => setOpen((current) => !current)}
        className={cn(
          'flex h-10 w-full items-center justify-between gap-2 rounded-md border bg-white px-3 text-left text-sm transition duration-hover',
          'focus:outline-none focus:ring-2 focus:ring-offset-0',
          'disabled:cursor-not-allowed disabled:bg-neutral-100 disabled:text-neutral-500',
          error
            ? 'border-danger focus:border-danger focus:ring-danger-bg'
            : 'border-neutral-200 hover:border-neutral-300 focus:border-brand-500 focus:ring-brand-100',
          open && !error && 'border-brand-500 ring-2 ring-brand-100',
        )}
      >
        <span className={cn('truncate', selected ? 'text-neutral-900' : 'text-neutral-400')}>
          {display}
        </span>
        <ChevronDown
          className={cn(
            'h-4 w-4 shrink-0 text-neutral-400 transition duration-hover',
            open && 'rotate-180',
          )}
          strokeWidth={1.75}
          aria-hidden="true"
        />
      </button>

      {open && (
        <div className="absolute left-0 right-0 z-[60] mt-1.5 overflow-hidden rounded-lg border border-neutral-200 bg-white p-1 shadow-dropdown">
          <ul
            id={listId}
            role="listbox"
            aria-label={label}
            className="max-h-60 overflow-y-auto [scrollbar-width:thin] [scrollbar-color:#cbd5e1_transparent]"
          >
            {options.map((option) => {
              const active = option.value === value
              return (
                <li key={option.value || '__empty'} role="presentation">
                  <button
                    type="button"
                    role="option"
                    aria-selected={active}
                    onClick={() => {
                      onValueChange(option.value)
                      setOpen(false)
                    }}
                    className={cn(
                      'relative flex h-9 w-full items-center rounded-md px-2 text-left text-sm transition duration-hover',
                      active
                        ? 'bg-brand-50 font-medium text-brand-600'
                        : 'text-neutral-700 hover:bg-neutral-50',
                    )}
                  >
                    <span className="truncate">{option.label}</span>
                  </button>
                </li>
              )
            })}
          </ul>
        </div>
      )}

      {message && (
        <p id={messageId} className={cn('text-[0.8125rem]', error ? 'text-danger' : 'text-neutral-500')}>
          {message}
        </p>
      )}
    </div>
  )
}
