import { LogOut, Settings } from 'lucide-react'
import { cn } from '../../lib/cn.ts'
import { initials } from '../../lib/initials.ts'
import Button from '../ui/Button.tsx'
import DropdownMenu from '../ui/DropdownMenu.tsx'
import MenuItem, { MenuLink } from '../ui/MenuItem.tsx'

type Props = {
  name: string
  onLogout: () => void
}

export default function UserMenu({ name, onLogout }: Props) {
  return (
    <DropdownMenu
      label="Menu akun"
      menuClassName="w-52"
      trigger={({ open, ...triggerProps }) => (
        <Button
          {...triggerProps}
          variant="ghost"
          size="none"
          justify="start"
          className={cn(
            'h-10 max-w-[15rem] gap-2 rounded-md px-1.5',
            open && 'bg-neutral-100',
          )}
        >
          <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-brand-50 text-xs font-semibold text-brand-600">
            {initials(name)}
          </span>
          <span className="hidden truncate text-[0.8125rem] font-medium text-neutral-800 sm:block">
            {name}
          </span>
        </Button>
      )}
    >
      <MenuLink role="menuitem" to="/settings">
        <Settings className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        Pengaturan profil
      </MenuLink>
      <MenuItem role="menuitem" onClick={onLogout}>
        <LogOut className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        Keluar
      </MenuItem>
    </DropdownMenu>
  )
}
