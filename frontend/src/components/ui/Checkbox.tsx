import { useId } from 'react'
import type { InputHTMLAttributes, ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

export type CheckboxProps = Omit<InputHTMLAttributes<HTMLInputElement>, 'id' | 'type'> & {
  label: ReactNode
  description?: ReactNode
  error?: string
  hint?: string
  id?: string
  containerClassName?: string
  labelClassName?: string
}

export default function Checkbox({
  label,
  description,
  error,
  hint,
  id,
  className,
  containerClassName,
  labelClassName,
  disabled,
  ...rest
}: CheckboxProps) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  const message = error ?? hint

  return (
    <div className={cn('space-y-1.5', containerClassName)}>
      <label
        htmlFor={inputId}
        className={cn(
          'flex cursor-pointer items-start gap-2.5 text-sm',
          disabled && 'cursor-not-allowed opacity-60',
          labelClassName,
        )}
      >
        <input
          id={inputId}
          type="checkbox"
          disabled={disabled}
          aria-invalid={error ? true : undefined}
          aria-describedby={message ? messageId : undefined}
          className={cn(
            'mt-0.5 h-4 w-4 shrink-0 rounded border-neutral-300 accent-brand-600',
            'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:ring-offset-2',
            'disabled:cursor-not-allowed',
            className,
          )}
          {...rest}
        />
        <span className="min-w-0">
          <span className="block font-medium text-neutral-900">{label}</span>
          {description && (
            <span className="mt-0.5 block text-xs leading-5 text-neutral-500">{description}</span>
          )}
        </span>
      </label>
      {message && (
        <p id={messageId} className={cn('text-[0.8125rem]', error ? 'text-danger' : 'text-neutral-500')}>
          {message}
        </p>
      )}
    </div>
  )
}
