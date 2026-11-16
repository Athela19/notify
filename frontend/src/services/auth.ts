import { apiRequest } from './http.ts'
import type {
  AuthResponse,
  SessionData,
  SessionInfo,
  UpdateProfileInput,
  UpdateProfileResponse,
} from '../types/auth.ts'

export const authApi = {
  me: () => apiRequest<SessionData>('/auth/me'),

  login: (email: string, password: string) =>
    apiRequest<AuthResponse>('/auth/login', { method: 'POST', body: { email, password } }),

  register: (name: string, email: string, password: string) =>
    apiRequest<{ user: SessionData['user'] }>('/auth/register', {
      method: 'POST',
      body: { name, email, password },
    }),

  verifyEmail: (email: string, code: string) =>
    apiRequest<AuthResponse>('/auth/verify-email', { method: 'POST', body: { email, code } }),

  resendVerification: (email: string) =>
    apiRequest<{ message: string }>('/auth/resend-verification', {
      method: 'POST',
      body: { email },
    }),

  forgotPassword: (email: string) =>
    apiRequest<{ message: string }>('/auth/forgot-password', { method: 'POST', body: { email } }),

  resetPassword: (email: string, code: string, newPassword: string) =>
    apiRequest<{ message: string }>('/auth/reset-password', {
      method: 'POST',
      body: { email, code, new_password: newPassword },
    }),

  logout: () => apiRequest<void>('/auth/logout', { method: 'POST' }),

  updateProfile: (input: UpdateProfileInput) =>
    apiRequest<UpdateProfileResponse>('/auth/me', { method: 'PATCH', body: input }),

  listSessions: () => apiRequest<SessionInfo[]>('/auth/sessions'),

  revokeSession: (id: string) =>
    apiRequest<void>(`/auth/sessions/${id}`, { method: 'DELETE' }),
}
