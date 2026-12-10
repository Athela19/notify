import { Bell, Menu } from 'lucide-react'
import { cn } from '../../lib/cn.ts'
import DropdownMenu from '../ui/DropdownMenu.tsx'
import IconButton from '../ui/IconButton.tsx'
import Logo from './Logo.tsx'
import UserMenu from './UserMenu.tsx'

type Props = {
  name: string
  onOpenNav: () => void
  onLogout: () => void
}

export default function Header({ name, onOpenNav, onLogout }: Props) {
  return (
    <header className="sticky top-0 z-20 flex h-header items-center gap-3 border-b border-neutral-200 bg-white px-4 sm:px-6 lg:px-8">
      <div className="flex items-center md:hidden">
        <Logo compact />
      </div>

      <div className="ml-auto flex shrink-0 items-center gap-1 sm:gap-2">
        <DropdownMenu
          label="Notifikasi"
          menuClassName="w-72"
          trigger={({ open, ...triggerProps }) => (
            <IconButton
              {...triggerProps}
              label="Notifikasi"
              variant="ghost"
              size="md"
              className={cn(open && 'bg-neutral-100 text-neutral-700')}
            >
              <Bell className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
            </IconButton>
          )}
        >
          <div className="border-b border-neutral-200 px-4 py-3">
            <p className="text-sm font-semibold text-neutral-900">Notifikasi</p>
          </div>
          <p className="px-4 py-8 text-center text-[0.8125rem] text-neutral-500">
            Belum ada notifikasi
          </p>
        </DropdownMenu>

        <div className="hidden md:block">
          <UserMenu name={name} onLogout={onLogout} />
        </div>

        <IconButton
          label="Buka navigasi"
          variant="ghost"
          size="md"
          onClick={onOpenNav}
          className="md:hidden"
        >
          <Menu className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
        </IconButton>
      </div>
    </header>
  )
}
