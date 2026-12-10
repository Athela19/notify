import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'

type StageProps = {
  children?: ReactNode
  className?: string
}

export function ModalStage({ children, className }: StageProps) {
  if (children == null || children === false) {
    return null
  }

  return (
    <div
      className={cn(
        'flex min-h-[7.5rem] flex-col items-center justify-center gap-2 py-2',
        className,
      )}
    >
      {children}
    </div>
  )
}

type MessageProps = {
  title?: string
  detail?: string | null
  tone?: 'neutral' | 'error' | 'success'
  className?: string
}

export function ModalMessage({ title, detail, tone = 'neutral', className }: MessageProps) {
  if (!title && !detail) {
    return null
  }

  return (
    <div className={cn('space-y-1 text-center', className)}>
      {title && <p className="text-sm font-medium text-neutral-800">{title}</p>}
      {detail && (
        <p
          className={cn(
            'text-sm',
            tone === 'error' && 'text-danger',
            tone === 'success' && 'text-success',
            tone === 'neutral' && 'text-neutral-500',
          )}
        >
          {detail}
        </p>
      )}
    </div>
  )
}
