import { forwardRef } from 'react'
import type { ButtonHTMLAttributes, ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

export type IconButtonVariant = 'ghost' | 'outline' | 'primary' | 'danger' | 'unstyled'
export type IconButtonSize = 'sm' | 'md' | 'lg' | 'none'

type Props = Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'aria-label'> & {
  label: string
  variant?: IconButtonVariant
  size?: IconButtonSize
  children?: ReactNode
}

const variants: Record<IconButtonVariant, string> = {
  ghost: 'text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700',
  outline: 'border border-neutral-200 bg-white text-neutral-600 hover:bg-neutral-50',
  primary: 'bg-brand-500 text-white hover:bg-brand-600',
  danger: 'text-danger hover:bg-danger-bg',
  unstyled: '',
}

const sizes: Record<IconButtonSize, string> = {
  sm: 'h-8 w-8',
  md: 'h-10 w-10',
  lg: 'h-11 w-11',
  none: '',
}

const IconButton = forwardRef<HTMLButtonElement, Props>(function IconButton(
  {
    label,
    variant = 'ghost',
    size = 'md',
    className,
    type = 'button',
    title,
    children,
    ...rest
  },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      aria-label={label}
      title={title ?? label}
      className={cn(
        'inline-flex items-center justify-center rounded-md transition duration-hover',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:ring-offset-2',
        'disabled:cursor-not-allowed disabled:opacity-50',
        variants[variant],
        sizes[size],
        className,
      )}
      {...rest}
    >
      {children}
    </button>
  )
})

export default IconButton
