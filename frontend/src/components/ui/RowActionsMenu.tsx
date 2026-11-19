import { MoreVertical } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { cn } from '../../lib/cn.ts'
import DropdownMenu from './DropdownMenu.tsx'
import IconButton from './IconButton.tsx'
import MenuItem from './MenuItem.tsx'

export type RowAction = {
  label: string
  icon?: LucideIcon
  danger?: boolean
  disabled?: boolean
  onSelect: () => void
}

type Props = {
  label: string
  items: RowAction[]
  align?: 'left' | 'right'
  className?: string
}

export default function RowActionsMenu({ label, items, align = 'right', className }: Props) {
  return (
    <DropdownMenu
      align={align}
      label={label}
      trigger={({ open, ...triggerProps }) => (
        <IconButton
          {...triggerProps}
          label={label}
          variant="ghost"
          size="sm"
          className={cn(open && 'bg-neutral-100 text-neutral-800', className)}
        >
          <MoreVertical className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
      )}
    >
      {items.map((item) => {
        const Icon = item.icon
        if (item.disabled) {
          return (
            <span
              key={item.label}
              role="menuitem"
              aria-disabled="true"
              className="flex h-10 w-full cursor-default items-center gap-2 px-3 text-left text-sm text-neutral-400"
            >
              {Icon && <Icon className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />}
              {item.label}
            </span>
          )
        }
        return (
          <MenuItem key={item.label} role="menuitem" danger={item.danger} onClick={item.onSelect}>
            {Icon && <Icon className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />}
            {item.label}
          </MenuItem>
        )
      })}
    </DropdownMenu>
  )
}
