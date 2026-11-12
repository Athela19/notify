import type { HTMLAttributes } from 'react'
import { cn } from '../../lib/cn.ts'

type Props = HTMLAttributes<HTMLDivElement>

export default function Card({ className, children, ...rest }: Props) {
  return (
    <div
      className={cn('rounded-lg border border-neutral-200 bg-white p-5 shadow-card', className)}
      {...rest}
    >
      {children}
    </div>
  )
}
