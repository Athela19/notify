import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useMe } from '../hooks/useMe.ts'
import PageLoader from './PageLoader.tsx'

export default function RequireAuth() {
  const me = useMe()
  const location = useLocation()

  if (me.isLoading) {
    return <PageLoader label="Memeriksa sesi" />
  }
  if (!me.data) {
    const from = `${location.pathname}${location.search}`
    return <Navigate to="/login" replace state={{ from }} />
  }
  return <Outlet />
}
