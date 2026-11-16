import { Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout.tsx'
import RequireAuth from './components/RequireAuth.tsx'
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
          <Route path="devices" element={<Devices />} />
          <Route path="messages" element={<Messages />} />
          <Route path="messages/history" element={<MessageHistory />} />
          <Route path="broadcast" element={<Broadcast />} />
          <Route path="inbox" element={<Navigate to="/messages" replace />} />
          <Route path="api-keys" element={<ApiKeys />} />
          <Route path="webhooks" element={<Placeholder title="Webhooks" />} />
          <Route path="settings" element={<Settings />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Route>
    </Routes>
  )
}
