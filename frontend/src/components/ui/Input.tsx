import { useId } from 'react'
import type { InputHTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = Omit<InputHTMLAttributes<HTMLInputElement>, 'id'> & {
  label: string
  error?: string
  hint?: string
  id?: string
}

export default function Input({ label, error, hint, id, className, ...rest }: Props) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  const message = error ?? hint

  return (
    <div className="space-y-1.5">
      <label htmlFor={inputId} className="block text-sm font-medium text-neutral-700">
        {label}
      </label>
      <input
        id={inputId}
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? messageId : undefined}
        className={cn(
          'h-10 w-full rounded-md border bg-white px-3 text-sm text-neutral-900 transition duration-hover',
          'placeholder:text-neutral-400',
          'focus:outline-none focus:ring-2 focus:ring-offset-0',
          error
            ? 'border-danger focus:border-danger focus:ring-red-100'
            : 'border-neutral-200 focus:border-brand-500 focus:ring-brand-100',
          'disabled:cursor-not-allowed disabled:bg-neutral-100 disabled:text-neutral-500',
          className,
        )}
        {...rest}
      />
      {message && (
        <p id={messageId} className={cn('text-[13px]', error ? 'text-danger' : 'text-neutral-500')}>
          {message}
        </p>
      )}
    </div>
  )
}
