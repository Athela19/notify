import type { ReactNode } from 'react'
import { cn } from '../../lib/cn.ts'
import PageTitle from './PageTitle.tsx'

type Props = {
  title: string
  actions?: ReactNode
  className?: string
}

export default function SectionHeader({ title, actions, className }: Props) {
  return (
    <div className={cn('flex shrink-0 flex-wrap justify-between gap-3', className)}>
      <PageTitle as="h2" size="section" title={title} />
      {actions}
    </div>
  )
}
