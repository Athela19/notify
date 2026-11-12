import { LogOut, Settings } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { cn } from '../lib/cn.ts'
import { initials } from '../lib/initials.ts'

type Props = {
  name: string
  role: string
  onLogout: () => void
}

export default function UserMenu({ name, role, onLogout }: Props) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const menuId = useId()

  useEffect(() => {
    if (!open) {
      return
    }
    const onPointer = (event: MouseEvent) => {
      if (!root.current?.contains(event.target as Node)) {
        setOpen(false)
      }
    }
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  return (
    <div ref={root} className={cn('relative', open && 'z-50')}>
      <button
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => setOpen((value) => !value)}
        className={cn(
          'inline-flex h-10 max-w-[240px] items-center gap-2 rounded-md px-1.5 transition duration-hover',
          'hover:bg-neutral-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500',
          open && 'bg-neutral-100',
        )}
      >
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-brand-50 text-xs font-semibold text-brand-600">
          {initials(name)}
        </span>
        <span className="hidden min-w-0 text-left sm:block">
          <span className="block truncate text-[13px] font-medium text-neutral-800">{name}</span>
          <span className="block truncate text-xs text-neutral-500">{role}</span>
        </span>
      </button>

      {open && (
        <div
          id={menuId}
          role="menu"
          className="absolute right-0 z-[60] mt-2 w-52 overflow-hidden rounded-lg border border-neutral-200 bg-white py-1 shadow-dropdown"
        >
          <Link
            role="menuitem"
            to="/settings"
            onClick={() => setOpen(false)}
            className="relative flex h-10 items-center gap-2 px-3 text-sm text-neutral-700 transition duration-hover hover:bg-neutral-50 focus-visible:bg-neutral-50 focus-visible:outline-none"
          >
            <Settings className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Pengaturan profil
          </Link>
          <button
            role="menuitem"
            type="button"
            onClick={() => {
              setOpen(false)
              onLogout()
            }}
            className="relative flex h-10 w-full items-center gap-2 px-3 text-sm text-neutral-700 transition duration-hover hover:bg-neutral-50 focus-visible:bg-neutral-50 focus-visible:outline-none"
          >
            <LogOut className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Keluar
          </button>
        </div>
      )}
    </div>
  )
}
