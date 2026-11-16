import type { PageMeta } from './pagination.ts'

export type ApiKeyStatus = 'active' | 'revoked'

export type ApiKey = {
  id: string
  tenant_id: string
  name: string
  key_prefix: string
  scopes: string[]
  status: ApiKeyStatus
  last_used_at?: string | null
  expires_at?: string | null
  revoked_at?: string | null
  created_at: string
}

export type ApiKeyListMeta = PageMeta

export type ApiKeyListParams = {
  q?: string
  status?: ApiKeyStatus | ''
  page?: number
  per_page?: number
}

export type CreateApiKeyInput = {
  name: string
  expires_at?: string | null
}

export type ApiKeyCreateResult = {
  api_key: ApiKey
  key: string
}
