import { ShieldAlert } from 'lucide-react'
import { Outlet } from 'react-router-dom'
import ButtonLink from './ui/ButtonLink.tsx'
import Card from './ui/Card.tsx'
import EmptyState from './ui/EmptyState.tsx'
import PageLoader from './PageLoader.tsx'
import { useMe } from '../hooks/useMe.ts'

export default function RequireSuperAdmin() {
  const me = useMe()

  if (me.isLoading) {
    return <PageLoader label="Memeriksa izin admin" className="min-h-full" />
  }
  if (me.data?.user.role !== 'super_admin') {
    return (
      <section className="flex min-h-0 flex-1 flex-col gap-6">
        <Card>
          <EmptyState
            icon={ShieldAlert}
            title="Akses ditolak"
            description="Halaman ini khusus untuk Super Admin. Jika Anda merasa ini keliru, hubungi administrator."
            action={<ButtonLink to="/">Kembali ke Ringkasan</ButtonLink>}
            className="py-10"
          />
        </Card>
      </section>
    )
  }
  return <Outlet />
}
