import type { ReactNode } from 'react'
import type { StatusTone } from '../../lib/status.ts'
import Badge from './Badge.tsx'

type Props = {
  tone?: StatusTone
  children: ReactNode
}

export default function StatusBadge({ tone = 'neutral', children }: Props) {
  return <Badge tone={tone}>{children}</Badge>
}
