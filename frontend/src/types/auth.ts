export type User = {
  id: string
  tenant_id: string
  name: string
  email: string
  pending_email?: string
  role: 'user' | 'super_admin'
  status: 'unverified' | 'active' | 'suspended'
  email_verified_at?: string
  created_at: string
}

export type Tenant = {
  id: string
  name: string
  status: 'active' | 'suspended'
  timezone: string
}

export type SessionData = {
  user: User
  tenant: Tenant
}

export type AuthResponse = SessionData & {
  csrf_token: string
}

export type UpdateProfileInput = {
  name?: string
  current_password?: string
  new_password?: string
  new_email?: string
}

export type UpdateProfileResponse = {
  user: User
  email_change_pending: boolean
  message: string
}
