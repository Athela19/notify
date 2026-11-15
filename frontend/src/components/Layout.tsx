import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useMe } from '../hooks/useMe.ts'
import { cn } from '../lib/cn.ts'
import { APP_NAME } from '../lib/env.ts'
import { authApi } from '../services/auth.ts'
import Header from './Header.tsx'
import RealtimeProvider from './RealtimeProvider.tsx'
import Sidebar from './Sidebar.tsx'
import IconButton from './ui/IconButton.tsx'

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
  const closeDrawer = () => setDrawer(false)

  return (
    <RealtimeProvider>
      <div className="flex h-full flex-col bg-neutral-50">
        <div className="fixed inset-y-0 left-0 z-30 hidden w-sidebar md:flex">
          <Sidebar />
        </div>

        <div
          className={cn(
            'fixed inset-0 z-40 md:hidden',
            drawer ? 'pointer-events-auto' : 'pointer-events-none',
          )}
        >
          <IconButton
            label="Tutup navigasi"
            variant="unstyled"
            size="none"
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
              'absolute inset-y-0 left-0 w-sidebar shadow-lg transition-transform duration-sidebar',
              drawer ? 'translate-x-0' : '-translate-x-full',
            )}
          >
            <Sidebar onNavigate={closeDrawer} onClose={closeDrawer} />
          </div>
        </div>

        <div className="flex min-h-0 flex-1 flex-col md:pl-sidebar">
          <Header
            name={name}
            role={roleLabel(user?.role)}
            onOpenNav={() => setDrawer(true)}
            onLogout={() => logout.mutate()}
          />

          <main className="mx-auto flex min-h-0 w-full max-w-content flex-1 flex-col p-4 sm:p-6 lg:p-8">
            <Outlet />
          </main>
        </div>
      </div>
    </RealtimeProvider>
  )
}
