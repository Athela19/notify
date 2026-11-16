import { apiRequest, apiRequestWithMeta } from './http.ts'
import type {
  ApiKey,
  ApiKeyCreateResult,
  ApiKeyListMeta,
  ApiKeyListParams,
  CreateApiKeyInput,
} from '../types/apikey.ts'

function qs(params: Record<string, string | number | undefined>): string {
  const query = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      query.set(key, String(value))
    }
  }
  const raw = query.toString()
  return raw ? `?${raw}` : ''
}

export const apiKeysApi = {
  list: (params: ApiKeyListParams = {}) =>
    apiRequestWithMeta<{ api_keys: ApiKey[] }, ApiKeyListMeta>(
      `/api-keys${qs(params)}`,
    ),

  create: (input: CreateApiKeyInput) =>
    apiRequest<ApiKeyCreateResult>('/api-keys', { method: 'POST', body: input }),

  revoke: (id: string) => apiRequest<void>(`/api-keys/${id}`, { method: 'DELETE' }),
}
