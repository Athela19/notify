import {
  History,
  KeyRound,
  LayoutDashboard,
  Megaphone,
  MessageSquare,
  Settings,
  ShieldCheck,
  Smartphone,
  Webhook,
  X,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { useMe } from '../../hooks/useMe.ts'
import { cn } from '../../lib/cn.ts'
import IconButton from '../ui/IconButton.tsx'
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
      { to: '/', label: 'Ringkasan', icon: LayoutDashboard, end: true },
      { to: '/devices', label: 'Perangkat', icon: Smartphone },
      { to: '/messages', label: 'Percakapan', icon: MessageSquare, end: true },
      { to: '/messages/history', label: 'Riwayat Pesan', icon: History },
      { to: '/siaran', label: 'Siaran', icon: Megaphone },
    ],
  },
  {
    label: 'Pengembang',
    items: [
      { to: '/api-keys', label: 'Kunci API', icon: KeyRound },
      { to: '/webhooks', label: 'Webhook', icon: Webhook },
    ],
  },
  {
    label: 'Akun',
    items: [{ to: '/settings', label: 'Pengaturan', icon: Settings }],
  },
]

function itemClass(active: boolean) {
  return cn(
    'flex h-[2.625rem] items-center gap-3 rounded-nav px-3 text-sm font-medium transition duration-hover',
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
  const { data: session } = useMe()
  const visibleSections =
    session?.user.role === 'super_admin'
      ? [
          sections[0],
          sections[1],
          { label: 'Admin', items: [{ to: '/admin', label: 'Konsol Admin', icon: ShieldCheck }] },
          sections[2],
        ]
      : sections

  return (
    <aside className={cn('flex h-full w-full flex-col bg-sidebar', className)}>
      <div className="relative flex h-[4.75rem] shrink-0 items-center justify-center px-4">
        <Logo variant="dark" className="justify-center" />
        {onClose && (
          <IconButton
            label="Tutup navigasi"
            variant="unstyled"
            size="md"
            onClick={onClose}
            className="absolute right-3 text-white/70 hover:bg-sidebar-hover hover:text-white focus-visible:ring-brand-400 md:hidden"
          >
            <X className="h-[1.125rem] w-[1.125rem]" strokeWidth={1.75} aria-hidden="true" />
          </IconButton>
        )}
      </div>

      <nav className="ui-scroll flex-1 overflow-y-auto px-4 py-4" aria-label="Navigasi utama">
        {visibleSections.map((section) => (
          <div key={section.label} className="mb-6 last:mb-0">
            <p className="mb-2 px-3 text-[0.6875rem] font-semibold uppercase tracking-wider text-white/40">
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
                  <item.icon className="h-[1.125rem] w-[1.125rem] shrink-0" strokeWidth={1.75} aria-hidden="true" />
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
