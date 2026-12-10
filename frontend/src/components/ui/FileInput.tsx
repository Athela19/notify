import { forwardRef, useId } from 'react'
import type { InputHTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'

export type FileInputProps = Omit<InputHTMLAttributes<HTMLInputElement>, 'id' | 'type'> & {
  label: string
  error?: string
  hint?: string
  id?: string
  hideLabel?: boolean
  containerClassName?: string
}

const fieldClass =
  'block w-full text-sm text-neutral-600 file:mr-3 file:rounded-md file:border-0 file:bg-neutral-100 file:px-3 file:py-2 file:text-sm file:font-medium file:text-neutral-700'

const FileInput = forwardRef<HTMLInputElement, FileInputProps>(function FileInput(
  {
    label,
    error,
    hint,
    id,
    className,
    containerClassName,
    hideLabel = false,
    ...rest
  },
  ref,
) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  const message = error ?? hint

  return (
    <div className={cn(!hideLabel || message ? 'space-y-1.5' : undefined, containerClassName)}>
      <label
        htmlFor={inputId}
        className={hideLabel ? 'sr-only' : 'block text-sm font-medium text-neutral-700'}
      >
        {label}
      </label>
      <input
        ref={ref}
        id={inputId}
        type="file"
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? messageId : undefined}
        className={cn(
          fieldClass,
          error ? 'text-danger' : undefined,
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
})

export default FileInput
