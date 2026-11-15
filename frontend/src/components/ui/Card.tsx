import type { HTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = HTMLAttributes<HTMLDivElement> & {
  padding?: 'none' | 'sm' | 'md' | 'lg'
}

const paddings = {
  none: '',
  sm: 'p-4',
  md: 'p-5',
  lg: 'p-6',
}

export default function Card({ className, padding = 'md', children, ...rest }: Props) {
  return (
    <div
      className={cn(
        'rounded-lg border border-neutral-200 bg-white shadow-card',
        paddings[padding],
        className,
      )}
      {...rest}
    >
      {children}
    </div>
  )
}
