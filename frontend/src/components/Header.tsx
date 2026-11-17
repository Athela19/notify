import { Bell, Menu } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'
import { cn } from '../lib/cn.ts'
import IconButton from './ui/IconButton.tsx'
import Logo from './Logo.tsx'
import UserMenu from './UserMenu.tsx'

type Props = {
  name: string
  onOpenNav: () => void
  onLogout: () => void
}

export default function Header({ name, onOpenNav, onLogout }: Props) {
  const [notifOpen, setNotifOpen] = useState(false)
  const notifRef = useRef<HTMLDivElement>(null)
  const notifId = useId()

  useEffect(() => {
    if (!notifOpen) {
      return
    }
    const onPointer = (event: MouseEvent) => {
      if (!notifRef.current?.contains(event.target as Node)) {
        setNotifOpen(false)
      }
    }
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setNotifOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [notifOpen])

  return (
    <header className="sticky top-0 z-20 flex h-header items-center gap-3 border-b border-neutral-200 bg-white px-4 sm:px-6 lg:px-8">
      <div className="flex items-center md:hidden">
        <Logo compact />
      </div>

      <div className="ml-auto flex shrink-0 items-center gap-1 sm:gap-2">
        <div ref={notifRef} className={cn('relative', notifOpen && 'z-50')}>
          <IconButton
            label="Notifikasi"
            variant="ghost"
            size="md"
            aria-haspopup="menu"
            aria-expanded={notifOpen}
            aria-controls={notifId}
            onClick={() => setNotifOpen((value) => !value)}
            className={cn(notifOpen && 'bg-neutral-100 text-neutral-700')}
          >
            <Bell className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
          </IconButton>

          {notifOpen && (
            <div
              id={notifId}
              role="menu"
              className="absolute right-0 z-[60] mt-2 w-72 overflow-hidden rounded-lg border border-neutral-200 bg-white py-1 shadow-dropdown"
            >
              <div className="border-b border-neutral-200 px-4 py-3">
                <p className="text-sm font-semibold text-neutral-900">Notifikasi</p>
              </div>
              <p className="px-4 py-8 text-center text-[13px] text-neutral-500">
                Belum ada notifikasi
              </p>
            </div>
          )}
        </div>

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
