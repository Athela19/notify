import { Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/layout/Layout.tsx'
import RequireAuth from './components/RequireAuth.tsx'
import RequireSuperAdmin from './components/RequireSuperAdmin.tsx'
import ForgotPassword from './pages/auth/ForgotPassword.tsx'
import Login from './pages/auth/Login.tsx'
import Register from './pages/auth/Register.tsx'
import ResetPassword from './pages/auth/ResetPassword.tsx'
import VerifyEmail from './pages/auth/VerifyEmail.tsx'
import ApiKeys from './pages/ApiKeys.tsx'
import Broadcast from './pages/Broadcast.tsx'
import Devices from './pages/Devices.tsx'
import MessageHistory from './pages/MessageHistory.tsx'
import Messages from './pages/Messages.tsx'
import Overview from './pages/Overview.tsx'
import Settings from './pages/Settings.tsx'
import Webhooks from './pages/Webhooks.tsx'
import Admin from './pages/admin/Admin.tsx'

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
          <Route path="devices" element={<Devices />} />
          <Route path="messages" element={<Messages />} />
          <Route path="messages/history" element={<MessageHistory />} />
          <Route path="siaran" element={<Broadcast />} />
          <Route path="inbox" element={<Navigate to="/messages" replace />} />
          <Route path="api-keys" element={<ApiKeys />} />
          <Route path="webhooks" element={<Webhooks />} />
          <Route path="settings" element={<Settings />} />
          <Route element={<RequireSuperAdmin />}>
            <Route path="admin" element={<Admin />} />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Route>
    </Routes>
  )
}
