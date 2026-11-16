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
  default_country_code?: string
  created_at?: string
  updated_at?: string
}

export type SessionData = {
  user: User
  tenant: Tenant
}

export type AuthResponse = SessionData & {
  csrf_token: string
}

export type SessionInfo = {
  id: string
  ip: string
  user_agent: string
  created_at: string
  last_used_at: string | null
  current: boolean
}

export type TenantUpdateInput = {
  name?: string
  timezone?: string
  default_country_code?: string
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
