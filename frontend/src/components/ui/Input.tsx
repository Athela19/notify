import { Eye, EyeOff } from 'lucide-react'
import { useId, useState } from 'react'
import type { InputHTMLAttributes, ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import IconButton from './IconButton.tsx'

export type InputProps = Omit<InputHTMLAttributes<HTMLInputElement>, 'id'> & {
  label: string
  error?: string
  hint?: string
  id?: string
  reveal?: boolean
  hideLabel?: boolean
  leading?: ReactNode
}

const fieldClass =
  'h-10 w-full rounded-md border bg-white px-3 text-sm text-neutral-900 transition duration-hover placeholder:text-neutral-400 focus:outline-none focus:ring-2 focus:ring-offset-0 disabled:cursor-not-allowed disabled:bg-neutral-100 disabled:text-neutral-500'

export default function Input({
  label,
  error,
  hint,
  id,
  className,
  reveal = false,
  hideLabel = false,
  leading,
  type,
  ...rest
}: InputProps) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  const message = error ?? hint
  const [visible, setVisible] = useState(false)
  const revealable = reveal && type === 'password'

  return (
    <div className={cn(!hideLabel || message ? 'space-y-1.5' : undefined)}>
      {!hideLabel && (
        <label htmlFor={inputId} className="block text-sm font-medium text-neutral-700">
          {label}
        </label>
      )}
      <div className="relative h-10">
        {hideLabel && (
          <label htmlFor={inputId} className="sr-only">
            {label}
          </label>
        )}
        {leading && (
          <span className="pointer-events-none absolute inset-y-0 left-0 flex w-10 items-center justify-center text-neutral-400">
            {leading}
          </span>
        )}
        <input
          id={inputId}
          type={revealable ? (visible ? 'text' : 'password') : type}
          aria-invalid={error ? true : undefined}
          aria-describedby={message ? messageId : undefined}
          className={cn(
            fieldClass,
            error
              ? 'border-danger focus:border-danger focus:ring-danger-bg'
              : 'border-neutral-200 focus:border-brand-500 focus:ring-brand-100',
            leading ? 'pl-9' : undefined,
            revealable ? 'pr-10' : undefined,
            className,
          )}
          {...rest}
        />
        {revealable && (
          <IconButton
            label={visible ? 'Sembunyikan password' : 'Tampilkan password'}
            variant="unstyled"
            size="none"
            onClick={() => setVisible((value) => !value)}
            aria-pressed={visible}
            className="absolute inset-y-0 right-0 flex w-10 items-center justify-center rounded-r-md text-neutral-400 transition duration-hover hover:text-neutral-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500"
          >
            {visible ? (
              <EyeOff className="h-[1.125rem] w-[1.125rem]" strokeWidth={1.75} aria-hidden="true" />
            ) : (
              <Eye className="h-[1.125rem] w-[1.125rem]" strokeWidth={1.75} aria-hidden="true" />
            )}
          </IconButton>
        )}
      </div>
      {message && (
        <p id={messageId} className={cn('text-[0.8125rem]', error ? 'text-danger' : 'text-neutral-500')}>
          {message}
        </p>
      )}
    </div>
  )
}
