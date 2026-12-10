import { useId } from 'react'
import type { TextareaHTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'

export type TextareaProps = Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'id'> & {
  label: string
  error?: string
  hint?: string
  id?: string
  hideLabel?: boolean
}

const fieldClass =
  'w-full rounded-md border border-neutral-200 bg-white px-3 py-2 text-sm text-neutral-900 transition duration-hover placeholder:text-neutral-400 focus:border-brand-500 focus:outline-none focus:ring-2 focus:ring-brand-100'

export default function Textarea({
  label,
  error,
  hint,
  id,
  className,
  hideLabel = false,
  ...rest
}: TextareaProps) {
  const autoId = useId()
  const textareaId = id ?? autoId
  const messageId = `${textareaId}-message`
  const message = error ?? hint

  return (
    <div className={cn(!hideLabel || message ? 'space-y-1.5' : undefined)}>
      <label
        htmlFor={textareaId}
        className={hideLabel ? 'sr-only' : 'block text-sm font-medium text-neutral-700'}
      >
        {label}
      </label>
      <textarea
        id={textareaId}
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? messageId : undefined}
        className={cn(
          fieldClass,
          error
            ? 'border-danger focus:border-danger focus:ring-danger-bg'
            : 'border-neutral-200 focus:border-brand-500 focus:ring-brand-100',
          className,
        )}
        {...rest}
      />
      {message && (
        <p id={messageId} className={cn('text-[0.8125rem]', error ? 'text-danger' : 'text-neutral-500')}>
          {message}
        </p>
      )}
    </div>
  )
}
