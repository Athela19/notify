import type { ButtonHTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  selected?: boolean
}

export default function ListRowButton({
  selected = false,
  className,
  type = 'button',
  ...rest
}: Props) {
  return (
    <button
      type={type}
      className={cn(
        'flex w-full text-left transition duration-hover',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand-500',
        'disabled:cursor-not-allowed disabled:opacity-60',
        selected && 'bg-neutral-50',
        className,
      )}
      {...rest}
    />
  )
}
