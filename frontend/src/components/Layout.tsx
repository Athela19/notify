import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Menu } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useMe } from '../hooks/useMe.ts'
import { cn } from '../lib/cn.ts'
import { APP_NAME } from '../lib/env.ts'
import { authApi } from '../services/auth.ts'
import Sidebar from './Sidebar.tsx'
import UserMenu from './UserMenu.tsx'

const pageTitles: Record<string, string> = {
  '/': 'Overview',
  '/devices': 'Devices',
  '/inbox': 'Inbox',
  '/messages': 'Messages',
  '/api-keys': 'API Keys',
  '/webhooks': 'Webhooks',
  '/settings': 'Settings',
}

function roleLabel(role?: string): string {
  if (role === 'super_admin') {
    return 'Super Admin'
  }
  return 'Pengguna'
}

export default function Layout() {
  const [drawer, setDrawer] = useState(false)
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
    setDrawer(false)
  }, [location.pathname])

  useEffect(() => {
    if (!drawer) {
      return
    }
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setDrawer(false)
      }
    }
    document.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      document.removeEventListener('keydown', onKey)
    }
  }, [drawer])

  const user = data?.user
  const name = user?.name ?? `Pengguna ${APP_NAME}`
  const title = pageTitles[location.pathname] ?? APP_NAME
  const closeDrawer = () => setDrawer(false)

  return (
    <div className="min-h-full bg-neutral-50">
      <div className="fixed inset-y-0 left-0 z-30 hidden w-sidebar border-r border-neutral-200 md:flex">
        <Sidebar />
      </div>

      <div
        className={cn(
          'fixed inset-0 z-40 md:hidden',
          drawer ? 'pointer-events-auto' : 'pointer-events-none',
        )}
      >
        <button
          type="button"
          aria-label="Tutup navigasi"
          tabIndex={drawer ? 0 : -1}
          className={cn(
            'absolute inset-0 bg-neutral-900/40 transition-opacity duration-sidebar',
            drawer ? 'opacity-100' : 'opacity-0',
          )}
          onClick={closeDrawer}
        />
        <div
          role="dialog"
          aria-modal="true"
          aria-label="Navigasi utama"
          className={cn(
            'absolute inset-y-0 left-0 w-sidebar border-r border-neutral-200 shadow-lg transition-transform duration-sidebar',
            drawer ? 'translate-x-0' : '-translate-x-full',
          )}
        >
          <Sidebar onNavigate={closeDrawer} onClose={closeDrawer} />
        </div>
      </div>

      <div className="min-h-full md:pl-sidebar">
        <header className="sticky top-0 z-20 flex h-16 items-center gap-2 border-b border-neutral-200 bg-white px-4 sm:px-6">
          <button
            type="button"
            onClick={() => setDrawer(true)}
            aria-label="Buka navigasi"
            className="inline-flex h-10 w-10 items-center justify-center rounded-md text-neutral-500 hover:bg-neutral-100 hover:text-neutral-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-500 md:hidden"
          >
            <Menu className="h-5 w-5" strokeWidth={1.75} aria-hidden="true" />
          </button>

          <h1 className="ml-1 min-w-0 flex-1 truncate text-sm font-semibold text-neutral-800">
            {title}
          </h1>

          <UserMenu
            name={name}
            role={roleLabel(user?.role)}
            onLogout={() => logout.mutate()}
          />
        </header>

        <main className="mx-auto w-full max-w-content p-4 sm:p-6 lg:p-8">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
