import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import Button from './Button.tsx'
import EmptyState from './EmptyState.tsx'

type Props = {
  icon: LucideIcon
  entity: string
  hasFilter: boolean
  onReset: () => void
  description?: string
  action?: ReactNode
  className?: string
}

export default function ListEmptyState({
  icon,
  entity,
  hasFilter,
  onReset,
  description,
  action,
  className = 'h-full',
}: Props) {
  if (hasFilter) {
    return (
      <EmptyState
        icon={icon}
        title={`Tidak ada ${entity} yang cocok`}
        description="Ubah kata kunci atau filter, lalu coba lagi."
        action={
          <Button size="sm" variant="outline" onClick={onReset}>
            Reset filter
          </Button>
        }
        className={className}
      />
    )
  }

  return (
    <EmptyState
      icon={icon}
      title={`Belum ada ${entity}`}
      description={description}
      action={action}
      className={className}
    />
  )
}
