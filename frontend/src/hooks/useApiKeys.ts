import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiKeysApi } from '../services/apikeys.ts'
import type {
  ApiKey,
  ApiKeyListMeta,
  ApiKeyListParams,
  CreateApiKeyInput,
} from '../types/apikey.ts'

export const apiKeyKeys = {
  all: ['api-keys'] as const,
  list: (params: ApiKeyListParams) => [...apiKeyKeys.all, 'list', params] as const,
}

export type ApiKeyListData = {
  keys: ApiKey[]
  meta: ApiKeyListMeta
}

export function useApiKeys(params: ApiKeyListParams) {
  return useQuery({
    queryKey: apiKeyKeys.list(params),
    queryFn: async () => {
      const result = await apiKeysApi.list(params)
      return {
        keys: result.data.api_keys,
        meta: result.meta ?? { page: 1, per_page: 10, total: 0, total_pages: 0 },
      }
    },
    placeholderData: (previous) => previous,
    staleTime: 30_000,
  })
}

export function useCreateApiKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateApiKeyInput) => apiKeysApi.create(input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: apiKeyKeys.all }),
  })
}

export function useRevokeApiKey() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => apiKeysApi.revoke(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: apiKeyKeys.all }),
  })
}
