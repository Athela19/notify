import { Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout.tsx'
import RequireAuth from './components/RequireAuth.tsx'
import ForgotPassword from './pages/auth/ForgotPassword.tsx'
import Login from './pages/auth/Login.tsx'
import Register from './pages/auth/Register.tsx'
import ResetPassword from './pages/auth/ResetPassword.tsx'
import VerifyEmail from './pages/auth/VerifyEmail.tsx'
import Overview from './pages/Overview.tsx'
import Placeholder from './pages/Placeholder.tsx'
import Settings from './pages/Settings.tsx'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
      <Route path="/verify-email" element={<VerifyEmail />} />
      <Route path="/forgot-password" element={<ForgotPassword />} />
      <Route path="/reset-password" element={<ResetPassword />} />

      <Route element={<RequireAuth />}>
        <Route element={<Layout />}>
          <Route index element={<Overview />} />
          <Route
            path="devices"
            element={<Placeholder title="Devices" description="Kelola device dan pairing QR." />}
          />
          <Route
            path="inbox"
            element={<Placeholder title="Inbox" description="Percakapan WhatsApp dua arah." />}
          />
          <Route
            path="messages"
            element={<Placeholder title="Messages" description="Riwayat dan status pengiriman." />}
          />
          <Route
            path="api-keys"
            element={<Placeholder title="API Keys" description="Kelola akses integrasi." />}
          />
          <Route
            path="webhooks"
            element={<Placeholder title="Webhooks" description="Endpoint event dan riwayat delivery." />}
          />
          <Route path="settings" element={<Settings />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Route>
    </Routes>
  )
}
