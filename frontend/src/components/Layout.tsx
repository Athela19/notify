import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Inbox,
  KeyRound,
  LayoutDashboard,
  LogOut,
  Menu,
  MessageSquare,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
  Smartphone,
  Webhook,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useMe } from '../hooks/useMe.ts'
import { cn } from '../lib/cn.ts'
import { APP_NAME } from '../lib/env.ts'
import { authApi } from '../services/auth.ts'
import Logo from './Logo.tsx'

type NavItem = {
  to: string
  label: string
  icon: LucideIcon
  end?: boolean
}

type Section = {
  label: string
  items: NavItem[]
}

const sections: Section[] = [
  {
    label: 'Utama',
    items: [
      { to: '/', label: 'Overview', icon: LayoutDashboard, end: true },
      { to: '/devices', label: 'Devices', icon: Smartphone },
      { to: '/inbox', label: 'Inbox', icon: Inbox },
      { to: '/messages', label: 'Messages', icon: MessageSquare },
    ],
  },
  {
    label: 'Developer',
    items: [
      { to: '/api-keys', label: 'API Keys', icon: KeyRound },
      { to: '/webhooks', label: 'Webhooks', icon: Webhook },
    ],
  },
]

const pageTitles: Record<string, string> = {
  '/': 'Overview',
  '/devices': 'Devices',
  '/inbox': 'Inbox',
  '/messages': 'Messages',
  '/api-keys': 'API Keys',
  '/webhooks': 'Webhooks',
  '/settings': 'Settings',
}

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  return (parts[0]?.[0] ?? 'W') + (parts[1]?.[0] ?? '')
}

function SidebarNav({ collapsed, onNavigate }: { collapsed: boolean; onNavigate?: () => void }) {
  return (
    <nav className="flex-1 overflow-y-auto px-3 py-4" aria-label="Navigasi utama">
      {sections.map((section) => (
        <div key={section.label} className="mb-6 last:mb-0">
          <p
            className={cn(
              'mb-2 text-[11px] font-semibold uppercase tracking-wider text-neutral-400',
              collapsed ? 'sr-only' : 'px-3',
            )}
          >
            {section.label}
          </p>
          <div className="space-y-1">
            {section.items.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                onClick={onNavigate}
                title={collapsed ? item.label : undefined}
                className={({ isActive }) =>
                  cn(
                    'flex h-10 items-center gap-3 rounded-md px-3 text-sm font-medium transition duration-hover',
                    collapsed && 'justify-center px-0',
                    isActive
                      ? 'bg-brand-50 text-brand-600'
                      : 'text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900',
                  )
                }
              >
                <item.icon className="h-[18px] w-[18px] shrink-0" strokeWidth={1.75} aria-hidden="true" />
                <span className={collapsed ? 'sr-only' : 'truncate'}>{item.label}</span>
              </NavLink>
            ))}
          </div>
        </div>
      ))}
    </nav>
  )
}

type SidebarFooterProps = {
  collapsed: boolean
  name: string
  email: string
  onLogout: () => void
  onNavigate?: () => void
}

function SidebarFooter({ collapsed, name, email, onLogout, onNavigate }: SidebarFooterProps) {
  return (
    <div className="border-t border-neutral-200 p-3">
      <NavLink
        to="/settings"
        onClick={onNavigate}
        title={collapsed ? 'Settings' : undefined}
        className={({ isActive }) =>
          cn(
            'flex h-10 items-center gap-3 rounded-md px-3 text-sm font-medium transition duration-hover',
            collapsed && 'justify-center px-0',
            isActive
              ? 'bg-brand-50 text-brand-600'
              : 'text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900',
          )
        }
      >
        <Settings className="h-[18px] w-[18px] shrink-0" strokeWidth={1.75} aria-hidden="true" />
        <span className={collapsed ? 'sr-only' : 'truncate'}>Settings</span>
      </NavLink>

      {!collapsed && (
        <div className="mt-3 flex items-center gap-3 rounded-md bg-neutral-50 p-3">
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-brand-100 text-sm font-semibold uppercase text-brand-700">
            {initials(name)}
          </span>
          <div className="min-w-0">
            <p className="truncate text-sm font-medium text-neutral-800">{name}</p>
            <p className="truncate text-xs text-neutral-500">{email}</p>
          </div>
        </div>
      )}

      <button
        type="button"
        onClick={onLogout}
        title={collapsed ? 'Keluar' : undefined}
        className={cn(
          'mt-2 flex h-10 w-full items-center gap-3 rounded-md px-3 text-sm font-medium text-neutral-600 transition duration-hover hover:bg-neutral-100 hover:text-neutral-900',
          collapsed && 'justify-center px-0',
        )}
      >
        <LogOut className="h-[18px] w-[18px] shrink-0" strokeWidth={1.75} aria-hidden="true" />
        <span className={collapsed ? 'sr-only' : 'Keluar'}>Keluar</span>
      </button>
    </div>
  )
}

