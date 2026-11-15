import {
  History,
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
import IconButton from './ui/IconButton.tsx'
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
      { to: '/messages', label: 'Percakapan', icon: MessageSquare, end: true },
      { to: '/messages/history', label: 'Riwayat', icon: History },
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
    'flex h-[42px] items-center gap-3 rounded-nav px-3 text-sm font-medium transition duration-hover',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 focus-visible:ring-offset-0',
    active
      ? 'bg-brand-500 text-white'
      : 'text-white/70 hover:bg-sidebar-hover hover:text-white',
  )
}

type Props = {
  onNavigate?: () => void
  onClose?: () => void
  className?: string
}

export default function Sidebar({ onNavigate, onClose, className }: Props) {
  return (
    <aside className={cn('flex h-full w-full flex-col bg-sidebar', className)}>
      <div className="relative flex h-[76px] shrink-0 items-center justify-center px-4">
        <Logo variant="dark" className="justify-center" />
        {onClose && (
          <IconButton
            label="Tutup navigasi"
            variant="unstyled"
            size="md"
            onClick={onClose}
            className="absolute right-3 text-white/70 hover:bg-sidebar-hover hover:text-white focus-visible:ring-brand-400 md:hidden"
          >
            <PanelLeftClose className="h-[18px] w-[18px]" strokeWidth={1.75} aria-hidden="true" />
          </IconButton>
        )}
      </div>

      <nav className="flex-1 overflow-y-auto px-4 py-4" aria-label="Navigasi utama">
        {sections.map((section) => (
          <div key={section.label} className="mb-6 last:mb-0">
            <p className="mb-2 px-3 text-[11px] font-semibold uppercase tracking-wider text-white/40">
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
