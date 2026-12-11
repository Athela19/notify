import { Link } from 'react-router-dom'
import { cn } from '../../lib/cn.ts'
import { APP_NAME } from '../../lib/env.ts'

type Props = {
  to?: string
  compact?: boolean
  variant?: 'light' | 'dark'
  className?: string
}

export default function Logo({
  to = '/',
  compact = false,
  variant = 'light',
  className,
}: Props) {
  return (
    <Link
      to={to}
      aria-label={APP_NAME}
      className={cn(
        'inline-flex items-center rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500',
        className,
      )}
    >
      <img
        src="/logo.png"
        alt=""
        className={cn(
          'object-contain object-center',
          compact ? 'h-8 w-auto max-w-[2.5rem]' : 'h-[2.925rem] w-auto max-w-[12.025rem]',
          variant === 'dark' && 'brightness-0 invert',
        )}
      />
    </Link>
  )
}