export default function Layout() {
  const [mobileOpen, setMobileOpen] = useState(false)
  const [collapsed, setCollapsed] = useState(() => {
    try {
      return localStorage.getItem('wanot.sidebar') === 'collapsed'
    } catch {
      return false
    }
  })
  const { data } = useMe()
  const location = useLocation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const logout = useMutation({
    mutationFn: authApi.logout,
    onSettled: () => {
      queryClient.clear()
      navigate('/login', { replace: true })
    },
  })

  useEffect(() => {
    try {
      localStorage.setItem('wanot.sidebar', collapsed ? 'collapsed' : 'expanded')
    } catch {
      // abaikan
    }
  }, [collapsed])

  useEffect(() => {
    if (!mobileOpen) {
      return
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setMobileOpen(false)
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [mobileOpen])

  const user = data?.user
  const tenant = data?.tenant
  const name = user?.name ?? `Pengguna ${APP_NAME}`
  const email = user?.email ?? ''
  const title = pageTitles[location.pathname] ?? APP_NAME

  return (
    <div className="min-h-full bg-neutral-50">
      <aside
        className={cn(
          'fixed inset-y-0 left-0 z-30 hidden flex-col border-r border-neutral-200 bg-white transition-[width] duration-sidebar lg:flex',
          collapsed ? 'w-sidebar-collapsed' : 'w-sidebar',
        )}
      >
        <div className={cn('flex h-16 shrink-0 items-center border-b border-neutral-200', collapsed ? 'justify-center px-2' : 'px-4')}>
          <Logo compact={collapsed} />
        </div>
        <SidebarNav collapsed={collapsed} />
        <SidebarFooter
          collapsed={collapsed}
          name={name}
          email={email}
          onLogout={() => logout.mutate()}
        />
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-40 lg:hidden">
          <button
            type="button"
            aria-label="Tutup navigasi"
            className="absolute inset-0 bg-neutral-900/40"
            onClick={() => setMobileOpen(false)}
          />
          <aside
            role="dialog"
            aria-modal="true"
            aria-label="Navigasi utama"
            className="absolute inset-y-0 left-0 flex w-sidebar flex-col border-r border-neutral-200 bg-white"
          >
            <div className="flex h-16 shrink-0 items-center justify-between border-b border-neutral-200 px-4">
              <Logo />
              <button
                type="button"
                onClick={() => setMobileOpen(false)}
                aria-label="Tutup navigasi"
                className="rounded-md p-2 text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700"
              >
                <PanelLeftClose className="h-[18px] w-[18px]" strokeWidth={1.75} aria-hidden="true" />
              </button>
            </div>
            <SidebarNav collapsed={false} onNavigate={() => setMobileOpen(false)} />
            <SidebarFooter
              collapsed={false}
              name={name}
              email={email}
              onLogout={() => logout.mutate()}
              onNavigate={() => setMobileOpen(false)}
            />
          </aside>
        </div>
      )}

      <div
        className={cn(
          'min-h-full transition-[padding] duration-sidebar',
          collapsed ? 'lg:pl-sidebar-collapsed' : 'lg:pl-sidebar',
        )}
      >
        <header className="sticky top-0 z-20 flex h-16 items-center gap-2 border-b border-neutral-200 bg-white px-4 sm:px-6">
          <button
            type="button"
            onClick={() => setMobileOpen(true)}
            aria-label="Buka navigasi"
            className="rounded-md p-2 text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700 lg:hidden"
          >
            <Menu className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
          </button>
          <button
            type="button"
            onClick={() => setCollapsed((value) => !value)}
            aria-label={collapsed ? 'Bentangkan sidebar' : 'Ciutkan sidebar'}
            className="hidden rounded-md p-2 text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700 lg:inline-flex"
          >
            {collapsed ? (
              <PanelLeftOpen className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
            ) : (
              <PanelLeftClose className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
            )}
          </button>

          <div className="ml-1 min-w-0 flex-1">
            <p className="text-xs text-neutral-400">{APP_NAME}</p>
            <p className="truncate text-sm font-semibold text-neutral-800">{title}</p>
          </div>

          <Link
            to="/settings"
            className="hidden items-center gap-2 rounded-md px-2 py-1.5 transition duration-hover hover:bg-neutral-100 sm:flex"
          >
            <span className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-100 text-xs font-semibold uppercase text-brand-700">
              {initials(name)}
            </span>
            <span className="max-w-[180px] text-right">
              <span className="block truncate text-[13px] font-medium text-neutral-800">{name}</span>
              <span className="block truncate text-xs text-neutral-500">{tenant?.name ?? 'Workspace'}</span>
            </span>
          </Link>

          <button
            type="button"
            onClick={() => logout.mutate()}
            aria-label="Keluar"
            className="rounded-md p-2 text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700 sm:hidden"
          >
            <LogOut className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
          </button>
        </header>

        <main className="mx-auto w-full max-w-content p-4 sm:p-6 lg:p-8">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
