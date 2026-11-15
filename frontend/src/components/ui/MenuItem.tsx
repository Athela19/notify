import type { ButtonHTMLAttributes } from 'react'
import { Link, type LinkProps } from 'react-router-dom'
import { cn } from '../../lib/cn.ts'

const base =
  'relative flex h-10 w-full items-center gap-2 px-3 text-left text-sm transition duration-hover focus-visible:outline-none'

type MenuItemProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  danger?: boolean
}

export default function MenuItem({
  danger = false,
  className,
  type = 'button',
  ...rest
}: MenuItemProps) {
  return (
    <button
      type={type}
      className={cn(
        base,
        danger
          ? 'text-danger hover:bg-danger-bg focus-visible:bg-danger-bg'
          : 'text-neutral-800 hover:bg-neutral-50 focus-visible:bg-neutral-50',
        className,
      )}
      {...rest}
    />
  )
}

type MenuLinkProps = Omit<LinkProps, 'className'> & {
  danger?: boolean
  className?: string
}

export function MenuLink({ danger = false, className, ...rest }: MenuLinkProps) {
  return (
    <Link
      className={cn(
        base,
        danger
          ? 'text-danger hover:bg-danger-bg focus-visible:bg-danger-bg'
          : 'text-neutral-700 hover:bg-neutral-50 focus-visible:bg-neutral-50',
        className,
      )}
      {...rest}
    />
  )
}
