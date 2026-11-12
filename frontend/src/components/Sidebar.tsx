import {
  KeyRound,
  LayoutDashboard,
  Megaphone,
  MessageSquare,
  PanelLeftClose,
  Settings,
  Smartphone,
  Webhook,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { cn } from '../lib/cn.ts'
import Logo from './Logo.tsx'

type NavItem = {
  to: string
  label: string
  icon: LucideIcon
  end?: boolean
}

const sections: { label: string; items: NavItem[] }[] = [
  {
    label: 'Utama',
    items: [
      { to: '/', label: 'Overview', icon: LayoutDashboard, end: true },
      { to: '/devices', label: 'Devices', icon: Smartphone },
      { to: '/messages', label: 'Messages', icon: MessageSquare },
      { to: '/broadcast', label: 'Broadcast', icon: Megaphone },
    ],
  },
  {
    label: 'Developer',
    items: [
      { to: '/api-keys', label: 'API Keys', icon: KeyRound },
      { to: '/webhooks', label: 'Webhooks', icon: Webhook },
    ],
  },
  {
    label: 'Akun',
    items: [{ to: '/settings', label: 'Settings', icon: Settings }],
  },
]

function itemClass(active: boolean) {
  return cn(
    'flex h-10 items-center gap-3 rounded-md px-3 text-sm font-medium transition duration-hover',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500 focus-visible:ring-offset-1',
    active
      ? 'bg-brand-50 text-brand-600'
      : 'text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900',
  )
}

type Props = {
  onNavigate?: () => void
  onClose?: () => void
  className?: string
}

export default function Sidebar({ onNavigate, onClose, className }: Props) {
  return (
    <aside className={cn('flex h-full w-full flex-col bg-white', className)}>
      <div className="flex h-16 shrink-0 items-center justify-between gap-2 border-b border-neutral-200 px-4">
        <Logo />
        {onClose && (
          <button
            type="button"
            onClick={onClose}
            aria-label="Tutup navigasi"
            className="inline-flex h-10 w-10 items-center justify-center rounded-md text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500 md:hidden"
          >
            <PanelLeftClose className="h-[18px] w-[18px]" strokeWidth={1.75} aria-hidden="true" />
          </button>
        )}
      </div>

      <nav className="flex-1 overflow-y-auto px-3 py-4" aria-label="Navigasi utama">
        {sections.map((section) => (
          <div key={section.label} className="mb-6 last:mb-0">
            <p className="mb-2 px-3 text-[11px] font-semibold uppercase tracking-wider text-neutral-400">
              {section.label}
            </p>
            <div className="space-y-1">
              {section.items.map((item) => (
                <NavLink
                  key={item.to}
                  to={item.to}
                  end={item.end}
                  onClick={onNavigate}
                  className={({ isActive }) => itemClass(isActive)}
                >
                  <item.icon className="h-[18px] w-[18px] shrink-0" strokeWidth={1.75} aria-hidden="true" />
                  <span className="truncate">{item.label}</span>
                </NavLink>
              ))}
            </div>
          </div>
        ))}
      </nav>
    </aside>
  )
}
